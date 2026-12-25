package service

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

var (
	ErrLoanNotFound       = errors.New("loan was not found")
	ErrInvalidLoanPeriod  = errors.New("invalid loan history period")
	ErrInvalidLoanRequest = errors.New("invalid loan request")
)

type loansByNIK interface {
	ByNIK(context.Context, string) ([]domain.Loan, error)
}

type installmentsByNIK interface {
	ByNIK(context.Context, string) ([]domain.Installment, error)
}

// LoanService applies the approved loan, schedule, and installment rules.
type LoanService struct {
	loans        loansByNIK
	installments installmentsByNIK
}

// NewLoanService constructs a service over the existing read-only repositories.
func NewLoanService(loans loansByNIK, installments installmentsByNIK) *LoanService {
	return &LoanService{loans: loans, installments: installments}
}

// LoanSummary contains the approved list fields and exact calculated amounts.
type LoanSummary struct {
	Source                    domain.Loan
	LoanType                  string
	TotalInstallments         *big.Rat
	TotalPrincipalPaid        *big.Rat
	RemainingPrincipalActual  *big.Rat
	RemainingPrincipalDisplay *big.Rat
	ProcessedInstallmentCount int
	ProgressPercent           *big.Rat
	Status                    string
}

// LoanPeriod is one generated monthly installment period.
type LoanPeriod struct {
	Number                 int
	DueDate                time.Time
	Status                 string
	InstallmentNumber      *int32
	ActualPaymentDate      *time.Time
	ActualPaymentAmount    *big.Rat
	ActualPrincipalPayment *big.Rat
}

// ExcessPayment is a valid payment beyond the generated schedule.
type ExcessPayment struct {
	InstallmentNumber      int32
	ActualPaymentDate      time.Time
	ActualPaymentAmount    *big.Rat
	ActualPrincipalPayment *big.Rat
}

// LoanDetail includes the loan summary, all schedule periods, and excess payments.
type LoanDetail struct {
	Summary        LoanSummary
	Periods        []LoanPeriod
	ExcessPayments []ExcessPayment
}

// InstallmentPeriodRange is an inclusive month/year range for payment history.
type InstallmentPeriodRange struct {
	StartYear  int32
	StartMonth int32
	EndYear    int32
	EndMonth   int32
}

// InstallmentHistoryItem preserves the actual source payment values.
type InstallmentHistoryItem struct {
	LoanNumber            int32
	InstallmentNumber     int32
	ActualPaymentDate     time.Time
	ActualPaymentAmount   *big.Rat
	ActualPrincipalAmount *big.Rat
}

// ListByNIK returns eligible loans ordered newest first.
func (s *LoanService) ListByNIK(ctx context.Context, nik string) ([]LoanSummary, error) {
	if strings.TrimSpace(nik) == "" {
		return nil, ErrInvalidLoanRequest
	}
	loans, err := s.loans.ByNIK(ctx, nik)
	if err != nil {
		return nil, fmt.Errorf("get loans: %w", err)
	}
	installments, err := s.installments.ByNIK(ctx, nik)
	if err != nil {
		return nil, fmt.Errorf("get loan installments: %w", err)
	}

	result := make([]LoanSummary, 0, len(loans))
	for _, loan := range loans {
		if !loanEligible(loan, nik) {
			continue
		}
		summary, err := summarizeLoan(loan, installments)
		if err != nil {
			return nil, fmt.Errorf("summarize loan %d: %w", loan.Number, err)
		}
		result = append(result, summary)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if !result[i].Source.Date.Equal(*result[j].Source.Date) {
			return result[i].Source.Date.After(*result[j].Source.Date)
		}
		return result[i].Source.Number > result[j].Source.Number
	})
	return result, nil
}

// DetailByNumber builds the approved monthly schedule and allocates payments FIFO.
func (s *LoanService) DetailByNumber(ctx context.Context, nik string, number int32) (LoanDetail, error) {
	if strings.TrimSpace(nik) == "" || number <= 0 {
		return LoanDetail{}, ErrInvalidLoanRequest
	}
	loans, err := s.loans.ByNIK(ctx, nik)
	if err != nil {
		return LoanDetail{}, fmt.Errorf("get loan detail: %w", err)
	}
	var selected *domain.Loan
	for i := range loans {
		if loans[i].Number == number && loanEligible(loans[i], nik) {
			selected = &loans[i]
			break
		}
	}
	if selected == nil {
		return LoanDetail{}, ErrLoanNotFound
	}
	installments, err := s.installments.ByNIK(ctx, nik)
	if err != nil {
		return LoanDetail{}, fmt.Errorf("get loan detail installments: %w", err)
	}
	summary, err := summarizeLoan(*selected, installments)
	if err != nil {
		return LoanDetail{}, fmt.Errorf("summarize loan %d: %w", number, err)
	}
	periods, err := buildLoanPeriods(*selected, installments)
	if err != nil {
		return LoanDetail{}, fmt.Errorf("build loan schedule %d: %w", number, err)
	}
	excess := make([]ExcessPayment, 0)
	matched := matchingInstallments(*selected, installments)
	for index, payment := range matched {
		if index < len(periods) {
			continue
		}
		item, err := excessPayment(payment.source)
		if err != nil {
			return LoanDetail{}, fmt.Errorf("map excess payment %d: %w", payment.source.Number, err)
		}
		excess = append(excess, item)
	}
	sort.SliceStable(excess, func(i, j int) bool {
		if !excess[i].ActualPaymentDate.Equal(excess[j].ActualPaymentDate) {
			return excess[i].ActualPaymentDate.Before(excess[j].ActualPaymentDate)
		}
		return excess[i].InstallmentNumber < excess[j].InstallmentNumber
	})
	return LoanDetail{Summary: summary, Periods: periods, ExcessPayments: excess}, nil
}

// HistoryByLoan returns actual positive payments, optionally restricted to an inclusive month range.
func (s *LoanService) HistoryByLoan(ctx context.Context, nik string, number int32, period *InstallmentPeriodRange) ([]InstallmentHistoryItem, error) {
	if strings.TrimSpace(nik) == "" || number <= 0 {
		return nil, ErrInvalidLoanRequest
	}
	if period != nil && !period.valid() {
		return nil, ErrInvalidLoanPeriod
	}
	loans, err := s.loans.ByNIK(ctx, nik)
	if err != nil {
		return nil, fmt.Errorf("get loan for installment history: %w", err)
	}
	valid := false
	for _, loan := range loans {
		if loan.Number == number && loanEligible(loan, nik) {
			valid = true
			break
		}
	}
	if !valid {
		return nil, ErrLoanNotFound
	}
	installments, err := s.installments.ByNIK(ctx, nik)
	if err != nil {
		return nil, fmt.Errorf("get installment history: %w", err)
	}
	result := make([]InstallmentHistoryItem, 0)
	for _, installment := range installments {
		if installment.LoanNumber == nil || *installment.LoanNumber != number || installment.Amount == nil || *installment.Amount <= 0 {
			continue
		}
		if period != nil && !period.includes(installment.Date) {
			continue
		}
		amount, err := exactRat(*installment.Amount)
		if err != nil {
			return nil, fmt.Errorf("convert installment amount: %w", err)
		}
		principal, err := nullableRat(installment.Principal)
		if err != nil {
			return nil, fmt.Errorf("convert installment principal: %w", err)
		}
		result = append(result, InstallmentHistoryItem{
			LoanNumber:            number,
			InstallmentNumber:     installment.Number,
			ActualPaymentDate:     installment.Date,
			ActualPaymentAmount:   amount,
			ActualPrincipalAmount: principal,
		})
	}
	sort.SliceStable(result, func(i, j int) bool {
		if !result[i].ActualPaymentDate.Equal(result[j].ActualPaymentDate) {
			return result[i].ActualPaymentDate.After(result[j].ActualPaymentDate)
		}
		return result[i].InstallmentNumber > result[j].InstallmentNumber
	})
	return result, nil
}

func (period InstallmentPeriodRange) valid() bool {
	if period.StartMonth < 1 || period.StartMonth > 12 || period.EndMonth < 1 || period.EndMonth > 12 {
		return false
	}
	start := period.StartYear*12 + period.StartMonth
	end := period.EndYear*12 + period.EndMonth
	return start <= end
}

func (period InstallmentPeriodRange) includes(value time.Time) bool {
	valueYear, valueMonth := int32(value.Year()), int32(value.Month())
	afterStart := valueYear > period.StartYear || (valueYear == period.StartYear && valueMonth >= period.StartMonth)
	beforeEnd := valueYear < period.EndYear || (valueYear == period.EndYear && valueMonth <= period.EndMonth)
	return afterStart && beforeEnd
}

func loanEligible(loan domain.Loan, nik string) bool {
	return loan.Principal != nil && *loan.Principal > 0 &&
		loan.InstallmentCount != nil && *loan.InstallmentCount > 0 &&
		loan.Date != nil && loan.NIK != nil && strings.TrimSpace(*loan.NIK) != "" && *loan.NIK == nik &&
		loan.TransactionTypeID != nil && validLoanType(*loan.TransactionTypeID)
}

func validLoanType(id int32) bool { return id == 1 || id == 2 || id == 3 }

func loanTypeName(id int32) string {
	switch id {
	case 1:
		return "Pinjaman Reguler"
	case 2:
		return "Pinjaman Pendanaan"
	case 3:
		return "Pinjaman Sosial"
	default:
		return ""
	}
}

func summarizeLoan(loan domain.Loan, installments []domain.Installment) (LoanSummary, error) {
	principal, err := exactRat(*loan.Principal)
	if err != nil {
		return LoanSummary{}, err
	}
	matched := matchingInstallments(loan, installments)
	amounts := make([]*float64, 0, len(matched))
	principalAmounts := make([]*float64, 0, len(matched))
	for _, item := range matched {
		amounts = append(amounts, item.source.Amount)
		principalAmounts = append(principalAmounts, item.source.Principal)
	}
	totalInstallments, err := sumFinancial(amounts...)
	if err != nil {
		return LoanSummary{}, err
	}
	totalPrincipalPaid, err := sumFinancial(principalAmounts...)
	if err != nil {
		return LoanSummary{}, err
	}
	remaining := subtractFinancial(principal, totalPrincipalPaid)
	var displayed *big.Rat
	status := "Belum Lunas"
	if loan.PaidFlag {
		status = "Lunas"
		displayed = zeroRat()
	} else if remaining != nil {
		displayed = new(big.Rat).Set(remaining)
	}
	var progress *big.Rat
	if loan.InstallmentCount != nil && *loan.InstallmentCount > 0 {
		progress = new(big.Rat).SetFrac(big.NewInt(int64(len(matched))*100), big.NewInt(int64(*loan.InstallmentCount)))
	}
	return LoanSummary{
		Source:                    loan,
		LoanType:                  loanTypeName(*loan.TransactionTypeID),
		TotalInstallments:         totalInstallments,
		TotalPrincipalPaid:        totalPrincipalPaid,
		RemainingPrincipalActual:  remaining,
		RemainingPrincipalDisplay: displayed,
		ProcessedInstallmentCount: len(matched),
		ProgressPercent:           progress,
		Status:                    status,
	}, nil
}

type matchedInstallment struct {
	source domain.Installment
}

func matchingInstallments(loan domain.Loan, installments []domain.Installment) []matchedInstallment {
	result := make([]matchedInstallment, 0)
	for _, installment := range installments {
		if installment.LoanNumber == nil || *installment.LoanNumber != loan.Number || installment.Amount == nil || *installment.Amount <= 0 {
			continue
		}
		result = append(result, matchedInstallment{source: installment})
	}
	sort.SliceStable(result, func(i, j int) bool {
		if !result[i].source.Date.Equal(result[j].source.Date) {
			return result[i].source.Date.Before(result[j].source.Date)
		}
		return result[i].source.Number < result[j].source.Number
	})
	return result
}

func buildLoanPeriods(loan domain.Loan, installments []domain.Installment) ([]LoanPeriod, error) {
	if loan.Date == nil || loan.InstallmentCount == nil || *loan.InstallmentCount <= 0 {
		return nil, ErrLoanNotFound
	}
	periods := make([]LoanPeriod, int(*loan.InstallmentCount))
	for i := range periods {
		periods[i] = LoanPeriod{Number: i + 1, DueDate: scheduledDate(*loan.Date, i+1), Status: "Belum Lunas"}
	}
	matched := matchingInstallments(loan, installments)
	for i := range matched {
		if i >= len(periods) {
			continue
		}
		payment := matched[i].source
		amount, err := exactRat(*payment.Amount)
		if err != nil {
			return nil, err
		}
		principal, err := nullableRat(payment.Principal)
		if err != nil {
			return nil, err
		}
		periods[i].Status = "Lunas"
		installmentNumber := payment.Number
		periods[i].InstallmentNumber = &installmentNumber
		paymentDate := payment.Date
		periods[i].ActualPaymentDate = &paymentDate
		periods[i].ActualPaymentAmount = amount
		periods[i].ActualPrincipalPayment = principal
	}
	return periods, nil
}

func excessPayment(installment domain.Installment) (ExcessPayment, error) {
	if installment.Amount == nil {
		return ExcessPayment{}, ErrLoanNotFound
	}
	amount, err := exactRat(*installment.Amount)
	if err != nil {
		return ExcessPayment{}, err
	}
	principal, err := nullableRat(installment.Principal)
	if err != nil {
		return ExcessPayment{}, err
	}
	return ExcessPayment{
		InstallmentNumber:      installment.Number,
		ActualPaymentDate:      installment.Date,
		ActualPaymentAmount:    amount,
		ActualPrincipalPayment: principal,
	}, nil
}

func scheduledDate(loanDate time.Time, monthOffset int) time.Time {
	monthStart := time.Date(loanDate.Year(), loanDate.Month()+time.Month(monthOffset), 1, loanDate.Hour(), loanDate.Minute(), loanDate.Second(), loanDate.Nanosecond(), loanDate.Location())
	lastDay := time.Date(monthStart.Year(), monthStart.Month()+1, 0, loanDate.Hour(), loanDate.Minute(), loanDate.Second(), loanDate.Nanosecond(), loanDate.Location()).Day()
	day := loanDate.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(monthStart.Year(), monthStart.Month(), day, loanDate.Hour(), loanDate.Minute(), loanDate.Second(), loanDate.Nanosecond(), loanDate.Location())
}
