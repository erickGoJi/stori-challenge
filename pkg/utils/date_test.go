package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWhenParseDateFlexibleIsCalledThenReturnsExpectetOutput(t *testing.T) {
	// Arrange
	testCases := []struct {
		desc    string
		dateStr string
		dateExp *time.Time
		wantErr bool
		errMsg  string
	}{
		{
			desc:    "with empty string",
			dateStr: "",
			wantErr: true,
			errMsg:  "empty date string",
		},
		{
			desc:    "with invalid date format",
			dateStr: "2023.15.07",
			wantErr: true,
			errMsg:  `error parsing date "2023.15.07": parsing time "2023.15.07": month out of range`,
		},
		{
			desc: "with valid date format",
			dateExp: func() *time.Time {
				t, _ := time.Parse("01/02/2006", "07/15/2023")
				return &t
			}(),
			dateStr: "07/15/2023",
			wantErr: false,
			errMsg:  "",
		},
		{
			desc: "with a date format without leading zeros",
			dateExp: func() *time.Time {
				t, _ := time.Parse("01/02/2006", "07/05/0000")
				return &t
			}(),
			dateStr: "7/5",
			wantErr: false,
			errMsg:  "",
		},
		{
			desc: "with a date format without leading zeros and year",
			dateExp: func() *time.Time {
				t, _ := time.Parse("01/02/2006", "05/07/2023")
				return &t
			}(),
			dateStr: "7/5/2023",
			wantErr: false,
			errMsg:  "",
		},
		{
			desc: "with a date format with dashes",
			dateExp: func() *time.Time {
				t, _ := time.Parse("01/02/2006", "07/15/2023")
				return &t
			}(),
			dateStr: "2023-07-15",
			wantErr: false,
			errMsg:  "",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Act
			got, err := ParseDateFlexible(tC.dateStr)
			// Assert
			if tC.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tC.errMsg, err.Error())
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tC.dateExp.Format("01/02/2006"), got.Format("01/02/2006"))
			}
		})
	}
}
