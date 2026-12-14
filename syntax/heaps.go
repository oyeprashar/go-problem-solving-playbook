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
	return h[i] < h[j]
}

func (h MinHeap) topValue() int {
    return h[0]
}


func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]

}

// This is changing the header so we need pointer to make actual changes
func (h *MinHeap) Push (x any) {
	*h = append(*h, x.(int))
}

// This is changing the header so we need pointer to make actual changes
func (h *MinHeap) Pop () any {

	length := len(*h)
	topValue := (*h)[length - 1]
	*h = (*h)[:length - 1]
	return topValue


}

func PlayingWithMinHeap() int {

	minHeap := &MinHeap{1, 2, 3, 4, 5, 6, 7}
	heap.Init(minHeap)             // This is heapify -> O(n)
	heap.Push(minHeap, 23)         // O(logn)
	top := heap.Pop(minHeap).(int) // // O(logn) time casted because it returns any
	return top
}
