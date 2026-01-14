package conditionals

import "fmt"

func SwitchCasePractice() {
	switch day := "friday"; day {
	case "sunday", "monday", "tuesday", "wednesday", "thursday":
		{
			fmt.Println("Weekday")
			fmt.Printf("Day: %s\n", day)
		}
	case "friday", "saturday":
		{
			fmt.Println("Weekend")
			fmt.Printf("Day: %s\n", day)
		}
	default:
		fmt.Println("Invalid day")
	}
}

func TagLessSwitchCasePractice() {
	switch {
	case 1 > 2:
		fmt.Println("1 is less than 2?")
	case 2 > 1:
		fmt.Println("2 is greater than 1?")
	default:
		fmt.Println("1 is equal to 2?")
	}
}
