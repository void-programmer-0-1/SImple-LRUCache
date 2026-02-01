package main

import "fmt"

type Node struct {
	key   int
	value int
	prev  *Node
	next  *Node
}

type LRUCache struct {
	capacity int
	cache    map[int]*Node
	head     *Node
	tail     *Node
}

func Constructor(capacity int) *LRUCache {

	head := &Node{}
	tail := &Node{}

	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[int]*Node),
		head:     head,
		tail:     tail,
	}

}

func (l *LRUCache) remove(node *Node) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (l *LRUCache) insertFront(node *Node) {
	firstNode := l.head.next
	node.prev = l.head
	node.next = firstNode
	l.head.next = node
	firstNode.prev = node
}

func (l *LRUCache) moveToFront(node *Node) {
	l.remove(node)
	l.insertFront(node)
}

func (l *LRUCache) popLRU() *Node {
	lru := l.tail.prev
	l.remove(lru)
	return lru
}

func (l *LRUCache) Get(key int) int {

	if node, ok := l.cache[key]; ok {
		l.moveToFront(node)
		return node.value
	}

	return -1
}

func (l *LRUCache) Put(key int, value int) {

	if node, ok := l.cache[key]; ok {
		node.value = value
		l.moveToFront(node)
		return
	}

	newNode := &Node{key: key, value: value}

	l.cache[key] = newNode
	l.insertFront(newNode)

	if len(l.cache) > l.capacity {
		lruNode := l.popLRU()
		delete(l.cache, lruNode.key)
	}
}

func main() {
	lru := Constructor(2)

	lru.Put(1, 100)
	lru.Put(2, 200)

	fmt.Println(lru.Get(1)) // 100 (1 becomes MRU)

	lru.Put(3, 300)         // evicts key=2 (LRU)
	fmt.Println(lru.Get(2)) // -1

	fmt.Println(lru.Get(3)) // 300
	fmt.Println(lru.Get(1)) // 100
}
