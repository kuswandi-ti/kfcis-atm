package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

type fixtureConnector struct{ state *fixtureState }

func (c fixtureConnector) Connect(context.Context) (driver.Conn, error) {
	return fixtureConn{state: c.state}, nil
}

func (c fixtureConnector) Driver() driver.Driver { return fixtureDriver{state: c.state} }

type fixtureDriver struct{ state *fixtureState }

func (d fixtureDriver) Open(string) (driver.Conn, error) {
	return fixtureConn{state: d.state}, nil
}

type fixtureConn struct{ state *fixtureState }

func (fixtureConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare is not used")
}
func (fixtureConn) Close() error              { return nil }
func (fixtureConn) Begin() (driver.Tx, error) { return nil, errors.New("transactions are not used") }

func (c fixtureConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.query = query
	c.state.args = append([]driver.NamedValue(nil), args...)
	if c.state.queryError != nil {
		return nil, c.state.queryError
	}
	columns, values := fixtureResult(query)
	if c.state.empty {
		values = nil
	}
	return &fixtureRows{columns: columns, values: values, iterationError: c.state.iterationError}, nil
}

type fixtureState struct {
	query          string
	args           []driver.NamedValue
	empty          bool
	queryError     error
	iterationError error
}

type fixtureRows struct {
	columns        []string
	values         [][]driver.Value
	index          int
	iterationError error
}

func (r *fixtureRows) Columns() []string { return r.columns }
func (r *fixtureRows) Close() error      { return nil }
func (r *fixtureRows) Next(destination []driver.Value) error {
	if r.index >= len(r.values) {
		if r.iterationError != nil {
			err := r.iterationError
			r.iterationError = nil
			return err
		}
		return io.EOF
	}
	copy(destination, r.values[r.index])
	r.index++
	return nil
}

func fixtureResult(query string) ([]string, [][]driver.Value) {
	now := time.Date(2026, time.December, 25, 10, 30, 0, 0, time.UTC)
	switch {
	case strings.Contains(query, "[dbo].[dbAnggota]"):
		return makeColumns(24), [][]driver.Value{{"M-1", nil, "Operations", nil, nil, nil, now,
			int64(2), int64(1), nil, float64(20000), nil, nil, nil, nil, nil, nil,
			false, true, nil, "ATM-1", nil, nil, nil}}
	case strings.Contains(query, "[dbo].[dbKoperasi]"):
		return makeColumns(22), [][]driver.Value{{int64(7), "M-1", nil, int64(2026), int64(12), now,
			float64(100), nil, nil, nil, nil, nil, nil, nil, nil, false, nil, nil, now,
			false, nil, nil}}
	case strings.Contains(query, "[dbo].[dbPinjaman]"):
		return makeColumns(22), [][]driver.Value{{int64(9), "M-1", nil, nil, nil, nil, nil, nil, nil,
			nil, nil, nil, nil, false, false, true, nil, nil, nil, nil, nil, nil}}
	case strings.Contains(query, "[dbo].[dbCicilan]"):
		return makeColumns(17), [][]driver.Value{{int64(11), int64(9), "M-1", nil, nil, nil, now,
			float64(50), float64(100), nil, false, nil, nil, nil, nil, nil, nil}}
	case strings.Contains(query, "[dbo].[cbJenisTransaksi]"):
		return makeColumns(2), [][]driver.Value{{int64(4), nil}}
	default:
		return nil, nil
	}
}

func makeColumns(count int) []string {
	columns := make([]string, count)
	for i := range columns {
		columns[i] = fmt.Sprintf("column_%d", i)
	}
	return columns
}

func newFixtureRepository(t *testing.T, state *fixtureState) (*Operational, *sql.DB) {
	t.Helper()
	db := sql.OpenDB(fixtureConnector{state: state})
	repository, err := NewOperational(db)
	if err != nil {
		_ = db.Close()
		t.Fatalf("NewOperational() error = %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close fixture database: %v", err)
		}
	})
	return repository, db
}

func TestNewOperationalRejectsNilDatabase(t *testing.T) {
	if repository, err := NewOperational(nil); repository != nil || err == nil {
		t.Fatal("NewOperational(nil) must return an error and no repository")
	}
}

func TestOperationalRepositoriesMapRowsAndBindInputs(t *testing.T) {
	state := &fixtureState{}
	repository, _ := newFixtureRepository(t, state)
	ctx := context.Background()

	member, err := repository.Members.MemberByNIK(ctx, "M-1")
	if err != nil {
		t.Fatalf("MemberByNIK() error = %v", err)
	}
	if member.NIK != "M-1" || member.Name != nil || member.Department == nil || *member.Department != "Operations" {
		t.Fatalf("MemberByNIK() mapping = %#v", member)
	}
	assertBoundReadQuery(t, state, "M-1", "[NIK] = @p1")

	savings, err := repository.Savings.TransactionsByNIK(ctx, "M-1")
	if err != nil || len(savings) != 1 || savings[0].ID != 7 || savings[0].PrincipalAdded == nil || *savings[0].PrincipalAdded != 100 {
		t.Fatalf("SavingsTransactionsByNIK() = %#v, %v", savings, err)
	}
	assertBoundReadQuery(t, state, "M-1", "[NIK] = @p1")
	if strings.Contains(state.query, "[TanggalPosting] IS NOT NULL") {
		t.Fatal("savings query filtered transactions by posting date")
	}

	loans, err := repository.Loans.ByNIK(ctx, "M-1")
	if err != nil || len(loans) != 1 || loans[0].Number != 9 || !loans[0].ApprovedFlag || loans[0].TransactionTypeID != nil {
		t.Fatalf("LoansByNIK() = %#v, %v", loans, err)
	}
	assertBoundReadQuery(t, state, "M-1", "[NIK] = @p1")
	if strings.Contains(state.query, "[FlagLunas] =") || strings.Contains(state.query, "[flgApprove] =") || strings.Contains(state.query, "[TanggalPosting] IS NOT NULL") {
		t.Fatal("loan query added an unapproved eligibility or posting filter")
	}

	installments, err := repository.Installments.ByNIK(ctx, "M-1")
	if err != nil || len(installments) != 1 || installments[0].Number != 11 || installments[0].LoanNumber == nil || *installments[0].LoanNumber != 9 {
		t.Fatalf("InstallmentsByNIK() = %#v, %v", installments, err)
	}
	assertBoundReadQuery(t, state, "M-1", "[Cicilan] > 0")

	transactionType, err := repository.TransactionTypes.ByID(ctx, 4)
	if err != nil || transactionType.ID != 4 || transactionType.Name != nil {
		t.Fatalf("TransactionTypeByID() = %#v, %v", transactionType, err)
	}
	assertBoundReadQuery(t, state, int32(4), "[ID] = @p1")
}

func TestOperationalRepositoriesHandleEmptyResults(t *testing.T) {
	state := &fixtureState{empty: true}
	repository, _ := newFixtureRepository(t, state)
	ctx := context.Background()

	if _, err := repository.Members.MemberByNIK(ctx, "missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("MemberByNIK() error = %v, want sql.ErrNoRows", err)
	}
	if values, err := repository.Savings.TransactionsByNIK(ctx, "missing"); err != nil || len(values) != 0 {
		t.Fatalf("SavingsTransactionsByNIK() = %#v, %v, want an empty result", values, err)
	}
	if values, err := repository.Loans.ByNIK(ctx, "missing"); err != nil || len(values) != 0 {
		t.Fatalf("LoansByNIK() = %#v, %v, want an empty result", values, err)
	}
	if values, err := repository.Installments.ByNIK(ctx, "missing"); err != nil || len(values) != 0 {
		t.Fatalf("InstallmentsByNIK() = %#v, %v, want an empty result", values, err)
	}
	if _, err := repository.TransactionTypes.ByID(ctx, 999); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("TransactionTypeByID() error = %v, want sql.ErrNoRows", err)
	}
}

func TestMemberQueryTreatsHostileInputAsBoundData(t *testing.T) {
	state := &fixtureState{}
	repository, _ := newFixtureRepository(t, state)
	input := "M-1'; DELETE FROM dbo.dbAnggota; --"

	if _, err := repository.Members.MemberByNIK(context.Background(), input); err != nil {
		t.Fatalf("MemberByNIK() with hostile fixture input error = %v", err)
	}
	assertBoundReadQuery(t, state, input, "[NIK] = @p1")
	if strings.Contains(state.query, input) {
		t.Fatal("hostile input was interpolated into SQL text")
	}
}

func TestOperationalRepositoriesPropagateQueryAndIterationErrors(t *testing.T) {
	queryFailure := errors.New("synthetic query failure")
	state := &fixtureState{queryError: queryFailure}
	repository, _ := newFixtureRepository(t, state)
	if _, err := repository.Savings.TransactionsByNIK(context.Background(), "M-1"); !errors.Is(err, queryFailure) {
		t.Fatalf("query error = %v, want wrapped synthetic error", err)
	}

	iterationFailure := errors.New("synthetic iteration failure")
	state = &fixtureState{iterationError: iterationFailure}
	repository, _ = newFixtureRepository(t, state)
	if _, err := repository.Savings.TransactionsByNIK(context.Background(), "M-1"); !errors.Is(err, iterationFailure) {
		t.Fatalf("iteration error = %v, want wrapped synthetic error", err)
	}
}

func assertBoundReadQuery(t *testing.T, state *fixtureState, wantArg any, wantPredicate string) {
	t.Helper()
	if !strings.Contains(state.query, wantPredicate) {
		t.Errorf("query does not contain predicate %q: %s", wantPredicate, state.query)
	}
	if len(state.args) != 1 || fmt.Sprint(state.args[0].Value) != fmt.Sprint(wantArg) {
		t.Errorf("bound args = %#v, want one argument %#v", state.args, wantArg)
	}
	upper := strings.ToUpper(state.query)
	for _, forbidden := range []string{"INSERT ", "UPDATE ", "DELETE ", "TRUNCATE ", "ALTER ", "DROP "} {
		if strings.Contains(upper, forbidden) {
			t.Errorf("operational query contains forbidden statement %q", forbidden)
		}
	}
}
