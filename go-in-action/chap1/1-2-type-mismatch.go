//go:build ignore

package main

import "fmt"

func main() {
	var number int
	var str string

	number = 1
	str = "one"
	fmt.Println(number, str)

	// number = str // Error: cannot use str (variable of type string) as int in assignment

}
