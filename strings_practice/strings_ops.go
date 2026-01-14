package strings_practice

import (
	"fmt"
	"strings"
)

func PracticeStrings() {
	fmt.Println("=== Basic String Operations ===")
	s1 := "Hello"
	s2 := "Go"

	// Concatenation
	full := s1 + ", " + s2 + "!"
	fmt.Println("Concatenated:", full)

	// Length (number of bytes)
	fmt.Println("Length of 'Hello':", len(s1))
	fmt.Println("Length of Go: ", len(s2))

	// Indexing (returns byte value)
	fmt.Printf("First character of '%s': %c (byte: %v)\n", s1, s1[0], s1[0])

	fmt.Println("\n=== The 'strings' Package ===")

	phrase := "Go is efficient, reliable, and powerful."

	// Contains
	fmt.Println("Contains 'efficient'?", strings.Contains(phrase, "efficient"))

	// Replace
	replaced := strings.ReplaceAll(phrase, "efficient", "fast")
	fmt.Println("Replaced:", replaced)

	// ToUpper / ToLower
	fmt.Println("Uppercase:", strings.ToUpper(s1))

	// Prefix / Suffix
	fmt.Println("Has prefix 'Go'?", strings.HasPrefix(phrase, "Go"))

	// Split and Join
	words := strings.Split(phrase, " ")
	fmt.Println("Split into words:", words)

	joined := strings.Join(words, "-")
	fmt.Println("Joined with dashes:", joined)
}
