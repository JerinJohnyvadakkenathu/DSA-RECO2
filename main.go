package main

import "fmt"

func main() {

	nums := []int{1, 2, 3, 4, 5, 6, 7}
	InsertAtIndex(nums)

	DeleteAtIndex(nums)
	ReverseArray(nums)

}

func InsertAtIndex(n []int) {
	index := 2
	val := 5
	for i := range n {
		if i == index {

			n[i] = val
		}
	}
	fmt.Println("Res 1:", n)

}

func DeleteAtIndex(n []int) {
	index := 3
	for i := 0; i < len(n)-1; i++ {
		if i > index {

			n[i] = n[i+1]

		}

	}

	fmt.Println("Res 2:", n)

}

func ReverseArray(n []int) {
	for i := 0; i < len(n)-1; i++ {
		for j := len(n) - 1; j > 0; j-- {
			temp := n[i]
			n[i] = n[j]
			n[j] = temp
		}
	}
	fmt.Println("Res 3:", n)
}
