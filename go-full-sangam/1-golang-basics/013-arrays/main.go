package main

import "fmt"

func main() {
	// fixed size and cannot grow. [3]int is the actual type, length is
	// part of the type
	var marks [3]int
	marks[0] = 10
	marks[1] = 20
	marks[2] = 50

	fmt.Println(marks)

	// array literally - creating a fixed size array in in one expression
	res := [5]int{2, 3, 4, 5, 6}
	fmt.Println(len(res))
}
