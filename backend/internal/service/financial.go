package service

import (
	"errors"
	"math/big"
)

var errNonFiniteFinancialValue = errors.New("non-finite financial value")

func exactRat(value float64) (*big.Rat, error) {
	result := new(big.Rat)
	if result.SetFloat64(value) == nil {
		return nil, errNonFiniteFinancialValue
	}
	return result, nil
}

func nullableRat(value *float64) (*big.Rat, error) {
	if value == nil {
		return nil, nil
	}
	return exactRat(*value)
}

func sumFinancial(values ...*float64) (*big.Rat, error) {
	var sum *big.Rat
	for _, value := range values {
		if value == nil {
			continue
		}
		amount, err := exactRat(*value)
		if err != nil {
			return nil, err
		}
		if sum == nil {
			sum = amount
			continue
		}
		sum.Add(sum, amount)
	}
	return sum, nil
}

func subtractFinancial(left, right *big.Rat) *big.Rat {
	if left == nil || right == nil {
		return nil
	}
	return new(big.Rat).Sub(left, right)
}

func addFinancial(values ...*big.Rat) *big.Rat {
	result := new(big.Rat)
	for _, value := range values {
		if value == nil {
			return nil
		}
		result.Add(result, value)
	}
	return result
}

func zeroRat() *big.Rat { return new(big.Rat) }
