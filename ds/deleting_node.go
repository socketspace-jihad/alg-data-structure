package ds

import (
	"fmt"
)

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

func (n *node) push(val int) {
	root := n
	var child *node
	if val < root.val {
		child = root.left
	} else {
		child = root.right
	}

	for child != nil {
		root = child
		if val < root.val {
			child = root.left
		} else {
			child = root.right
		}
	}

	if val < root.val {
		root.left = newnode(val)
	} else {
		root.right = newnode(val)
	}

}

func (n *node) preorder() {
	if n == nil {
		return
	}
	fmt.Println(n.val)
	n.left.preorder()
	n.right.preorder()
}
func (n *node) inorder() {
	if n == nil {
		return
	}
	n.left.inorder()
	fmt.Println(n.val)
	n.right.inorder()
}

func (n *node) getLevel() int {
	if n == nil {
		return 0
	}
	left := n.left.getLevel() + 1
	right := n.right.getLevel() + 1
	if left > right {
		return left
	}
	return right
}

func (n *node) getHeight() int {
	level := n.getLevel()
	return level - 1
}

func (n *node) countNode() int {
	if n == nil {
		return 0
	}
	left := n.left.countNode()
	right := n.right.countNode()
	return left + right + 1
}

func (n *node) rpush(val int) {
	root := n
	if val < root.val {
		if root.left != nil {
			root.left.rpush(val)
		} else {
			root.left = newnode(val)
			return
		}
	} else {
		if root.right != nil {
			root.right.rpush(val)
		} else {
			root.right = newnode(val)
			return
		}
	}
}

func (n *node) inOrdPre() *node {
	root := n
	if root.left == nil {
		return nil
	}
	if root.left.right == nil {
		return root.left
	}
	inOrd := root.left.right
	for inOrd.right != nil {
		inOrd = inOrd.right
	}
	return inOrd
}

func (n *node) inOrdSuc() *node {
	root := n
	if root.right == nil {
		return nil
	}
	if root.right.left == nil {
		return root.right
	}
	inOrd := root.right.left
	for inOrd.left != nil {
		inOrd = inOrd.left
	}
	return inOrd
}

func (n *node) isLeaf() bool {
	return n.left == nil && n.right == nil
}

func deleteNode(n **node, target int) {
	root := n
	if target < (*root).val {
		if (*root).left != nil {
			deleteNode(&(*root).left, target)
		}
	} else if target > (*root).val {
		if (*root).right != nil {
			deleteNode(&(*root).right, target)
		}
	} else {
		// perform delete
		if (*root).isLeaf() {
			*root = nil
			return
		}

		if (*root).right != nil && (*root).left != nil {
			fmt.Println("is not leaf")
			if (*root).left.getHeight() > (*root).right.getHeight() {
				prec := (*root).inOrdPre()
				(*root).val = prec.val
				deleteNode(&(*root).left, prec.val)
			} else {
				succ := (*root).inOrdSuc()
				(*root).val = succ.val
				deleteNode(&(*root).right, succ.val)
			}
			return
		}

		if (*root).right != nil {
			*root = (*root).right
		}
		if (*root).left != nil {
			*root = (*root).left
		}
	}
}

func main() {
	root := newnode(20)
	root.push(10)
	root.push(15)
	root.push(16)
	root.rpush(5)
	root.push(1)
	root.rpush(40)
	root.preorder()
	fmt.Println("---")
	root.inorder()
	fmt.Println("height of tree", root.getHeight())
	fmt.Println("count nodes", root.countNode())
	deleteNode(&root, 15)
	deleteNode(&root, 20)
	fmt.Println(root.val)
	fmt.Println("----")
	root.inorder()
}
