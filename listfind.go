package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	if l.Head == nil {
		return nil
	}

	var found *interface{}
	for node := l.Head; node != nil; node = node.Next {
		if comp(ref, node.Data) {
			found = &node.Data
			break
		}
	}
	return found
}
