package main

import (
	"container/list"
	"fmt"
)

type Node struct {
	Key   string
	Value any
}

type LRUCache struct {
	capacity int
	m        map[string]*list.Element
	list     list.List // https://pkg.go.dev/container/list
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		m:        make(map[string]*list.Element),
		list:     list.List{},
	}
}

func (c *LRUCache) Get(key string) (interface{}, bool) {
	elem, ok := c.m[key]
	if !ok {
		return nil, false
	}
	c.list.MoveToBack(elem)
	return elem.Value.(*Node).Value, true
}

func (c *LRUCache) Put(key string, value interface{}) {
	if elem, ok := c.m[key]; ok {
		elem.Value.(*Node).Value = value
		c.list.MoveToBack(elem)
		return
	}

	node := &Node{Key: key, Value: value}
	elem := c.list.PushBack(node)
	c.m[key] = elem

	if c.list.Len() > c.capacity {
		oldest := c.list.Front()
		c.list.Remove(oldest)
		delete(c.m, oldest.Value.(*Node).Key)
	}
}

func (c *LRUCache) Len() int {
	return c.list.Len()
}

func main() {
	cache := NewLRUCache(3)

	cache.Put("a", "one")
	cache.Put("b", "two")
	cache.Put("c", "three")

	fmt.Println(cache.Get("a")) // "one", true - теперь "a" недавно использован

	cache.Put("d", "four") // Должно вытеснить "b" (наименее использованный)

	fmt.Println(cache.Get("b")) // nil, false
	fmt.Println(cache.Get("a")) // "one", true
}
