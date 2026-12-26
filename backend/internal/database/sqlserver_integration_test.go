//go:build integration

package database

import (
	"context"
	"crypto/x509"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

func TestSQLServerDevelopmentConnection(t *testing.T) {
	db, connectTimeout := openDevelopmentDatabase(t)

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("SQL Server Development PingContext failed or timed out (category %s; details suppressed)", safeErrorCategory(err))
	}
}

func TestSQLServerDevelopmentOperationalTablePermissions(t *testing.T) {
	db, connectTimeout := openDevelopmentDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("SQL Server Development PingContext failed or timed out (category %s; details suppressed)", safeErrorCategory(err))
	}

	const query = `
SELECT table_permissions.TableName,
       HAS_PERMS_BY_NAME(table_permissions.TableName, 'OBJECT', 'SELECT'),
       HAS_PERMS_BY_NAME(table_permissions.TableName, 'OBJECT', 'INSERT'),
       HAS_PERMS_BY_NAME(table_permissions.TableName, 'OBJECT', 'UPDATE'),
       HAS_PERMS_BY_NAME(table_permissions.TableName, 'OBJECT', 'DELETE'),
       HAS_PERMS_BY_NAME(table_permissions.TableName, 'OBJECT', 'CONTROL'),
       HAS_PERMS_BY_NAME(table_permissions.TableName, 'OBJECT', 'ALTER'),
       HAS_PERMS_BY_NAME(table_permissions.TableName, 'OBJECT', 'TAKE OWNERSHIP')
FROM (VALUES (@p1),
             (@p2),
             (@p3),
             (@p4),
             (@p5)) AS table_permissions(TableName)
ORDER BY table_permissions.TableName;`

	rows, err := db.QueryContext(
		ctx,
		query,
		"dbo.dbAnggota",
		"dbo.dbKoperasi",
		"dbo.dbPinjaman",
		"dbo.dbCicilan",
		"dbo.cbJenisTransaksi",
	)
	if err != nil {
		t.Fatal("operational table permission metadata check failed; details suppressed")
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close permission metadata rows: %v", err)
		}
	}()

	checked := 0
	for rows.Next() {
		var table string
		var selectPermission, insertPermission, updatePermission, deletePermission sql.NullInt64
		var controlPermission, alterPermission, takeOwnershipPermission sql.NullInt64
		if err := rows.Scan(
			&table,
			&selectPermission,
			&insertPermission,
			&updatePermission,
			&deletePermission,
			&controlPermission,
			&alterPermission,
			&takeOwnershipPermission,
		); err != nil {
			t.Fatal("scan operational table permission metadata result failed")
		}
		checked++
		if !selectPermission.Valid || selectPermission.Int64 != 1 {
			t.Errorf("SELECT permission is missing or indeterminate for %s", table)
		}
		for permissionName, permission := range map[string]sql.NullInt64{
			"INSERT":         insertPermission,
			"UPDATE":         updatePermission,
			"DELETE":         deletePermission,
			"CONTROL":        controlPermission,
			"ALTER":          alterPermission,
			"TAKE OWNERSHIP": takeOwnershipPermission,
		} {
			if !permission.Valid {
				t.Errorf("%s permission is indeterminate for %s", permissionName, table)
			} else if permission.Int64 != 1 {
				t.Errorf("approved Development %s permission is missing for %s", permissionName, table)
			}
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal("read-only operational table permission iteration failed")
	}
	if checked != 5 {
		t.Fatalf("checked %d operational tables; want 5", checked)
	}
}

func openDevelopmentDatabase(t *testing.T) (*sql.DB, time.Duration) {
	t.Helper()
	t.Chdir("../..")

	startup, err := config.LoadStartup()
	if err != nil {
		t.Fatal("load Development database configuration failed")
	}
	if startup.Environment != "development" {
		t.Fatal("refusing SQL Server integration test outside Development")
	}

	db, err := OpenSQLServer(startup.Database)
	if err != nil {
		t.Fatal("open SQL Server handle failed")
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error("close SQL Server handle failed")
		}
	})
	return db, startup.Database.ConnectTimeout
}

func TestSQLServerPingContextCancellationIsControlled(t *testing.T) {
	db, err := OpenSQLServer(testSQLServerConfig())
	if err != nil {
		t.Fatal("open SQL Server handle failed")
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error("close SQL Server handle failed")
		}
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := db.PingContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled SQL Server PingContext did not return a controlled cancellation")
	}
}

func safeErrorCategory(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	var hostnameErr x509.HostnameError
	if errors.As(err, &hostnameErr) {
		return "tls-hostname-validation"
	}
	var authorityErr x509.UnknownAuthorityError
	if errors.As(err, &authorityErr) {
		return "tls-certificate-trust"
	}
	var certificateErr x509.CertificateInvalidError
	if errors.As(err, &certificateErr) {
		return "tls-certificate-validation"
	}

	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "unknown authority") || strings.Contains(message, "self-signed"):
		return "tls-certificate-trust"
	case strings.Contains(message, "not valid for") || strings.Contains(message, "hostname"):
		return "tls-hostname-validation"
	case strings.Contains(message, "expired") || strings.Contains(message, "not yet valid"):
		return "tls-certificate-validity"
	case strings.Contains(message, "certificate") || strings.Contains(message, "x509"):
		return "tls-certificate"
	case strings.Contains(message, "tls") || strings.Contains(message, "handshake"):
		return "tls-handshake"
	case strings.Contains(message, "login") || strings.Contains(message, "authentication"):
		return "sql-authentication"
	default:
		return "driver-error"
	}
}
