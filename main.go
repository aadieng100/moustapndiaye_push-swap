package main

import (
	"fmt"
	Tools "push-swap/Tools"
)

func main() {
	tab := []int{1, 2, 3, 5}
	fmt.Println(Tools.IsOrderer(tab))
}
