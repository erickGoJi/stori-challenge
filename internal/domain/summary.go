package domain

type MonthlySummary struct {
	MontName         string
	TransactionCount int
	AvgCredit        float64
	AvgDebit         float64
}

type AccountSummary struct {
	TotalBalance float64
	MonthlyData  []MonthlySummary
}
