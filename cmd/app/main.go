package main

import (
	"log"

	"go.uber.org/zap"

	"github.com/erickGoJi/stori-challenge/internal/infra/csvreader"
	"github.com/erickGoJi/stori-challenge/internal/infra/email"
	"github.com/erickGoJi/stori-challenge/internal/service"
)

var (
	Log    *zap.SugaredLogger
	Sender email.IEmailSender
	Reader csvreader.ICSVReader
)

func initializePackages() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()
	zap.ReplaceGlobals(logger)
	Log = logger.Sugar()

	Sender, err = email.LoadConfig(Log, "smtp_config.json")
	if err != nil {
		Log.Fatal(err)
	}

	Reader = csvreader.CSVReader{Logger: Log}
}

func main() {
	initializePackages()

	transactions, err := Reader.ReadTransactions("transactions.csv")
	if err != nil {
		Log.Fatal(err)
	}

	summary := service.ProcessTransactions(Log, transactions)

	if err := Sender.SendSummaryEmail(summary, "stori@test.com"); err != nil {
		Log.Fatal(err)
	}
}
