package main

import (
	"fmt"
	"sort"
)

func threeSum(nums []int) [][]int {

	sort.Ints(nums)
	res := [][]int{}

	for i := range len(nums) - 2 {

		left := i + 1
		right := len(nums) - 1

		for left < right {

			fmt.Println(i, left, right)

			currSum := nums[i] + nums[left] + nums[right]

			if currSum == 0 {
				newRes := []int{nums[i], nums[left], nums[right]}
				res = append(res, newRes)
				left++
				right--

			} else if currSum < 0 {
				left++
			} else {
				right--
			}
		}
	}
	return res
}

func main() {
	threeSum([]int{-1, 0, 1, 2, -1, -4})
}
