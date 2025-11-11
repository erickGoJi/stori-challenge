package service

import (
	"time"

	"go.uber.org/zap"

	"github.com/erickGoJi/stori-challenge/internal/domain"
)

// Process transactions and generate an account summary
// Input:
// log: Logger instance for logging
// txs: Slice of transactions to process
// Output:
// domain.AccountSummary: Summary of the account based on the transactions
func ProcessTransactions(log *zap.SugaredLogger, txs []domain.Transaction) domain.AccountSummary {
	monthly := make(map[time.Month][]domain.Transaction)
	var total float64

	for _, tx := range txs {
		total += tx.Amount
		monthKey := tx.Date.Month()
		monthly[monthKey] = append(monthly[monthKey], tx)
	}

	var summary domain.AccountSummary
	summary.TotalBalance = total

	for month, list := range monthly {
		var credits, debits []float64
		for _, tx := range list {
			if tx.IsCredit() {
				credits = append(credits, tx.Amount)
			} else if tx.IsDebit() {
				debits = append(debits, tx.Amount)
			}
		}

		summary.MonthlyData = append(summary.MonthlyData, domain.MonthlySummary{
			MontName:         month.String(),
			TransactionCount: len(list),
			AvgCredit:        avg(credits),
			AvgDebit:         avg(debits),
		})
	}

	log.Infof("Processed %d transactions into account summary", len(txs))

	return summary
}

func avg(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, n := range values {
		sum += n
	}
	return sum / float64(len(values))
}
