package rates

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"time"
)

const defaultBaseURL = "https://api.frankfurter.dev/v1"

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type Currency struct {
	Code string
	Name string
}

func NewClient() *Client {
	return &Client{
		BaseURL:    defaultBaseURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) Convert(amount float64, from, to string) (float64, error) {
	var body struct {
		Rates map[string]float64 `json:"rates"`
	}
	query := url.Values{"base": {from}, "symbols": {to}}
	if err := c.get("/latest", query, &body); err != nil {
		return 0, err
	}
	rate, ok := body.Rates[to]
	if !ok {
		return 0, fmt.Errorf("no rate returned for %s", to)
	}
	return amount * rate, nil
}

func (c *Client) Currencies() ([]Currency, error) {
	var body map[string]string
	if err := c.get("/currencies", nil, &body); err != nil {
		return nil, err
	}
	list := make([]Currency, 0, len(body))
	for code, name := range body {
		list = append(list, Currency{Code: code, Name: name})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Code < list[j].Code })
	return list, nil
}

func (c *Client) get(path string, query url.Values, out any) error {
	target := c.BaseURL + path
	if query != nil {
		target += "?" + query.Encode()
	}
	resp, err := c.HTTPClient.Get(target)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &apiErr) == nil && apiErr.Message != "" {
			return fmt.Errorf("API returned status %d: %s", resp.StatusCode, apiErr.Message)
		}
		return fmt.Errorf("API returned status %d", resp.StatusCode)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	return nil
}
