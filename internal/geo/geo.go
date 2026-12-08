package geo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/tariff"
)

type HTTP struct {
	endpoint string
	client   *http.Client
}

func NewHTTP(endpoint string, client *http.Client) (*HTTP, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("geo endpoint: %w", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return nil, fmt.Errorf("geo: invalid HTTP endpoint %q", endpoint)
	}
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	return &HTTP{endpoint: endpoint, client: client}, nil
}

func (g *HTTP) LookupZone(ctx context.Context, address string) (tariff.Zone, error) {
	body, err := json.Marshal(struct {
		Address string `json:"address"`
	}{Address: address})
	if err != nil {
		return "", fmt.Errorf("geo request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("geo request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := g.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("geo lookup: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("geo: HTTP status %d", response.StatusCode)
	}
	var result struct {
		Zone tariff.Zone `json:"delivery_zone"`
	}
	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(&result); err != nil {
		return "", fmt.Errorf("geo response: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return "", fmt.Errorf("geo: expected a single JSON response")
	}
	if !result.Zone.Valid() {
		return "", fmt.Errorf("geo: invalid zone %q", result.Zone)
	}
	return result.Zone, nil
}

type Static struct{ zones map[string]tariff.Zone }

func NewStatic(zones map[string]tariff.Zone) *Static { return &Static{zones: maps.Clone(zones)} }

func OpenStatic(path string) (*Static, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("geo fixture: %w", err)
	}
	var zones map[string]tariff.Zone
	if err := json.Unmarshal(data, &zones); err != nil {
		return nil, fmt.Errorf("geo fixture: %w", err)
	}
	if zones == nil {
		return nil, fmt.Errorf("geo: expected a JSON object")
	}
	for address, zone := range zones {
		if !zone.Valid() {
			return nil, fmt.Errorf("geo: invalid zone %q for address %q", zone, address)
		}
	}
	return NewStatic(zones), nil
}

func (g *Static) LookupZone(ctx context.Context, address string) (tariff.Zone, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	zone, found := g.zones[address]
	if !found {
		return "", fmt.Errorf("geo: address %q not found", address)
	}
	if !zone.Valid() {
		return "", fmt.Errorf("geo: invalid zone %q for address %q", zone, address)
	}
	return zone, nil
}
