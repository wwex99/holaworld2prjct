package examples

import "fmt"

func RunConditions() {
	fmt.Println(".---=== Conditions ===---.")

	if 8%2 == 0 {
		fmt.Println("8 - chetnoe")
	}

	if 7%2 == 0 {
		fmt.Println("7 - chetnoe")
	} else {
		fmt.Println("7 - nechetnoe")
	}

	val := 3
	fmt.Print("Write ", val, " as ")
	switch val {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("undefined")
	}
}
