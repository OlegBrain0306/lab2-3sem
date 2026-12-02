package tasks

import (
	"errors"
	"fmt"
	"io"
	"strconv"

	"dbms/structures"
)

func measure(output io.Writer, keys *structures.Array, name string, probing structures.Probing, count int) error {
	table := structures.NewHashTable[int](probing)
	for i := 0; i < count; i++ {
		key, _ := keys.Get(i)
		table.Put(key, i)
	}
	insertion := table.ProbeCount()
	table.ResetProbeCount()
	for i := 0; i < count; i++ {
		key, _ := keys.Get(i)
		if _, ok := table.Find(key); !ok {
			return errors.New("benchmark key is missing")
		}
	}
	hits := table.ProbeCount()
	table.ResetProbeCount()
	for i := 0; i < count; i++ {
		if _, ok := table.Find("missing_" + strconv.Itoa(i)); ok {
			return errors.New("unexpected benchmark key")
		}
	}
	n := float64(count)
	fmt.Fprintf(output, "%d,%s,%.3f,%.3f,%.3f\n", count, name,
		float64(insertion)/n, float64(hits)/n, float64(table.ProbeCount())/n)
	return nil
}

func benchmark(output io.Writer) error {
	sizes := [3]int{192, 768, 3072}
	var keys structures.Array
	for i := 0; i < sizes[2]; i++ {
		keys.Push("employee_" + strconv.Itoa(i))
	}
	fmt.Fprintln(output, "n,method,insert_probes,hit_probes,miss_probes")
	for _, count := range sizes {
		if err := measure(output, &keys, "linear", structures.Linear, count); err != nil {
			return err
		}
		if err := measure(output, &keys, "double", structures.DoubleHash, count); err != nil {
			return err
		}
	}
	return nil
}

type employee struct {
	manager      int
	pending      int
	subordinates int
}

func employees(input io.Reader, output io.Writer) error {
	var pairs int
	if _, err := fmt.Fscan(input, &pairs); err != nil || pairs < 0 {
		return errors.New("invalid number of pairs")
	}

	indices := structures.NewHashTable[int](structures.DoubleHash)
	var names structures.Array
	staff := make([]employee, pairs*2)
	idOf := func(name string) int {
		if id, ok := indices.Find(name); ok {
			return id
		}
		id := names.Len()
		names.Push(name)
		indices.Put(name, id)
		staff[id].manager = -1
		return id
	}
	for i := 0; i < pairs; i++ {
		var person, manager string
		if _, err := fmt.Fscan(input, &person, &manager); err != nil {
			return err
		}
		child, parent := idOf(person), idOf(manager)
		assigned := staff[child].manager
		if assigned >= 0 && assigned != parent {
			return errors.New("multiple managers")
		}
		if assigned == -1 {
			staff[child].manager = parent
			if child != parent {
				staff[parent].pending++
			}
		}
	}

	var ready structures.Queue
	for i := 0; i < names.Len(); i++ {
		if staff[i].pending == 0 {
			ready.Push(strconv.Itoa(i))
		}
	}
	processed := 0
	for token, ok := ready.Pop(); ok; token, ok = ready.Pop() {
		id, _ := strconv.Atoi(token)
		parent := staff[id].manager
		processed++
		if parent == -1 || parent == id {
			continue
		}
		staff[parent].subordinates += staff[id].subordinates + 1
		staff[parent].pending--
		if staff[parent].pending == 0 {
			ready.Push(strconv.Itoa(parent))
		}
	}
	if processed != names.Len() {
		return errors.New("management cycle")
	}

	names.Sort()
	for i := 0; i < names.Len(); i++ {
		name, _ := names.Get(i)
		id, _ := indices.Find(name)
		if i > 0 {
			fmt.Fprint(output, ", ")
		}
		fmt.Fprintf(output, "%s-%d", name, staff[id].subordinates)
	}
	fmt.Fprintln(output)
	return nil
}

type cacheEntry struct {
	value string
	node  *structures.DNode
}

type lruCache struct {
	capacity int
	order    structures.DList
	index    *structures.HashTable[cacheEntry]
}

func (c *lruCache) set(key, value string) {
	if c.capacity == 0 {
		return
	}
	if entry, ok := c.index.Find(key); ok {
		entry.value = value
		c.index.Put(key, entry)
		c.order.MoveToTail(entry.node)
		return
	}
	if c.order.Len() == c.capacity {
		oldest, _ := c.order.DelHead()
		c.index.Erase(oldest)
	}
	c.index.Put(key, cacheEntry{value, c.order.PushTail(key)})
}

func (c *lruCache) get(key string) string {
	entry, ok := c.index.Find(key)
	if !ok {
		return "-1"
	}
	c.order.MoveToTail(entry.node)
	return entry.value
}

func runCache(input io.Reader, output io.Writer) error {
	var capacity, queries int
	if _, err := fmt.Fscan(input, &capacity, &queries); err != nil || capacity < 0 || queries < 0 {
		return errors.New("invalid capacity or query count")
	}
	cache := lruCache{capacity: capacity, index: structures.NewHashTable[cacheEntry](structures.DoubleHash)}
	wrote := false
	for i := 0; i < queries; i++ {
		var command, key string
		if _, err := fmt.Fscan(input, &command, &key); err != nil {
			return err
		}
		switch command {
		case "SET":
			var value string
			if _, err := fmt.Fscan(input, &value); err != nil {
				return err
			}
			cache.set(key, value)
		case "GET":
			if wrote {
				fmt.Fprint(output, " ")
			}
			fmt.Fprint(output, cache.get(key))
			wrote = true
		default:
			return errors.New("invalid cache query")
		}
	}
	fmt.Fprintln(output)
	return nil
}
