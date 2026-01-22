package ds

import (
	"fmt"
	"math"
)

func pow(num int, basePow int) int {
	result := 1
	for i := 0; i < basePow; i++ {
		result = result * num
	}
	return result
}

type treenode struct {
	arr    []int
	length int
}

func newtreenode() *treenode {
	return &treenode{
		arr:    []int{0},
		length: 0,
	}
}

func (t *treenode) leftchild(idx int) int {
	return (2 * idx) + 1
}

func (t *treenode) rightchild(idx int) int {
	return (2 * idx) + 2
}

func (t *treenode) parent(idx int) int {
	return (idx - 1) / 2
}

func (t *treenode) push(val int) {

	if t.length == 0 {
		t.arr[0] = val
		t.length++
		return
	}

	i := 0
	for i < t.length {
		if val < t.arr[i] {
			i = t.leftchild(i)
		} else {
			i = t.rightchild(i)
		}
		if i < t.length && t.arr[i] == 0 {
			break
		}
	}

	diff := i - (t.length - 1)
	for j := 0; j < diff; j++ {
		t.arr = append(t.arr, 0)
		t.length++
	}
	t.arr[i] = val
}

func (t *treenode) print() {
	for _, el := range t.arr {
		fmt.Println(el)
	}
}

func maxNumNodes(height int) int {
	return (pow(2, height+1)) - 1
}

func minNodes(height int) int {
	return height + 1
}

func minHeight(nodes int) int {
	return math.Log(nodes+1) - 1
}

func main() {
	root := newtreenode()
	root.push(10)
	root.push(20)
	root.push(5)
	root.push(25)
	root.push(15)
	root.print()
	fmt.Println(maxNumNodes(3))
}
