package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the function below.




 */

func printTop(stack []int64) {

	if len(stack) == 0 {
		fmt.Println("EMPTY")
	} else {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		fmt.Println(top)
	}

}

func superStack(operations []string) {

	stack := []int64{}
	//unaffectedElementsStack := []int64{}
	//modifiedElementsStack := []int64{}

	for _, operation := range operations {

		currOperation := strings.Split(operation, " ")

		// push O(1)
		if len(currOperation) == 2 {

			data, _ := strconv.ParseInt(currOperation[1], 10, 64)

			if currOperation[0] == "push" {
				stack = append(stack, data)
				printTop(stack)
			}

			// incr -> O(n)
		} else if len(currOperation) == 3 {

			data, _ := strconv.ParseInt(currOperation[1], 10, 64)

			incrementValue, _ := strconv.ParseInt(currOperation[2], 10, 64)
			affectedCount := min(data, int64(len(stack)))

			for i := range affectedCount {
				stack[i] += incrementValue
			}

			//fmt.Println("affected count :", affectedCount, "current stack :", stack)

			printTop(stack)

		} else {
			// this is pop and then print
			// pop -> O(1)
			stack = stack[:len(stack)-1]
			printTop(stack)
		}

	}

}

func main() {

	f, _ := os.Open("input.txt")
	reader := bufio.NewReader(f)

	operationsSize, err := strconv.ParseInt(readLine(reader), 10, 64)
	checkError(err)

	var operations []string
	for i := 0; i < int(operationsSize); i++ {
		operationsItem := readLine(reader)

		operations = append(operations, operationsItem)
	}

	superStack(operations)
}

func readLine(reader *bufio.Reader) string {
	str, _, err := reader.ReadLine()
	if err == io.EOF {
		return ""
	}

	return strings.TrimRight(string(str), "\r\n")
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
