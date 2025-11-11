package csvreader

import (
	"encoding/csv"
	"io"
	"os"
	"strconv"

	"go.uber.org/zap"

	"github.com/erickGoJi/stori-challenge/internal/domain"
	errors "github.com/erickGoJi/stori-challenge/internal/domain/errors"
	utils "github.com/erickGoJi/stori-challenge/pkg/utils"
)

const (
	rowID = iota
	rowDate
	rowTransaction
)

// ICSVReader interface defines methods for reading CSV files
type ICSVReader interface {
	ReadTransactions(filePath string) ([]domain.Transaction, error)
	ParseReader(r io.Reader) ([]domain.Transaction, error)
}

// CSVReader struct represents a CSV file reader
type CSVReader struct {
	Logger *zap.SugaredLogger
}

// Reads transactions from a CSV file
// Input:
// log: Logger instance for logging
// filePath: Path to the CSV file
// Output:
// []domain.Transaction: Slice of transactions read from the file
// error: Error if reading fails
func (csv CSVReader) ReadTransactions(filePath string) ([]domain.Transaction, error) {
	f, err := os.Open(filePath)
	if err != nil {
		csv.Logger.Errorf("Failed to open file: %v", err)
		return nil, err
	}
	defer f.Close()

	return csv.parseCSV(f)
}

// Parses transactions from an io.ParseReader
// Input:
// log: Logger instance for logging
// r: io.Reader instance to read CSV data from
// Output:
// []domain.Transaction: Slice of transactions read from the reader
// error: Error if reading fails
func (csv CSVReader) ParseReader(r io.Reader) ([]domain.Transaction, error) {
	return csv.parseCSV(r)
}

// Internal method to parse CSV data from an io.Reader
// Input:
// r: io.Reader instance to read CSV data from
// Output:
// []domain.Transaction: Slice of transactions read from the reader
// error: Error if reading fails
func (c CSVReader) parseCSV(r io.Reader) ([]domain.Transaction, error) {
	reader := csv.NewReader(r)
	rows, err := reader.ReadAll()
	if err != nil {
		c.Logger.Errorf("Failed to read CSV data: %v", err)
		return nil, err
	}

	var txs []domain.Transaction
	for i := 1; i < len(rows); i++ {
		row := rows[i]

		// Check if row has enough columns
		if len(row) < 3 {
			c.Logger.Warnf("Skipping row %d: insufficient columns", i)
			continue
		}

		// Parse date with error handling
		date, err := utils.ParseDateFlexible(row[rowDate])
		if err != nil {
			c.Logger.Warnf("Skipping row %d: failed to parse date: %v", i, err)
			continue
		}

		// Parse amount with error handling
		amount, err := strconv.ParseFloat(row[rowTransaction], 64)
		if err != nil {
			c.Logger.Warnf("Skipping row %d: failed to parse amount: %v", i, err)
			continue
		}

		txs = append(txs, domain.Transaction{Date: *date, Amount: amount})
	}

	if len(txs) == 0 {
		c.Logger.Errorf("No transactions found in the file")
		return nil, errors.ErrNoTransactions
	}

	c.Logger.Infof("Read %d transactions from file", len(txs))

	return txs, nil
}
