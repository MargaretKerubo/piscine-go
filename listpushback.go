package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	newNode := &NodeL{Data: data} // Create a new node

	if l.Head == nil { // Case 1: empty list
		l.Head = newNode
		l.Tail = newNode
	} else { // Case 2: list already has elements
		l.Tail.Next = newNode // Link the current tail to the new node
		l.Tail = newNode      // Update tail to point to the new node
	}
}
