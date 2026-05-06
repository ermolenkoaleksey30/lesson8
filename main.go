package main

import (
	"fmt"
	"time"
)

func WriteChet() {
	for i := 0; i < 11; i++ {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
}

func WriteNotChet() {
	for i := 0; i < 11; i++ {
		if i%2 == 1 {
			fmt.Println(i)
		}
	}
}

func main() {
	go WriteChet()
	go WriteNotChet()

	time.Sleep(2 * time.Second)
}
