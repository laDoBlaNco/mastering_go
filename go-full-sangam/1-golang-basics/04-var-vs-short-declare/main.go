package main

import (
	"fmt"
)

func main() {
	var city string
	city = "London"
	fmt.Println(city)

	var channel = "sangam"
	fmt.Println(channel)

	// := short declaration with type inferrance. Only inside functions
	// not allowed at package level
	subscribers := 5000
	subscribers += 1000

	likes, comments := 100, 30
	fmt.Println(city, channel, subscribers, likes, comments)

}
