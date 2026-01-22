package main

import "fmt"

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

func getIndex(arr []node, target int) int {
	i := 0
	length := len(arr)
	for i < length {
		if target == arr[i].val {
			return i
		}
		i++
	}
	return -1
}

func generateTree(preOrd []node, inOrd []node) *node {
	if preOrd == nil || inOrd == nil {
		return nil
	}
	length := len(preOrd)
	if length == 0 {
		return nil
	}
	if length == 1 {
		return newnode(preOrd[0].val)
	}
	root := newnode(preOrd[0].val)
	rootIdx := getIndex(inOrd, preOrd[0].val)
	root.right = generateTree(preOrd[1:rootIdx+1], inOrd[:rootIdx])
	root.left = generateTree(preOrd[rootIdx+1:], inOrd[rootIdx+1:])
	return root
}

func main() {
	root := newnode(10)
	root.left = newnode(20)
	root.left.right = newnode(30)
	root.left.left = newnode(15)
	root.right = newnode(35)
	root.right.right = newnode(40)
	preOrd := []node{}
	inOrd := []node{}
	root.preorder(func(n *node) {
		preOrd = append(preOrd, *n)
	})
	root.inorder(func(n *node) {
		inOrd = append(inOrd, *n)
	})
	fmt.Println(preOrd)
	fmt.Println(inOrd)
	newRoot := generateTree(preOrd, inOrd)
	newRoot.preorder(func(n *node) {
		fmt.Println(n.val)
	})
	fmt.Println(newRoot.left.left)
	fmt.Println(newRoot.left.right)
	fmt.Println(newRoot.right.left)

}
