package main

import (
	"fmt"
)

type heap struct {
	arr    []int
	length int
}

func getParent(idx int) int {
	return (idx - 1) / 2
}

func getLeftChild(idx int) int {
	return (idx * 2) + 1
}

func getRightChild(idx int) int {
	return (idx * 2) + 2
}

func heapify(arr []int, idx int) {
	if idx <= 0 {
		return
	}
	parent := getParent(idx)
	if arr[idx] < arr[parent] {
		arr[idx], arr[parent] = arr[parent], arr[idx]
		heapify(arr, parent)
	}
	return
}

func createMinHeap(arr []int) *heap {
	if arr == nil {
		return nil
	}
	length := len(arr)
	h := &heap{
		arr:    arr,
		length: length,
	}
	if length <= 1 {
		return h
	}
	heapLength := 1
	for heapLength < length {
		heapify(h.arr, heapLength)
		heapLength++
	}
	return h
}

func bubbleDown(arr []int, idx int, length int) []int {
	left := getLeftChild(idx)
	right := getRightChild(idx)
	if left > length-2 {
		return arr
	}
	if arr[left] == 0 {
		return arr
	}
	if arr[right] == 0 {
		if arr[left] < arr[idx] {
			arr[left], arr[idx] = arr[idx], arr[left]
			return bubbleDown(arr, left, length)
		}
	}
	if arr[left] < arr[idx] && arr[left] < arr[right] {
		arr[left], arr[idx] = arr[idx], arr[left]
		return bubbleDown(arr, left, length)
	}
	if arr[right] < arr[idx] && arr[right] < arr[left] {
		arr[right], arr[idx] = arr[idx], arr[right]
		return bubbleDown(arr, right, length)
	}
	return arr
}

func pop(h *heap) int {
	if h == nil {
		return 0
	}
	if h.arr == nil {
		return 0
	}
	switch h.length {
	case 0:
		return 0
	case 1:
		h.arr[0] = 0
		h.length--
		return h.arr[0]
	}
	val := h.arr[0]
	h.arr[0] = h.arr[h.length-1]
	h.arr[h.length-1] = 0
	h.arr = bubbleDown(h.arr, 0, h.length)
	h.length--
	return val
}

func push(h *heap, val int) {
	h.arr[h.length] = val
	h.length++
	heapify(h.arr, h.length-1)
}

func main() {
	arr := []int{5, 3, 10, 4, 12, 1}
	heap := createMinHeap(arr)
	fmt.Println(heap)
	fmt.Println(pop(heap))
	fmt.Println(heap)
	fmt.Println(pop(heap))
	fmt.Println(heap)
	fmt.Println(pop(heap))
	fmt.Println(heap)
	push(heap, 1)
	fmt.Println(heap)
}
