package piscine

func ListLast(l *List) interface{} {
	if l.Head == nil {
		return nil
	}

	data := l.Tail.Data
	return data
}
