package main

import (
	"fmt"

	"github.com/unvgo/closelib"
)

func main() {
	fmt.Printf("3+5=%d\n", closelib.AddGo(3, 5))
	fmt.Printf("3+5=%d\n", closelib.AddRs(3, 5))
	fmt.Printf("3+5=%d\n", closelib.AddRsWasm(3, 5))
}
