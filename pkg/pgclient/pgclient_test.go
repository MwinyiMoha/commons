package pgclient

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseID(t *testing.T) {
	client := &Client{}

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "Valid UUID string",
			input:   "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			wantErr: false,
		},
		{
			name:    "Invalid UUID string format",
			input:   "not-a-uuid",
			wantErr: true,
		},
		{
			name:    "Empty input",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := client.ParseID(tt.input)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.True(t, got.Valid, "UUID status should be marked valid for correct inputs")
			}
		})
	}
}

func TestExecTransaction_CommitSuccess(t *testing.T) {
	// Initialize the mock pgx pool
	mock, err := pgxmock.NewPool()
	// require is used here because if the mock pool fails to setup,
	// continuing the test execution is entirely pointless.
	require.NoError(t, err, "failed to create mock pool")
	defer mock.Close()

	// Intercept and assert standard SQL lifecycle expectations
	mock.ExpectBegin()
	mock.ExpectCommit()

	client := &Client{pool: mock, timeout: 2 * time.Second}

	err = client.ExecTransaction(context.Background(), func(tx pgx.Tx) error {
		return nil
	})

	assert.NoError(t, err)

	// Ensure all pgxmock expectations were met cleanly
	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestExecTransaction_RollbackOnError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err, "failed to create mock pool")
	defer mock.Close()

	mock.ExpectBegin()
	mock.ExpectRollback()

	client := &Client{pool: mock, timeout: 2 * time.Second}
	expectedErr := errors.New("something went wrong inside transactional logic")

	err = client.ExecTransaction(context.Background(), func(tx pgx.Tx) error {
		return expectedErr
	})

	assert.ErrorIs(t, err, expectedErr)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}
