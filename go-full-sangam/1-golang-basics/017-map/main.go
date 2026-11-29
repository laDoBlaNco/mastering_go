package main

import "fmt"

func main() {

	// map[keyType]valueType
	ages := map[string]int{
		"ladoblanco": 49,
		"Odalis":     52,
		"Kelen":      20,
		"Xavier":     17,
	}
	fmt.Println(ages, len(ages))
	fmt.Println(ages["Odalis"])

	// make(map[k]v) to create an empty map
	var scores map[string]int        // this is a nil map
	fmt.Println(scores, scores["a"]) // getting nonexisting key gives zero default
	fmt.Println()

	// we need to actually initialize so we have an empty map rather than nil
	scores = make(map[string]int)
	scores["math"] = 90
	fmt.Println(scores, scores["math"]) // getting nonexisting key gives zero default
	fmt.Println()

	users := map[string]string{
		"u1": "kevin",
		"u2": "odalis",
		"u3": "xavier",
	}
	fmt.Println(users)

	delete(users, "u3")
	delete(users, "u1000") // no error, Go just ignores it
	fmt.Println(users)

}
