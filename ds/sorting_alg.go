package main

import (
	"fmt"
	"math"
)

func bubbleSort(arr []int) []int {
	if arr == nil {
		return nil
	}
	length := len(arr)
	if length <= 1 {
		return arr
	}
	newArr := make([]int, length)
	copy(newArr, arr)
	for i := 0; i < length-1; i++ {
		for j := i; j < length; j++ {
			if newArr[i] > newArr[j] {
				newArr[i], newArr[j] = newArr[j], newArr[i]
			}
		}
	}
	return newArr
}

func insertionSort(arr []int) []int {
	if arr == nil {
		return nil
	}
	length := len(arr)
	if length <= 1 {
		return arr
	}

	newArr := make([]int, length)
	copy(newArr, arr)
	i := 1
	for i < length {
		j := i
		k := i - 1
		for k >= 0 && newArr[j] < newArr[k] {
			newArr[k], newArr[j] = newArr[j], newArr[k]
			j--
			k--
		}
		i++
	}

	return newArr
}

func findMinIdx(arr []int) int {
	min := math.MaxInt
	index := 0
	for i, el := range arr {
		if el < min {
			min = el
			index = i
		}
	}
	return index
}

func selectionSort(arr []int) []int {
	if arr == nil {
		return nil
	}
	length := len(arr)
	if length <= 1 {
		return arr
	}
	newArr := make([]int, length)
	copy(newArr, arr)
	i := 0
	for i < length {
		idxMin := findMinIdx(newArr[i:])
		newArr[i], newArr[idxMin+i] = newArr[idxMin+i], newArr[i]
		i++
	}
	return newArr
}

func quicksort(arr []int, low, high int) {
	if low < high {
		pivIndex := partition(arr, low, high)
		quicksort(arr, low, pivIndex-1)
		quicksort(arr, pivIndex+1, high)
	}
}

func partition(arr []int, low, pivIndex int) int {
	i := low - 1
	for low < pivIndex {
		if arr[low] < arr[pivIndex] {
			i++
			arr[i], arr[low] = arr[low], arr[i]
		}
		low++
	}
	i++
	arr[pivIndex], arr[i] = arr[i], arr[pivIndex]
	return i
}

func merge(left []int, right []int) []int {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}
	leftLength := len(left)
	rightLength := len(right)
	if leftLength == 0 {
		return right
	}
	if rightLength == 0 {
		return left
	}
	arr := make([]int, leftLength+rightLength)
	i := 0
	j := 0
	k := 0
	for i < leftLength && j < rightLength {
		if left[i] < right[j] {
			arr[k] = left[i]
			i++
		} else {
			arr[k] = right[j]
			j++
		}
		k++
	}
	for i < leftLength {
		arr[k] = left[i]
		i++
		k++
	}
	for j < rightLength {
		arr[k] = right[j]
		j++
		k++
	}
	return arr
}

func mergeSort(arr []int) []int {
	if arr == nil {
		return nil
	}

	length := len(arr)
	if length <= 1 {
		return arr
	}
	mid := length / 2
	left := mergeSort(arr[:mid])
	right := mergeSort(arr[mid:])

	return merge(left, right)
}

func findMax(arr []int) int {
	max := math.MinInt
	for _, el := range arr {
		if el > max {
			max = el
		}
	}
	return max
}

func countSort(arr []int) []int {
	if arr == nil {
		return nil
	}
	length := len(arr)
	if length <= 1 {
		return arr
	}
	newArr := make([]int, length)
	copy(newArr, arr)
	counter := make([]int, findMax(newArr)+1)
	for _, el := range newArr {
		counter[el]++
	}
	i := 0
	for j, el := range counter {
		for el > 0 {
			newArr[i] = j
			el--
			i++
		}
	}
	return newArr
}

func shellsort(arr []int) []int {
	if arr == nil {
		return nil
	}
	length := len(arr)
	if length <= 1 {
		return arr
	}
	newArr := make([]int, length)
	copy(newArr, arr)

	gap := length / 2

	for gap > 0 {
		i := 0
		iGap := i + gap
		for iGap < length {

			if newArr[iGap] < newArr[i] {
				j := i - gap
				k := i
				newArr[iGap], newArr[i] = newArr[i], newArr[iGap]
				for j >= 0 && newArr[k] < newArr[j] {
					newArr[k], newArr[j] = newArr[j], newArr[k]
					j = j - gap
					k = k - gap
				}
			}
			i = i + gap
			iGap = i + gap
		}
		gap = gap / 2
	}

	return newArr
}

func main() {
	arr := []int{9, 5, 16, 8, 13, 6, 12, 10, 4, 2, 3}
	newArr := bubbleSort(arr)
	fmt.Println(newArr)
	newArr2 := insertionSort(arr)
	fmt.Println(newArr2)
	newArr3 := selectionSort(arr)
	fmt.Println(newArr3)
	newArr4 := make([]int, len(arr))
	copy(newArr4, arr)
	quicksort(newArr4, 0, len(newArr4)-1)
	fmt.Println(newArr4)

	newArr5 := mergeSort(arr)
	fmt.Println(newArr5)

	newArr6 := countSort(arr)
	fmt.Println(newArr6)

	newArr7 := shellsort(arr)
	fmt.Println(newArr7)
}
