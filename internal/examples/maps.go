package examples

import "fmt"

func RunMaps() {
	fmt.Println(".---=== Maps ===---.")

	m := make(map[string]int)
	m["k1"] = 7
	m["k2"] = 13

	fmt.Println("map:", m)
	fmt.Println("v1 'k1':", m["k1"])
	fmt.Println("v3 'k3' (not set):", m["k3"])
}
