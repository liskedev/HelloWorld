package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()
	fmt.Printf("Текущее время: %s\n", now.Format("15:04:05"))
	fmt.Printf("День недели: %s\n", now.Weekday())
}
