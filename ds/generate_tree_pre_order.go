package ds

import "fmt"

type node struct {
	val   int
	left  *node
	right *node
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

func newnode(val int) *node {
	return &node{
		val: val,
	}
}

/*

			10
		 /  \
	 20    35
  /  \      \
 15 	 30     40

*/

func findIndexAt(arr []int, target int) int {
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

func generateTree(preOrd []int, inOrd []int) *node {
	if preOrd == nil || inOrd == nil {
		return nil
	}
	length := len(preOrd)
	if length == 0 {
		return nil
	}
	if length == 1 {
		return &node{
			val: preOrd[0],
		}
	}
	root := newnode(preOrd[0])
	rootIndex := findIndexAt(inOrd, root.val)
	root.left = generateTree(preOrd[1:rootIndex+1], inOrd[:rootIndex])
	root.right = generateTree(preOrd[rootIndex+1:], inOrd[rootIndex+1:])
	return root
}

func main() {
	root := newnode(10)
	root.left = newnode(20)
	root.left.right = newnode(30)
	root.left.left = newnode(15)
	root.right = newnode(35)
	root.right.right = newnode(40)
	arrPreOrder := []int{}
	arrInOrder := []int{}
	root.preorder(func(n *node) {
		arrPreOrder = append(arrPreOrder, n.val)
	})
	root.inorder(func(n *node) {
		arrInOrder = append(arrInOrder, n.val)
	})
	fmt.Println("pre:", arrPreOrder)
	fmt.Println("in:", arrInOrder)

	newRoot := generateTree(arrPreOrder, arrInOrder)
	newRoot.preorder(func(n *node) {
		fmt.Println(n.val)
	})
}
