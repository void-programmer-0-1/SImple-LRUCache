package main

import "fmt"

type Node struct {
	data int
	prev *Node
	next *Node
}

type DoublyLinkedList struct {
	size int
	head *Node
	tail *Node
}

func (dll *DoublyLinkedList) PushFront(val int) {

	newNode := &Node{data: val, prev: nil, next: nil}

	if dll.head == nil {
		dll.head = newNode
		dll.tail = newNode
		dll.size = 1
		return 
	}

	newNode.next = dll.head
	dll.head.prev = newNode
	dll.head = newNode
	dll.size++
}

func (dll *DoublyLinkedList) PushBack(val int) {

	newNode := &Node{data: val, prev: nil, next: nil}

	if dll.tail == nil {
		dll.head = newNode
		dll.tail = newNode
		dll.size = 1
		return 
	}

	newNode.prev = dll.tail
	dll.tail.next = newNode
	dll.tail = newNode
	dll.size++
}

func (dll *DoublyLinkedList) Remove(node *Node) {

	if dll.head == nil || dll.tail == nil {
		return
	}

	if node == nil {
		return
	}

	if dll.head == node {
		dll.head = node.next
	}

	if dll.tail == node {
		dll.tail = node.prev
	}

	if node.prev != nil {
		node.prev.next = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	}

}

func (dll *DoublyLinkedList) PrintForward() {
	curr := dll.head
	for curr != nil {
		fmt.Print(curr.data, " <-> ")
		curr = curr.next
	}
	fmt.Println("nil")
}

func (dll *DoublyLinkedList) PrintBackward() {
	curr := dll.tail
	for curr != nil {
		fmt.Print(curr.data, " <-> ")
		curr = curr.prev
	}
	fmt.Println("nil")
}

func main() {
	dll := &DoublyLinkedList{}

	dll.PushBack(10)
	dll.PushBack(20)
	dll.PushBack(30)
	dll.PrintForward()  // 10 <-> 20 <-> 30 <-> nil
	dll.PrintBackward() // 30 <-> 20 <-> 10 <-> nil

	dll.PushFront(5)
	dll.PrintForward() // 5 <-> 10 <-> 20 <-> 30 <-> nil

	// remove middle node (20)
	node := dll.head.next.next // points to 20
	dll.Remove(node)
	dll.PrintForward() // 5 <-> 10 <-> 30 <-> nil
}
