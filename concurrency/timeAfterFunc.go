package concurrency

import (
	"fmt"
	"sync"
	"time"
)

func runningAScheduledTask(wg *sync.WaitGroup, seconds int) {

	go time.AfterFunc(time.Duration(seconds)*time.Second, func() {
		fmt.Println("executed after ", seconds, " seconds")
		wg.Done()
	})

	fmt.Println("Spawned the go routine and returned back to the caller")

}

func PlayingWithTimeAfterFunc() {

	wg := sync.WaitGroup{}
	wg.Add(1)
	runningAScheduledTask(&wg, 3)
	wg.Wait()

}
