package main

import (
	"testing"
	"time"
)

func TestTradingStatusAt(t *testing.T) {
	tests := []struct {
		name          string
		at            time.Time
		percent       int
		label         string
		remaining     int
		showRemaining bool
		trading       bool
		barText       string
	}{
		{
			name:    "盘前之前",
			at:      clockTime(9, 14, 59),
			label:   "非交易时间",
			barText: "非交易时间 (0%)",
		},
		{
			name:          "盘前竞价开始",
			at:            clockTime(9, 15, 0),
			percent:       0,
			label:         "盘前竞价",
			remaining:     600,
			showRemaining: true,
			trading:       true,
			barText:       "盘前竞价:600 (0%)",
		},
		{
			name:          "盘前竞价结束前一秒",
			at:            clockTime(9, 24, 59),
			percent:       7,
			label:         "盘前竞价",
			remaining:     1,
			showRemaining: true,
			trading:       true,
			barText:       "盘前竞价:1 (7%)",
		},
		{
			name:          "开盘等待",
			at:            clockTime(9, 25, 0),
			percent:       7,
			label:         "开盘等待",
			remaining:     300,
			showRemaining: true,
			trading:       true,
			barText:       "开盘等待:300 (7%)",
		},
		{
			name:          "上午交易开始",
			at:            clockTime(9, 30, 0),
			percent:       11,
			label:         "交易中",
			remaining:     7200,
			showRemaining: true,
			trading:       true,
			barText:       "交易中:7200 (11%)",
		},
		{
			name:          "上午交易结束前一秒",
			at:            clockTime(11, 29, 59),
			percent:       99,
			label:         "交易中",
			remaining:     1,
			showRemaining: true,
			trading:       true,
			barText:       "交易中:1 (99%)",
		},
		{
			name:          "午间休市开始",
			at:            clockTime(11, 30, 0),
			percent:       0,
			label:         "午间休市",
			remaining:     5400,
			showRemaining: true,
			barText:       "午间休市:5400 (0%)",
		},
		{
			name:          "午间休市过半",
			at:            clockTime(12, 15, 0),
			percent:       50,
			label:         "午间休市",
			remaining:     2700,
			showRemaining: true,
			barText:       "午间休市:2700 (50%)",
		},
		{
			name:          "下午交易开始",
			at:            clockTime(13, 0, 0),
			percent:       0,
			label:         "交易中",
			remaining:     7020,
			showRemaining: true,
			trading:       true,
			barText:       "交易中:7020 (0%)",
		},
		{
			name:          "收盘竞价开始",
			at:            clockTime(14, 57, 0),
			percent:       97,
			label:         "收盘竞价",
			remaining:     180,
			showRemaining: true,
			trading:       true,
			barText:       "收盘竞价:180 (97%)",
		},
		{
			name:          "收盘竞价结束前一秒",
			at:            clockTime(14, 59, 59),
			percent:       99,
			label:         "收盘竞价",
			remaining:     1,
			showRemaining: true,
			trading:       true,
			barText:       "收盘竞价:1 (99%)",
		},
		{
			name:    "收盘之后",
			at:      clockTime(15, 0, 0),
			label:   "非交易时间",
			barText: "非交易时间 (0%)",
		},
		{
			name:    "周六交易时段",
			at:      beijingTime(2027, 1, 2, 10, 0, 0),
			label:   "非交易时间",
			barText: "非交易时间 (0%)",
		},
		{
			name:    "周日下午交易时段",
			at:      beijingTime(2027, 1, 3, 14, 0, 0),
			label:   "非交易时间",
			barText: "非交易时间 (0%)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tradingStatusAt(tt.at)
			if got.Percent != tt.percent ||
				got.Label != tt.label ||
				got.Remaining != tt.remaining ||
				got.ShowRemaining != tt.showRemaining ||
				got.Trading != tt.trading {
				t.Fatalf("status = %+v, want percent=%d label=%q remaining=%d show=%v trading=%v",
					got, tt.percent, tt.label, tt.remaining, tt.showRemaining, tt.trading)
			}
			if got.BarText() != tt.barText {
				t.Fatalf("bar text = %q, want %q", got.BarText(), tt.barText)
			}
		})
	}
}

func clockTime(hour, minute, second int) time.Time {
	return time.Date(2026, 12, 31, hour, minute, second, 0, chinaLocation)
}

func TestTradingStatusAtUsesBeijingTime(t *testing.T) {
	utc := time.Date(2026, 12, 31, 1, 15, 0, 0, time.UTC)
	if got := tradingStatusAt(utc); got.Label != "盘前竞价" || got.Remaining != 600 {
		t.Fatalf("UTC 01:15 status = %+v, want 北京时间 09:15 盘前竞价", got)
	}
}

func TestNextMarketWake(t *testing.T) {
	tests := []struct {
		name string
		at   time.Time
		want time.Time
	}{
		{
			name: "盘前",
			at:   beijingTime(2026, 12, 31, 9, 14, 59),
			want: beijingTime(2026, 12, 31, 9, 15, 0),
		},
		{
			name: "午间休市",
			at:   beijingTime(2026, 12, 31, 12, 15, 0),
			want: beijingTime(2026, 12, 31, 13, 0, 0),
		},
		{
			name: "上午交易中",
			at:   beijingTime(2026, 12, 31, 10, 0, 0),
			want: beijingTime(2026, 12, 31, 10, 0, 1),
		},
		{
			name: "下午交易中",
			at:   beijingTime(2026, 12, 31, 14, 0, 0),
			want: beijingTime(2026, 12, 31, 14, 0, 1),
		},
		{
			name: "收盘后",
			at:   beijingTime(2026, 12, 31, 15, 0, 0),
			want: beijingTime(2027, 1, 1, 9, 15, 0),
		},
		{
			name: "周五收盘后跳到周一",
			at:   beijingTime(2027, 1, 1, 15, 0, 0),
			want: beijingTime(2027, 1, 4, 9, 15, 0),
		},
		{
			name: "周末跳到周一",
			at:   beijingTime(2027, 1, 2, 10, 30, 0),
			want: beijingTime(2027, 1, 4, 9, 15, 0),
		},
		{
			name: "非北京时间自动换算",
			at:   time.Date(2026, 12, 31, 4, 0, 0, 0, time.UTC),
			want: beijingTime(2026, 12, 31, 13, 0, 0),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nextMarketWake(tt.at)
			if !got.Equal(tt.want) {
				t.Fatalf("nextMarketWake(%v) = %v, want %v", tt.at, got, tt.want)
			}
		})
	}
}

func beijingTime(year int, month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(year, month, day, hour, minute, second, 0, chinaLocation)
}
