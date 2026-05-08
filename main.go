package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	wg := sync.WaitGroup{}

	wg.Add(1)
	go func(wg *sync.WaitGroup) { defer wg.Done(); time.Sleep(1 * time.Second); fmt.Println("File 1 is ready") }(&wg)
	wg.Add(1)
	go func(wg *sync.WaitGroup) { defer wg.Done(); time.Sleep(2 * time.Second); fmt.Println("File 2 is ready") }(&wg)
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		time.Sleep(500 * time.Millisecond)
		fmt.Println("File 3 is ready")
	}(&wg)

	wg.Wait()
}
