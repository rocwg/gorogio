package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func TestParseSymbols(t *testing.T) {
	got := parseSymbols(" sz000717, SZ000333,,sz000717,sh601318 ")
	want := []string{"sz000717", "sz000333", "sh601318"}
	if len(got) != len(want) {
		t.Fatalf("symbols = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("symbols[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseQuotesOrderAndFields(t *testing.T) {
	body := `v_sz000717="51~中南股份~000717~1.77~1.87~";
v_sz000333="51~美的集团~000333~94.12~95.21~";
v_bad="broken";`
	quotes, err := parseQuotes(body, []string{"sz000333", "sz000717", "sh600000"})
	if err != nil {
		t.Fatalf("parseQuotes error = %v", err)
	}
	if len(quotes) != 2 {
		t.Fatalf("quotes len = %d, want 2", len(quotes))
	}
	if quotes[0].Name != "美的集团" || quotes[0].Price != "94.12" {
		t.Fatalf("first quote = %+v", quotes[0])
	}
	if quotes[1].Name != "中南股份" || quotes[1].Price != "1.77" {
		t.Fatalf("second quote = %+v", quotes[1])
	}
}

func TestParseQuotesChangePercent(t *testing.T) {
	fields := make([]string, 33)
	fields[0] = "51"
	fields[1] = "中南股份"
	fields[2] = "000717"
	fields[3] = "1.77"
	fields[32] = "-5.35"
	body := `v_sz000717="` + strings.Join(fields, "~") + `";`

	quotes, err := parseQuotes(body, []string{"sz000717"})
	if err != nil {
		t.Fatalf("parseQuotes error = %v", err)
	}
	if len(quotes) != 1 || !quotes[0].HasChange || quotes[0].ChangePercent != -5.35 {
		t.Fatalf("quotes = %+v, want ChangePercent=-5.35", quotes)
	}
}

func TestFormatPrice(t *testing.T) {
	tests := []struct {
		price string
		want  string
	}{
		{price: "1.77", want: "1.77"},
		{price: " 94.12 ", want: "94.12"},
		{price: "", want: "--"},
		{price: "0.00", want: "--"},
		{price: "-1.20", want: "--"},
		{price: "abc", want: "--"},
	}
	for _, tt := range tests {
		if got := formatPrice(tt.price); got != tt.want {
			t.Fatalf("formatPrice(%q) = %q, want %q", tt.price, got, tt.want)
		}
	}
}

func TestParseQuotesRejectsEmptyResponse(t *testing.T) {
	if _, err := parseQuotes("v_bad=\"broken\";", []string{"sz000717"}); err == nil {
		t.Fatal("expected error for response without quotes")
	}
}

func TestQuoteClientFetchDecodesGBK(t *testing.T) {
	body := encodeGBK(t, `v_sz000717="51~中南股份~000717~1.77~1.87~";`)
	var requestURI string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestURI = r.RequestURI
		w.Write(body)
	}))
	defer server.Close()

	client := &quoteClient{
		http:     server.Client(),
		endpoint: server.URL + "/q=",
	}
	quotes, err := client.fetch(context.Background(), []string{"sz000717"})
	if err != nil {
		t.Fatalf("fetch error = %v", err)
	}
	if requestURI != "/q=sz000717" {
		t.Fatalf("request URI = %q, want /q=sz000717", requestURI)
	}
	if len(quotes) != 1 || quotes[0].Name != "中南股份" || quotes[0].Price != "1.77" {
		t.Fatalf("quotes = %+v", quotes)
	}
}

func TestQuoteClientFetchHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	client := &quoteClient{
		http:     server.Client(),
		endpoint: server.URL + "/q=",
	}
	if _, err := client.fetch(context.Background(), []string{"sz000717"}); err == nil {
		t.Fatal("expected error for non-200 response")
	} else if !strings.Contains(err.Error(), "502") {
		t.Fatalf("error = %v, want status code", err)
	}
}

func encodeGBK(t *testing.T, value string) []byte {
	t.Helper()
	encoded, _, err := transform.Bytes(simplifiedchinese.GBK.NewEncoder(), []byte(value))
	if err != nil {
		t.Fatalf("encode GBK: %v", err)
	}
	return encoded
}
