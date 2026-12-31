package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

const (
	defaultSymbols = "sz000717,sz000333,sh601318,sz000927"
	quoteEndpoint  = "https://qt.gtimg.cn/q="
	maxQuoteBody   = 1 << 20
)

type stockQuote struct {
	Symbol        string
	Name          string
	Price         string
	ChangePercent float64
	HasChange     bool
}

type quoteClient struct {
	http     *http.Client
	endpoint string
}

func newQuoteClient() *quoteClient {
	return &quoteClient{
		http:     &http.Client{Timeout: 5 * time.Second},
		endpoint: quoteEndpoint,
	}
}

func (c *quoteClient) fetch(ctx context.Context, symbols []string) ([]stockQuote, error) {
	if len(symbols) == 0 {
		return nil, errors.New("股票代码列表为空")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+strings.Join(symbols, ","), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("行情接口返回状态码 %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxQuoteBody))
	if err != nil {
		return nil, err
	}

	text, err := decodeGBK(body)
	if err != nil {
		return nil, err
	}

	return parseQuotes(text, symbols)
}

func decodeGBK(data []byte) (string, error) {
	decoded, _, err := transform.Bytes(simplifiedchinese.GBK.NewDecoder(), data)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func parseQuotes(body string, symbols []string) ([]stockQuote, error) {
	bySymbol := make(map[string]stockQuote)
	for _, entry := range strings.Split(body, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		namePart, valuePart, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}

		symbol := strings.TrimPrefix(strings.TrimSpace(namePart), "v_")
		valuePart = strings.Trim(strings.TrimSpace(valuePart), "\"")
		fields := strings.Split(valuePart, "~")
		if symbol == "" || len(fields) <= 3 {
			continue
		}

		name := strings.TrimSpace(fields[1])
		if name == "" {
			continue
		}
		quote := stockQuote{
			Symbol: symbol,
			Name:   name,
			Price:  strings.TrimSpace(fields[3]),
		}
		if len(fields) > 32 {
			if pct, err := strconv.ParseFloat(strings.TrimSpace(fields[32]), 64); err == nil {
				quote.ChangePercent = pct
				quote.HasChange = true
			}
		}
		bySymbol[symbol] = quote
	}

	quotes := make([]stockQuote, 0, len(symbols))
	for _, symbol := range symbols {
		if quote, ok := bySymbol[symbol]; ok {
			quotes = append(quotes, quote)
		}
	}
	if len(quotes) == 0 {
		return nil, errors.New("行情响应中没有有效股票数据")
	}
	return quotes, nil
}

func formatPrice(price string) string {
	price = strings.TrimSpace(price)
	if price == "" {
		return "--"
	}
	value, err := strconv.ParseFloat(price, 64)
	if err != nil || value <= 0 {
		return "--"
	}
	return price
}

func parseSymbols(value string) []string {
	fields := strings.Split(value, ",")
	symbols := make([]string, 0, len(fields))
	seen := make(map[string]bool)
	for _, field := range fields {
		symbol := strings.ToLower(strings.TrimSpace(field))
		if symbol == "" || seen[symbol] {
			continue
		}
		seen[symbol] = true
		symbols = append(symbols, symbol)
	}
	return symbols
}
