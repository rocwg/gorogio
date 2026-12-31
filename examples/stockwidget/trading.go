package main

import (
	"fmt"
	"time"
)

const (
	morningStart          = 9*3600 + 15*60
	callAuctionEnd        = 9*3600 + 25*60
	morningOpen           = 9*3600 + 30*60
	morningEnd            = 11*3600 + 30*60
	noonStart             = morningEnd
	noonEnd               = 13 * 3600
	afternoonStart        = noonEnd
	afternoonAuctionStart = 14*3600 + 57*60
	afternoonEnd          = 15 * 3600
)

var chinaLocation = time.FixedZone("CST", 8*3600)

type tradingStatus struct {
	Percent       int
	Label         string
	Remaining     int
	ShowRemaining bool
	Trading       bool
}

func (s tradingStatus) BarText() string {
	if s.ShowRemaining {
		return fmt.Sprintf("%s:%d (%d%%)", s.Label, s.Remaining, s.Percent)
	}
	return fmt.Sprintf("%s (%d%%)", s.Label, s.Percent)
}

func tradingStatusAt(t time.Time) tradingStatus {
	bt := t.In(chinaLocation)
	if !isWeekday(bt.Weekday()) {
		return tradingStatus{Label: "非交易时间"}
	}
	sec := bt.Hour()*3600 + bt.Minute()*60 + bt.Second()
	switch {
	case sec >= morningStart && sec < morningEnd:
		percent := (sec - morningStart) * 100 / (morningEnd - morningStart)
		switch {
		case sec < callAuctionEnd:
			return sessionStatus("盘前竞价", percent, callAuctionEnd-sec, true)
		case sec < morningOpen:
			return sessionStatus("开盘等待", percent, morningOpen-sec, true)
		default:
			return sessionStatus("交易中", percent, morningEnd-sec, true)
		}
	case sec >= noonStart && sec < noonEnd:
		percent := (sec - noonStart) * 100 / (noonEnd - noonStart)
		return sessionStatus("午间休市", percent, noonEnd-sec, false)
	case sec >= afternoonStart && sec < afternoonEnd:
		percent := (sec - afternoonStart) * 100 / (afternoonEnd - afternoonStart)
		if sec < afternoonAuctionStart {
			return sessionStatus("交易中", percent, afternoonAuctionStart-sec, true)
		}
		return sessionStatus("收盘竞价", percent, afternoonEnd-sec, true)
	default:
		return tradingStatus{Label: "非交易时间"}
	}
}

// nextMarketWake 返回严格晚于 t 的下一个行情/渲染唤醒时刻：交易时段为
// refreshInterval 后，午间休市为当日 13:00，其余非交易时段为下一工作日 9:15。
func nextMarketWake(t time.Time) time.Time {
	bt := t.In(chinaLocation)
	year, month, day := bt.Date()
	sec := bt.Hour()*3600 + bt.Minute()*60 + bt.Second()
	if isWeekday(bt.Weekday()) {
		switch {
		case sec < morningStart:
			return time.Date(year, month, day, 9, 15, 0, 0, chinaLocation)
		case sec >= morningStart && sec < morningEnd:
			return t.Add(refreshInterval)
		case sec >= noonStart && sec < noonEnd:
			return time.Date(year, month, day, 13, 0, 0, 0, chinaLocation)
		case sec >= afternoonStart && sec < afternoonEnd:
			return t.Add(refreshInterval)
		}
	}
	for offset := 1; offset <= 7; offset++ {
		candidate := time.Date(year, month, day+offset, 9, 15, 0, 0, chinaLocation)
		if isWeekday(candidate.Weekday()) {
			return candidate
		}
	}
	return time.Date(year, month, day+1, 9, 15, 0, 0, chinaLocation)
}

func isWeekday(day time.Weekday) bool {
	return day != time.Saturday && day != time.Sunday
}

func sessionStatus(label string, percent, remaining int, trading bool) tradingStatus {
	return tradingStatus{
		Percent:       percent,
		Label:         label,
		Remaining:     remaining,
		ShowRemaining: true,
		Trading:       trading,
	}
}
