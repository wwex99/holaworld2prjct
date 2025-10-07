package examples

import "fmt"

func RunFunctions() {
	fmt.Println(".---=== Functions ===---.")

	plus := func(x, y int) int {
		return x + y
	}

	sum := func(a, b, c int) int {
		return a + b + c
	}

	fmt.Println("1 + 2 =", plus(1, 2))
	fmt.Println("1 + 2 + 3 =", sum(1, 2, 3))
}
