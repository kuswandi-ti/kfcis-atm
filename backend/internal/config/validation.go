package config

import (
	"fmt"
	"strings"
)

// Validate checks the supported database mode and the established operational
// constraints for a loaded database configuration.
func (c DatabaseConfig) Validate() error {
	if strings.TrimSpace(c.Host) == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("DB_PORT must be between 1 and 65535")
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	if c.AuthMode == "" {
		return fmt.Errorf("DB_AUTH_MODE is required")
	}
	if c.AuthMode != "sqlserver" {
		return fmt.Errorf("DB_AUTH_MODE must be sqlserver")
	}
	if strings.TrimSpace(c.User) == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if c.Password == "" {
		return fmt.Errorf("DB_PASSWORD is required")
	}
	if !c.Encrypt {
		return fmt.Errorf("DB_ENCRYPT must be true")
	}
	if c.TrustServerCertificate {
		return fmt.Errorf("DB_TRUST_SERVER_CERTIFICATE must be false")
	}
	if c.MaxOpenConns <= 0 {
		return fmt.Errorf("DB_MAX_OPEN_CONNS must be greater than zero")
	}
	if c.MaxIdleConns < 0 || c.MaxIdleConns > c.MaxOpenConns {
		return fmt.Errorf("DB_MAX_IDLE_CONNS must be between zero and DB_MAX_OPEN_CONNS")
	}
	if c.ConnMaxLifetime <= 0 {
		return fmt.Errorf("DB_CONN_MAX_LIFETIME must be greater than zero")
	}
	if c.ConnMaxIdleTime <= 0 {
		return fmt.Errorf("DB_CONN_MAX_IDLE_TIME must be greater than zero")
	}
	if c.ConnectTimeout <= 0 {
		return fmt.Errorf("DB_CONNECT_TIMEOUT must be greater than zero")
	}
	if c.QueryTimeout <= 0 {
		return fmt.Errorf("DB_QUERY_TIMEOUT must be greater than zero")
	}

	return nil
}
