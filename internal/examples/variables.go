package examples

import (
	"fmt"
	"math"
	"time"
)

func RunVariables() {
	fmt.Println(".---=== Variables ===---.")

	var a = "initial"
	fmt.Println(a)

	var b, c int = 1, 2
	fmt.Println(b, c)

	var d = true
	fmt.Println(d)

	var e int
	fmt.Println(e)

	f := "apple"
	fmt.Println(f)

	const s string = "constant"
	fmt.Println(s)

	const n = 500000000
	const d2 = 3e20 / n
	fmt.Println(d2)
	fmt.Println(int64(d2))
	fmt.Println(math.Sin(n))

	for i := 1; i <= 4; i++ {
		fmt.Println("number", i)
	}

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("vihodnie")
	default:
		fmt.Println("rabochii denek")
	}

	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Println("do poludnya")
	default:
		fmt.Println("posle poludnya")
	}
}
