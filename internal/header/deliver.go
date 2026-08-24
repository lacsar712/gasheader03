package header

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func PostOutbound(ctx context.Context, endpoint string, payload []byte) error {
	transport := &http.Transport{
		// DialContext threads the request ctx into connection establishment:
		// a canceled upstream ctx aborts the dial and, on an established
		// connection, the transport tears down the TCP socket so the read
		// does not drift to Client.Timeout.
		DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
	}
	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: transport,
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-gasheader-Entity", "Header")
	resp, err := client.Do(req)
	if err != nil {
		return WrapRetryable("outbound", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 500 {
		return WrapRetryable("outbound", fmt.Errorf("status %d", resp.StatusCode))
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("outbound client error: %d", resp.StatusCode)
	}
	return nil
}
