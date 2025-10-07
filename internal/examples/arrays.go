package examples

import "fmt"

func RunArrays() {
	fmt.Println(".---=== Arrays ===---.")

	var arr [7]int
	arr[0] = 700
	arr[1] = 600
	arr[2] = 200
	arr[3] = 300
	arr[4] = 100
	arr[5] = 400
	arr[6] = 500

	fmt.Println("Full array:", arr)
	fmt.Println("Length:", len(arr))

	b := [8]int{1, 2, 3, 4, 5, 6, 7, 8}
	fmt.Println("Initialized arr:", b)

	c := [...]int{11, 22, 32, 42, 53, 64}
	fmt.Println(" array b:", c)
}
