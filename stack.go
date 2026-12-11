package main

import "fmt"

type Stack struct {
	data []int
	size int
	ptr  int
}

func NewStack(size int) *Stack {
	return &Stack{
		data: make([]int, size),
		size: size,
		ptr:  -1,
	}
}

func (self *Stack) Push(data int) {
	if self.ptr+1 == self.size {
		return
	}
	self.ptr += 1
	self.data[self.ptr] = data
}

func (self *Stack) Pop() int {
	if self.ptr == -1 {
		return -1
	}

	data := self.data[self.ptr]

	self.ptr -= 1

	return data
}

func main() {
	stack := NewStack(3)

	stack.Push(1)
	stack.Push(2)
	stack.Push(4)
	stack.Push(3)

	for i := 0; i < stack.size; i++ {
		fmt.Println(stack.Pop())
	}
}
