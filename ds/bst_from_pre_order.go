package ds

import "fmt"

func quicksort(arr []int, low, high int) {
	if low <= high {
		pivIdx := partition(arr, low, high)
		quicksort(arr, low, pivIdx-1)
		quicksort(arr, pivIdx+1, high)
	}
}

func partition(arr []int, low, pivIdx int) int {
	i := low - 1

	for low < pivIdx {
		if arr[low] < arr[pivIdx] {
			i++
			arr[low], arr[i] = arr[i], arr[low]
		}
		low++
	}
	i++
	arr[pivIdx], arr[i] = arr[i], arr[pivIdx]
	return i
}

type node struct {
	val   int
	left  *node
	right *node
}

func newnode(val int) *node {
	return &node{
		val: val,
	}
}

func (n *node) preorder(fn func(*node)) {
	if n == nil {
		return
	}
	fn(n)
	n.left.preorder(fn)
	n.right.preorder(fn)
}

func (n *node) inorder(fn func(*node)) {
	if n == nil {
		return
	}
	n.left.inorder(fn)
	fn(n)
	n.right.inorder(fn)
}

func getIndex(arr []int, target int) int {
	i := 0
	length := len(arr)
	for i < length {
		if arr[i] == target {
			return i
		}
		i++
	}
	return -1
}

func generateBST(preOrd []int, inOrd []int) *node {
	if preOrd == nil || inOrd == nil {
		return nil
	}
	length := len(preOrd)
	if length == 0 {
		return nil
	}
	if length == 1 {
		return newnode(preOrd[0])
	}
	root := newnode(preOrd[0])
	rootIndex := getIndex(inOrd, root.val)
	root.left = generateBST(preOrd[1:rootIndex+1], inOrd[:rootIndex])
	root.right = generateBST(preOrd[rootIndex+1:], inOrd[rootIndex+1:])
	return root
}

func main() {
	a := []int{1, 3, 6, 4, 2, 4, 5, 3}
	quicksort(a, 0, len(a)-1)
	fmt.Println(a)

	root := newnode(20)

	root.left = newnode(10)
	root.left.left = newnode(5)
	root.left.right = newnode(15)
	root.right = newnode(30)
	arrPreOrd := []int{}
	root.preorder(func(n *node) {
		arrPreOrd = append(arrPreOrd, n.val)
	})
	arrInOrd := make([]int, len(arrPreOrd))
	copy(arrInOrd, arrPreOrd)
	quicksort(arrInOrd, 0, len(arrInOrd)-1)
	fmt.Println("pre", arrPreOrd)
	fmt.Println("in", arrInOrd)
	newRoot := generateBST(arrPreOrd, arrInOrd)
	newRoot.inorder(func(n *node) {
		fmt.Println(n.val)
	})
}
