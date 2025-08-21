package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListRemoveIf(l *List, data_ref interface{}) {
	if l.Head == nil {
		return
	}

	if l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	if l.Head == nil {
		l.Tail = nil
		return
	}

	curr := l.Head
	for curr.Next != nil {
		if curr.Next.Data == data_ref {
			curr.Next = curr.Next.Next
			if curr.Next == nil {
				l.Tail = curr
			}
		} else {
			curr = curr.Next
		}
	}
}
