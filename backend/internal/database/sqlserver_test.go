package database

import (
	"strings"
	"testing"
	"time"

	"github.com/microsoft/go-mssqldb/msdsn"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

func testSQLServerConfig() config.DatabaseConfig {
	return config.DatabaseConfig{
		Host:            "db.example.invalid",
		Port:            15433,
		Name:            "Test DB & fixtures",
		AuthMode:        "sqlserver",
		User:            "fixture@login",
		Password:        " synthetic:/?&@%+# ",
		Encrypt:         true,
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
		ConnectTimeout:  5 * time.Second,
		QueryTimeout:    time.Second,
	}
}

func TestSQLServerDriverConfig(t *testing.T) {
	for _, host := range []string{"db.example.invalid", "127.0.0.1", "::1"} {
		t.Run(host, func(t *testing.T) {
			cfg := testSQLServerConfig()
			cfg.Host = host

			driverConfig, err := sqlServerDriverConfig(cfg)
			if err != nil {
				t.Fatalf("sqlServerDriverConfig() error = %v", err)
			}
			if driverConfig.Host != cfg.Host || driverConfig.Port != uint64(cfg.Port) || driverConfig.Database != cfg.Name {
				t.Fatal("driver configuration did not preserve the database endpoint")
			}
			if len(driverConfig.Protocols) != 1 || driverConfig.Protocols[0] != "tcp" {
				t.Fatalf("driver protocols = %v, want [tcp]", driverConfig.Protocols)
			}
			if driverConfig.User != cfg.User || driverConfig.Password != cfg.Password {
				t.Fatal("driver configuration did not preserve the synthetic credentials")
			}
			if driverConfig.Encryption != msdsn.EncryptionRequired || driverConfig.TrustServerCertificate {
				t.Fatal("driver configuration must require encryption and certificate validation")
			}
			tlsConfig := driverConfig.TLSConfig
			if tlsConfig == nil || tlsConfig.InsecureSkipVerify || tlsConfig.ServerName != cfg.Host {
				t.Fatal("TLS must verify the certificate against the configured host")
			}
		})
	}
}

func TestSQLServerDriverConfigPreservesTrustServerCertificate(t *testing.T) {
	cfg := testSQLServerConfig()
	cfg.TrustServerCertificate = true

	driverConfig, err := sqlServerDriverConfig(cfg)
	if err != nil {
		t.Fatalf("sqlServerDriverConfig() error = %v", err)
	}
	if !driverConfig.TrustServerCertificate {
		t.Fatal("driver configuration did not preserve the configured certificate trust setting")
	}
}

func TestOpenSQLServerCreatesConfiguredHandle(t *testing.T) {
	cfg := testSQLServerConfig()
	cfg.MaxOpenConns = 7
	db, err := OpenSQLServer(cfg)
	if err != nil {
		t.Fatalf("OpenSQLServer() error = %v", err)
	}
	if db == nil {
		t.Fatal("OpenSQLServer() returned a nil handle")
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database handle: %v", err)
		}
	})
	stats := db.Stats()
	if stats.MaxOpenConnections != cfg.MaxOpenConns {
		t.Errorf("max open connections = %d, want %d", stats.MaxOpenConnections, cfg.MaxOpenConns)
	}
	if stats.OpenConnections != 0 {
		t.Fatalf("open connections = %d, want 0 before first use", stats.OpenConnections)
	}
}

func TestOpenSQLServerRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name string
		edit func(*config.DatabaseConfig)
		want string
	}{
		{"invalid authentication", func(c *config.DatabaseConfig) { c.AuthMode = "invalid-mode" }, "DB_AUTH_MODE must be sqlserver"},
		{"encryption disabled", func(c *config.DatabaseConfig) { c.Encrypt = false }, "DB_ENCRYPT must be true"},
		{"invalid DSN host", func(c *config.DatabaseConfig) { c.Host = "fixture/invalid" }, "invalid SQL Server connection settings"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := testSQLServerConfig()
			test.edit(&cfg)

			db, err := OpenSQLServer(cfg)
			if db != nil {
				_ = db.Close()
				t.Fatal("OpenSQLServer() returned a handle for invalid settings")
			}
			if err == nil {
				t.Fatal("OpenSQLServer() accepted invalid settings")
			}
			message := err.Error()
			if strings.Contains(message, cfg.User) || strings.Contains(message, "synthetic") || strings.Contains(message, "sqlserver://") {
				t.Fatal("OpenSQLServer() exposed a credential or DSN")
			}
			if message != test.want {
				t.Fatalf("OpenSQLServer() error = %q, want %q", message, test.want)
			}
		})
	}
}
