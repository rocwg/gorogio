package main

import (
	"context"
	"errors"
	"image/color"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNextDueSchedules(t *testing.T) {
	active := beijingTime(2026, 12, 31, 10, 0, 0)
	if got := nextFetchDue(active); !got.Equal(active.Add(refreshInterval)) {
		t.Fatalf("交易中 nextFetchDue = %v, want %v", got, active.Add(refreshInterval))
	}
	if got := nextFrameDue(active, tradingStatusAt(active)); !got.Equal(active.Add(refreshInterval)) {
		t.Fatalf("交易中 nextFrameDue = %v, want %v", got, active.Add(refreshInterval))
	}

	lunch := beijingTime(2026, 12, 31, 12, 15, 0)
	lunchWake := beijingTime(2026, 12, 31, 13, 0, 0)
	if got := nextFetchDue(lunch); !got.Equal(lunchWake) {
		t.Fatalf("午间休市 nextFetchDue = %v, want %v", got, lunchWake)
	}
	if got := nextFrameDue(lunch, tradingStatusAt(lunch)); !got.Equal(lunch.Add(refreshInterval)) {
		t.Fatalf("午间休市 nextFrameDue = %v, want %v", got, lunch.Add(refreshInterval))
	}

	closed := beijingTime(2026, 12, 31, 16, 0, 0)
	open := beijingTime(2027, 1, 1, 9, 15, 0)
	if got := nextFetchDue(closed); !got.Equal(open) {
		t.Fatalf("收盘后 nextFetchDue = %v, want %v", got, open)
	}
	if got := nextFrameDue(closed, tradingStatusAt(closed)); !got.Equal(open) {
		t.Fatalf("收盘后 nextFrameDue = %v, want %v", got, open)
	}

	weekend := beijingTime(2027, 1, 2, 10, 0, 0)
	weekendWake := beijingTime(2027, 1, 4, 9, 15, 0)
	if got := nextFetchDue(weekend); !got.Equal(weekendWake) {
		t.Fatalf("周末 nextFetchDue = %v, want %v", got, weekendWake)
	}
	if got := nextFrameDue(weekend, tradingStatusAt(weekend)); !got.Equal(weekendWake) {
		t.Fatalf("周末 nextFrameDue = %v, want %v", got, weekendWake)
	}
}

func TestWidgetFetchesAndSleepsOutsideTrading(t *testing.T) {
	now := beijingTime(2026, 12, 31, 16, 0, 0)
	quote := stockQuote{Symbol: "sz000717", Name: "中南股份", Price: "1.77", ChangePercent: -5.35, HasChange: true}
	w, done := newTestWidget([]string{"sz000717"}, func(context.Context, []string) ([]stockQuote, error) {
		return []stockQuote{quote}, nil
	})

	w.update(now)
	if !w.fetching {
		t.Fatal("首次更新应发起请求")
	}
	if got := w.labelText(); got != "加载中..." {
		t.Fatalf("加载中 labelText = %q", got)
	}
	waitFetch(t, done)

	w.update(now.Add(100 * time.Millisecond))
	if w.fetching || w.loadErr != nil {
		t.Fatalf("fetching=%v loadErr=%v, want false/nil", w.fetching, w.loadErr)
	}
	if got := w.labelText(); got != "中南股份: 1.77元" {
		t.Fatalf("labelText = %q", got)
	}
	if got := w.labelRows()[0].color; got != labelGreen {
		t.Fatalf("下跌颜色 = %v, want %v", got, labelGreen)
	}
	wantWake := beijingTime(2027, 1, 1, 9, 15, 0)
	if !w.nextFetch.Equal(wantWake) || !w.nextFrame.Equal(wantWake) {
		t.Fatalf("nextFetch=%v nextFrame=%v, want %v", w.nextFetch, w.nextFrame, wantWake)
	}

	w.update(now.Add(time.Minute))
	if w.fetching {
		t.Fatal("非交易时段不应重复请求")
	}
	if !w.nextFetch.Equal(wantWake) || !w.nextFrame.Equal(wantWake) {
		t.Fatalf("非交易时段调度被改变: nextFetch=%v nextFrame=%v", w.nextFetch, w.nextFrame)
	}
}

func TestWidgetSkipsWeekendPolling(t *testing.T) {
	now := beijingTime(2027, 1, 2, 10, 0, 0)
	quote := stockQuote{Symbol: "sz000717", Name: "中南股份", Price: "1.77", ChangePercent: -5.35, HasChange: true}
	w, done := newTestWidget([]string{"sz000717"}, func(context.Context, []string) ([]stockQuote, error) {
		return []stockQuote{quote}, nil
	})

	w.update(now)
	if !w.fetching {
		t.Fatal("首次更新应发起请求")
	}
	waitFetch(t, done)

	w.update(now.Add(100 * time.Millisecond))
	wantWake := beijingTime(2027, 1, 4, 9, 15, 0)
	if !w.nextFetch.Equal(wantWake) || !w.nextFrame.Equal(wantWake) {
		t.Fatalf("nextFetch=%v nextFrame=%v, want %v", w.nextFetch, w.nextFrame, wantWake)
	}

	w.update(now.Add(time.Minute))
	if w.fetching {
		t.Fatal("周末不应重复请求")
	}
	if !w.nextFetch.Equal(wantWake) || !w.nextFrame.Equal(wantWake) {
		t.Fatalf("周末调度被改变: nextFetch=%v nextFrame=%v", w.nextFetch, w.nextFrame)
	}
}

func TestWidgetTradingErrorKeepsLastQuotes(t *testing.T) {
	base := beijingTime(2026, 12, 31, 10, 0, 0)
	quote := stockQuote{Symbol: "sz000717", Name: "中南股份", Price: "1.77", ChangePercent: -5.35, HasChange: true}
	calls := 0
	w, done := newTestWidget([]string{"sz000717"}, func(context.Context, []string) ([]stockQuote, error) {
		calls++
		if calls == 1 {
			return []stockQuote{quote}, nil
		}
		return nil, errors.New("network down")
	})

	w.update(base)
	waitFetch(t, done)
	w.update(base.Add(100 * time.Millisecond))
	if got := w.labelText(); got != "中南股份: 1.77元" {
		t.Fatalf("labelText = %q", got)
	}
	if !w.nextFetch.Equal(base.Add(refreshInterval)) {
		t.Fatalf("nextFetch = %v, want %v", w.nextFetch, base.Add(refreshInterval))
	}

	w.update(base.Add(refreshInterval))
	if !w.fetching {
		t.Fatal("交易时段到达刷新周期应再次请求")
	}
	waitFetch(t, done)
	w.update(base.Add(refreshInterval + 100*time.Millisecond))
	if w.loadErr == nil || len(w.quotes) != 1 {
		t.Fatalf("loadErr=%v quotes=%+v, want 保留上次行情并记录错误", w.loadErr, w.quotes)
	}
	if got := w.labelText(); got != "中南股份: 1.77元\n更新失败" {
		t.Fatalf("labelText = %q", got)
	}
}

func TestWidgetRetriesOutsideTradingOnError(t *testing.T) {
	now := beijingTime(2026, 12, 31, 16, 0, 0)
	w, done := newTestWidget([]string{"sz000717"}, func(context.Context, []string) ([]stockQuote, error) {
		return nil, errors.New("network down")
	})

	w.update(now)
	waitFetch(t, done)
	finished := now.Add(100 * time.Millisecond)
	w.update(finished)
	if got := w.labelText(); got != "数据获取失败，请检查网络！" {
		t.Fatalf("labelText = %q", got)
	}
	retryAt := finished.Add(retryInterval)
	if !w.nextFetch.Equal(retryAt) || !w.nextFrame.Equal(retryAt) {
		t.Fatalf("nextFetch=%v nextFrame=%v, want %v", w.nextFetch, w.nextFrame, retryAt)
	}
}

func TestWidgetCloseCancelsFetch(t *testing.T) {
	started := make(chan struct{})
	canceled := make(chan struct{})
	w, _ := newTestWidget([]string{"sz000717"}, func(ctx context.Context, _ []string) ([]stockQuote, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		return nil, ctx.Err()
	})

	w.update(beijingTime(2026, 12, 31, 10, 0, 0))
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("等待请求启动超时")
	}
	w.close()
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("关闭挂件后请求未取消")
	}
}

func TestWidgetSlowFetchErrorRetriesImmediately(t *testing.T) {
	base := beijingTime(2026, 12, 31, 10, 0, 0)
	release := make(chan struct{})
	secondStarted := make(chan struct{})
	var calls atomic.Int32
	w, done := newTestWidget([]string{"sz000717"}, func(ctx context.Context, _ []string) ([]stockQuote, error) {
		if calls.Add(1) == 1 {
			<-release
			return nil, errors.New("timeout")
		}
		close(secondStarted)
		return []stockQuote{{Symbol: "sz000717", Name: "中南股份", Price: "1.77"}}, nil
	})

	w.update(base)
	close(release)
	waitFetch(t, done)

	w.update(base.Add(1200 * time.Millisecond))
	select {
	case <-secondStarted:
	case <-time.After(time.Second):
		t.Fatal("慢请求失败后未立即重试")
	}
	if !w.fetching {
		t.Fatal("慢请求失败后应立即进入下一次请求")
	}
	waitFetch(t, done)
}

func TestLabelTextStatesAndColors(t *testing.T) {
	w := &stockWidget{}
	if got := w.labelText(); got != "加载中..." {
		t.Fatalf("初始 labelText = %q", got)
	}

	w.loaded = true
	w.loadErr = errors.New("network down")
	if got := w.labelText(); got != "数据获取失败，请检查网络！" {
		t.Fatalf("失败 labelText = %q", got)
	}
	if got := w.labelRows()[0].color; got != labelError {
		t.Fatalf("失败颜色 = %v, want %v", got, labelError)
	}

	w.loadErr = nil
	w.quotes = []stockQuote{
		{Name: "上涨", Price: "10.00", ChangePercent: 2.5, HasChange: true},
		{Name: "下跌", Price: "5.00", ChangePercent: -1.2, HasChange: true},
		{Name: "平盘", Price: "3.00", ChangePercent: 0, HasChange: true},
		{Name: "停牌", Price: ""},
	}
	want := "上涨: 10.00元\n下跌: 5.00元\n平盘: 3.00元\n停牌: --"
	if got := w.labelText(); got != want {
		t.Fatalf("labelText = %q, want %q", got, want)
	}
	wantColors := []color.NRGBA{labelRed, labelGreen, labelFlat, labelFlat}
	rows := w.labelRows()
	for i, wantColor := range wantColors {
		if rows[i].color != wantColor {
			t.Fatalf("row %d color = %v, want %v", i, rows[i].color, wantColor)
		}
	}

	w.loadErr = errors.New("timeout")
	if got := w.labelText(); got != want+"\n更新失败" {
		t.Fatalf("更新失败 labelText = %q", got)
	}
	rows = w.labelRows()
	if got := rows[len(rows)-1].color; got != labelError {
		t.Fatalf("更新失败颜色 = %v, want %v", got, labelError)
	}
}

func (w *stockWidget) labelText() string {
	rows := w.labelRows()
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = row.text
	}
	return strings.Join(lines, "\n")
}

func newTestWidget(symbols []string, fetch func(context.Context, []string) ([]stockQuote, error)) (*stockWidget, chan struct{}) {
	done := make(chan struct{}, 16)
	ctx, cancel := context.WithCancel(context.Background())
	w := &stockWidget{
		symbols:    symbols,
		fetch:      fetch,
		invalidate: func() { done <- struct{}{} },
		ctx:        ctx,
		cancel:     cancel,
		results:    make(chan fetchResult, 1),
	}
	return w, done
}

func waitFetch(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("等待请求结果超时")
	}
}
