package syntax

import "errors"

func Divide(num1, num2 int) (float32, error) {

	if num2 == 0 {
		return 0, errors.New("division by zero")
	}

	return float32(num1 / num2), nil
}
