package warframe

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

const weeklyRivensURL = "https://www-static.warframe.com/repos/weeklyRivensPC.json"

type Client struct {
	http      *http.Client
	userAgent string
	url       string
}

func New(hc *http.Client, loop, contact string) *Client {
	return &Client{http: hc, userAgent: fmt.Sprintf("api.merframe.net %s (+%s)", loop, contact), url: weeklyRivensURL}
}

// WeeklyRivens returns last week's riven trades per weapon as Digital Extremes publishes them.
func (c *Client) WeeklyRivens(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the weekly riven trades answered %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading the weekly riven trades: %w", err)
	}
	return string(body), nil
}
