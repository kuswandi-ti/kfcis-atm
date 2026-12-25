package service

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type loanReaderFunc func(context.Context, string) ([]domain.Loan, error)

func (f loanReaderFunc) ByNIK(ctx context.Context, nik string) ([]domain.Loan, error) {
	return f(ctx, nik)
}

type installmentReaderFunc func(context.Context, string) ([]domain.Installment, error)

func (f installmentReaderFunc) ByNIK(ctx context.Context, nik string) ([]domain.Installment, error) {
	return f(ctx, nik)
}

func TestLoanListAppliesEligibilityAndOrderWithoutApprovalOrPostingFilter(t *testing.T) {
	dateOld := time.Date(2025, 1, 31, 10, 0, 0, 0, time.UTC)
	dateNew := time.Date(2026, 2, 28, 10, 0, 0, 0, time.UTC)
	service := NewLoanService(
		loanReaderFunc(func(context.Context, string) ([]domain.Loan, error) {
			return []domain.Loan{
				{Number: 1, NIK: stringPointer("M-1"), Date: &dateOld, Principal: float64Pointer(100), InstallmentCount: int16Pointer(10), TransactionTypeID: int32Pointer(1), ApprovedFlag: false},
				{Number: 2, NIK: stringPointer("M-1"), Date: &dateNew, Principal: float64Pointer(200), InstallmentCount: int16Pointer(12), TransactionTypeID: int32Pointer(3), PaidFlag: true, PostedAt: nil},
				{Number: 3, NIK: stringPointer("M-1"), Date: &dateNew, Principal: float64Pointer(200), InstallmentCount: int16Pointer(12), TransactionTypeID: int32Pointer(99)},
				{Number: 4, NIK: stringPointer("OTHER"), Date: &dateNew, Principal: float64Pointer(200), InstallmentCount: int16Pointer(12), TransactionTypeID: int32Pointer(1)},
			}, nil
		}),
		installmentReaderFunc(func(context.Context, string) ([]domain.Installment, error) { return nil, nil }),
	)

	got, err := service.ListByNIK(context.Background(), "M-1")
	if err != nil {
		t.Fatalf("ListByNIK() error = %v", err)
	}
	if len(got) != 2 || got[0].Source.Number != 2 || got[1].Source.Number != 1 {
		t.Fatalf("ListByNIK() = %#v, want eligible loans newest first", got)
	}
	if got[0].Status != "Lunas" || got[0].RemainingPrincipalDisplay == nil || got[0].RemainingPrincipalDisplay.Sign() != 0 {
		t.Fatalf("paid loan summary = %#v, want Lunas and displayed zero", got[0])
	}
}

func TestLoanDetailBuildsScheduleAndAllocatesFIFO(t *testing.T) {
	loanDate := time.Date(2024, time.January, 31, 9, 30, 0, 0, time.UTC)
	loan := domain.Loan{Number: 7, NIK: stringPointer("M-1"), Date: &loanDate, Principal: float64Pointer(100), InstallmentCount: int16Pointer(2), TransactionTypeID: int32Pointer(1)}
	installments := []domain.Installment{
		{Number: 12, LoanNumber: int32Pointer(7), Date: time.Date(2024, time.March, 5, 0, 0, 0, 0, time.UTC), Amount: float64Pointer(30), Principal: float64Pointer(20)},
		{Number: 10, LoanNumber: int32Pointer(7), Date: time.Date(2024, time.February, 5, 0, 0, 0, 0, time.UTC), Amount: float64Pointer(25), Principal: float64Pointer(10)},
		{Number: 11, LoanNumber: int32Pointer(7), Date: time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC), Amount: float64Pointer(35), Principal: float64Pointer(30)},
	}
	service := NewLoanService(
		loanReaderFunc(func(context.Context, string) ([]domain.Loan, error) { return []domain.Loan{loan}, nil }),
		installmentReaderFunc(func(context.Context, string) ([]domain.Installment, error) { return installments, nil }),
	)

	got, err := service.DetailByNumber(context.Background(), "M-1", 7)
	if err != nil {
		t.Fatalf("DetailByNumber() error = %v", err)
	}
	if len(got.Periods) != 2 || len(got.ExcessPayments) != 1 {
		t.Fatalf("detail periods/excess = %d/%d, want 2/1", len(got.Periods), len(got.ExcessPayments))
	}
	if got.Periods[0].DueDate.Day() != 29 || got.Periods[0].DueDate.Month() != time.February || got.Periods[1].DueDate.Day() != 31 || got.Periods[1].DueDate.Month() != time.March {
		t.Fatalf("due dates = %v, %v", got.Periods[0].DueDate, got.Periods[1].DueDate)
	}
	if got.Periods[0].InstallmentNumber == nil || *got.Periods[0].InstallmentNumber != 10 || got.Periods[1].InstallmentNumber == nil || *got.Periods[1].InstallmentNumber != 11 {
		t.Fatalf("FIFO payment allocation = %#v", got.Periods)
	}
	assertRat(t, got.Summary.TotalPrincipalPaid, "60")
	assertRat(t, got.Summary.RemainingPrincipalActual, "40")
	assertRat(t, got.Summary.ProgressPercent, "150")
	if got.ExcessPayments[0].InstallmentNumber != 12 {
		t.Fatalf("excess payment = %#v, want installment 12", got.ExcessPayments[0])
	}
}

func TestInstallmentHistoryFiltersPeriodAndOrdersNewestFirst(t *testing.T) {
	date := time.Date(2026, time.March, 4, 12, 0, 0, 0, time.UTC)
	loan := domain.Loan{Number: 7, NIK: stringPointer("M-1"), Date: &date, Principal: float64Pointer(100), InstallmentCount: int16Pointer(3), TransactionTypeID: int32Pointer(1)}
	installments := []domain.Installment{
		{Number: 1, LoanNumber: int32Pointer(7), Date: time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC), Amount: float64Pointer(5)},
		{Number: 2, LoanNumber: int32Pointer(7), Date: date, Amount: float64Pointer(7), Principal: float64Pointer(3)},
		{Number: 3, LoanNumber: int32Pointer(7), Date: date, Amount: float64Pointer(8)},
		{Number: 4, LoanNumber: int32Pointer(8), Date: date, Amount: float64Pointer(9)},
		{Number: 5, LoanNumber: int32Pointer(7), Date: date, Amount: float64Pointer(0)},
	}
	service := NewLoanService(
		loanReaderFunc(func(context.Context, string) ([]domain.Loan, error) { return []domain.Loan{loan}, nil }),
		installmentReaderFunc(func(context.Context, string) ([]domain.Installment, error) { return installments, nil }),
	)
	period := &InstallmentPeriodRange{StartYear: 2026, StartMonth: 3, EndYear: 2026, EndMonth: 3}
	got, err := service.HistoryByLoan(context.Background(), "M-1", 7, period)
	if err != nil {
		t.Fatalf("HistoryByLoan() error = %v", err)
	}
	if len(got) != 2 || got[0].InstallmentNumber != 3 || got[1].InstallmentNumber != 2 {
		t.Fatalf("HistoryByLoan() = %#v, want March positive payments ordered newest first", got)
	}
	assertRat(t, got[0].ActualPaymentAmount, "8")
	if got[1].ActualPrincipalAmount == nil || got[1].ActualPrincipalAmount.Cmp(big.NewRat(3, 1)) != 0 {
		t.Fatalf("principal history = %#v, want 3", got[1].ActualPrincipalAmount)
	}
}

func TestLoanServicePropagatesErrorsAndRejectsInvalidPeriod(t *testing.T) {
	failure := errors.New("repository failure")
	service := NewLoanService(
		loanReaderFunc(func(context.Context, string) ([]domain.Loan, error) { return nil, failure }),
		installmentReaderFunc(func(context.Context, string) ([]domain.Installment, error) { return nil, nil }),
	)
	if _, err := service.ListByNIK(context.Background(), "M-1"); !errors.Is(err, failure) {
		t.Fatalf("ListByNIK() error = %v, want wrapped failure", err)
	}
	if _, err := service.HistoryByLoan(context.Background(), "M-1", 7, &InstallmentPeriodRange{StartYear: 2026, StartMonth: 4, EndYear: 2026, EndMonth: 3}); !errors.Is(err, ErrInvalidLoanPeriod) {
		t.Fatalf("invalid history period error = %v", err)
	}
}

func stringPointer(value string) *string { return &value }
func int16Pointer(value int16) *int16    { return &value }
