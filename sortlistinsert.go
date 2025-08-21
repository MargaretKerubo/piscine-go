package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	newNode := &NodeI{Data: data_ref}

	// Case 1: empty list or insert at the front
	if l == nil || data_ref <= l.Data {
		newNode.Next = l
		return newNode
	}

	// Case 2: insert somewhere after the head
	curr := l
	for curr.Next != nil && curr.Next.Data < data_ref {
		curr = curr.Next
	}

	// Insert newNode after curr
	newNode.Next = curr.Next
	curr.Next = newNode

	return l
}
