package main

import (
	"fmt"
	"reflect"
)

type MapItem struct {
	key string
	val int
}

func (m *MapItem) Equals(other *MapItem) bool {
	if other == nil {
		return false
	}
	return m.key == other.key && m.val == other.val
}

type StringIntMap struct {
	items []*MapItem
}

func NewStringIntMap() *StringIntMap {
	return &StringIntMap{
		items: make([]*MapItem, 0),
	}
}

func (m *StringIntMap) Equals(other *StringIntMap) bool {
	if other == nil {
		return false
	}
	return reflect.DeepEqual(m.items, other.items)
}

func (m *StringIntMap) Add(key string, value int) {
	newItem := MapItem{key: key, val: value}
	for _, item := range m.items {
		if item.key == key {
			item.val = value
			return
		}
	}
	m.items = append(m.items, &newItem)
}

func (m *StringIntMap) Remove(key string) {
	for i, item := range m.items {
		if item.key == key {
			m.items = append(m.items[:i], m.items[i+1:]...)
			break
		}
	}
}

func (m *StringIntMap) Copy() *map[string]int {
	newMap := make(map[string]int)
	for _, item := range m.items {
		newMap[item.key] = item.val
	}
	return &newMap
}

func (m *StringIntMap) CopyToMap() *StringIntMap {
	newMap := NewStringIntMap()
	for _, item := range m.items {
		newMap.Add(item.key, item.val)
	}
	return newMap

}

func (m *StringIntMap) Exists(key string) (int, bool) {
	for _, item := range m.items {
		if item.key == key {
			return item.val, true
		}
	}
	return *new(int), false
}

func main() {
	myMap := NewStringIntMap()
	myMap.Add("1", 1)
	myMap.Add("2", 2)
	myMap.Add("3", 3)

	val, exists := myMap.Exists("1")
	myMap.Remove("1")
	val, exists = myMap.Exists("1")
	val, exists = myMap.Exists("4")
	fmt.Println(val, exists)

}
