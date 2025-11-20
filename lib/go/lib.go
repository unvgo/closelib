package main

import "C"

//export add
func add(a, b int) int {
	println("called add() from libaddgo")
	return a + b
}

func main() {}
