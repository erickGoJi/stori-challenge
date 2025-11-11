package csvreader

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenReaderTransactionsIsCalledThenReturnsExpectedOutputs(t *testing.T) {
	// Arrange
	logger := zap.NewExample().Sugar()
	defer logger.Sync()
	csvReader := CSVReader{Logger: logger}

	testCases := []struct {
		desc                 string
		filePath             string
		expectedTransactions int
		expectError          bool
	}{
		{
			desc:                 "when file does not exist then returns an error",
			filePath:             "non_existent_file.csv",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when file is empty then returns an error",
			filePath:             "testdata/empty_file.csv",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when file has invalid format then returns an error",
			filePath:             "testdata/invalid_format.csv",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when file has valid transactions then returns transactions",
			filePath:             "testdata/valid_transactions.csv",
			expectedTransactions: 4,
			expectError:          false,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			transactions, err := csvReader.ReadTransactions(tC.filePath)

			// Assert
			if tC.expectError {
				assert.NotNil(t, err)
				assert.Nil(t, transactions)
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, transactions)
				assert.Equal(t, tC.expectedTransactions, len(transactions))
			}
		})
	}
}

func TestWhenCSVReaderReadTransactionsIsCalledThenReturnsExpectedBehaviors(t *testing.T) {
	// Arrange
	logger := zap.NewExample().Sugar()
	defer logger.Sync()
	csvReader := CSVReader{Logger: logger}

	testCases := []struct {
		desc                 string
		filePath             string
		expectedTransactions int
		expectError          bool
	}{
		{
			desc:                 "when file does not exist then returns an error",
			filePath:             "testdata/non_existent_file.csv",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when file is empty then returns an error",
			filePath:             "testdata/empty_file.csv",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when file has invalid format then returns an error",
			filePath:             "testdata/invalid_format.csv",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when file has valid transactions then returns transactions",
			filePath:             "testdata/valid_transactions.csv",
			expectedTransactions: 4,
			expectError:          false,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			transactions, err := csvReader.ReadTransactions(tC.filePath)

			// Assert
			if tC.expectError {
				assert.NotNil(t, err)
				assert.Nil(t, transactions)
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, transactions)
				assert.Equal(t, tC.expectedTransactions, len(transactions))
			}
		})
	}
}

func TestWhenCSVReaderParseReaderIsCalledThenReturnsExpectedOutput(t *testing.T) {
	// Arrange
	logger := zap.NewExample().Sugar()
	defer logger.Sync()
	csvReader := CSVReader{Logger: logger}

	testCases := []struct {
		desc                 string
		inputData            string
		expectedTransactions int
		expectError          bool
	}{
		{
			desc:                 "when input data is empty then returns an error",
			inputData:            "",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when input data has invalid format then returns an error",
			inputData:            "id,date,transaction\n1,invalid_date,invalid_amount",
			expectedTransactions: 0,
			expectError:          true,
		},
		{
			desc:                 "when input data has valid transactions then returns transactions",
			inputData:            "id,date,transaction\n1,2023-01-01,100.50\n2,2023-01-02,-50.25",
			expectedTransactions: 2,
			expectError:          false,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			reader := io.NopCloser(strings.NewReader(tC.inputData))
			transactions, err := csvReader.ParseReader(reader)

			// Assert
			if tC.expectError {
				assert.NotNil(t, err)
				assert.Nil(t, transactions)
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, transactions)
				assert.Equal(t, tC.expectedTransactions, len(transactions))
			}
		})
	}
}

func TestWhenReadTransactionsIsCalledWithInvalidFileThenReturnsError(t *testing.T) {
	// Arrange
	logger := zap.NewExample().Sugar()
	defer logger.Sync()
	csvReader := CSVReader{Logger: logger}

	testCases := []struct {
		desc     string
		filePath string
	}{
		{
			desc:     "when file does not exist",
			filePath: "testdata/non_existent_file.csv",
		},
		{
			desc:     "when file is empty",
			filePath: "testdata/empty_file.csv",
		},
		{
			desc:     "when file has invalid format",
			filePath: "testdata/invalid_format.csv",
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			transactions, err := csvReader.ReadTransactions(tC.filePath)

			// Assert
			assert.NotNil(t, err)
			assert.Nil(t, transactions)
		})
	}
}

func TestWhenReadTransactionsIsCalledWithValidFileThenReturnsTransactions(t *testing.T) {
	// Arrange
	logger := zap.NewExample().Sugar()
	defer logger.Sync()
	csvReader := CSVReader{Logger: logger}

	// Act
	transactions, err := csvReader.ReadTransactions("testdata/valid_transactions.csv")

	// Assert
	assert.Nil(t, err)
	assert.NotNil(t, transactions)
	assert.Equal(t, 4, len(transactions))
}

func TestWhenParseReaderIsCalledWithInvalidDataThenReturnsError(t *testing.T) {
	// Arrange
	logger := zap.NewExample().Sugar()
	defer logger.Sync()
	csvReader := CSVReader{Logger: logger}

	testCases := []struct {
		desc      string
		inputData string
	}{
		{
			desc:      "when input data is empty",
			inputData: "",
		},
		{
			desc:      "when input data has invalid format",
			inputData: "id,date,transaction\n1,invalid_date,invalid_amount",
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			reader := io.NopCloser(strings.NewReader(tC.inputData))
			transactions, err := csvReader.ParseReader(reader)

			// Assert
			assert.NotNil(t, err)
			assert.Nil(t, transactions)
		})
	}
}

func TestWhenParseReaderIsCalledWithValidDataThenReturnsTransactions(t *testing.T) {
	// Arrange
	logger := zap.NewExample().Sugar()
	defer logger.Sync()
	csvReader := CSVReader{Logger: logger}

	inputData := "id,date,transaction\n1,2023-01-01,100.50\n2,2023-01-02,-50.25"

	// Act
	reader := io.NopCloser(strings.NewReader(inputData))
	transactions, err := csvReader.ParseReader(reader)

	// Assert
	assert.Nil(t, err)
	assert.NotNil(t, transactions)
	assert.Equal(t, 2, len(transactions))
}
