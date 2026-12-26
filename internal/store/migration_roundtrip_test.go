package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/secret"
)

func TestMigrationBackupRestoreRoundTrip(t *testing.T) {
	baseURL := os.Getenv("WVC_TEST_DATABASE_URL")
	if baseURL == "" {
		t.Skip("WVC_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	admin, err := pgx.Connect(ctx, baseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)

	sourceSchema := "wvc_mig_src_" + randomHex(t, 6)
	restoreSchema := "wvc_mig_dst_" + randomHex(t, 6)
	legacySchema := "wvc_mig_old_" + randomHex(t, 6)
	failSchema := "wvc_mig_bad_" + randomHex(t, 6)
	role := "wvc_mig_" + randomHex(t, 6)
	for _, schema := range []string{sourceSchema, restoreSchema, legacySchema, failSchema} {
		if _, err := admin.Exec(ctx, `CREATE SCHEMA `+quoteIdent(schema)); err != nil {
			t.Fatal(err)
		}
	}
	roleIdent := quoteIdent(role)
	if _, err := admin.Exec(ctx, `CREATE ROLE `+roleIdent+` NOLOGIN`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `GRANT `+roleIdent+` TO CURRENT_USER`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cleanupCancel()
		conn, err := pgx.Connect(cleanupCtx, baseURL)
		if err != nil {
			t.Logf("cleanup connect: %v", err)
			return
		}
		defer conn.Close(cleanupCtx)
		for _, schema := range []string{sourceSchema, restoreSchema, legacySchema, failSchema} {
			_, _ = conn.Exec(cleanupCtx, `DROP SCHEMA IF EXISTS `+quoteIdent(schema)+` CASCADE`)
		}
		_, _ = conn.Exec(cleanupCtx, `DROP ROLE IF EXISTS `+roleIdent)
	})

	source := openSchemaStore(t, ctx, baseURL, sourceSchema)
	defer source.Close()
	if err := source.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := source.Migrate(ctx); err != nil {
		t.Fatalf("idempotent migrate: %v", err)
	}
	var emptyUsers int
	if err := source.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&emptyUsers); err != nil || emptyUsers != 0 {
		t.Fatalf("empty database users = %d, %v", emptyUsers, err)
	}

	user := User{ID: id.New("user"), Username: "roundtrip-" + randomHex(t, 4), PasswordHash: "unused-hash", Role: "operator"}
	if err := source.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	hostID := id.New("host")
	sealed, err := source.cipher.SealFor("host:"+hostID, "qemu:///system")
	if err != nil {
		t.Fatal(err)
	}
	host := Host{ID: hostID, Name: "host-" + randomHex(t, 4), URICiphertext: sealed, Description: "isolated", Enabled: true}
	if err := source.CreateHost(ctx, host); err != nil {
		t.Fatal(err)
	}
	next := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	policy := BackupPolicy{
		ID: id.New("backup"), HostID: host.ID, VMName: "vm-roundtrip",
		IntervalHours: 24, RetainCount: 3, Enabled: true, NextRunAt: next,
		TargetKind: "nfs", TargetRef: "nas:/exports/isolated",
	}
	if err := source.SaveBackupPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	sourceDigest := rowDigest(user.ID, user.Username, host.ID, host.Name, policy.VMName, policy.TargetKind, policy.TargetRef, next.Format(time.RFC3339Nano))
	if _, err := source.pool.Exec(ctx, `INSERT INTO backup_restore_marks(id, source_ref, row_digest) VALUES($1,$2,$3)`,
		id.New("mark"), sourceSchema, sourceDigest); err != nil {
		t.Fatal(err)
	}

	dump, err := logicalDump(ctx, source, sourceSchema)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dump, sourceDigest) {
		t.Fatal("logical dump is missing the restore mark")
	}

	if _, err := admin.Exec(ctx, fmt.Sprintf(`GRANT USAGE ON SCHEMA %s TO %s`, quoteIdent(sourceSchema), roleIdent)); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, fmt.Sprintf(`GRANT SELECT ON ALL TABLES IN SCHEMA %s TO %s`, quoteIdent(sourceSchema), roleIdent)); err != nil {
		t.Fatal(err)
	}
	limited, err := pgx.Connect(ctx, baseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer limited.Close(ctx)
	if _, err := limited.Exec(ctx, `SET ROLE `+roleIdent); err != nil {
		t.Fatal(err)
	}
	if _, err := limited.Exec(ctx, `SET search_path TO `+quoteIdent(sourceSchema)); err != nil {
		t.Fatal(err)
	}
	var seen int
	if err := limited.QueryRow(ctx, `SELECT count(*) FROM backup_restore_marks`).Scan(&seen); err != nil {
		t.Fatal(err)
	}
	if seen != 1 {
		t.Fatalf("limited role saw %d marks", seen)
	}
	if _, err := limited.Exec(ctx, `CREATE TABLE role_should_fail(id INT)`); err == nil {
		t.Fatal("temporary role created a table")
	}

	restored := openSchemaStore(t, ctx, baseURL, restoreSchema)
	defer restored.Close()
	if err := restoreDump(ctx, restored, dump); err != nil {
		t.Fatal(err)
	}
	var gotUser, gotName, gotHash, gotRole string
	if err := restored.pool.QueryRow(ctx, `SELECT id, username, password_hash, role FROM users WHERE id=$1`, user.ID).Scan(&gotUser, &gotName, &gotHash, &gotRole); err != nil {
		t.Fatal(err)
	}
	var gotHost, gotHostName, gotCipher string
	if err := restored.pool.QueryRow(ctx, `SELECT id, name, uri_ciphertext FROM hosts WHERE id=$1`, host.ID).Scan(&gotHost, &gotHostName, &gotCipher); err != nil {
		t.Fatal(err)
	}
	var gotVM, gotKind, gotRef string
	var gotNext time.Time
	if err := restored.pool.QueryRow(ctx, `SELECT vm_name, target_kind, target_ref, next_run_at FROM backup_policies WHERE host_id=$1`, host.ID).
		Scan(&gotVM, &gotKind, &gotRef, &gotNext); err != nil {
		t.Fatal(err)
	}
	var gotDigest string
	if err := restored.pool.QueryRow(ctx, `SELECT row_digest FROM backup_restore_marks`).Scan(&gotDigest); err != nil {
		t.Fatal(err)
	}
	gotNext = gotNext.UTC().Truncate(time.Microsecond)
	restoredDigest := rowDigest(gotUser, gotName, gotHost, gotHostName, gotVM, gotKind, gotRef, gotNext.Format(time.RFC3339Nano))
	if gotHash != user.PasswordHash || gotRole != user.Role || gotCipher != sealed || !gotNext.Equal(next) || gotDigest != sourceDigest || restoredDigest != sourceDigest {
		t.Fatalf("integrity mismatch source=%s restored=%s mark=%s", sourceDigest, restoredDigest, gotDigest)
	}
	if err := restored.Migrate(ctx); err != nil {
		t.Fatalf("migrate restored schema: %v", err)
	}

	legacy := openSchemaStore(t, ctx, baseURL, legacySchema)
	defer legacy.Close()
	if err := replayMigrations(ctx, legacy, 8); err != nil {
		t.Fatal(err)
	}
	legacyUser := id.New("user")
	legacyName := "legacy-" + randomHex(t, 4)
	if _, err := legacy.pool.Exec(ctx, `INSERT INTO users(id, username, password_hash, role) VALUES($1,$2,$3,'viewer')`,
		legacyUser, legacyName, "old-hash"); err != nil {
		t.Fatal(err)
	}
	var before int
	if err := legacy.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema=current_schema() AND table_name='backup_policies'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if before != 0 {
		t.Fatal("old schema already had backup_policies")
	}
	if err := legacy.Migrate(ctx); err != nil {
		t.Fatalf("upgrade old schema: %v", err)
	}
	var policies int
	if err := legacy.pool.QueryRow(ctx, `SELECT count(*) FROM backup_policies`).Scan(&policies); err != nil {
		t.Fatal(err)
	}
	if policies != 0 {
		t.Fatalf("upgraded empty policies = %d", policies)
	}
	var keptName, keptHash string
	if err := legacy.pool.QueryRow(ctx, `SELECT username, password_hash FROM users WHERE id=$1`, legacyUser).Scan(&keptName, &keptHash); err != nil {
		t.Fatal(err)
	}
	if keptName != legacyName || keptHash != "old-hash" {
		t.Fatalf("legacy user changed to %s %s", keptName, keptHash)
	}

	failing := openSchemaStore(t, ctx, baseURL, failSchema)
	defer failing.Close()
	if err := replayMigrations(ctx, failing, 31); err != nil {
		t.Fatal(err)
	}
	if _, err := failing.pool.Exec(ctx, `CREATE TABLE backup_restore_marks (
		id TEXT PRIMARY KEY,
		source_ref TEXT NOT NULL,
		row_digest TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := failing.pool.Exec(ctx, `INSERT INTO backup_restore_marks(id, source_ref, row_digest) VALUES('bad','x','not-a-digest')`); err != nil {
		t.Fatal(err)
	}
	err = failing.Migrate(ctx)
	if err == nil || !strings.Contains(err.Error(), "032_backup_restore_marks.sql") {
		t.Fatalf("failing migrate = %v", err)
	}
	var bad string
	if err := failing.pool.QueryRow(ctx, `SELECT row_digest FROM backup_restore_marks WHERE id='bad'`).Scan(&bad); err != nil {
		t.Fatal(err)
	}
	if bad != "not-a-digest" {
		t.Fatalf("failed migration changed row to %s", bad)
	}
	var version32 int
	if err := failing.pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations WHERE version=32`).Scan(&version32); err != nil {
		t.Fatal(err)
	}
	if version32 != 0 {
		t.Fatal("failed migration recorded a version")
	}
}

func openSchemaStore(t *testing.T, ctx context.Context, baseURL, schema string) *Store {
	t.Helper()
	db, err := Open(ctx, schemaURL(t, baseURL, schema))
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.New(bytes.Repeat([]byte{0x5a}, 32))
	if err != nil {
		t.Fatal(err)
	}
	db.SetCipher(cipher)
	return db
}

func schemaURL(t *testing.T, baseURL, schema string) string {
	t.Helper()
	parsed, err := url.Parse(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("options", "-csearch_path="+schema)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func rowDigest(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(sum[:])
}

func logicalDump(ctx context.Context, db *Store, schema string) (string, error) {
	conn, err := db.pool.Acquire(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Release()
	rows, err := conn.Query(ctx, `SELECT c.relname FROM pg_class c
		JOIN pg_namespace n ON n.oid=c.relnamespace
		WHERE n.nspname=$1 AND c.relkind='r' AND c.relname <> 'schema_migrations'
		ORDER BY c.relname`, schema)
	if err != nil {
		return "", err
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return "", err
		}
		tables = append(tables, name)
	}
	order := map[string]int{
		"users": 10, "hosts": 20, "sessions": 30, "jobs": 40,
		"backup_policies": 50, "backup_drills": 60, "backup_restore_marks": 70,
	}
	sort.SliceStable(tables, func(i, j int) bool {
		return order[tables[i]] < order[tables[j]]
	})
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, table := range tables {
		var buf bytes.Buffer
		if _, err := conn.Conn().PgConn().CopyTo(ctx, &buf, fmt.Sprintf(`COPY %s TO STDOUT`, quoteIdent(table))); err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "TABLE %s\n", table)
		b.Write(buf.Bytes())
		if !bytes.HasSuffix(buf.Bytes(), []byte("\n")) {
			b.WriteByte('\n')
		}
		b.WriteString("END\n")
	}
	mig, err := conn.Query(ctx, `SELECT version, checksum FROM schema_migrations ORDER BY version`)
	if err != nil {
		return "", err
	}
	defer mig.Close()
	b.WriteString("MIGRATIONS\n")
	for mig.Next() {
		var version int
		var checksum string
		if err := mig.Scan(&version, &checksum); err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "%d %s\n", version, checksum)
	}
	return b.String(), mig.Err()
}

func restoreDump(ctx context.Context, db *Store, dump string) error {
	if err := db.Migrate(ctx); err != nil {
		return err
	}
	conn, err := db.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	lines := strings.Split(dump, "\n")
	var current string
	var body bytes.Buffer
	apply := func() error {
		if current == "" {
			return nil
		}
		if _, err := conn.Exec(ctx, fmt.Sprintf(`TRUNCATE %s CASCADE`, quoteIdent(current))); err != nil {
			return err
		}
		payload := body.Bytes()
		if len(bytes.TrimSpace(payload)) > 0 {
			if _, err := conn.Conn().PgConn().CopyFrom(ctx, bytes.NewReader(payload), fmt.Sprintf(`COPY %s FROM STDIN`, quoteIdent(current))); err != nil {
				return fmt.Errorf("restore %s: %w", current, err)
			}
		}
		current = ""
		body.Reset()
		return nil
	}
	for _, line := range lines {
		switch {
		case line == "MIGRATIONS":
			if err := apply(); err != nil {
				return err
			}
			current = ""
		case strings.HasPrefix(line, "TABLE "):
			if err := apply(); err != nil {
				return err
			}
			current = strings.TrimPrefix(line, "TABLE ")
		case line == "END" && current != "":
			if err := apply(); err != nil {
				return err
			}
		case current != "":
			body.WriteString(line)
			body.WriteByte('\n')
		case strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "TABLE "):
			var version int
			var checksum string
			if _, err := fmt.Sscanf(line, "%d %s", &version, &checksum); err != nil {
				return fmt.Errorf("migration record %q: %w", line, err)
			}
			if _, err := conn.Exec(ctx, `INSERT INTO schema_migrations(version, checksum) VALUES($1,$2) ON CONFLICT (version) DO UPDATE SET checksum=EXCLUDED.checksum`, version, checksum); err != nil {
				return err
			}
		}
	}
	return nil
}

func replayMigrations(ctx context.Context, db *Store, until int) error {
	conn, err := db.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		checksum TEXT NOT NULL DEFAULT ''
	)`); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, name := range files {
		base := strings.TrimPrefix(name, "migrations/")
		version, err := strconv.Atoi(strings.SplitN(base, "_", 2)[0])
		if err != nil {
			return err
		}
		if version > until {
			continue
		}
		sql, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := conn.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("replay %s: %w", name, err)
		}
		sum := sha256.Sum256(sql)
		if _, err := conn.Exec(ctx, `INSERT INTO schema_migrations(version, checksum) VALUES($1,$2)`, version, hex.EncodeToString(sum[:])); err != nil {
			return err
		}
	}
	return nil
}
