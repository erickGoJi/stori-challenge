package readermock

import (
	"io"

	"github.com/erickGoJi/stori-challenge/internal/domain"
	"github.com/stretchr/testify/mock"
)

type ReaderMock struct {
	mock.Mock
}

func (r *ReaderMock) ReadTransactions(filePath string) ([]domain.Transaction, error) {
	args := r.Called(filePath)
	return args.Get(0).([]domain.Transaction), args.Error(1)
}

func (r *ReaderMock) ParseReader(reader io.Reader) ([]domain.Transaction, error) {
	args := r.Called(reader)
	return args.Get(0).([]domain.Transaction), args.Error(1)
}
