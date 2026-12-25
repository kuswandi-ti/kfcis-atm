package service

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type memberReaderFunc func(context.Context, string) (domain.Member, error)

func (f memberReaderFunc) MemberByNIK(ctx context.Context, nik string) (domain.Member, error) {
	return f(ctx, nik)
}

type savingsReaderFunc func(context.Context, string) ([]domain.SavingsTransaction, error)

func (f savingsReaderFunc) TransactionsByNIK(ctx context.Context, nik string) ([]domain.SavingsTransaction, error) {
	return f(ctx, nik)
}

func TestValidateMemberStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int16
		want   error
	}{
		{name: "active", status: MemberStatusActive},
		{name: "inactive", status: MemberStatusInactive, want: ErrInactiveMember},
		{name: "unknown", status: 3, want: ErrUnknownMemberStatus},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ValidateMemberStatus(test.status); !errors.Is(got, test.want) {
				t.Fatalf("ValidateMemberStatus(%d) = %v, want %v", test.status, got, test.want)
			}
		})
	}
}

func TestSavingsSummaryByNIKUsesAllRowsAndExactAmounts(t *testing.T) {
	posted := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	memberRepo := memberReaderFunc(func(_ context.Context, nik string) (domain.Member, error) {
		if nik != "M-1" {
			t.Fatalf("member NIK = %q, want M-1", nik)
		}
		return domain.Member{NIK: nik, Status: MemberStatusActive}, nil
	})
	savingsRepo := savingsReaderFunc(func(_ context.Context, nik string) ([]domain.SavingsTransaction, error) {
		if nik != "M-1" {
			t.Fatalf("savings NIK = %q, want M-1", nik)
		}
		return []domain.SavingsTransaction{
			{ID: 1, Date: posted, PrincipalAdded: float64Pointer(100), RequiredAdded: float64Pointer(40), VoluntaryAdded: float64Pointer(30), VoluntaryAdded2: float64Pointer(20), PrincipalWithdraw: float64Pointer(10), RequiredWithdraw: float64Pointer(5), VoluntaryWithdraw: float64Pointer(2)},
			// This unposted row is intentionally included by the summary query contract.
			{ID: 2, Date: posted.AddDate(0, 0, 1), PrincipalAdded: float64Pointer(7), RequiredAdded: float64Pointer(3), VoluntaryAdded: float64Pointer(4), VoluntaryAdded2: float64Pointer(6)},
		}, nil
	})

	got, err := NewSavingsService(memberRepo, savingsRepo).SummaryByNIK(context.Background(), "M-1")
	if err != nil {
		t.Fatalf("SummaryByNIK() error = %v", err)
	}
	assertRat(t, got.Principal, "97")
	assertRat(t, got.Required, "38")
	assertRat(t, got.Voluntary, "32")
	assertRat(t, got.Voluntary2, "26")
	assertRat(t, got.TotalSavings, "193")
}

func TestSavingsSummaryByNIKPreservesSQLSumNullSemantics(t *testing.T) {
	service := NewSavingsService(
		memberReaderFunc(func(context.Context, string) (domain.Member, error) {
			return domain.Member{NIK: "M-1", Status: MemberStatusActive}, nil
		}),
		savingsReaderFunc(func(context.Context, string) ([]domain.SavingsTransaction, error) {
			return []domain.SavingsTransaction{{ID: 1, VoluntaryAdded2: float64Pointer(5)}}, nil
		}),
	)

	got, err := service.SummaryByNIK(context.Background(), "M-1")
	if err != nil {
		t.Fatalf("SummaryByNIK() error = %v", err)
	}
	if got.Principal != nil || got.Required != nil || got.Voluntary != nil || got.TotalSavings != nil {
		t.Fatalf("summary = %#v, want NULL component/total propagation", got)
	}
	assertRat(t, got.Voluntary2, "5")
}

func TestSavingsSummaryByNIKReturnsMemberAndRepositoryErrors(t *testing.T) {
	repositoryFailure := errors.New("repository failure")
	memberService := NewSavingsService(
		memberReaderFunc(func(context.Context, string) (domain.Member, error) { return domain.Member{}, repositoryFailure }),
		savingsReaderFunc(func(context.Context, string) ([]domain.SavingsTransaction, error) {
			t.Fatal("savings repository called after member error")
			return nil, nil
		}),
	)
	if _, err := memberService.SummaryByNIK(context.Background(), "M-1"); !errors.Is(err, repositoryFailure) {
		t.Fatalf("SummaryByNIK() error = %v, want wrapped repository error", err)
	}

	savingsService := NewSavingsService(
		memberReaderFunc(func(context.Context, string) (domain.Member, error) {
			return domain.Member{Status: MemberStatusActive}, nil
		}),
		savingsReaderFunc(func(context.Context, string) ([]domain.SavingsTransaction, error) { return nil, repositoryFailure }),
	)
	if _, err := savingsService.SummaryByNIK(context.Background(), "M-1"); !errors.Is(err, repositoryFailure) {
		t.Fatalf("SummaryByNIK() error = %v, want wrapped repository error", err)
	}

	if _, err := NewSavingsService(
		memberReaderFunc(func(context.Context, string) (domain.Member, error) {
			return domain.Member{Status: MemberStatusActive}, nil
		}),
		savingsReaderFunc(func(context.Context, string) ([]domain.SavingsTransaction, error) { return nil, nil }),
	).SummaryByNIK(context.Background(), "M-1"); !errors.Is(err, ErrSavingsTransactions) {
		t.Fatalf("empty SummaryByNIK() error = %v, want no-transactions error", err)
	}
}

func TestSavingsSummaryByNIKRejectsInactiveBeforeSavingsRead(t *testing.T) {
	service := NewSavingsService(
		memberReaderFunc(func(context.Context, string) (domain.Member, error) {
			return domain.Member{Status: MemberStatusInactive}, nil
		}),
		savingsReaderFunc(func(context.Context, string) ([]domain.SavingsTransaction, error) {
			t.Fatal("savings repository called for inactive member")
			return nil, nil
		}),
	)
	if _, err := service.SummaryByNIK(context.Background(), "M-1"); !errors.Is(err, ErrInactiveMember) {
		t.Fatalf("SummaryByNIK() error = %v, want inactive error", err)
	}
}

func TestSavingsMutationsByPeriodMapsNonzeroComponentsAndSorts(t *testing.T) {
	date := time.Date(2026, time.March, 10, 9, 0, 0, 0, time.UTC)
	service := NewSavingsService(nil, savingsReaderFunc(func(context.Context, string) ([]domain.SavingsTransaction, error) {
		return []domain.SavingsTransaction{
			{ID: 1, Year: int32Pointer(2026), Month: int32Pointer(3), Date: date, PrincipalAdded: float64Pointer(10), PrincipalWithdraw: float64Pointer(-2), RequiredAdded: float64Pointer(0), VoluntaryAdded2: float64Pointer(5)},
			{ID: 2, Year: int32Pointer(2026), Month: int32Pointer(3), Date: date.Add(time.Hour), VoluntaryAdded: float64Pointer(7)},
			{ID: 3, Year: int32Pointer(2026), Month: int32Pointer(2), Date: date.AddDate(0, -1, 0), PrincipalAdded: float64Pointer(9)},
		}, nil
	}))

	got, err := service.MutationsByPeriod(context.Background(), "M-1", 2026, 3)
	if err != nil {
		t.Fatalf("MutationsByPeriod() error = %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("len(MutationsByPeriod()) = %d, want 4", len(got))
	}
	if got[0].SavingsTransactionID != 2 || got[1].SavingsTransactionID != 1 || got[1].componentOrder != 1 || got[2].componentOrder != 2 || got[3].SavingsType != SavingsVoluntary2 {
		t.Fatalf("mutation order/mapping = %#v", got)
	}
	assertRat(t, got[2].Amount, "-2")
}

func TestSavingsMutationsByPeriodRejectsInvalidInputAndPropagatesErrors(t *testing.T) {
	repositoryFailure := errors.New("repository failure")
	service := NewSavingsService(nil, savingsReaderFunc(func(context.Context, string) ([]domain.SavingsTransaction, error) {
		return nil, repositoryFailure
	}))
	if _, err := service.MutationsByPeriod(context.Background(), " ", 2026, 3); !errors.Is(err, ErrInvalidMutationInput) {
		t.Fatalf("blank NIK error = %v, want invalid input", err)
	}
	if _, err := service.MutationsByPeriod(context.Background(), "M-1", 2026, 13); !errors.Is(err, ErrInvalidMutationInput) {
		t.Fatalf("invalid month error = %v, want invalid input", err)
	}
	if _, err := service.MutationsByPeriod(context.Background(), "M-1", 2026, 3); !errors.Is(err, repositoryFailure) {
		t.Fatalf("repository error = %v, want wrapped error", err)
	}
}

func float64Pointer(value float64) *float64 { return &value }
func int32Pointer(value int32) *int32       { return &value }

func assertRat(t *testing.T, got *big.Rat, want string) {
	t.Helper()
	if got == nil {
		t.Fatalf("amount = nil, want %s", want)
	}
	expected, ok := new(big.Rat).SetString(want)
	if !ok || got.Cmp(expected) != 0 {
		t.Fatalf("amount = %s, want %s", got.RatString(), want)
	}
}
