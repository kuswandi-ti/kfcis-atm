package domain

import "time"

// Member is a read-only projection of dbo.dbAnggota.
type Member struct {
	NIK               string
	Name              *string
	Department        *string
	TaxNumber         *string
	Address           *string
	EmploymentStarted *time.Time
	JoinedAt          *time.Time
	EmployeeType      int16
	Status            int16
	PrincipalSavings  *float64
	RequiredSavings   *float64
	VoluntarySavings  *float64
	VoluntarySavings2 *float64
	PrincipalWithdraw *float64
	RequiredWithdraw  *float64
	VoluntaryWithdraw *float64
	Note              *string
	DebtRelated       bool
	InstallmentFlag   bool
	BarcodeID         *string
	ATMMemberID       string
	AccountNumber     *string
	AccountName       *string
	PrintBarcode      *bool
}

// SavingsTransaction is a read-only transaction projection of dbo.dbKoperasi.
type SavingsTransaction struct {
	ID                int32
	NIK               *string
	Name              *string
	Year              *int32
	Month             *int32
	Date              time.Time
	PrincipalAdded    *float64
	RequiredAdded     *float64
	VoluntaryAdded    *float64
	VoluntaryAdded2   *float64
	PrincipalWithdraw *float64
	RequiredWithdraw  *float64
	VoluntaryWithdraw *float64
	Note              *string
	Number            *string
	Cash              bool
	EmployeeType      *int16
	BarcodeID         *string
	PostedAt          *time.Time
	Template          bool
	TabID             *int32
	ReleaseID         *string
}

// Loan is a read-only source projection of dbo.dbPinjaman.
type Loan struct {
	Number               int32
	NIK                  *string
	Name                 *string
	Date                 *time.Time
	Year                 *int32
	Month                *int32
	Principal            *float64
	InstallmentCount     *int16
	ServiceCharge        *float64
	ServiceAmount        *float64
	InstallmentAmount    *float64
	PrincipalPlusService *float64
	Purpose              *string
	Cash                 bool
	PaidFlag             bool
	ApprovedFlag         bool
	TransactionTypeID    *int32
	EmployeeType         *int16
	PreviousLoanNumber   *string
	CardNumber           *string
	PostedAt             *time.Time
	ReleaseID            *string
}

// Installment is a read-only source projection of dbo.dbCicilan.
type Installment struct {
	Number                  int32
	LoanNumber              *int32
	NIK                     *string
	Name                    *string
	Year                    *int32
	Month                   *int32
	Date                    time.Time
	Principal               *float64
	Amount                  *float64
	Note                    *string
	Cash                    bool
	EmployeeType            *int16
	TransactionTypeID       *int32
	BarcodeID               *string
	LegacyInstallmentNumber *string
	PostedAt                *time.Time
	ReleaseID               *string
}

// TransactionType is a read-only projection of dbo.cbJenisTransaksi.
type TransactionType struct {
	ID   int32
	Name *string
}
