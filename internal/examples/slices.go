package examples

import (
	"fmt"
	"slices"
)

func RunSlices() {
	fmt.Println(".---=== Slices ===---.")

	var s []string
	fmt.Println("Uninitialized:", s, s == nil, len(s) == 0)

	s = make([]string, 4)
	s[0], s[1], s[2], s[3] = "a", "b", "c", "d"
	s = append(s, "e", "f", "g")

	fmt.Println("Slice:", s)
	fmt.Println("Slice[2:5]:", s[2:5])
	fmt.Println("Slice[:5]:", s[:5])
	fmt.Println("Slice[2:]:", s[2:])

	t := []string{"g", "h", "i"}
	t2 := []string{"g", "h", "i"}

	if slices.Equal(t, t2) {
		fmt.Println("t == t2")
	}
}
