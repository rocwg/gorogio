package main

import "github.com/rocwg/gorogio/application"

func main() {
	application.Run("Gio: Life - Conway's Game of Life", NewLifeScene())
}
