package concurrency

import (
	"fmt"
	"time"
)

/*

	What are channels?
	A way to communicate with goroutines

	Types of channels
		* Unbuffered :
			- Unbuffered channels do not store the data in them. Sending and receiving happens at the same time.
			- The sender waits to send to the data in the channel until receiver flow is at extraction. And receiver
              code waits at the extraction line until sender is ready to send.
			- The exchange happens only when both sender and receiver are at sending and receiving line of code
				simultaneously and wait for each other if one of them arrive at the line of code early

		* Buffered :
			- Buffered channels can hold data that's why they are called buffered (just specify the size in make)
			- Since values can stay in the channels the waiting is different and exchange does have to happen at the same time
			- Waiting only happens when channel is full or empty
			- Send waits only if the buffer is full
			- Receive waits only if the buffer is empty.
			- Receiver receives the data in which it was sent

	* Closing any type of channel using close(ch) ends these deadlocks and waiting

*/

func UnbufferedChannelsExample() {

	ch := make(chan int) // unbuffered of ints

	// this go routine can access the variables i the scope of its parent method
	go func() {
		// lets sayit takes 2 seconds to complete some work
		time.Sleep(2 * time.Second)
		ch <- 99 // pushes the result in the channel
	}()

	// this waits until the data is there in the channel since it was unbuffered
	value := <-ch
	fmt.Println(value)
}

func BufferedChannelsExample() {

	// buffered basically means we specify the size of the buffer
	ch := make(chan int, 2)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 99
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 521
	}()

	fmt.Println("first extracted value :", <-ch)
	fmt.Println("second extracted value :", <-ch)

}

func BufferedChannelsDeadlockExample() {

	// buffered basically means we specify the size of the buffer
	ch := make(chan int, 2)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 99
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 521
	}()

	fmt.Println("first extracted value :", <-ch)
	fmt.Println("second extracted value :", <-ch)

	// Channel is empty and there is no one to push the data. The receiver keeps on waiting.
	// Deadlock !!
	fmt.Println("second extracted value :", <-ch)

}

func BufferedChannelsDeadlockExampleV2() {

	/*
		We can use close(ch) to close the channel and avoid deadlocks if someone
		tries to read and there is no one writing or vice vera

		The receiver will just receive default value of the data-type in this case
		the default value of int is 0
	*/

	// buffered basically means we specify the size of the buffer
	ch := make(chan int, 2)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 99
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch <- 521
	}()

	fmt.Println("first extracted value :", <-ch)
	fmt.Println("second extracted value :", <-ch)

	close(ch)

	// Channel is empty and there is no one to push the data. The receiver keeps on waiting.
	// Deadlock !!
	fmt.Println("second extracted value :", <-ch)
}

func ReadingFromMultipleChannelsExample() {

	/*
		Now assume that this method called multiple goroutines with channels, and we cannot keep on waiting on one
		channel to send some data.

		Instead, we just read the data from the channel that is sending the data and just do something

		We did not need wait group here since select was waiting for the 3 channels already
	*/

	ch1 := make(chan int)
	ch2 := make(chan string)
	ch3 := make(chan float32)

	go func() {
		time.Sleep(2 * time.Second)
		ch1 <- 99

	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "some random string"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch3 <- 89.12
	}()

	// select is for channels and it is not like switch case

	for range 3 {

		select {
		case v := <-ch1:
			fmt.Println("data received from channel 1 :", v)
		case v := <-ch2:
			fmt.Println("data received from channel 2 :", v)
		case v := <-ch3:
			fmt.Println("data received from channel 3 :", v)
		}

	}

}
