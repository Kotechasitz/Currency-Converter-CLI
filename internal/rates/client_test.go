package rates

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := NewClient()
	c.BaseURL = srv.URL
	return c
}

func TestConvertSuccess(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/latest" {
			t.Errorf("path = %q, want /latest", r.URL.Path)
		}
		if got := r.URL.Query().Get("base"); got != "USD" {
			t.Errorf("base = %q, want USD", got)
		}
		if got := r.URL.Query().Get("symbols"); got != "THB" {
			t.Errorf("symbols = %q, want THB", got)
		}
		fmt.Fprint(w, `{"amount":1.0,"base":"USD","date":"2026-12-11","rates":{"THB":33.96}}`)
	})

	got, err := c.Convert(100, "USD", "THB")
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}
	if math.Abs(got-3396) > 1e-9 {
		t.Errorf("Convert(100, USD, THB) = %v, want 3396", got)
	}
}

func TestConvertNon200(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	_, err := c.Convert(1, "USD", "THB")
	if err == nil {
		t.Fatal("Convert() error = nil, want error for status 500")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %q, want it to contain 500", err)
	}
}

func TestConvertMalformedJSON(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"rates": {"THB": `)
	})

	_, err := c.Convert(1, "USD", "THB")
	if err == nil {
		t.Fatal("Convert() error = nil, want parse error")
	}
	if !strings.Contains(err.Error(), "parse response") {
		t.Errorf("error = %q, want it to mention parse response", err)
	}
}

func TestConvertUnknownCurrency(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"not found"}`)
	})

	_, err := c.Convert(1, "USD", "XXX")
	if err == nil {
		t.Fatal("Convert() error = nil, want error for unknown currency")
	}
	if !strings.Contains(err.Error(), "404") || !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %q, want it to contain 404 and not found", err)
	}
}

func TestConvertMissingRate(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"amount":1.0,"base":"USD","date":"2026-12-11","rates":{}}`)
	})

	if _, err := c.Convert(1, "USD", "THB"); err == nil {
		t.Fatal("Convert() error = nil, want error when rate is missing")
	}
}

func TestCurrencies(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/currencies" {
			t.Errorf("path = %q, want /currencies", r.URL.Path)
		}
		fmt.Fprint(w, `{"USD":"United States Dollar","THB":"Thai Baht","EUR":"Euro"}`)
	})

	list, err := c.Currencies()
	if err != nil {
		t.Fatalf("Currencies() error = %v", err)
	}
	want := []Currency{
		{Code: "EUR", Name: "Euro"},
		{Code: "THB", Name: "Thai Baht"},
		{Code: "USD", Name: "United States Dollar"},
	}
	if len(list) != len(want) {
		t.Fatalf("len = %d, want %d", len(list), len(want))
	}
	for i := range want {
		if list[i] != want[i] {
			t.Errorf("list[%d] = %+v, want %+v", i, list[i], want[i])
		}
	}
}
