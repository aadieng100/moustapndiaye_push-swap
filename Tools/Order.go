package Tools

import (
	"fmt"
	"io"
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

func DoThePushSwap(tab []int) []int {
	/* res := ""
	optab:=[]string{} */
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

func DotheChecker() {
	input, _ := io.ReadAll(os.Stdin)
	str := string(input)
	tab := strings.Split(str, " ")
	if len(str) == 0 || len(tab) == 0 {
		PersoError("No value entred")
	}
	Operations := []string{"pa", "pa", "sa", "sb", "ss", "ra", "rb", "rr", "rra", "rrb", "rrr"}
	for _, v := range tab {
		if !TabContains(Operations, v) {
			PersoError("Unknown operation detected")
		}
	}

}

func PA(tab []int) []int {
	return tab
}

func TabContains(tab []string, s string) bool {
	for _, mot := range tab {
		if s == mot {
			return true
		}
	}
	return false
}

func PersoError(s string) {
	fmt.Println(s)
	os.Exit(0)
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
