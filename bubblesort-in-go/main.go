package main

import "fmt"

// recebe o array e o tamanho do arry
func bubbleSort(array [10]int, n int) [10]int {
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if array[j] > array[j+1] {
				temp := array[j+1]
				array[j+1] = array[j]
				array[j] = temp
				swapped = true
			}
		}

		if swapped == false {
			break
		}
	}

	return array
}

func main() {
	b := [10]int{1, 45, 21, 42, 76, 23, 12, 54, 37, 12}
	result := bubbleSort(b, 10)
	fmt.Println(result)
}
