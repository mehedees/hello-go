package conditionals

import "fmt"

func ConditionalPractice() {
	if x := 10; x > 0 {
		fmt.Println("x is positive")
	} else if x < 0 {
		fmt.Printf("x is %d and it is negative\n", x)
	} else {
		fmt.Printf("x is %d and it is zero\n", x)
	}
}
