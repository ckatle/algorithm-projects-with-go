package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// Get the number of items and maximum item value.
	var numItems, maxValue int
	fmt.Printf("# Items: ")
	_, _ = fmt.Scanln(&numItems)
	fmt.Printf("Max: ")
	_, _ = fmt.Scanln(&maxValue)

	// Make and display an unsorted slice.
	slice := makeRandomSlice(numItems, maxValue)
	printSlice(slice, 40)
	fmt.Println()

	// Sort and display the result.
	bubbleSort(slice)
	printSlice(slice, 40)

	// Verify that it's sorted.
	checkSorted(slice)
}

// Make a slice containing pseudorandom numbers in [0, max).
func makeRandomSlice(numItems, max int) []int {
	slice := make([]int, numItems)
	for i := range slice {
		slice[i] = rand.IntN(max)
	}

	return slice
}

// Print at most numItems items.
func printSlice(slice []int, numItems int) {
	if len(slice) <= numItems {
		fmt.Println(slice)
	} else {
		fmt.Println(slice[:numItems])
	}
}

// Verify that the slice is sorted.
func checkSorted(slice []int) {
	n := len(slice)
	for i := 0; i < n-1; i++ {
		if slice[i] > slice[i+1] {
			fmt.Println("The slice is NOT sorted!")
			return
		}
	}
	fmt.Println("The slice is sorted")
}

// Use bubble sort to sort the slice.
func bubbleSort(slice []int) {
	n := len(slice)
	for {
		swapped := false
		for i := 0; i < n-1; i++ {
			if slice[i] > slice[i+1] {
				slice[i], slice[i+1] = slice[i+1], slice[i]
				swapped = true
			}
		}
		if !swapped {
			return
		}
	}
}
