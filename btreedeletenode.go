package piscine

type TreeNode struct {
    Left, Right, Parent *TreeNode
    Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
    if root == nil {
        return &TreeNode{Data: data}
    }
    if data < root.Data {
        if root.Left == nil {
            root.Left = &TreeNode{Data: data, Parent: root}
        } else {
            BTreeInsertData(root.Left, data)
        }
    } else {
        if root.Right == nil {
            root.Right = &TreeNode{Data: data, Parent: root}
        } else {
            BTreeInsertData(root.Right, data)
        }
    }
    return root
}

func BTreeSearchItem(root *TreeNode, data string) *TreeNode {
    if root == nil || root.Data == data {
        return root
    }
    if data < root.Data {
        return BTreeSearchItem(root.Left, data)
    }
    return BTreeSearchItem(root.Right, data)
}

func BTreeIsBinary(root *TreeNode) bool {
    return isBST(root, "", "")
}

func isBST(node *TreeNode, min, max string) bool {
    if node == nil {
        return true
    }
    if (min != "" && node.Data <= min) || (max != "" && node.Data >= max) {
        return false
    }
    return isBST(node.Left, min, node.Data) && isBST(node.Right, node.Data, max)
}

func BTreeApplyInorder(root *TreeNode, f func(string)) {
    if root == nil {
        return
    }
    BTreeApplyInorder(root.Left, f)
    f(root.Data)
    BTreeApplyInorder(root.Right, f)
}

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
    if node == nil {
        return root
    }

    if node.Left == nil && node.Right == nil {
        if node.Parent == nil {
            return nil
        }
        if node.Parent.Left == node {
            node.Parent.Left = nil
        } else {
            node.Parent.Right = nil
        }
        return root
    }

    if node.Left == nil || node.Right == nil {
        var child *TreeNode
        if node.Left != nil {
            child = node.Left
        } else {
            child = node.Right
        }

        child.Parent = node.Parent

        if node.Parent == nil {
            return child
        }

        if node.Parent.Left == node {
            node.Parent.Left = child
        } else {
            node.Parent.Right = child
        }

        return root
    }

    successor := node.Right
    for successor.Left != nil {
        successor = successor.Left
    }

    node.Data = successor.Data

    return BTreeDeleteNode(root, successor)
}