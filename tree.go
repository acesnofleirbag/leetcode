package main

import "fmt"

type Node struct {
	data  int
	left  *Node
	right *Node
}

func NewNode(data int) *Node {
	return &Node{
		data:  data,
		left:  nil,
		right: nil,
	}
}

type Tree struct {
	root *Node
}

func PreOrderTraversal(node *Node) {
	if node == nil {
		return
	}

	fmt.Println(node.data)
	PreOrderTraversal(node.left)
	PreOrderTraversal(node.right)
}

func InOrderTraversal(node *Node) {
	if node == nil {
		return
	}

	InOrderTraversal(node.left)
	fmt.Println(node.data)
	InOrderTraversal(node.right)
}

func PostOrderTraversal(node *Node) {
	if node == nil {
		return
	}

	PostOrderTraversal(node.left)
	PostOrderTraversal(node.right)
	fmt.Println(node.data)
}

func main() {
	tree := Tree{root: NewNode(1)}

	tree.root.left = NewNode(5)
	tree.root.right = NewNode(7)
	tree.root.right.right = NewNode(4)
	tree.root.right.left = NewNode(3)

	// PreOrderTraversal(tree.root)
	// InOrderTraversal(tree.root)
	PostOrderTraversal(tree.root)
}
