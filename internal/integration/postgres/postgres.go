package postgres

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"pgvault/internal/util/strutil"
	"github.com/orsinium-labs/enum"
)

/*
	Important:
	Versions supported by PgVault must be supported in PostgreSQL Version Policy
	https://www.postgresql.org/support/versioning/

	Backing up a database from an old unsupported version should not be allowed.
*/

type version struct {
	Version   string
	PGDump    string
	PGRestore string
	PSQL      string
}

type PGVersion enum.Member[version]

var (
	PG13 = PGVersion{version{
		Version:   "13",
		PGDump:    "/usr/lib/postgresql/13/bin/pg_dump",
		PGRestore: "/usr/lib/postgresql/13/bin/pg_restore",
		PSQL:      "/usr/lib/postgresql/13/bin/psql",
	}}
	PG14 = PGVersion{version{
		Version:   "14",
		PGDump:    "/usr/lib/postgresql/14/bin/pg_dump",
		PGRestore: "/usr/lib/postgresql/14/bin/pg_restore",
		PSQL:      "/usr/lib/postgresql/14/bin/psql",
	}}
	PG15 = PGVersion{version{
		Version:   "15",
		PGDump:    "/usr/lib/postgresql/15/bin/pg_dump",
		PGRestore: "/usr/lib/postgresql/15/bin/pg_restore",
		PSQL:      "/usr/lib/postgresql/15/bin/psql",
	}}
	PG16 = PGVersion{version{
		Version:   "16",
		PGDump:    "/usr/lib/postgresql/16/bin/pg_dump",
		PGRestore: "/usr/lib/postgresql/16/bin/pg_restore",
		PSQL:      "/usr/lib/postgresql/16/bin/psql",
	}}
	PG17 = PGVersion{version{
		Version:   "17",
		PGDump:    "/usr/lib/postgresql/17/bin/pg_dump",
		PGRestore: "/usr/lib/postgresql/17/bin/pg_restore",
		PSQL:      "/usr/lib/postgresql/17/bin/psql",
	}}
	PG18 = PGVersion{version{
		Version:   "18",
		PGDump:    "/usr/lib/postgresql/18/bin/pg_dump",
		PGRestore: "/usr/lib/postgresql/18/bin/pg_restore",
		PSQL:      "/usr/lib/postgresql/18/bin/psql",
	}}

	PGVersions     = []PGVersion{PG13, PG14, PG15, PG16, PG17, PG18}
	PGVersionsDesc = []PGVersion{PG18, PG17, PG16, PG15, PG14, PG13}
)

type Client struct{}

func New() *Client {
	return &Client{}
}

// ParseVersion returns the PGVersion enum member for the given PostgreSQL
// version as a string.
func (Client) ParseVersion(version string) (PGVersion, error) {
	switch version {
	case "13":
		return PG13, nil
	case "14":
		return PG14, nil
	case "15":
		return PG15, nil
	case "16":
		return PG16, nil
	case "17":
		return PG17, nil
	case "18":
		return PG18, nil
	default:
		return PGVersion{}, fmt.Errorf("pg version not allowed: %s", version)
	}
}

// Test tests the connection to the PostgreSQL database
func (Client) Test(version PGVersion, connString string) error {
	cmd := exec.Command(version.Value.PSQL, connString, "-c", "SELECT 1;")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"error running psql test v%s: %s",
			version.Value.Version, output,
		)
	}

	return nil
}

// DumpParams contains the parameters for the pg_dump command
type DumpParams struct {
	// DataOnly (--data-only): Dump only the data, not the schema (data definitions).
	// Table data, large objects, and sequence values are dumped.
	DataOnly bool

	// SchemaOnly (--schema-only): Dump only the object definitions (schema), not data.
	SchemaOnly bool

	// Clean (--clean): Output commands to DROP all the dumped database objects
	// prior to outputting the commands for creating them. This option is useful
	// when the restore is to overwrite an existing database. If any of the
	// objects do not exist in the destination database, ignorable error messages
	// will be reported during restore, unless --if-exists is also specified.
	Clean bool

	// IfExists (--if-exists): Use DROP ... IF EXISTS commands to drop objects in
	// --clean mode. This suppresses “does not exist” errors that might otherwise
	// be reported. This option is not valid unless --clean is also specified.
	IfExists bool

	// Create (--create): Begin the output with a command to create the database
	// itself and reconnect to the created database. (With a script of this form,
	// it doesn't matter which database in the destination installation you
	// connect to before running the script.) If --clean is also specified, the
	// script drops and recreates the target database before reconnecting to it.
	Create bool

	// NoComments (--no-comments): Do not dump comments.
	NoComments bool

	Progress func(processedBytes int64)
	Context  context.Context
}

// Dump runs the pg_dump command with the given parameters. It returns the SQL
// dump as an io.Reader.
func (Client) Dump(
	version PGVersion, connString string, params ...DumpParams,
) io.Reader {
	pickedParams := DumpParams{}
	if len(params) > 0 {
		pickedParams = params[0]
	}

	args := []string{connString, "--format=custom"}
	if pickedParams.DataOnly {
		args = append(args, "--data-only")
	}
	if pickedParams.SchemaOnly {
		args = append(args, "--schema-only")
	}
	if pickedParams.Clean {
		args = append(args, "--clean")
	}
	if pickedParams.IfExists {
		args = append(args, "--if-exists")
	}
	if pickedParams.Create {
		args = append(args, "--create")
	}
	if pickedParams.NoComments {
		args = append(args, "--no-comments")
	}

	errorBuffer := &bytes.Buffer{}
	reader, writer := io.Pipe()
	commandContext := pickedParams.Context
	if commandContext == nil {
		commandContext = context.Background()
	}
	cmd := exec.CommandContext(commandContext, version.Value.PGDump, args...)
	cmd.Stdout = writer
	cmd.Stderr = errorBuffer

	go func() {
		defer writer.Close()
		if err := cmd.Run(); err != nil {
			writer.CloseWithError(fmt.Errorf(
				"error running pg_dump v%s: %s",
				version.Value.Version, errorBuffer.String(),
			))
		}
	}()

	return reader
}

// DumpZip runs the pg_dump command with the given parameters and returns the
// ZIP-compressed SQL dump as an io.Reader.
func (c *Client) DumpZip(
	version PGVersion, connString string, params ...DumpParams,
) io.Reader {
	dumpReader := c.Dump(version, connString, params...)
	if len(params) > 0 && params[0].Progress != nil {
		dumpReader = &progressReader{reader: dumpReader, report: params[0].Progress}
	}
	reader, writer := io.Pipe()

	go func() {
		defer writer.Close()

		zipWriter := zip.NewWriter(writer)
		defer zipWriter.Close()

		fileWriter, err := zipWriter.Create("dump.dump")
		if err != nil {
			writer.CloseWithError(fmt.Errorf("error creating zip file: %w", err))
			return
		}

		if _, err := io.Copy(fileWriter, dumpReader); err != nil {
			writer.CloseWithError(fmt.Errorf("error writing to zip file: %w", err))
			return
		}
	}()

	return reader
}

// RestoreZip downloads or copies the ZIP from the given url or path, unzips it,
// and runs the psql command to restore the database.
//
// The ZIP file must contain a dump.sql file with the SQL dump to restore.
//
//   - version: PostgreSQL version to use for the restore
//   - connString: connection string to the database
//   - isLocal: whether the ZIP file is local or a URL
//   - zipURLOrPath: URL or path to the ZIP file
func extractZipMember(zipPath, memberName, outputPath string) (bool, error) {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return false, fmt.Errorf("invalid ZIP archive: %w", err)
	}
	defer reader.Close()
	for _, member := range reader.File {
		if member.Name != memberName {
			continue
		}
		source, err := member.Open()
		if err != nil {
			return false, err
		}
		defer source.Close()
		target, err := os.Create(outputPath)
		if err != nil {
			return false, err
		}
		_, copyErr := io.Copy(target, source)
		closeErr := target.Close()
		if copyErr != nil {
			return false, fmt.Errorf("invalid ZIP member %s: %w", memberName, copyErr)
		}
		if closeErr != nil {
			return false, closeErr
		}
		return true, nil
	}
	return false, nil
}

// VerifyZip validates ZIP CRCs and asks pg_restore to parse the custom archive catalog.
func (Client) VerifyZip(version PGVersion, zipPath string) error {
	workDir, err := os.MkdirTemp("", "pgvault-verify-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workDir)
	dumpPath := strutil.CreatePath(true, workDir, "dump.dump")
	found, err := extractZipMember(zipPath, "dump.dump", dumpPath)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("dump.dump not found in ZIP archive")
	}
	info, err := os.Stat(dumpPath)
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return fmt.Errorf("PostgreSQL dump is empty")
	}
	cmd := exec.Command(version.Value.PGRestore, "--list", dumpPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pg_restore could not read archive v%s: %s", version.Value.Version, output)
	}
	return nil
}

// RestoreZip supports current custom-format archives and legacy dump.sql ZIPs.
func (Client) RestoreZip(version PGVersion, connString string, isLocal bool, zipURLOrPath string) error {
	workDir, err := os.MkdirTemp("", "pgvault-restore-*")
	if err != nil {
		return fmt.Errorf("error creating temp dir: %w", err)
	}
	defer os.RemoveAll(workDir)
	zipPath := strutil.CreatePath(true, workDir, "dump.zip")
	if isLocal {
		input, err := os.Open(zipURLOrPath)
		if err != nil {
			return err
		}
		defer input.Close()
		output, err := os.Create(zipPath)
		if err != nil {
			return err
		}
		if _, err = io.Copy(output, input); err != nil {
			output.Close()
			return err
		}
		output.Close()
	} else {
		cmd := exec.Command("wget", "--no-verbose", "-O", zipPath, zipURLOrPath)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("error downloading ZIP file: %s", output)
		}
	}
	customPath := strutil.CreatePath(true, workDir, "dump.dump")
	if found, err := extractZipMember(zipPath, "dump.dump", customPath); err != nil {
		return err
	} else if found {
		cmd := exec.Command(version.Value.PGRestore, "--no-owner", "--no-privileges", "--dbname", connString, customPath)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("error running pg_restore v%s: %s", version.Value.Version, output)
		}
		return nil
	}
	legacyPath := strutil.CreatePath(true, workDir, "dump.sql")
	found, err := extractZipMember(zipPath, "dump.sql", legacyPath)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("neither dump.dump nor dump.sql found in ZIP archive")
	}
	cmd := exec.Command(version.Value.PSQL, connString, "-f", legacyPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("error running psql v%s command: %s", version.Value.Version, output)
	}
	return nil
}

// DatabaseSize returns PostgreSQL's estimated on-disk database size in bytes.
func (Client) DatabaseSize(version PGVersion, connString string) (int64, error) {
	cmd := exec.Command(
		version.Value.PSQL, connString, "-tA", "-c",
		"SELECT pg_database_size(current_database());",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("error getting database size v%s: %s", version.Value.Version, output)
	}

	size, err := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing database size: %w", err)
	}
	return size, nil
}

type progressReader struct {
	reader     io.Reader
	report     func(int64)
	processed  int64
	lastReport time.Time
}

func (r *progressReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.processed += int64(n)
	if time.Since(r.lastReport) >= time.Second || err == io.EOF {
		r.report(r.processed)
		r.lastReport = time.Now()
	}
	return n, err
}
