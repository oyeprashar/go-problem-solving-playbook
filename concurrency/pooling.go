package concurrency

import "fmt"

/*
* Pooling is about restricting how many concurrent executing go routines you want at a single time
* There are 4 goroutines that will run concurrently and inside each, processing is sequential
* Effectively, 4 tasks are executed concurrently at max
* Even when the channel is empty, the worker will go sleep and wait for tasks since range is there
 */

func pool() {

	someDataChan := make(chan string)

	for _ = range 4 {

		go func() {
			for str := range someDataChan {
				fmt.Println("string ", str)
			}
		}()

	}

}
