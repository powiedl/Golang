package main

func countOccurrences(s string, r rune) int {
  cnt :=0
	for _,char := range s {
		if char == r { cnt++ }
	}
	return cnt
}