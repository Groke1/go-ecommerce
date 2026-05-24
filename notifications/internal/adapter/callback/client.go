package callback

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/adapter/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.notifications/internal/port"
)

type client struct {
	addr       string
	httpClient *http.Client
}

func New(addr string, httpClient *http.Client) *client {
	return &client{
		addr:       normalizeAddr(addr),
		httpClient: httpClient,
	}
}

func normalizeAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ""
	}
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return addr
	}

	return "http://" + addr
}

func (c *client) SendOrderStatus(
	ctx context.Context,
	notification entity.Order,
) error {
	if c.addr == "" {
		return nil
	}

	payload := port.CallbackPayload{
		UserID:  notification.UserID,
		OrderID: notification.OrderID,
		Status:  string(converter.FromOrderStatus(notification.Status)),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal callback payload: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.addr,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("create callback request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send callback request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("callback returned status: %d", resp.StatusCode)
	}

	return nil
}
