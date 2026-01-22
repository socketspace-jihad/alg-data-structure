package ds

import (
	"fmt"
)

type node struct {
	val  int
	next *node
}

func newnode(val int) *node {
	return &node{
		val: val,
	}
}

func (n *node) traverse(target int) {
	root := n
	for root.next != nil {
		if root.val == target {
			return
		}
		root = root.next
	}
	root.next = newnode(target)
}

type graph struct {
	arr    []*node
	cap    int
	length int
}

func newgraph(cap int) *graph {
	return &graph{
		arr:    make([]*node, cap),
		cap:    cap,
		length: 0,
	}
}

func (g *graph) inValidRange(src, target int) bool {
	if src < 0 || src > g.cap-1 || target < 0 || target > g.cap-1 {
		return false
	}
	return true
}

func (g *graph) linkNode(src int, target int) {
	if ok := g.inValidRange(src, target); !ok {
		return
	}
	if g.arr[src] == nil {
		g.arr[src] = newnode(target)
		return
	}
	g.arr[src].traverse(target)
}

func (g *graph) neighboor(src int) {
	root := g.arr[src]
	for root != nil {
		fmt.Println(root.val)
		root = root.next
	}
}

func (g *graph) deleteConnection(src, target int) {
	if ok := g.inValidRange(src, target); !ok {
		return
	}
	root := g.arr[src]
	if root == nil {
		return
	}
	if root.val == target {
		g.arr[src] = root.next
		return
	}
	for root.next != nil {
		if root.next.val == target {
			root.next = root.next.next
			return
		}
	}
}

type CircularQueue[T any] struct {
	arr    []T
	cap    int
	length int
	high   int
	low    int
}

func newcicularqueue[T any](cap int) *CircularQueue[T] {
	return &CircularQueue[T]{
		arr: make([]T, cap),
		cap: cap,
	}
}

func (c *CircularQueue[T]) isFull() bool {
	if c.length == c.cap {
		return true
	}
	return false
}

func (c *CircularQueue[T]) isEmpty() bool {
	if c.low == c.high {
		return true
	}
	return false
}

func (c *CircularQueue[T]) push(val T) {
	if c.isFull() {
		fmt.Println("queue is full")
		return
	}
	index := c.high % c.cap
	c.arr[index] = val
	c.high++
	c.length++
}

func (c *CircularQueue[T]) pop() T {
	var d T
	if c.isEmpty() {
		fmt.Println("queue is empty")
		return d
	}
	index := c.low % c.cap
	c.low++
	c.length--
	return c.arr[index]
}

func (g *graph) bfs() {
	seen := make([]int, g.cap)
	q := newcicularqueue[int](100)
	i := 0
	q.push(i)
	for !q.isEmpty() {
		n := q.pop()
		if seen[n] == 0 {
			fmt.Println(n)
			seen[n] = 1
			if g.arr[n] != nil {
				root := g.arr[n]
				for root != nil {
					if seen[root.val] == 0 {
						q.push(root.val)
					}
					root = root.next
				}
			}
		}
	}
}

type stack[T any] struct {
	arr    []T
	cap    int
	length int
}

func newstack[T any](cap int) *stack[T] {
	return &stack[T]{
		arr:    make([]T, cap),
		cap:    cap,
		length: 0,
	}
}

func (s *stack[T]) isFull() bool {
	if s.length == s.cap {
		return true
	}
	return false
}

func (s *stack[T]) isEmpty() bool {
	if s.length == 0 {
		return true
	}
	return false
}

func (s *stack[T]) push(val T) {
	if s.isFull() {
		return
	}
	s.arr[s.length] = val
	s.length++
}

func (s *stack[T]) pop() T {
	var d T
	if s.isEmpty() {
		return d
	}
	d = s.arr[s.length-1]
	s.length--
	return d
}

func (g *graph) dfs(idx int, seen []int) {
	if idx > g.cap-1 {
		return
	}
	if seen[idx] == 0 {
		fmt.Println(idx)
		seen[idx] = 1
	}
	if g.arr[idx] == nil {
		return
	}
	root := g.arr[idx]
	for root != nil {
		if seen[root.val] == 0 {
			g.dfs(root.val, seen)
		}
		root = root.next
	}
}

/*

	 0
  / \ \
 1   2 6
 \   /
	 3
	 \
   4
	  \
		 5
*/
