package syntax

import "fmt"

func someRandomLoop() {

	// OG for loop syntax
	for i := 0; i < 10; i++ {

		fmt.Println(i)

	}

	// modern for loop syntax
	n := 10
	for range n {
		fmt.Println("do something where the loop variable is not needed")
	}

	// another modern loop
	for i := range n {
		fmt.Println(i)
	}

}
