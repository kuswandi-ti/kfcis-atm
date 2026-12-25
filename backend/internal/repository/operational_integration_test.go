//go:build integration

package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"testing"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/config"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/database"
)

func TestOperationalQueriesAgainstSQLServerDevelopment(t *testing.T) {
	t.Chdir("../..")
	startup, err := config.LoadStartup()
	if err != nil {
		t.Fatal("load SQL Server Development configuration failed")
	}
	if startup.Environment != "development" {
		t.Fatal("refusing operational repository integration test outside Development")
	}

	db, err := database.OpenSQLServer(startup.Database)
	if err != nil {
		t.Fatal("open SQL Server handle failed")
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error("close SQL Server handle failed")
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), startup.Database.ConnectTimeout)
	if err := db.PingContext(ctx); err != nil {
		cancel()
		t.Fatal("SQL Server Development ping failed or timed out; details suppressed")
	}
	cancel()

	repositories, err := NewOperational(db)
	if err != nil {
		t.Fatal("construct operational repositories failed")
	}

	// The suffix is non-space and the value is longer than the source NIK column,
	// so no stored nvarchar(10) NIK can match this synthetic probe.
	const noMatchNIK = "T04TEST-NO-MATCH!"
	if len(noMatchNIK) <= 10 || noMatchNIK[len(noMatchNIK)-1] == ' ' {
		t.Fatal("synthetic NIK probe must be longer than the source column and end in a non-space character")
	}

	withQueryTimeout := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), startup.Database.QueryTimeout)
	}

	ctx, cancel = withQueryTimeout()
	_, err = repositories.Members.MemberByNIK(ctx, noMatchNIK)
	cancel()
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("member query did not return the expected no-match result")
	}

	ctx, cancel = withQueryTimeout()
	savings, err := repositories.Savings.TransactionsByNIK(ctx, noMatchNIK)
	cancel()
	if err != nil || len(savings) != 0 {
		t.Fatal("savings query failed or returned rows for the synthetic no-match NIK")
	}

	ctx, cancel = withQueryTimeout()
	loans, err := repositories.Loans.ByNIK(ctx, noMatchNIK)
	cancel()
	if err != nil || len(loans) != 0 {
		t.Fatal("loan query failed or returned rows for the synthetic no-match NIK")
	}

	ctx, cancel = withQueryTimeout()
	installments, err := repositories.Installments.ByNIK(ctx, noMatchNIK)
	cancel()
	if err != nil || len(installments) != 0 {
		t.Fatal("installment query failed or returned rows for the synthetic no-match NIK")
	}

	ctx, cancel = withQueryTimeout()
	_, err = repositories.TransactionTypes.ByID(ctx, math.MinInt32)
	cancel()
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("transaction type query did not return the expected no-match result")
	}
}
