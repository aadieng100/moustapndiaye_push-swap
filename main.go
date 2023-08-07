package main

import (
	"fmt"
	Tools "push-swap/Tools"
)

func main() {
	tab := Tools.ParseNumbers()
	fmt.Println(Tools.IsOrderer(tab))
}
