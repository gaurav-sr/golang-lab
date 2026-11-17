package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

var wg sync.WaitGroup

func main() {
	fmt.Println("Hello, Co routine!")
	runtime.GOMAXPROCS(2)
	wg.Add(2) // Number of coroutines to wait for
	go someCoroutine("A")
	go someCoroutine("B")
	wg.Wait() // Wait for all coroutines to finish
}

func someCoroutine(tag string) {
	defer wg.Done()           // Mark this coroutine as done when it finishes
	for i := range [5]int{} { // Loop 5 times
		fmt.Println("This is a coroutine with tag:", tag, "iteration:", i)
		// add random wait time between 100 msec to 900 msec
		time.Sleep(time.Duration(100+rand.Intn(800)) * time.Millisecond)
	}
}
