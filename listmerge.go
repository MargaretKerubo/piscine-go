package piscine

func ListMerge(l1 *List, l2 *List) {
	if l2.Head == nil {
		return
	}

	for node := l2.Head; node != nil; node = node.Next {
		if l1.Head == nil {
			l1.Head = node
			l1.Tail = node
		} else {
			l1.Tail.Next = node
			l1.Tail = node
		}
	}
}
