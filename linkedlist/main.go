package main

import (
	"fmt"
)

type Node struct {
	val  int
	next *Node
}

type LinkedList struct {
	head *Node
}

func (ll *LinkedList) Append(val int) {
	newNode := &Node{val: val, next: nil}

	if ll.head == nil {
		ll.head = newNode
		return
	}

	currNode := ll.head

	for currNode.next != nil {
		currNode = currNode.next
	}

	currNode.next = newNode
}

func (ll *LinkedList) Print() {
	currNode := ll.head
	for currNode != nil {
		fmt.Print(currNode.val, " -> ")
		currNode = currNode.next
	}
	fmt.Println("nil")
}

func (ll *LinkedList) Prepend(val int) {
	newHead := &Node{val: val, next: nil}
	newHead.next = ll.head
	ll.head = newHead
}

func (ll *LinkedList) Search(val int) bool {
	currNode := ll.head
	for currNode.next != nil {
		if currNode.val == val {
			return true
		}
		currNode = currNode.next
	}
	return false
}

func (ll *LinkedList) Delete(val int) {

	if ll.head == nil {
		return
	}

	if ll.head.val == val {
		ll.head = ll.head.next
		return
	}

	currNode := ll.head.next
	prevNode := ll.head

	for currNode != nil {
		if currNode.val == val {
			prevNode.next = currNode.next
			return
		}
		prevNode = currNode
		currNode = currNode.next
	}
}

func main() {
	var ll LinkedList

	ll.Append(10)
	ll.Append(20)
	ll.Append(30)
	ll.Print()

	ll.Prepend(5)
	ll.Print()

	fmt.Println("Search 20:", ll.Search(20))
	fmt.Println("Search 99:", ll.Search(99))

	ll.Delete(20)
	ll.Print()
}
