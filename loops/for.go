package loops

import "fmt"

func ForPractice() {
	fmt.Println("--- Standard For Loop ---")
	for i := 0; i < 5; i++ {
		fmt.Printf("%5d(%T, %t)\n", i, i, i%2 == 0)
	}

	fmt.Println("\n--- While-style For Loop ---")
	j := 0
	for j < 5 {
		fmt.Println(j)
		j++
	}

	fmt.Println("\n--- Infinite Loop with Break ---")
	k := 0
	for {
		if k >= 5 {
			break
		}
		fmt.Println(k)
		k++
	}

	fmt.Println("\n--- Range Loop (Slices) ---")
	nums := []int{10, 20, 30}
	for index, value := range nums {
		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}
}
