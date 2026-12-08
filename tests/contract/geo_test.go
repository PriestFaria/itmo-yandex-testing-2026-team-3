package contract

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/delivery"
	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/geo"
	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/tariff"
)

var _ delivery.GeoService = (*geo.HTTP)(nil)
var _ delivery.GeoService = (*geo.Static)(nil)

func TestC1GeoRequest(t *testing.T) {
	address := "Москва, улица \"Тестовая\", 1"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.RequestURI() != "/zone?version=1" {
			t.Errorf("URL = %s", r.URL)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if !reflect.DeepEqual(body, map[string]any{"address": address}) {
			t.Errorf("body = %#v", body)
		}
		io.WriteString(w, `{"delivery_zone":"LOCAL"}`)
	}))
	defer server.Close()
	adapter, err := geo.NewHTTP(server.URL+"/zone?version=1", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.LookupZone(context.Background(), address); err != nil {
		t.Fatal(err)
	}
}

func TestC2GeoResponse(t *testing.T) {
	for _, zone := range []tariff.Zone{tariff.Local, tariff.Regional, tariff.Remote} {
		t.Run(string(zone), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]tariff.Zone{"delivery_zone": zone})
			}))
			defer server.Close()
			adapter, err := geo.NewHTTP(server.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := adapter.LookupZone(context.Background(), "X")
			if err != nil || got != zone {
				t.Fatalf("zone = %q, err = %v", got, err)
			}
		})
	}
}

func TestGeoRejectsInvalidResponse(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"server_error", 500, `{"delivery_zone":"LOCAL"}`},
		{"created", 201, `{"delivery_zone":"LOCAL"}`},
		{"empty", 200, ""}, {"malformed", 200, "{"},
		{"missing_zone", 200, `{}`}, {"null", 200, `null`},
		{"unknown_zone", 200, `{"delivery_zone":"OTHER"}`},
		{"lowercase", 200, `{"delivery_zone":"local"}`},
		{"wrong_type", 200, `{"delivery_zone":1}`},
		{"trailing_json", 200, `{"delivery_zone":"LOCAL"}{}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); io.WriteString(w, tc.body) }))
			defer server.Close()
			adapter, err := geo.NewHTTP(server.URL, server.Client())
			if err != nil {
				t.Fatal(err)
			}
			if zone, err := adapter.LookupZone(context.Background(), "X"); err == nil || zone != "" {
				t.Fatalf("zone = %q, err = %v", zone, err)
			}
		})
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGeoNetworkError(t *testing.T) {
	want := errors.New("connection failed")
	client := &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) { return nil, want })}
	adapter, err := geo.NewHTTP("https://geo.example/zone", client)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adapter.LookupZone(context.Background(), "X"); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
}

func TestGeoContext(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)
	adapter, err := geo.NewHTTP(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := adapter.LookupZone(ctx, "X"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}

func TestGeoEndpoint(t *testing.T) {
	for _, endpoint := range []string{"", "/zone", "ftp://geo.example", "http://", "://invalid"} {
		t.Run(endpoint, func(t *testing.T) {
			if _, err := geo.NewHTTP(endpoint, nil); err == nil {
				t.Fatal("expected invalid endpoint error")
			}
		})
	}
}

func TestStaticGeo(t *testing.T) {
	zones := map[string]tariff.Zone{"X": tariff.Local, "Y": tariff.Regional, "Z": tariff.Remote, "bad": "OTHER"}
	adapter := geo.NewStatic(zones)
	zones["X"] = tariff.Remote
	for address, want := range map[string]tariff.Zone{"X": tariff.Local, "Y": tariff.Regional, "Z": tariff.Remote} {
		got, err := adapter.LookupZone(context.Background(), address)
		if err != nil || got != want {
			t.Errorf("%q: zone = %q, err = %v", address, got, err)
		}
	}
	for _, address := range []string{"missing", " X", "x", "bad"} {
		if _, err := adapter.LookupZone(context.Background(), address); err == nil {
			t.Errorf("%q: expected error", address)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := adapter.LookupZone(ctx, "X"); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
	if _, err := geo.NewStatic(nil).LookupZone(context.Background(), "X"); err == nil {
		t.Error("nil map: expected error")
	}
}

func TestOpenStatic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "geo.json")
	if _, err := geo.OpenStatic(path); err == nil {
		t.Fatal("missing file: expected error")
	}
	for _, body := range []string{`{`, `null`, `[]`, `{"X":"OTHER"}`, `{"X":1}`, `{"X":"LOCAL"}{}`} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := geo.OpenStatic(path); err == nil {
			t.Errorf("%s: expected error", body)
		}
	}
	if err := os.WriteFile(path, []byte(`{"X":"LOCAL","Y":"REGIONAL","Z":"REMOTE"}`), 0600); err != nil {
		t.Fatal(err)
	}
	adapter, err := geo.OpenStatic(path)
	if err != nil {
		t.Fatal(err)
	}
	for address, want := range map[string]tariff.Zone{"X": tariff.Local, "Y": tariff.Regional, "Z": tariff.Remote} {
		got, err := adapter.LookupZone(context.Background(), address)
		if err != nil || got != want {
			t.Errorf("%q: zone = %q, err = %v", address, got, err)
		}
	}
}

func TestGeoClientTimeout(t *testing.T) {
	for _, tc := range []struct {
		name    string
		client  *http.Client
		timeout time.Duration
	}{
		{"default", nil, 3 * time.Second},
		{"provided", &http.Client{Timeout: 50 * time.Millisecond}, 50 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			release := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.Copy(io.Discard, r.Body)
				<-release
			}))
			defer server.Close()
			defer close(release)
			adapter, err := geo.NewHTTP(server.URL, tc.client)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			start := time.Now()
			_, err = adapter.LookupZone(ctx, "X")
			elapsed := time.Since(start)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("err = %v", err)
			}
			if elapsed < tc.timeout || elapsed > tc.timeout+2*time.Second {
				t.Fatalf("elapsed = %v, timeout = %v", elapsed, tc.timeout)
			}
		})
	}
}
