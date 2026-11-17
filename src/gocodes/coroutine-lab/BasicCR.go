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
	wg.Add(2)
	go someCoroutine("A")
	go someCoroutine("B")
	wg.Wait()
}

func someCoroutine(tag string) {
	defer wg.Done()
	// execute this 5 times
	for i := range 5 {
		fmt.Println("This is a coroutine with tag:", tag, "iteration:", i)
		// add random wait time between 100 msec to 900 msec
		time.Sleep(time.Duration(100+rand.Intn(800)) * time.Millisecond)
	}
}
