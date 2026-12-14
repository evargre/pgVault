package sftp

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"path"
	"strconv"
	"strings"
	"time"

	pkgsftp "github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const (
	AuthTypePassword = "password"
	AuthTypeKey      = "key"

	// ZipPrefix is the folder inside the backup ZIP that holds copied files.
	ZipPrefix = "files"

	dialTimeout = 30 * time.Second
)

// SplitPaths turns the newline-separated list of remote paths stored on a
// backup task into a slice, dropping blank lines.
func SplitPaths(raw string) []string {
	var paths []string
	for _, line := range strings.Split(raw, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			paths = append(paths, trimmed)
		}
	}
	return paths
}

// Config describes a remote SFTP source.
type Config struct {
	Host string
	Port int
	User string
	// AuthType is AuthTypePassword or AuthTypeKey.
	AuthType string
	// Secret is the password or the PEM-encoded private key.
	Secret string
	// HostFingerprint is an optional SHA256 host key fingerprint in the
	// OpenSSH format ("SHA256:..."). When empty, the host key is not verified.
	HostFingerprint string
	// Paths are absolute remote files or folders to copy recursively.
	Paths []string
}

func (c Config) clientConfig() (*ssh.ClientConfig, error) {
	var auth ssh.AuthMethod
	switch c.AuthType {
	case AuthTypePassword:
		auth = ssh.Password(c.Secret)
	case AuthTypeKey:
		signer, err := ssh.ParsePrivateKey([]byte(c.Secret))
		if err != nil {
			return nil, fmt.Errorf("invalid SSH private key: %w", err)
		}
		auth = ssh.PublicKeys(signer)
	default:
		return nil, fmt.Errorf("unsupported SFTP auth type: %s", c.AuthType)
	}

	hostKeyCallback := ssh.InsecureIgnoreHostKey()
	if c.HostFingerprint != "" {
		expected := strings.TrimSpace(c.HostFingerprint)
		hostKeyCallback = func(_ string, _ net.Addr, key ssh.PublicKey) error {
			sum := sha256.Sum256(key.Marshal())
			actual := "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(sum[:]), "=")
			if actual != expected {
				return fmt.Errorf("SFTP host key mismatch: got %s", actual)
			}
			return nil
		}
	}

	return &ssh.ClientConfig{
		User:            c.User,
		Auth:            []ssh.AuthMethod{auth},
		HostKeyCallback: hostKeyCallback,
		Timeout:         dialTimeout,
	}, nil
}

func (c Config) connect() (*ssh.Client, *pkgsftp.Client, error) {
	if c.Port <= 0 {
		return nil, nil, fmt.Errorf("invalid SFTP port")
	}
	cfg, err := c.clientConfig()
	if err != nil {
		return nil, nil, err
	}
	address := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	sshClient, err := ssh.Dial("tcp", address, cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("error connecting to SFTP server: %w", err)
	}
	sftpClient, err := pkgsftp.NewClient(sshClient)
	if err != nil {
		_ = sshClient.Close()
		return nil, nil, fmt.Errorf("error opening SFTP session: %w", err)
	}
	return sshClient, sftpClient, nil
}

// Test connects to the server and checks that every configured path exists.
func Test(cfg Config) error {
	sshClient, client, err := cfg.connect()
	if err != nil {
		return err
	}
	defer sshClient.Close()
	defer client.Close()

	for _, p := range cfg.Paths {
		if _, err := client.Stat(p); err != nil {
			return fmt.Errorf("remote path %s is not accessible: %w", p, err)
		}
	}
	return nil
}

// WriteFiles connects to the server and writes every regular file under the
// configured paths into zipWriter, under the "files/" prefix. Data is streamed
// file by file; nothing is staged on disk.
//
// progress receives the cumulative number of bytes copied so far.
func WriteFiles(
	ctx context.Context, cfg Config, zipWriter *zip.Writer, progress func(int64),
) error {
	sshClient, client, err := cfg.connect()
	if err != nil {
		return err
	}
	defer sshClient.Close()
	defer client.Close()

	var copied int64
	for _, root := range cfg.Paths {
		walker := client.Walk(root)
		for walker.Step() {
			if err := ctx.Err(); err != nil {
				return err
			}
			if walker.Err() != nil {
				return fmt.Errorf("error reading remote path %s: %w", walker.Path(), walker.Err())
			}
			remotePath := walker.Path()
			info, err := client.Stat(remotePath)
			if err != nil {
				return fmt.Errorf("error reading remote file %s: %w", remotePath, err)
			}
			if !info.Mode().IsRegular() {
				continue
			}

			err = writeRemoteFile(client, zipWriter, remotePath, info.ModTime(), func(delta int64) {
				copied += delta
				if progress != nil {
					progress(copied)
				}
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func writeRemoteFile(
	client *pkgsftp.Client, zipWriter *zip.Writer, remotePath string,
	modTime time.Time, onBytes func(int64),
) error {
	file, err := client.Open(remotePath)
	if err != nil {
		return fmt.Errorf("error opening remote file %s: %w", remotePath, err)
	}
	defer file.Close()

	writer, err := zipWriter.CreateHeader(&zip.FileHeader{
		Name:     zipEntryName(remotePath),
		Method:   zip.Deflate,
		Modified: modTime,
	})
	if err != nil {
		return fmt.Errorf("error creating zip entry for %s: %w", remotePath, err)
	}

	reader := &countingReader{reader: file, onBytes: onBytes}
	if _, err := io.Copy(writer, reader); err != nil {
		return fmt.Errorf("error copying remote file %s: %w", remotePath, err)
	}
	return nil
}

// zipEntryName maps a remote absolute path to a safe relative ZIP entry name.
// Windows OpenSSH servers report paths like "/C:/Users/x", so the drive colon
// is dropped to keep the entry extractable on every platform.
func zipEntryName(remotePath string) string {
	clean := path.Clean("/" + strings.ReplaceAll(remotePath, "\\", "/"))
	clean = strings.TrimPrefix(clean, "/")
	clean = strings.ReplaceAll(clean, ":", "")
	return ZipPrefix + "/" + clean
}

type countingReader struct {
	reader  io.Reader
	onBytes func(int64)
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if n > 0 && r.onBytes != nil {
		r.onBytes(int64(n))
	}
	return n, err
}
