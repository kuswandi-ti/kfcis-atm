package service

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type memberByNIK interface {
	MemberByNIK(context.Context, string) (domain.Member, error)
}

type savingsTransactionsByNIK interface {
	TransactionsByNIK(context.Context, string) ([]domain.SavingsTransaction, error)
}

// SavingsService applies member status, savings aggregation, and mutation rules.
type SavingsService struct {
	members memberByNIK
	savings savingsTransactionsByNIK
}

// NewSavingsService constructs a service over the existing read-only repositories.
func NewSavingsService(members memberByNIK, savings savingsTransactionsByNIK) *SavingsService {
	return &SavingsService{members: members, savings: savings}
}

// SavingsSummary contains separate exact components and the approved total.
// A nil amount preserves the corresponding SQL SUM NULL result.
type SavingsSummary struct {
	NIK          string
	Principal    *big.Rat
	Required     *big.Rat
	Voluntary    *big.Rat
	Voluntary2   *big.Rat
	TotalSavings *big.Rat
}

// SavingsMutation is one non-NULL, non-zero source component.
type SavingsMutation struct {
	SavingsTransactionID int32
	SavingsType          string
	TransactionType      string
	Description          string
	Date                 time.Time
	Amount               *big.Rat
	componentOrder       int
}

const (
	SavingsPrincipal     = "Simpanan Pokok"
	SavingsRequired      = "Simpanan Wajib"
	SavingsVoluntary     = "Simpanan Sukarela"
	SavingsVoluntary2    = "Simpanan Sukarela 2"
	TransactionDeposit   = "Setoran"
	TransactionReduction = "Pengurangan"
)

// SummaryByNIK calculates balances from all transaction rows for an active member.
func (s *SavingsService) SummaryByNIK(ctx context.Context, nik string) (SavingsSummary, error) {
	member, err := s.members.MemberByNIK(ctx, nik)
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("get member for savings summary: %w", err)
	}
	if err := ValidateMemberStatus(member.Status); err != nil {
		return SavingsSummary{}, err
	}
	transactions, err := s.savings.TransactionsByNIK(ctx, nik)
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("get savings transactions: %w", err)
	}
	if len(transactions) == 0 {
		return SavingsSummary{}, ErrSavingsTransactions
	}

	principalAdded, err := sumSavings(transactions, func(row domain.SavingsTransaction) *float64 { return row.PrincipalAdded })
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("sum principal savings additions: %w", err)
	}
	principalWithdrawal, err := sumSavings(transactions, func(row domain.SavingsTransaction) *float64 { return row.PrincipalWithdraw })
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("sum principal savings reductions: %w", err)
	}
	requiredAdded, err := sumSavings(transactions, func(row domain.SavingsTransaction) *float64 { return row.RequiredAdded })
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("sum required savings additions: %w", err)
	}
	requiredWithdrawal, err := sumSavings(transactions, func(row domain.SavingsTransaction) *float64 { return row.RequiredWithdraw })
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("sum required savings reductions: %w", err)
	}
	voluntaryAdded, err := sumSavings(transactions, func(row domain.SavingsTransaction) *float64 { return row.VoluntaryAdded })
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("sum voluntary savings additions: %w", err)
	}
	voluntaryWithdrawal, err := sumSavings(transactions, func(row domain.SavingsTransaction) *float64 { return row.VoluntaryWithdraw })
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("sum voluntary savings reductions: %w", err)
	}
	voluntary2Added, err := sumSavings(transactions, func(row domain.SavingsTransaction) *float64 { return row.VoluntaryAdded2 })
	if err != nil {
		return SavingsSummary{}, fmt.Errorf("sum second voluntary savings additions: %w", err)
	}

	principal := subtractFinancial(principalAdded, principalWithdrawal)
	required := subtractFinancial(requiredAdded, requiredWithdrawal)
	voluntary := subtractFinancial(voluntaryAdded, voluntaryWithdrawal)
	total := addFinancial(principal, required, voluntary, voluntary2Added)
	return SavingsSummary{
		NIK:          nik,
		Principal:    principal,
		Required:     required,
		Voluntary:    voluntary,
		Voluntary2:   voluntary2Added,
		TotalSavings: total,
	}, nil
}

// MutationsByPeriod expands non-zero source components for one member/month.
func (s *SavingsService) MutationsByPeriod(ctx context.Context, nik string, year, month int32) ([]SavingsMutation, error) {
	if strings.TrimSpace(nik) == "" || month < 1 || month > 12 {
		return nil, ErrInvalidMutationInput
	}
	transactions, err := s.savings.TransactionsByNIK(ctx, nik)
	if err != nil {
		return nil, fmt.Errorf("get savings mutations: %w", err)
	}
	mutations := make([]SavingsMutation, 0)
	for _, row := range transactions {
		if row.Year == nil || *row.Year != year || row.Month == nil || *row.Month != month {
			continue
		}
		components := []struct {
			value           *float64
			savingsType     string
			transactionType string
			description     string
		}{
			{row.PrincipalAdded, SavingsPrincipal, TransactionDeposit, "Setoran Simpanan Pokok"},
			{row.PrincipalWithdraw, SavingsPrincipal, TransactionReduction, "Pengurangan Simpanan Pokok"},
			{row.RequiredAdded, SavingsRequired, TransactionDeposit, "Setoran Simpanan Wajib"},
			{row.RequiredWithdraw, SavingsRequired, TransactionReduction, "Pengurangan Simpanan Wajib"},
			{row.VoluntaryAdded, SavingsVoluntary, TransactionDeposit, "Setoran Simpanan Sukarela"},
			{row.VoluntaryWithdraw, SavingsVoluntary, TransactionReduction, "Pengurangan Simpanan Sukarela"},
			{row.VoluntaryAdded2, SavingsVoluntary2, TransactionDeposit, "Setoran Simpanan Sukarela 2"},
		}
		for order, component := range components {
			if component.value == nil || *component.value == 0 {
				continue
			}
			amount, err := exactRat(*component.value)
			if err != nil {
				return nil, fmt.Errorf("convert savings mutation amount: %w", err)
			}
			mutations = append(mutations, SavingsMutation{
				SavingsTransactionID: row.ID,
				SavingsType:          component.savingsType,
				TransactionType:      component.transactionType,
				Description:          component.description,
				Date:                 row.Date,
				Amount:               amount,
				componentOrder:       order + 1,
			})
		}
	}
	sort.SliceStable(mutations, func(i, j int) bool {
		if !mutations[i].Date.Equal(mutations[j].Date) {
			return mutations[i].Date.After(mutations[j].Date)
		}
		if mutations[i].SavingsTransactionID != mutations[j].SavingsTransactionID {
			return mutations[i].SavingsTransactionID > mutations[j].SavingsTransactionID
		}
		return mutations[i].componentOrder < mutations[j].componentOrder
	})
	return mutations, nil
}

func sumSavings(rows []domain.SavingsTransaction, value func(domain.SavingsTransaction) *float64) (*big.Rat, error) {
	amounts := make([]*float64, 0, len(rows))
	for _, row := range rows {
		amounts = append(amounts, value(row))
	}
	return sumFinancial(amounts...)
}
