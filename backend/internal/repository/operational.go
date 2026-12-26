package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

const memberByNIKQuery = `
SELECT [NIK], [Nama], [Dep], [NPWP], [Alamat], [TglMskKerja], [TglBergabung],
       [JenisKaryawan], [Status], [SimPok+], [SimWjb+], [SimSuk+], [SimSuk2+],
       [SimPok-], [SimWjb-], [SimSuk-], [Ket], [flgTerkaitHutang], [flgNyicil],
       [IDBarcode], [NIK_ATM], [NoRekening], [NamaRekening], [flgCetakBarcode]
FROM [dbo].[dbAnggota]
WHERE [NIK] = @p1;`

const savingsByNIKQuery = `
SELECT [IDKoperasi], [NIK], [Nama], [Tahun], [Bulan], [Tanggal],
       [SimPok+], [SimWjb+], [SimSuk+], [SimSuk2+], [SimPok-], [SimWjb-], [SimSuk-],
       [Ket], [Nomor], [flgTunai], [JenisKaryawan], [ID Barcode], [TanggalPosting],
       [flgTemplate], [IDTab], [ID_Release]
FROM [dbo].[dbKoperasi]
WHERE [NIK] = @p1;`

const loansByNIKQuery = `
SELECT [NoPinjaman], [NIK], [Nama], [Tanggal], [Tahun], [Bulan], [NilaiPinjaman],
       [KaliCicilan], [Jasa], [JasaUang], [JmlCicilan], [Pinjaman+Jasa], [UtkKeperluan],
       [flgTunai], [FlagLunas], [flgApprove], [JnsTransaksi], [JenisKaryawan],
       [NoPinjaman_Lama], [NO_KARTU], [TanggalPosting], [ID_Release]
FROM [dbo].[dbPinjaman]
WHERE [NIK] = @p1;`

const installmentsByNIKQuery = `
SELECT [NoCicilan], [NoPinjaman], [NIK], [Nama], [Tahun], [Bulan], [Tanggal], [Pokok],
       [Cicilan], [Ket], [flgTunai], [JenisKaryawan], [JnsTransaksi], [ID Barcode],
       [Nomor Cicilan Lama], [TanggalPosting], [ID_Release]
FROM [dbo].[dbCicilan]
WHERE [NIK] = @p1 AND [Cicilan] > 0;`

const transactionTypeByIDQuery = `
SELECT [ID], [JnsTransaksi]
FROM [dbo].[cbJenisTransaksi]
WHERE [ID] = @p1;`

// Operational groups the five read-only repositories over one shared database handle.
type Operational struct {
	Members          MemberRepository
	Savings          SavingsRepository
	Loans            LoanRepository
	Installments     InstallmentRepository
	TransactionTypes TransactionTypeRepository
}

// MemberRepository reads member master data.
type MemberRepository struct{ db *sql.DB }

// SavingsRepository reads posted savings transaction rows.
type SavingsRepository struct{ db *sql.DB }

// LoanRepository reads source loan rows.
type LoanRepository struct{ db *sql.DB }

// InstallmentRepository reads positive installment transaction rows.
type InstallmentRepository struct{ db *sql.DB }

// TransactionTypeRepository reads transaction type reference data.
type TransactionTypeRepository struct{ db *sql.DB }

// NewOperational constructs a repository over the application's shared handle.
func NewOperational(db *sql.DB) (*Operational, error) {
	if db == nil {
		return nil, errors.New("operational repository requires a database handle")
	}
	return &Operational{
		Members:          MemberRepository{db: db},
		Savings:          SavingsRepository{db: db},
		Loans:            LoanRepository{db: db},
		Installments:     InstallmentRepository{db: db},
		TransactionTypes: TransactionTypeRepository{db: db},
	}, nil
}

// MemberByNIK retrieves the source member row identified by NIK.
func (r *MemberRepository) MemberByNIK(ctx context.Context, nik string) (domain.Member, error) {
	var member domain.Member
	var name, department, taxNumber, address sql.NullString
	var employmentStarted, joinedAt sql.NullTime
	var principalSavings, requiredSavings, voluntarySavings, voluntarySavings2 sql.NullFloat64
	var principalWithdraw, requiredWithdraw, voluntaryWithdraw sql.NullFloat64
	var note, barcodeID, accountNumber, accountName sql.NullString
	var printBarcode sql.NullBool

	err := r.db.QueryRowContext(ctx, memberByNIKQuery, nik).Scan(
		&member.NIK, &name, &department, &taxNumber, &address, &employmentStarted, &joinedAt,
		&member.EmployeeType, &member.Status, &principalSavings, &requiredSavings,
		&voluntarySavings, &voluntarySavings2, &principalWithdraw, &requiredWithdraw,
		&voluntaryWithdraw, &note, &member.DebtRelated, &member.InstallmentFlag, &barcodeID,
		&member.ATMMemberID, &accountNumber, &accountName, &printBarcode,
	)
	if err != nil {
		return domain.Member{}, fmt.Errorf("get member by NIK: %w", err)
	}
	member.Name = nullable(name.String, name.Valid)
	member.Department = nullable(department.String, department.Valid)
	member.TaxNumber = nullable(taxNumber.String, taxNumber.Valid)
	member.Address = nullable(address.String, address.Valid)
	member.EmploymentStarted = nullable(employmentStarted.Time, employmentStarted.Valid)
	member.JoinedAt = nullable(joinedAt.Time, joinedAt.Valid)
	member.PrincipalSavings = nullable(principalSavings.Float64, principalSavings.Valid)
	member.RequiredSavings = nullable(requiredSavings.Float64, requiredSavings.Valid)
	member.VoluntarySavings = nullable(voluntarySavings.Float64, voluntarySavings.Valid)
	member.VoluntarySavings2 = nullable(voluntarySavings2.Float64, voluntarySavings2.Valid)
	member.PrincipalWithdraw = nullable(principalWithdraw.Float64, principalWithdraw.Valid)
	member.RequiredWithdraw = nullable(requiredWithdraw.Float64, requiredWithdraw.Valid)
	member.VoluntaryWithdraw = nullable(voluntaryWithdraw.Float64, voluntaryWithdraw.Valid)
	member.Note = nullable(note.String, note.Valid)
	member.BarcodeID = nullable(barcodeID.String, barcodeID.Valid)
	member.AccountNumber = nullable(accountNumber.String, accountNumber.Valid)
	member.AccountName = nullable(accountName.String, accountName.Valid)
	member.PrintBarcode = nullable(printBarcode.Bool, printBarcode.Valid)
	return member, nil
}

// SavingsTransactionsByNIK retrieves all savings transaction rows for a member without aggregation.
func (r *SavingsRepository) TransactionsByNIK(ctx context.Context, nik string) ([]domain.SavingsTransaction, error) {
	rows, err := r.db.QueryContext(ctx, savingsByNIKQuery, nik)
	if err != nil {
		return nil, fmt.Errorf("query savings transactions by NIK: %w", err)
	}
	defer func() { _ = rows.Close() }()

	transactions := make([]domain.SavingsTransaction, 0)
	for rows.Next() {
		var item domain.SavingsTransaction
		var memberNIK, name sql.NullString
		var year, month, tabID sql.NullInt32
		var employeeType sql.NullInt16
		var principalAdded, requiredAdded, voluntaryAdded, voluntaryAdded2 sql.NullFloat64
		var principalWithdraw, requiredWithdraw, voluntaryWithdraw sql.NullFloat64
		var note, number, barcodeID, releaseID sql.NullString
		var postedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &memberNIK, &name, &year, &month, &item.Date,
			&principalAdded, &requiredAdded, &voluntaryAdded, &voluntaryAdded2,
			&principalWithdraw, &requiredWithdraw, &voluntaryWithdraw, &note, &number,
			&item.Cash, &employeeType, &barcodeID, &postedAt, &item.Template, &tabID, &releaseID,
		); err != nil {
			return nil, fmt.Errorf("scan savings transaction: %w", err)
		}
		item.NIK = nullable(memberNIK.String, memberNIK.Valid)
		item.Name = nullable(name.String, name.Valid)
		item.Year = nullable(year.Int32, year.Valid)
		item.Month = nullable(month.Int32, month.Valid)
		item.PrincipalAdded = nullable(principalAdded.Float64, principalAdded.Valid)
		item.RequiredAdded = nullable(requiredAdded.Float64, requiredAdded.Valid)
		item.VoluntaryAdded = nullable(voluntaryAdded.Float64, voluntaryAdded.Valid)
		item.VoluntaryAdded2 = nullable(voluntaryAdded2.Float64, voluntaryAdded2.Valid)
		item.PrincipalWithdraw = nullable(principalWithdraw.Float64, principalWithdraw.Valid)
		item.RequiredWithdraw = nullable(requiredWithdraw.Float64, requiredWithdraw.Valid)
		item.VoluntaryWithdraw = nullable(voluntaryWithdraw.Float64, voluntaryWithdraw.Valid)
		item.Note = nullable(note.String, note.Valid)
		item.Number = nullable(number.String, number.Valid)
		item.EmployeeType = nullable(employeeType.Int16, employeeType.Valid)
		item.BarcodeID = nullable(barcodeID.String, barcodeID.Valid)
		item.PostedAt = nullable(postedAt.Time, postedAt.Valid)
		item.TabID = nullable(tabID.Int32, tabID.Valid)
		item.ReleaseID = nullable(releaseID.String, releaseID.Valid)
		transactions = append(transactions, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate savings transactions: %w", err)
	}
	return transactions, nil
}

// LoansByNIK retrieves source loan rows without deciding approval, posting, or paid-status eligibility.
func (r *LoanRepository) ByNIK(ctx context.Context, nik string) ([]domain.Loan, error) {
	rows, err := r.db.QueryContext(ctx, loansByNIKQuery, nik)
	if err != nil {
		return nil, fmt.Errorf("query loans by NIK: %w", err)
	}
	defer func() { _ = rows.Close() }()

	loans := make([]domain.Loan, 0)
	for rows.Next() {
		var item domain.Loan
		var memberNIK, name sql.NullString
		var date sql.NullTime
		var year, month, transactionTypeID sql.NullInt32
		var principal, serviceCharge, serviceAmount, installmentAmount, principalPlusService sql.NullFloat64
		var installmentCount, employeeType sql.NullInt16
		var purpose, previousNumber, cardNumber, releaseID sql.NullString
		var postedAt sql.NullTime
		if err := rows.Scan(
			&item.Number, &memberNIK, &name, &date, &year, &month, &principal, &installmentCount,
			&serviceCharge, &serviceAmount, &installmentAmount, &principalPlusService, &purpose,
			&item.Cash, &item.PaidFlag, &item.ApprovedFlag, &transactionTypeID, &employeeType,
			&previousNumber, &cardNumber, &postedAt, &releaseID,
		); err != nil {
			return nil, fmt.Errorf("scan loan: %w", err)
		}
		item.NIK = nullable(memberNIK.String, memberNIK.Valid)
		item.Name = nullable(name.String, name.Valid)
		item.Date = nullable(date.Time, date.Valid)
		item.Year = nullable(year.Int32, year.Valid)
		item.Month = nullable(month.Int32, month.Valid)
		item.Principal = nullable(principal.Float64, principal.Valid)
		item.InstallmentCount = nullable(installmentCount.Int16, installmentCount.Valid)
		item.ServiceCharge = nullable(serviceCharge.Float64, serviceCharge.Valid)
		item.ServiceAmount = nullable(serviceAmount.Float64, serviceAmount.Valid)
		item.InstallmentAmount = nullable(installmentAmount.Float64, installmentAmount.Valid)
		item.PrincipalPlusService = nullable(principalPlusService.Float64, principalPlusService.Valid)
		item.Purpose = nullable(purpose.String, purpose.Valid)
		item.TransactionTypeID = nullable(transactionTypeID.Int32, transactionTypeID.Valid)
		item.EmployeeType = nullable(employeeType.Int16, employeeType.Valid)
		item.PreviousLoanNumber = nullable(previousNumber.String, previousNumber.Valid)
		item.CardNumber = nullable(cardNumber.String, cardNumber.Valid)
		item.PostedAt = nullable(postedAt.Time, postedAt.Valid)
		item.ReleaseID = nullable(releaseID.String, releaseID.Valid)
		loans = append(loans, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate loans: %w", err)
	}
	return loans, nil
}

// InstallmentsByNIK retrieves only installment records whose Cicilan value is positive.
func (r *InstallmentRepository) ByNIK(ctx context.Context, nik string) ([]domain.Installment, error) {
	rows, err := r.db.QueryContext(ctx, installmentsByNIKQuery, nik)
	if err != nil {
		return nil, fmt.Errorf("query installments by NIK: %w", err)
	}
	defer func() { _ = rows.Close() }()

	installments := make([]domain.Installment, 0)
	for rows.Next() {
		var item domain.Installment
		var loanNumber, year, month, transactionTypeID sql.NullInt32
		var memberNIK, name, note, barcodeID, legacyNumber, releaseID sql.NullString
		var principal, amount sql.NullFloat64
		var employeeType sql.NullInt16
		var postedAt sql.NullTime
		if err := rows.Scan(
			&item.Number, &loanNumber, &memberNIK, &name, &year, &month, &item.Date,
			&principal, &amount, &note, &item.Cash, &employeeType, &transactionTypeID,
			&barcodeID, &legacyNumber, &postedAt, &releaseID,
		); err != nil {
			return nil, fmt.Errorf("scan installment: %w", err)
		}
		item.LoanNumber = nullable(loanNumber.Int32, loanNumber.Valid)
		item.NIK = nullable(memberNIK.String, memberNIK.Valid)
		item.Name = nullable(name.String, name.Valid)
		item.Year = nullable(year.Int32, year.Valid)
		item.Month = nullable(month.Int32, month.Valid)
		item.Principal = nullable(principal.Float64, principal.Valid)
		item.Amount = nullable(amount.Float64, amount.Valid)
		item.Note = nullable(note.String, note.Valid)
		item.EmployeeType = nullable(employeeType.Int16, employeeType.Valid)
		item.TransactionTypeID = nullable(transactionTypeID.Int32, transactionTypeID.Valid)
		item.BarcodeID = nullable(barcodeID.String, barcodeID.Valid)
		item.LegacyInstallmentNumber = nullable(legacyNumber.String, legacyNumber.Valid)
		item.PostedAt = nullable(postedAt.Time, postedAt.Valid)
		item.ReleaseID = nullable(releaseID.String, releaseID.Valid)
		installments = append(installments, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate installments: %w", err)
	}
	return installments, nil
}

// TransactionTypeByID retrieves the transaction type referenced by its source ID.
func (r *TransactionTypeRepository) ByID(ctx context.Context, id int32) (domain.TransactionType, error) {
	var item domain.TransactionType
	var name sql.NullString
	if err := r.db.QueryRowContext(ctx, transactionTypeByIDQuery, id).Scan(&item.ID, &name); err != nil {
		return domain.TransactionType{}, fmt.Errorf("get transaction type by ID: %w", err)
	}
	item.Name = nullable(name.String, name.Valid)
	return item, nil
}

func nullable[T any](value T, valid bool) *T {
	if !valid {
		return nil
	}
	return &value
}
