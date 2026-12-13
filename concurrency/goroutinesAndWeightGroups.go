package concurrency

import (
	"fmt"
	"sync"
)

/*
	Goroutines are how we achieve concurrency in golang

	Why Goroutines are da best?
		* Light weight : starts with a small stack size and grows or shrinks dynamically unlike OS threads that starts big
		* Fast switching between goroutines : Switching between OS managed threads are slow whereas switching between
			goroutines are faster because it happens in the user space

*/

func test1() {
	fmt.Println("Hello World from test 1 method")

}

func test2() {
	fmt.Println("Hello World from test 2 method")
}

func test3() {
	fmt.Println("Hello World from test 3 method")

}

func test4(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Hello World from test 4 method")
}

func test5(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Hello World from test 5 method")
}

func PlayingWithGoRoutines() {
	/*
		There will no output since we will fire these goroutines in the background and not wait for them
		the flow goes back to main and it exists and the goroutines will be terminated as well with the main
	*/
	go test1()
	go test2()
	go test3()
}

func PlayingWithGoRoutinesWithWait() {

	wg := sync.WaitGroup{}
	wg.Add(2)

	go test4(&wg)
	go test5(&wg)
	//go test3()
	wg.Wait() // simply waits till wg becomes 0 and then PlayingWithGoRoutinesWithWait exits and goes back to main

}
