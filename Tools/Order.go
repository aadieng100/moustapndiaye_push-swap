package Tools

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func IsOrderer(tab []int) bool {
	if len(tab) == 0 {
		return true
	}
	for i := 0; i < len(tab)-1; i++ {
		if tab[i] > tab[i+1] {
			return false
		}
	}
	return true
}

func ParseNumbers() []int {
	if len(os.Args) != 2 {
		fmt.Println("Only one argument waited")
		os.Exit(0)
	}
	strtab := strings.Split(os.Args[1], " ")
	tab := []int{}
	for _, let := range strtab {
		n, err := strconv.Atoi(let)
		if err != nil {
			fmt.Println(err)
			os.Exit(0)
		}
		tab = append(tab, n)
	}
	if len(tab) == 0 {
		fmt.Println("No int found")
		os.Exit(0)
	} else if len(tab) == 1 {
		os.Exit(0)
	}
	return tab
}

type Operation struct {
}

func DoTheWord(tab []int) []int {
	for !IsOrderer(tab) {

	}
	return tab
}
