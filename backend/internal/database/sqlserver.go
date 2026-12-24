package database

import (
	"database/sql"
	"errors"
	"net"
	"net/url"
	"strconv"

	"github.com/microsoft/go-mssqldb"
	"github.com/microsoft/go-mssqldb/msdsn"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
)

// OpenSQLServer creates a database handle and configures its connection pool.
// The caller owns the handle and verifies connectivity separately.
func OpenSQLServer(cfg config.DatabaseConfig) (*sql.DB, error) {
	driverConfig, err := sqlServerDriverConfig(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(mssql.NewConnectorConfig(driverConfig))
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	return db, nil
}

func sqlServerDriverConfig(cfg config.DatabaseConfig) (msdsn.Config, error) {
	if err := cfg.Validate(); err != nil {
		return msdsn.Config{}, err
	}

	options := url.Values{
		msdsn.Database:               {cfg.Name},
		msdsn.Protocol:               {"tcp"},
		msdsn.Encrypt:                {strconv.FormatBool(cfg.Encrypt)},
		msdsn.TrustServerCertificate: {strconv.FormatBool(cfg.TrustServerCertificate)},
	}
	dsn := url.URL{
		Scheme:   "sqlserver",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		RawQuery: options.Encode(),
	}

	driverConfig, err := msdsn.Parse(dsn.String())
	if err != nil {
		// Driver diagnostics may include connection parameters.
		return msdsn.Config{}, errors.New("invalid SQL Server connection settings")
	}
	return driverConfig, nil
}
