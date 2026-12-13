package unitTesting

import "testing"

func TestAdd(t *testing.T) {

	res := add(9, 2)
	expected := 11

	if res != expected {
		t.Errorf("add(9, 2) = %d; want %d", res, expected)
	}

	// TODO : Since we are not adding return, we can add more checks and log blow t.Error and each one of them will
	// 		be logged while the first will mark it fail as soong as it is reached

	t.Error("A random error message after the first one! Both gets logged")
}
