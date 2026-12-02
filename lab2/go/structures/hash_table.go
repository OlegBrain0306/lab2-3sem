package structures

type Probing int

const (
	Linear Probing = iota
	DoubleHash
)

type slotState int

const (
	empty slotState = iota
	full
	deleted
)

type slot[V any] struct {
	key   string
	value V
	state slotState
}

type location struct {
	index int
	found bool
}

type HashTable[V any] struct {
	slots    []slot[V]
	method   Probing
	size     int
	occupied int
	probes   int
}

func NewHashTable[V any](method Probing) *HashTable[V] {
	return &HashTable[V]{slots: make([]slot[V], 8), method: method}
}

func hashKey(key string) uint64 {
	var result uint64 = 14695981039346656037
	for i := 0; i < len(key); i++ {
		result ^= uint64(key[i])
		result *= 1099511628211
	}
	return result
}

func (h *HashTable[V]) locate(key string) location {
	code := hashKey(key)
	mask := len(h.slots) - 1
	index, step := int(code&uint64(mask)), 1
	// Ёмкость — степень двойки. Нечётный шаг посещает все ячейки.
	if h.method == DoubleHash {
		step = int((code>>32)&uint64(mask)) | 1
	}
	firstDeleted := -1
	for {
		h.probes++
		entry := &h.slots[index]
		if entry.state == empty {
			if firstDeleted >= 0 {
				index = firstDeleted
			}
			return location{index, false}
		}
		if entry.state == full && entry.key == key {
			return location{index, true}
		}
		if entry.state == deleted && firstDeleted < 0 {
			firstDeleted = index
		}
		index = (index + step) & mask
	}
}

func (h *HashTable[V]) Find(key string) (V, bool) {
	place := h.locate(key)
	if place.found {
		return h.slots[place.index].value, true
	}
	var zero V
	return zero, false
}

func (h *HashTable[V]) Put(key string, value V) {
	place := h.locate(key)
	if !place.found && h.occupied >= len(h.slots)*3/4 {
		capacity := len(h.slots)
		if h.size >= capacity/2 {
			capacity *= 2
		}
		h.rehash(capacity)
		place = h.locate(key)
	}
	h.store(place, key, value)
}

func (h *HashTable[V]) Erase(key string) bool {
	place := h.locate(key)
	if !place.found {
		return false
	}
	h.slots[place.index] = slot[V]{state: deleted}
	h.size--
	return true
}

func (h *HashTable[V]) ProbeCount() int  { return h.probes }
func (h *HashTable[V]) ResetProbeCount() { h.probes = 0 }

func (h *HashTable[V]) store(place location, key string, value V) {
	if !place.found {
		if h.slots[place.index].state == empty {
			h.occupied++
		}
		h.size++
	}
	h.slots[place.index] = slot[V]{key, value, full}
}

func (h *HashTable[V]) rehash(capacity int) {
	old := h.slots
	h.slots = make([]slot[V], capacity)
	h.size, h.occupied = 0, 0
	for _, entry := range old {
		if entry.state == full {
			h.store(h.locate(entry.key), entry.key, entry.value)
		}
	}
}
