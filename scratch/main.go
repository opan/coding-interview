package main

import (
	"fmt"
	"time"
)

func main() {

	window := 1 * time.Minute
	now := time.Now()

	// start := time.Date(2026, time.November, 28, 14, 0, 0, 0, time.Local)
	start := now.Add(-2 * time.Minute)

	if now.Sub(start) >= window {
		fmt.Print("time has passed the time window\n")
	}

	fmt.Println(now)
	fmt.Println(start)
	fmt.Println(window)
}
