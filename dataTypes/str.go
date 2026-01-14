package dataTypes

import (
	"fmt"
	"reflect"
)

func MainStr() {
	var a string = "Hello Go!"
	if n := "s"; reflect.TypeOf(n) == reflect.TypeOf(a) {
		fmt.Println("n is of type string")
	} else {
		fmt.Println("n is not of type string")
	}
}
