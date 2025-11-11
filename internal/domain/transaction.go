package domain

import "time"

type Transaction struct {
	Date   time.Time
	Amount float64
}

func (t Transaction) IsCredit() bool {
	return t.Amount > 0
}

func (t Transaction) IsDebit() bool {
	return t.Amount < 0
}
