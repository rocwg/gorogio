package main

import (
	"fmt"
	"strconv"
)

func main() {
	println("Hello World")

	print0()
	print1()
}

func print0() {
	n := 65
	// 显式转 rune：string(int) 的语义是「按码点转字符」，
	// 不是「数字转字符串」。写成 string(rune(n)) 让意图可读，也过 go vet。
	s := string(rune(n))
	fmt.Println(s) // 输出：A
}

func print1() {
	n := 65
	s := strconv.Itoa(n)
	fmt.Println(s) // 输出：65
}
