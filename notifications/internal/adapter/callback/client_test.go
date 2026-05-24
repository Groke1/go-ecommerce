package callback

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/adapter/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
	"github.com/stretchr/testify/require"
)

func TestNormalizeAddr(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		addr     string
		expected string
	}{
		{
			name:     "empty addr",
			addr:     "",
			expected: "",
		},
		{
			name:     "spaces only",
			addr:     "   ",
			expected: "",
		},
		{
			name:     "without http and https",
			addr:     "localhost:8080",
			expected: "http://localhost:8080",
		},
		{
			name:     "http addr",
			addr:     "http://localhost:8080",
			expected: "http://localhost:8080",
		},
		{
			name:     "https addr",
			addr:     "https://localhost:8080",
			expected: "https://localhost:8080",
		},
		{
			name:     "addr with spaces",
			addr:     "  localhost:8080  ",
			expected: "http://localhost:8080",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			actual := normalizeAddr(tc.addr)

			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestClient_SendOrderStatus(t *testing.T) {
	t.Parallel()

	order := entity.Order{
		OrderID: 100,
		UserID:  42,
		Status:  entity.OrderStatusNew,
	}

	testCases := []struct {
		name        string
		order       entity.Order
		setupClient func(t *testing.T, order entity.Order) *client
		expectedErr bool
	}{
		{
			name:  "success",
			order: order,
			setupClient: func(t *testing.T, order entity.Order) *client {
				t.Helper()

				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					require.Equal(t, http.MethodPost, r.Method)
					require.Equal(t, "application/json", r.Header.Get("Content-Type"))

					var payload port.CallbackPayload
					err := json.NewDecoder(r.Body).Decode(&payload)
					require.NoError(t, err)

					require.Equal(t, port.CallbackPayload{
						UserID:  order.UserID,
						OrderID: order.OrderID,
						Status:  string(converter.FromOrderStatus(order.Status)),
					}, payload)

					w.WriteHeader(http.StatusOK)
				}))

				t.Cleanup(server.Close)

				return New(server.URL, server.Client())
			},
			expectedErr: false,
		},
		{
			name:  "empty addr",
			order: order,
			setupClient: func(t *testing.T, order entity.Order) *client {
				t.Helper()

				return New("", http.DefaultClient)
			},
			expectedErr: false,
		},
		{
			name:  "invalid url",
			order: order,
			setupClient: func(t *testing.T, order entity.Order) *client {
				t.Helper()
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				}))
				return New("invalid url", server.Client())
			},
			expectedErr: true,
		},
		{
			name:  "non 2xx response",
			order: order,
			setupClient: func(t *testing.T, order entity.Order) *client {
				t.Helper()

				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
				}))

				t.Cleanup(server.Close)

				return New(server.URL, server.Client())
			},
			expectedErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := tc.setupClient(t, tc.order)

			err := client.SendOrderStatus(context.Background(), tc.order)

			if tc.expectedErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
