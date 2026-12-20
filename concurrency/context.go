package concurrency

import (
	"fmt"
	"time"
)

/*

	* Context interface, used to carry deadlines, cancellation signals, and request-scoped values across API
		boundaries and goroutines

	* ctx.Done() is a channel which is empty until the context is actually canceled and struct{}{} is pushed into it

*/

import "context"

func checkingIfCtxGotCacelled(ctx context.Context) {

	//time.Sleep(2 * time.Second)

	select {
	case <-ctx.Done():
		fmt.Println("context cancelled")
		return
	default:
		fmt.Println("context was not cancelled before execution")
	}

}

func PlayingWithContext() {

	// ctx is the struct with all the variables and signals we pass along
	// cancel is a function that we got to send the cancel signal who ever got the ctx
	// the second argument 1*time.Second just says that if we dont cancel it, time out after these many seconds
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	checkingIfCtxGotCacelled(ctx)

}
