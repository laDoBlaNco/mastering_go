package main

import "fmt"

func main() {
	// most common collection type in Go
	// dynamic and can grow
	// []T{...}
	results := []string{"Kevin", "Odalis", "Xavier", "Kelen"}
	fmt.Println(results,results[0],results[len(results)-1])
	results[0] = "ladoblanco"
	fmt.Println(results)
	fmt.Println()
	
	var nums []int
	nums=append(nums,10)
	nums=append(nums,20,30)
	fmt.Println(nums)


}
