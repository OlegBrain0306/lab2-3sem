package structures

type StringSet struct {
	buckets []FList
	size    int
}

func setIndex(value string, capacity int) int {
	var hash uint64 = 14695981039346656037
	for i := 0; i < len(value); i++ {
		hash ^= uint64(value[i])
		hash *= 1099511628211
	}
	return int(hash % uint64(capacity))
}

func (s *StringSet) grow() {
	newCapacity := 8
	if len(s.buckets) != 0 {
		newCapacity = 2 * len(s.buckets)
	}
	buckets := make([]FList, newCapacity)
	s.ForEach(func(value string) {
		buckets[setIndex(value, newCapacity)].PushHead(value)
	})
	s.buckets = buckets
}

func (s *StringSet) Add(value string) bool {
	if s.Contains(value) {
		return false
	}
	if s.size >= len(s.buckets)*3/4 {
		s.grow()
	}
	s.buckets[setIndex(value, len(s.buckets))].PushHead(value)
	s.size++
	return true
}

func (s *StringSet) Remove(value string) bool {
	if len(s.buckets) == 0 || !s.buckets[setIndex(value, len(s.buckets))].DelValue(value) {
		return false
	}
	s.size--
	return true
}

func (s *StringSet) Contains(value string) bool {
	return len(s.buckets) != 0 && s.buckets[setIndex(value, len(s.buckets))].Find(value)
}

func (s *StringSet) ForEach(visit func(string)) {
	for i := range s.buckets {
		s.buckets[i].ForEach(visit)
	}
}
