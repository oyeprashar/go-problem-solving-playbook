package concurrency

import "sync"

/*
	Race condition occurs when a variable is shared between multiple threads and they are writing to it at the same
	time. The value of the shared variable becomes unpredictable.

	To solve this problem, we make the critical sections (cs) mutually exclusive using some form of locking mechanism.
	Critical sections is basically the code causing the race condition and mutual exclusion just means that no two threads
	can execute this code together.

	This locking mechanism is called mutex

	Drawback of mutex  :
		- If we use locking way too much, the goroutines which were async will now execute sequentially defying the purpose
*/

func MutexExample() {

	mu := &sync.Mutex{}

	go func() {
		mu.Lock()
		defer mu.Unlock()
		// critical section code that causes race when executed concurrently

	}()

	go func() {
		mu.Lock()
		defer mu.Unlock()
		// critical section code that causes race when executed concurrently
	}()

}
