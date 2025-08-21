package piscine

func ListReverse(l *List) {
	var prev *NodeL
	curr := l.Head
	l.Tail = l.Head // old head becomes new tail

	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}

	l.Head = prev
}
