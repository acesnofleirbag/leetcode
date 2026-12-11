package main

import "fmt"

type Node struct {
	data int
	next *Node
}

func NewNode(data int) *Node {
	return &Node{
		data: data,
		next: nil,
	}
}

type List struct {
	root *Node
}

func Append(list *List, node *Node) {
	ptr := list.root

	for ptr.next != nil {
		ptr = ptr.next
	}

	ptr.next = node
}

func main() {
	list := List{root: NewNode(1)}

	Append(&list, NewNode(2))
	Append(&list, NewNode(3))

	ptr := list.root

	for ptr != nil {
		fmt.Println(ptr.data)
		ptr = ptr.next
	}
}
