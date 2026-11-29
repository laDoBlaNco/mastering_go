package main

import (
	"errors"
	"fmt"
)

func main() {
	// schedules a function call to run RIGHT BEFORE the current
	// function returns. Mainly for clean-up work: stopping, closing, unlocking, etc
	// when you have many different return points
	// example: defer resp.body.Close()

	fmt.Println("Case 1: Success")
	if err := doWork(true); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("Case 2: Fail Early")
	if err := doWork(false); err != nil {
		fmt.Println("error:", err)
	}
}

func doWork(success bool) error {
	// doing resource related work
	// start message -> resources acquired
	// cleanup message -> resources released

	fmt.Println("start: resource acquired")

	// keep in mind that this will run regardless of where our function returns
	// on error or success this will happen
	defer fmt.Println("cleanup: resource released")

	if !success {
		return errors.New("something went wrong. I'm returning early.")
	}

	fmt.Println("work: doing something important")
	fmt.Println("work: this work is done")

	return nil

}
