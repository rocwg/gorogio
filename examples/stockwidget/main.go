package main

import (
	"flag"
	"log"
	"os"

	"gioui.org/app"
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
		platform := newWindowPlatform()
		platform.Configure(w)
		if err := run(w, platform, symbols); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}
