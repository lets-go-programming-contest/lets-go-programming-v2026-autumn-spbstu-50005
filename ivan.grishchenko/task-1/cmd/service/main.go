package main

import (
	"fmt"
	"strconv"
)

func main() {
	var s1, s2, c string
	n, err := fmt.Scan(&s1, &s2, &c)
	if err != nil && n == 0 {
		fmt.Println("Invalid first operand")
		return
	}

	a, err1 := strconv.Atoi(s1)
	b, err2 := strconv.Atoi(s2)

	if err1 != nil {
		fmt.Println("Invalid first operand")
		return
	}
	if err2 != nil {
		fmt.Println("Invalid second operand")
		return
	}

	switch c {
	case "+":
		fmt.Println(a + b)
	case "-":
		fmt.Println(a - b)
	case "*":
		fmt.Println(a * b)
	case "/":
		if b == 0 {
			fmt.Println("Division by zero")
			return
		}
		fmt.Println(a / b)
	default:
		fmt.Println("Invalid operation")
	}
}
