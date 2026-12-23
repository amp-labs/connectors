package datautils

import (
	"reflect"
)

// IndexedLists is a dynamic list of identifiable slices.
// Each slice is associated to the unique comparable object.
type IndexedLists[ID comparable, V any] map[ID][]V

// NamedLists is a collection of lists each having a string name.
type NamedLists[V any] IndexedLists[string, V]

// UniqueLists is a collection of Sets each associated to identifier.
type UniqueLists[ID, V comparable] map[ID]Set[V]

// Add objects into the named list.
// If the list didn't exist it will create it.
func (l IndexedLists[ID, V]) Add(bucket ID, objects ...V) {
	if _, ok := l[bucket]; !ok {
		l[bucket] = make([]V, 0)
	}

	l[bucket] = append(l[bucket], objects...)
}

// Remove will remove all elements in the list under the bucket matching the filter.
// A bucket may have a list with no items. If you need to remove the bucket itself, do it explicitly.
func (l IndexedLists[ID, V]) Remove(bucket ID, filter func(V) bool) {
	items, exists := l[bucket]
	if !exists || len(items) == 0 {
		return
	}

	// Reuse underlying array to avoid allocations
	filtered := items[:0]

	for _, item := range items {
		if !filter(item) {
			filtered = append(filtered, item)
		}
	}

	// Clear trailing references.
	var zero V
	for i := len(filtered); i < len(items); i++ {
		items[i] = zero
	}

	l[bucket] = filtered
}

func (l NamedLists[V]) Add(bucket string, objects ...V) {
	IndexedLists[string, V](l).Add(bucket, objects...)
}

func (l UniqueLists[ID, V]) Add(bucket ID, objects ...V) {
	if _, ok := l[bucket]; !ok {
		l[bucket] = NewSet[V]()
	}

	l[bucket].Add(objects)
}

func (l UniqueLists[ID, V]) GetList(bucket ID) []V {
	return l[bucket].List()
}

// GetBuckets returns names of lists, buckets they are in.
// Example:
//
//	veggies: cucumber, tomato;
//	fruits: pineapple;
//
// Will return veggies and fruits.
func (l IndexedLists[ID, V]) GetBuckets() []ID {
	result := make([]ID, len(l))

	index := 0

	for name := range l {
		result[index] = name
		index++
	}

	return result
}

func (l IndexedLists[ID, V]) GetBucketSet() Set[ID] {
	return NewSetFromList(l.GetBuckets())
}

func (l IndexedLists[ID, V]) CombinedLength() int {
	length := 0
	for _, list := range l {
		length += len(list)
	}

	return length
}

func (l NamedLists[V]) GetBuckets() []string {
	return IndexedLists[string, V](l).GetBuckets()
}

func (l UniqueLists[ID, V]) GetBuckets() []ID {
	result := make([]ID, len(l))

	index := 0

	for name := range l {
		result[index] = name
		index++
	}

	return result
}

func SliceNoNil[T any](input ...T) []T {
	output := make([]T, 0, len(input))

	for _, data := range input {
		if !isNil(data) {
			output = append(output, data)
		}
	}

	return output
}

func isNil[T any](t T) bool {
	v := reflect.ValueOf(t)
	if !v.IsValid() {
		return true // untyped nil
	}

	// nolint:exhaustive
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
		return v.IsNil()
	default:
		return false
	}
}
