package main

import "fmt"

func main() {

	points := map[string]int{
		"a": 10,
		"b": 0, // valid value
	}

	fmt.Println("a", points["a"])
	fmt.Println("b", points["b"])
	fmt.Println("c", points["c"]) // not a valid key but same result

	valB, okB := points["b"]
	fmt.Println(valB, okB)

	valC, okC := points["c"]
	fmt.Println(valC, okC)

	if val, ok := points["c"]; ok {
		fmt.Println(val, "is present")
	} else {
		fmt.Println("c key isn't present in the map")

	}
	if val, ok := points["b"]; ok {
		fmt.Println(val, "is present")
	} else {
		fmt.Println("c key isn't present in the map")
	}
	fmt.Println()

	prices := map[string]int{
		"xyz": 500,
		"def": 1800,
	}

	total := 0

	for item, price := range prices {
		fmt.Println(item, price)
		total += price
	}
	fmt.Println(total)
	fmt.Println()

	for item := range prices {
		fmt.Println(item)
	}
	fmt.Println()

	for _, price := range prices {
		fmt.Println(price)

	}
}
