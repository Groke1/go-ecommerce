package outbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

var errDB = errors.New("db error")

func TestOutboxRepository_SendMessage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		idempotencyKey string
		kind           Kind
		message        []byte
		setupMocks     mocksSetupFunc
		expectedErr    error
	}{
		{
			name:           "success",
			idempotencyKey: "505_2",
			kind:           KindNotification,
			message:        []byte(`{"order_id":505}`),
			setupMocks: func(deps testDeps) {
				expectSendOutboxMessage(
					deps.dbMock,
					"505_2",
					KindNotification,
					[]byte(`{"order_id":505}`),
					nil,
				)
			},
			expectedErr: nil,
		},
		{
			name:           "db error",
			idempotencyKey: "505_2",
			kind:           KindNotification,
			message:        []byte(`{"order_id":505}`),
			setupMocks: func(deps testDeps) {
				expectSendOutboxMessage(
					deps.dbMock,
					"505_2",
					KindNotification,
					[]byte(`{"order_id":505}`),
					errDB,
				)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.SendMessage(
				context.Background(),
				tc.idempotencyKey,
				tc.kind,
				tc.message,
			)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestOutboxRepository_GetMessages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		batchSize     int
		ttl           time.Duration
		setupMocks    mocksSetupFunc
		expectedItems []Data
		expectedErr   error
	}{
		{
			name:      "success",
			batchSize: 10,
			ttl:       time.Minute,
			setupMocks: func(deps testDeps) {
				expectGetOutboxMessages(
					deps.dbMock,
					10,
					time.Minute,
					[]Data{
						{
							IdempotencyKey: "505_2",
							Data:           []byte(`{"order_id":505}`),
							Kind:           KindNotification,
						},
						{
							IdempotencyKey: "506_2",
							Data:           []byte(`{"order_id":506}`),
							Kind:           KindNotification,
						},
					},
					nil,
				)
			},
			expectedItems: []Data{
				{
					IdempotencyKey: "505_2",
					Data:           []byte(`{"order_id":505}`),
					Kind:           KindNotification,
				},
				{
					IdempotencyKey: "506_2",
					Data:           []byte(`{"order_id":506}`),
					Kind:           KindNotification,
				},
			},
			expectedErr: nil,
		},
		{
			name:      "db error",
			batchSize: 10,
			ttl:       time.Minute,
			setupMocks: func(deps testDeps) {
				expectGetOutboxMessages(
					deps.dbMock,
					10,
					time.Minute,
					nil,
					errDB,
				)
			},
			expectedItems: nil,
			expectedErr:   errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			items, err := deps.repo.GetMessages(
				context.Background(),
				tc.batchSize,
				tc.ttl,
			)

			checkError(t, err, tc.expectedErr)

			if tc.expectedErr != nil {
				require.Nil(t, items)
				return
			}

			require.Equal(t, tc.expectedItems, items)
		})
	}
}

func TestOutboxRepository_MarkAsProcessed(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		idempotencyKeys []string
		setupMocks      mocksSetupFunc
		expectedErr     error
	}{
		{
			name:            "success",
			idempotencyKeys: []string{"505_2", "506_2"},
			setupMocks: func(deps testDeps) {
				expectMarkOutboxMessagesAsProcessed(
					deps.dbMock,
					[]string{"505_2", "506_2"},
					nil,
				)
			},
			expectedErr: nil,
		},
		{
			name:            "db error",
			idempotencyKeys: []string{"505_2", "506_2"},
			setupMocks: func(deps testDeps) {
				expectMarkOutboxMessagesAsProcessed(
					deps.dbMock,
					[]string{"505_2", "506_2"},
					errDB,
				)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.MarkAsProcessed(context.Background(), tc.idempotencyKeys)

			checkError(t, err, tc.expectedErr)
		})
	}
}

func TestOutboxRepository_MarkAsRetryable(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		idempotencyKeys []string
		setupMocks      mocksSetupFunc
		expectedErr     error
	}{
		{
			name:            "success",
			idempotencyKeys: []string{"505_2", "506_2"},
			setupMocks: func(deps testDeps) {
				expectMarkOutboxMessagesAsRetryable(
					deps.dbMock,
					[]string{"505_2", "506_2"},
					nil,
				)
			},
			expectedErr: nil,
		},
		{
			name:            "db error",
			idempotencyKeys: []string{"505_2", "506_2"},
			setupMocks: func(deps testDeps) {
				expectMarkOutboxMessagesAsRetryable(
					deps.dbMock,
					[]string{"505_2", "506_2"},
					errDB,
				)
			},
			expectedErr: errDB,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deps := newTestDeps(t)
			tc.setupMocks(deps)

			err := deps.repo.MarkAsRetryable(context.Background(), tc.idempotencyKeys)

			checkError(t, err, tc.expectedErr)
		})
	}
}

type mocksSetupFunc func(deps testDeps)

type testDeps struct {
	dbMock pgxmock.PgxPoolIface
	repo   *outboxRepository
}

func newTestDeps(t *testing.T) testDeps {
	t.Helper()

	dbMock, err := pgxmock.NewPool()
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, dbMock.ExpectationsWereMet())
		dbMock.Close()
	})

	return testDeps{
		dbMock: dbMock,
		repo:   NewOutbox(dbMock),
	}
}

func expectSendOutboxMessage(
	dbMock pgxmock.PgxPoolIface,
	idempotencyKey string,
	kind Kind,
	message []byte,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(idempotencyKey, message, int32(kind))
}

func expectGetOutboxMessages(
	dbMock pgxmock.PgxPoolIface,
	batchSize int,
	ttl time.Duration,
	items []Data,
	err error,
) {
	query := dbMock.ExpectQuery(".*").
		WithArgs(pgtype.Interval{
			Microseconds: ttl.Microseconds(),
			Valid:        true,
		}, int32(batchSize))

	if err != nil {
		query.WillReturnError(err)
		return
	}

	rows := pgxmock.NewRows([]string{
		"idempotency_key", "data", "kind",
	})

	for _, item := range items {
		rows.AddRow(
			item.IdempotencyKey, item.Data, int32(item.Kind),
		)
	}

	query.WillReturnRows(rows)
}

func expectMarkOutboxMessagesAsProcessed(
	dbMock pgxmock.PgxPoolIface,
	idempotencyKeys []string,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(idempotencyKeys)
}

func expectMarkOutboxMessagesAsRetryable(
	dbMock pgxmock.PgxPoolIface,
	idempotencyKeys []string,
	err error,
) {
	expectExec(dbMock, err).
		WithArgs(idempotencyKeys)
}

func expectExec(
	dbMock pgxmock.PgxPoolIface,
	err error,
) *pgxmock.ExpectedExec {
	exec := dbMock.ExpectExec(".*")

	if err != nil {
		exec.WillReturnError(err)
		return exec
	}

	exec.WillReturnResult(pgconn.NewCommandTag("INSERT 1"))
	return exec
}

func checkError(t *testing.T, actualErr error, expectedErr error) {
	t.Helper()

	if expectedErr == nil {
		require.NoError(t, actualErr)
		return
	}

	require.Error(t, actualErr)
	require.True(t, errors.Is(actualErr, expectedErr))
}
