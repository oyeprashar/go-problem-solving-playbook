package syntax

import "fmt"

/*
* String are not mutable in golang
* []byte is mutable
* Both are exactly the same but are of different datatypes
* The only reason we might do string([]byte) is when some expects string and we have byte

* []byte -> one element can be 1 byte (uint8)
* []rune -> one element can be 4 bytes (int32)

* So for certain special characters such as é which are more than 1 byte, the slice of byte will split it across
	multiple indices while rune will keep it at one index as it got the space per index for it. This means when we are
	processing element by element like reversing and special character is stored in slice of bytes, things will mess up
	because special characters were spread across multiple indices to store them
*/

func PlayingWithStrings(name string) string {

	// we cannot change anything in a string directly
	// illegal name[0] = "P"

	// If we want to change something in a string, we convert it to slice of bytes and then back to string
	nameByes := []byte(name)
	nameByes[0] = 'H'

	fmt.Println("looking at the byte array :", string(nameByes))

	name = string(nameByes)

	fmt.Println("looking at the modified name string :", string(nameByes))

	fmt.Println()

	nameRune := []rune(name)

	fmt.Println("looking at the rune array :", string(nameRune))

	return name

}
