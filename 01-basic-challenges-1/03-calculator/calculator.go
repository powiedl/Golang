package main

import (
	"errors"
	"math"
	"fmt"
)

func calculator(num1,num2 float64, op string) (float64,error) {
	switch op {
		case "+":
			return num1+num2,nil
		case "-":
			return num1-num2,nil
		case "*":
			return num1*num2,nil
		case "/":
			if num2 == 0.0 {
				return math.Inf(1),nil
			} else {
				return num1/num2,nil
			}
		default:
			return 0,errors.New(fmt.Sprintf("Invalid operator (%v)",op))
	}
}