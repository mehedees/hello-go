package main

import (
	"fmt"
	"strconv"
	"strings"
)

func calculateMinuteOfDay(str_time string) int {
	time := str_time[:5]
	partOfDay := strings.ToLower(str_time[len(str_time)-2:])
	hour, min := func(time string) (int, int) {
		time_parts := strings.Split(time, ".")
		hour, _ := strconv.Atoi(time_parts[0])
		min, _ := strconv.Atoi(time_parts[1])
		return hour, min
	}(time)
	if partOfDay == "am" {
		if hour == 12 {
			hour = 0
		}
	} else {
		if hour != 12 {
			hour += 12
		}
	}
	return hour*60 + min
}

func countMinutes(input_str string, out chan<- string) {
	times := strings.Split(input_str, "-")
	startMinutes := calculateMinuteOfDay(times[0])
	endMinuites := calculateMinuteOfDay(times[1])
	minutesElapsed := endMinuites - startMinutes
	if minutesElapsed < 0 {
		out <- "Minutes elapsed for " + input_str + ": " + strconv.Itoa(minutesElapsed+1440)
	} else {
		out <- "Minutes elapsed for " + input_str + ": " + strconv.Itoa(minutesElapsed)
	}
}

func main() {
	countedMinutes := make(chan string, 3)
	go countMinutes("10.30am-12.30pm", countedMinutes)
	go countMinutes("10.30pm-12.30pm", countedMinutes)
	go countMinutes("12.30pm-11.55am", countedMinutes)

	// res := <-countedMinutes
	for i := 0; i < 3; i++ {
		fmt.Println(<-countedMinutes)
	}

	// fmt.Println("Minutes elapsed for", "10.30am-12.30pm", ":", countMinutes("10.30am-12.30pm"))
	// fmt.Println("Minutes elapsed for", "10.30pm-12.30pm", ":", countMinutes("10.30pm-12.30pm"))
	// fmt.Println("Minutes elapsed for", "12.30pm-11.55am", ":", countMinutes("12.30pm-11.55am"))
}
