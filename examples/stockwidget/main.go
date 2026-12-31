package main

import (
	"context"
	"flag"
	"image"
	"image/color"
	"log"
	"os"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

const (
	windowWidth     = unit.Dp(150)
	windowHeight    = unit.Dp(140)
	maxWindowWidth  = unit.Dp(600)
	maxWindowHeight = unit.Dp(480)
	contentMargin   = unit.Dp(10)
	progressHeight  = unit.Dp(20)
	refreshInterval = time.Second
	retryInterval   = 10 * time.Second
)

var (
	widgetBackground = color.NRGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff}
	labelGreen       = color.NRGBA{R: 0x00, G: 0xb0, B: 0x50, A: 0xff}
	labelRed         = color.NRGBA{R: 0xf2, G: 0x36, B: 0x45, A: 0xff}
	labelFlat        = color.NRGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 0xff}
	labelError       = color.NRGBA{R: 0xff, G: 0x6b, B: 0x6b, A: 0xff}
	barBackground    = color.NRGBA{R: 0x2c, G: 0x2c, B: 0x2c, A: 0xff}
	barActive        = color.NRGBA{R: 0x1e, G: 0x88, B: 0xe5, A: 0xff}
	barInactive      = color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	barTextColor     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

func main() {
	symbolsFlag := flag.String("symbols", defaultSymbols, "腾讯行情股票代码，逗号分隔")
	flag.Parse()

	symbols := parseSymbols(*symbolsFlag)
	if len(symbols) == 0 {
		log.Fatal("至少需要一个股票代码")
	}

	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("实时股票价格"),
			app.Size(windowWidth, windowHeight),
			app.MinSize(windowWidth, windowHeight),
			app.MaxSize(maxWindowWidth, maxWindowHeight),
			app.Decorated(false),
			app.TopMost(true),
		)
		if err := run(w, symbols); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, symbols []string) error {
	widget := newStockWidget(w, symbols)
	platform := newWindowPlatform()
	var ops op.Ops
	var lastSize image.Point
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.ViewEvent:
			if e.Valid() {
				platform.Attach(e, w)
			}
		case app.ConfigEvent:
			if e.Config.Size != lastSize {
				lastSize = e.Config.Size
				platform.ShapeChanged()
			}
		case app.FrameEvent:
			if e.Size != lastSize {
				lastSize = e.Size
				platform.ShapeChanged()
			}
			now := time.Now()
			widget.update(now)
			gtx := app.NewContext(&ops, e)
			widget.draw(gtx, now)
			e.Frame(gtx.Ops)
		}
	}
}

type fetchResult struct {
	quotes []stockQuote
	err    error
}

type stockWidget struct {
	window  *app.Window
	symbols []string
	theme   *material.Theme

	fetch      func(context.Context, []string) ([]stockQuote, error)
	invalidate func()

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
	return &stockWidget{
		window:     w,
		symbols:    symbols,
		theme:      material.NewTheme(),
		fetch:      client.fetch,
		invalidate: w.Invalidate,
		results:    make(chan fetchResult, 1),
	}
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
		quotes, err := w.fetch(context.Background(), symbols)
		w.results <- fetchResult{quotes: quotes, err: err}
		w.invalidate()
	}()
}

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

func (w *stockWidget) labelText() string {
	rows := w.labelRows()
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = row.text
	}
	return strings.Join(lines, "\n")
}

func (w *stockWidget) draw(gtx layout.Context, now time.Time) {
	paint.Fill(gtx.Ops, widgetBackground)

	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	system.ActionInputOp(system.ActionMove).Add(gtx.Ops)

	layout.Inset{
		Top:    contentMargin,
		Bottom: contentMargin,
		Left:   contentMargin,
		Right:  contentMargin,
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		barHeight := gtx.Dp(progressHeight)

		contentHeight := size.Y - barHeight
		if contentHeight < 0 {
			contentHeight = 0
		}
		rowsArea := clip.Rect{Max: image.Pt(size.X, contentHeight)}.Push(gtx.Ops)
		y := 0
		for _, row := range w.labelRows() {
			labelGtx := gtx
			labelGtx.Constraints.Min = image.Point{}
			label := material.Label(w.theme, unit.Sp(14), row.text)
			label.Color = row.color
			label.Alignment = text.Start
			label.LineHeight = unit.Sp(17)
			offset := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
			dims := label.Layout(labelGtx)
			offset.Pop()
			y += dims.Size.Y
		}
		rowsArea.Pop()

		if size.Y >= barHeight {
			barGtx := gtx
			barGtx.Constraints = layout.Exact(image.Pt(size.X, barHeight))
			offset := op.Offset(image.Pt(0, size.Y-barHeight)).Push(gtx.Ops)
			w.layoutProgressBar(barGtx, now)
			offset.Pop()
		}
		return layout.Dimensions{Size: size}
	})

	if !w.nextFrame.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: w.nextFrame})
	}
}

func (w *stockWidget) layoutProgressBar(gtx layout.Context, now time.Time) layout.Dimensions {
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}

	status := tradingStatusAt(now)
	radius := gtx.Dp(unit.Dp(5))

	area := clip.UniformRRect(image.Rectangle{Max: size}, radius).Push(gtx.Ops)
	paint.Fill(gtx.Ops, barBackground)
	area.Pop()

	fillWidth := size.X * status.Percent / 100
	if fillWidth > size.X {
		fillWidth = size.X
	}
	if fillWidth > 0 {
		fillColor := barInactive
		if status.Trading {
			fillColor = barActive
		}
		fillArea := clip.UniformRRect(image.Rectangle{Max: image.Pt(fillWidth, size.Y)}, radius).Push(gtx.Ops)
		paint.Fill(gtx.Ops, fillColor)
		fillArea.Pop()
	}

	label := material.Label(w.theme, unit.Sp(11), status.BarText())
	label.Color = barTextColor
	label.Alignment = text.Middle
	label.MaxLines = 1
	label.Truncator = ""
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return label.Layout(gtx)
	})
}
