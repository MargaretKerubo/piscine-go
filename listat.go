package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	curr := l
	index := 0

	for curr != nil {
		if index == pos {
			return curr
		}
		curr = curr.Next
		index++
	}
	return nil
}
