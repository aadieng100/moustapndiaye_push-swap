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
	for i := 0; i < len(tab); i++ {
		for j := i + 1; j < len(tab); j++ {
			if tab[i] == tab[j] {
				fmt.Println("All numbers must be different")
				os.Exit(0)
			}
		}
	}
	return tab
}

type Operation struct {
}

func DoThePushSwap(tab []int) []int {
	res := ""
	tab2 := []int{}
	/* for !IsOrderer(tab) {
		id := mintab(tab)
		for {
			if id>len(tab){

			}
			if id == 0 {
				tab2 = append(tab2, id)
				break
			}
		}
	} */
	return tab
}

func mintab(tab []int) int {
	if len(tab) == 0 {
		os.Exit(0)
	}
	min := tab[0]
	id := 0
	for i, n := range tab {
		if n < min {
			id = i
		}
	}
	return id
}
