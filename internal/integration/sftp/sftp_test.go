package sftp

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"

	pkgsftp "github.com/pkg/sftp"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
)

const testPassword = "s3cret"

// startTestServer runs an in-process SSH server that serves SFTP from the
// local filesystem. It returns the port and the host key fingerprint.
func startTestServer(t *testing.T) (int, string) {
	t.Helper()

	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	signer, err := ssh.NewSignerFromKey(privateKey)
	require.NoError(t, err)

	serverConfig := &ssh.ServerConfig{
		PasswordCallback: func(_ ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if string(password) == testPassword {
				return nil, nil
			}
			return nil, io.ErrUnexpectedEOF
		},
	}
	serverConfig.AddHostKey(signer)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go serveSSHConnection(conn, serverConfig)
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port, ssh.FingerprintSHA256(signer.PublicKey())
}

func serveSSHConnection(conn net.Conn, config *ssh.ServerConfig) {
	sshConn, chans, reqs, err := ssh.NewServerConn(conn, config)
	if err != nil {
		_ = conn.Close()
		return
	}
	defer sshConn.Close()
	go ssh.DiscardRequests(reqs)

	for newChannel := range chans {
		if newChannel.ChannelType() != "session" {
			_ = newChannel.Reject(ssh.UnknownChannelType, "unsupported")
			continue
		}
		channel, requests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		go func() {
			for req := range requests {
				ok := req.Type == "subsystem" && string(req.Payload[4:]) == "sftp"
				_ = req.Reply(ok, nil)
				if ok {
					server, err := pkgsftp.NewServer(channel)
					if err == nil {
						_ = server.Serve()
					}
					_ = channel.Close()
					return
				}
			}
		}()
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func TestWriteFilesCopiesTreeIntoZip(t *testing.T) {
	port, fingerprint := startTestServer(t)

	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	writeFile(t, filepath.Join(docs, "a.txt"), "alpha")
	writeFile(t, filepath.Join(docs, "nested", "b.txt"), "bravo")
	single := filepath.Join(root, "config.ini")
	writeFile(t, single, "[main]")

	cfg := Config{
		Host: "127.0.0.1", Port: port, User: "backup",
		AuthType: AuthTypePassword, Secret: testPassword,
		HostFingerprint: fingerprint,
		Paths:           []string{docs, single},
	}
	require.NoError(t, Test(cfg))

	var buf bytes.Buffer
	zipWriter := zip.NewWriter(&buf)
	require.NoError(t, WriteFiles(context.Background(), cfg, zipWriter, nil))
	require.NoError(t, zipWriter.Close())

	reader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)

	contents := map[string]string{}
	for _, f := range reader.File {
		rc, err := f.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(rc)
		require.NoError(t, err)
		require.NoError(t, rc.Close())
		contents[f.Name] = string(data)
	}

	require.Equal(t, map[string]string{
		"files" + docs + "/a.txt":        "alpha",
		"files" + docs + "/nested/b.txt": "bravo",
		"files" + single:                 "[main]",
	}, contents)
}

func TestWriteFilesRejectsWrongFingerprint(t *testing.T) {
	port, _ := startTestServer(t)
	cfg := Config{
		Host: "127.0.0.1", Port: port, User: "backup",
		AuthType: AuthTypePassword, Secret: testPassword,
		HostFingerprint: "SHA256:notthekey",
		Paths:           []string{"/tmp"},
	}
	require.ErrorContains(t, Test(cfg), "host key mismatch")
}

func TestTestFailsForMissingPath(t *testing.T) {
	port, _ := startTestServer(t)
	cfg := Config{
		Host: "127.0.0.1", Port: port, User: "backup",
		AuthType: AuthTypePassword, Secret: testPassword,
		Paths: []string{filepath.Join(t.TempDir(), "missing")},
	}
	require.ErrorContains(t, Test(cfg), "is not accessible")
}

func TestZipEntryName(t *testing.T) {
	require.Equal(t, "files/home/app/a.txt", zipEntryName("/home/app/a.txt"))
	require.Equal(t, "files/C/Users/op/doc.pdf", zipEntryName("/C:/Users/op/doc.pdf"))
	require.Equal(t, "files/C/Users/op/doc.pdf", zipEntryName(`C:\Users\op\doc.pdf`))
	require.Equal(t, "files/etc/passwd", zipEntryName("/../etc/passwd"))
}

func TestSplitPaths(t *testing.T) {
	require.Equal(t, []string{"/a", "/b c"}, SplitPaths("/a\n\n  /b c  \n"))
	require.Empty(t, SplitPaths(" \n "))
}
