package main

import (
	"fmt"
	"sync"
)

func worker(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Working...")
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1) // 等待一个 Goroutine
	go worker(&wg)
	wg.Wait() // 等待所有 Goroutines 完成
}
