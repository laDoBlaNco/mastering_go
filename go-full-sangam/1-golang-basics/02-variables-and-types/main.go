package main

import "fmt"

func main(){

	// declaration then initialization:
	// var name type
	var channelName string
	channelName = "AceDevHub"
	fmt.Println("Channel:",channelName)
	

	// declaration and initialization together
	var year int = 2026
	fmt.Println("Year:",year)

	// declaring multiple variales at once
	var rating,score float64 = 4.8,99
	fmt.Println("Rating:",rating)
	fmt.Println("Score:",score)
}