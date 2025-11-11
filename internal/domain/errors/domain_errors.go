package errors

import "errors"

// ErrNoTransactions is returned when no transactions are found in the data source.
var ErrNoTransactions = errors.New("no transactions found")
