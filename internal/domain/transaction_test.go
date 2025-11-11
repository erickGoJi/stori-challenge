package domain

import (
	"testing"

	"github.com/go-playground/assert/v2"
)

func TestWhenIsCreditCalledThenReturnsExpectedBehavior(t *testing.T) {
	// Arrange
	testCases := []struct {
		desc        string
		want        bool
		transaction Transaction
	}{
		{
			desc: "should return true for positive amount",
			want: true,
			transaction: Transaction{
				Amount: 100.0,
			},
		},
		{
			desc: "should return false for negative amount",
			want: false,
			transaction: Transaction{
				Amount: -50.0,
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			got := tC.transaction.IsCredit()
			// Assert
			assert.Equal(t, tC.want, got)
		})
	}
}

func TestWhenIsDebitIsCalledThenReturnsExpectedBehavior(t *testing.T) {
	// Arrange
	testCases := []struct {
		desc string
		want bool
		Transaction
	}{
		{
			desc: "should return true for negative amount",
			want: true,
			Transaction: Transaction{
				Amount: -100.0,
			},
		},
		{
			desc: "should return false for positive amount",
			want: false,
			Transaction: Transaction{
				Amount: 100.0,
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			got := tC.Transaction.IsDebit()
			// Assert
			assert.Equal(t, tC.want, got)
		})
	}
}
