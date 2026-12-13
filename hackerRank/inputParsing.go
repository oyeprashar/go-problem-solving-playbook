package hackerRank

import "fmt"

/*
	Reading input and returning some output

	expected input format

		5 <-- int
		10 20 30 40 50 <-- slice of int
		Shubham <--- string
*/

func ReadInput() {
	/*
		Since we are writing scan at a new line, the line is expected on a new line
	*/
	var n int
	fmt.Scan(&n)

	intArray := make([]int, n)

	// this works with space separated array or new line. Both works. Space or enter (new line) both delimits
	for i := 0; i < n; i++ {
		fmt.Scan(&intArray[i])
	}

	var name string
	fmt.Scan(&name)

	fmt.Println("n =", n, "intArray =", intArray, "name =", name)

}
