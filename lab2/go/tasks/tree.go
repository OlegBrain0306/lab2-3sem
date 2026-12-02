package tasks

import (
	"errors"
	"fmt"
	"io"

	"dbms/structures"
)

func recoverTree(input io.Reader, output io.Writer) error {
	var items structures.Array
	for {
		var token string
		if _, err := fmt.Fscan(input, &token); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		items.Push(token)
	}
	var tree structures.BinaryTree
	if err := tree.Load(&items); err != nil {
		return err
	}
	if !tree.RecoverSearchOrder() {
		return errors.New("cannot recover the tree with one swap")
	}
	tree.WriteLevelOrder(output)
	fmt.Fprintln(output)
	return nil
}
