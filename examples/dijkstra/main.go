package main

import "github.com/rocwg/gorogio/application"

func main() {
	application.Run("Gio: Dijkstra - Graph Shortest Path Visualizer", NewDijkstraScene())
}
