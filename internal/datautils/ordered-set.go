package datautils

// OrderedSet data structure that can hold any type of data.
type OrderedSet[T comparable] struct {
	unique Set[T]
	list   []T
}

// NewOrderedSet creates an ordered set from multiple values.
func NewOrderedSet[V comparable](values ...V) OrderedSet[V] {
	return NewOrderedSetFromList(values)
}

// NewOrderedSetFromList creates an ordered set from slice.
func NewOrderedSetFromList[V comparable](values []V) OrderedSet[V] {
	set := make(Set[V], len(values))

	list := make([]V, 0, len(values))
	for _, value := range values {
		if !set.Has(value) {
			set.AddOne(value)
			list = append(list, value)
		}
	}

	return OrderedSet[V]{unique: set, list: list}
}

// Add will add a list of values to the unique set. Repetitions will be omitted.
func (s *OrderedSet[T]) Add(values []T) {
	for _, value := range values {
		s.AddOne(value)
	}
}

// AddOne will add single value to the unique set.
func (s *OrderedSet[T]) AddOne(value T) {
	if !s.unique.Has(value) {
		s.list = append(s.list, value)
		s.unique.AddOne(value)
	}
}

// List returns underlying slice.
// It should be read only.
func (s OrderedSet[T]) List() []T {
	return s.list
}

func (s OrderedSet[T]) Has(key T) bool {
	return s.unique.Has(key)
}

// Remove will delete a key from the set.
func (s *OrderedSet[T]) Remove(key T) {
	s.unique.Remove(key)

	result := make([]T, 0, len(s.list))
	for _, item := range s.list {
		if item != key {
			result = append(result, item)
		}
	}

	s.list = result
}
