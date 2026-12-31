package main

import (
	"context"
	"image/color"
	"time"

	"gioui.org/app"
	"gioui.org/widget/material"
)

const (
	refreshInterval = time.Second
	retryInterval   = 10 * time.Second
)

type fetchResult struct {
	quotes []stockQuote
	err    error
}

type stockWidget struct {
	symbols []string
	theme   *material.Theme

	fetch      func(context.Context, []string) ([]stockQuote, error)
	invalidate func()

	ctx    context.Context
	cancel context.CancelFunc

	quotes    []stockQuote
	loaded    bool
	loadErr   error
	fetching  bool
	nextFetch time.Time
	nextFrame time.Time
	results   chan fetchResult
}

func newStockWidget(w *app.Window, symbols []string) *stockWidget {
	client := newQuoteClient()
	ctx, cancel := context.WithCancel(context.Background())
	return &stockWidget{
		symbols:    symbols,
		theme:      material.NewTheme(),
		fetch:      client.fetch,
		invalidate: w.Invalidate,
		ctx:        ctx,
		cancel:     cancel,
		results:    make(chan fetchResult, 1),
	}
}

func (w *stockWidget) close() {
	w.cancel()
}

func (w *stockWidget) update(now time.Time) {
	for draining := true; draining; {
		select {
		case res := <-w.results:
			w.fetching = false
			w.loaded = true
			if res.err != nil {
				w.loadErr = res.err
				w.scheduleRetry(now)
			} else {
				w.loadErr = nil
				w.quotes = res.quotes
			}
		default:
			draining = false
		}
	}

	if !w.fetching && (w.nextFetch.IsZero() || !now.Before(w.nextFetch)) {
		// 本帧处理完结果后若已到唤醒时刻（例如慢请求耗时超过刷新周期），立即发起下一次请求。
		w.startFetch(now)
	} else if w.fetching && !now.Before(w.nextFetch) {
		// 网络慢于刷新周期时跳过本轮，等结果回包后继续。
		w.nextFetch = nextFetchDue(now)
	}

	status := tradingStatusAt(now)
	nextFrame := nextFrameDue(now, status)
	if !w.nextFetch.IsZero() && w.nextFetch.Before(nextFrame) {
		nextFrame = w.nextFetch
	}
	w.nextFrame = nextFrame
}

func (w *stockWidget) startFetch(now time.Time) {
	w.fetching = true
	w.nextFetch = nextFetchDue(now)
	symbols := append([]string(nil), w.symbols...)
	go func() {
		quotes, err := w.fetch(w.ctx, symbols)
		if w.ctx.Err() != nil {
			return
		}
		w.results <- fetchResult{quotes: quotes, err: err}
		w.invalidate()
	}()
}

// scheduleRetry 仅在 nextFetch 晚于 now+retryInterval 时将下一次请求提前到重试时刻。
// 非交易时段 nextFetch 指向下一开市时间，失败后按 retryInterval 重试；
// 交易时段 nextFetch 是 1 秒刷新点，早于重试时刻，仍按刷新周期重试。
func (w *stockWidget) scheduleRetry(now time.Time) {
	retryAt := now.Add(retryInterval)
	if w.nextFetch.IsZero() || w.nextFetch.After(retryAt) {
		w.nextFetch = retryAt
	}
}

func nextFetchDue(now time.Time) time.Time {
	if tradingStatusAt(now).Trading {
		return now.Add(refreshInterval)
	}
	return nextMarketWake(now)
}

func nextFrameDue(now time.Time, status tradingStatus) time.Time {
	if status.ShowRemaining {
		return now.Add(refreshInterval)
	}
	return nextMarketWake(now)
}

type labelRow struct {
	text  string
	color color.NRGBA
}

func (w *stockWidget) labelRows() []labelRow {
	if !w.loaded {
		return []labelRow{{text: "加载中...", color: labelGreen}}
	}
	if len(w.quotes) == 0 {
		if w.loadErr != nil {
			return []labelRow{{text: "数据获取失败，请检查网络！", color: labelError}}
		}
		return []labelRow{{text: "暂无数据", color: labelFlat}}
	}

	rows := make([]labelRow, 0, len(w.quotes)+1)
	for _, quote := range w.quotes {
		price := formatPrice(quote.Price)
		text := quote.Name + ": --"
		if price != "--" {
			text = quote.Name + ": " + price + "元"
		}
		rows = append(rows, labelRow{text: text, color: quoteColor(quote)})
	}
	if w.loadErr != nil {
		rows = append(rows, labelRow{text: "更新失败", color: labelError})
	}
	return rows
}

func quoteColor(quote stockQuote) color.NRGBA {
	if !quote.HasChange || quote.ChangePercent == 0 {
		return labelFlat
	}
	if quote.ChangePercent > 0 {
		return labelRed
	}
	return labelGreen
}
