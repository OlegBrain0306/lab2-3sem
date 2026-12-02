package structures

import (
	"errors"
	"io"
	"strconv"
)

type treeNode struct {
	data        int
	left, right *treeNode
}

// BinaryTree переносит узел и загрузку по уровням из дерева ЛР1 на Go.
type BinaryTree struct {
	root  *treeNode
	count int
}

func (t *BinaryTree) Load(items *Array) error {
	t.root, t.count = nil, 0
	if items.Len() == 0 {
		return nil
	}
	token, _ := items.Get(0)
	if token == "#" && items.Len() == 1 {
		return nil
	}
	value, err := strconv.ParseInt(token, 10, 32)
	if err != nil {
		return err
	}

	nodes := make([]*treeNode, items.Len())
	nodes[0] = &treeNode{data: int(value)}
	head, tail, index := 0, 1, 1
	for head < tail && index < items.Len() {
		parent := nodes[head]
		head++
		for _, branch := range [2]**treeNode{&parent.left, &parent.right} {
			token, ok := items.Get(index)
			if !ok {
				break
			}
			index++
			if token == "#" {
				continue
			}
			value, err = strconv.ParseInt(token, 10, 32)
			if err != nil {
				return err
			}
			child := &treeNode{data: int(value)}
			*branch = child
			nodes[tail] = child
			tail++
		}
	}
	if index != items.Len() {
		return errors.New("invalid level-order tree")
	}
	t.root, t.count = nodes[0], tail
	return nil
}

func (t *BinaryTree) RecoverSearchOrder() bool {
	path := make([]*treeNode, t.count)
	var first, second *treeNode

	scan := func(findSwapped bool) bool {
		current := t.root
		var previous *treeNode
		depth := 0
		for current != nil || depth != 0 {
			for current != nil {
				path[depth] = current
				depth++
				current = current.left
			}
			depth--
			current = path[depth]
			if previous != nil && previous.data >= current.data {
				if !findSwapped {
					return false
				}
				if first == nil {
					first = previous
				}
				second = current
			}
			previous = current
			current = current.right
		}
		return true
	}

	scan(true)
	if first == nil {
		return true
	}
	first.data, second.data = second.data, first.data
	if scan(false) {
		return true
	}
	first.data, second.data = second.data, first.data
	return false
}

func (t *BinaryTree) WriteLevelOrder(output io.Writer) {
	if t.root == nil {
		io.WriteString(output, "#")
		return
	}
	var result Array
	result.Push(strconv.Itoa(t.root.data))
	nodes := make([]*treeNode, t.count)
	nodes[0] = t.root
	head, tail, skipped := 0, 1, 0
	for head < tail {
		parent := nodes[head]
		head++
		for _, child := range [2]*treeNode{parent.left, parent.right} {
			if child == nil {
				skipped++
				continue
			}
			for skipped > 0 {
				result.Push("#")
				skipped--
			}
			result.Push(strconv.Itoa(child.data))
			nodes[tail] = child
			tail++
		}
	}
	result.WriteTo(output, " ")
}
