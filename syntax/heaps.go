package syntax

import "container/heap"

/*
* In Golang, if you implement all the methods of an interface, you implement that interface!
* We can implement heap interface for anything! It can even work for structs

 */

// type keyword is used to declare a custom datatype

type MinHeap []int

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i] < h[j] // in max heap we flip this operator
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(int))

}

func (h *MinHeap) Pop() any {
	n := len(*h)
	topVal := (*h)[n-1]
	*h = (*h)[:n-1]
	return topVal
}

func PlayingWithMinHeap() int {

	minHeap := &MinHeap{1, 2, 3, 4, 5, 6, 7}
	heap.Init(minHeap)             // This is heapify -> O(n)
	heap.Push(minHeap, 23)         // O(logn)
	top := heap.Pop(minHeap).(int) // // O(logn) time casted because it returns any
	return top
}
