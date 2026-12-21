package main

import (
	"fmt"
	"strconv"
)

const (
	msgInvalidFirstOperand  = "Invalid first operand"
	msgInvalidSecondOperand = "Invalid second operand"
	msgInvalidOperation     = "Invalid operation"
	msgDivisionByZero       = "Division by zero"
)

func main() {
	fmt.Println(process())
}

func process() string {
	first, err := readOperand()
	if err != nil {
		return msgInvalidFirstOperand
	}

	second, err := readOperand()
	if err != nil {
		return msgInvalidSecondOperand
	}

	var operation string

	_, err = fmt.Scan(&operation)
	if err != nil {
		return msgInvalidOperation
	}

	return calculate(first, second, operation)
}

func readOperand() (int, error) {
	var input string

	_, err := fmt.Scan(&input)
	if err != nil {
		return 0, fmt.Errorf("read operand: %w", err)
	}

	operand, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("parse operand: %w", err)
	}

	return operand, nil
}

func calculate(first, second int, operation string) string {
	switch operation {
	case "+":
		return strconv.Itoa(first + second)
	case "-":
		return strconv.Itoa(first - second)
	case "*":
		return strconv.Itoa(first * second)
	case "/":
		if second == 0 {
			return msgDivisionByZero
		}

		return strconv.Itoa(first / second)
	default:
		return msgInvalidOperation
	}
}
