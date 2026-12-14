package cmd

import "testing"

func TestParseAmount(t *testing.T) {
	valid := map[string]float64{"100": 100, "0.5": 0.5}
	for in, want := range valid {
		got, err := parseAmount(in)
		if err != nil || got != want {
			t.Errorf("parseAmount(%q) = %v, %v; want %v, nil", in, got, err, want)
		}
	}

	for _, in := range []string{"abc", "-5", "0", "NaN", "Inf", ""} {
		if _, err := parseAmount(in); err == nil {
			t.Errorf("parseAmount(%q) error = nil, want error", in)
		}
	}
}

func TestParseCode(t *testing.T) {
	got, err := parseCode("usd")
	if err != nil || got != "USD" {
		t.Errorf("parseCode(usd) = %q, %v; want USD, nil", got, err)
	}

	for _, in := range []string{"US", "USDX", "U5D", ""} {
		if _, err := parseCode(in); err == nil {
			t.Errorf("parseCode(%q) error = nil, want error", in)
		}
	}
}
