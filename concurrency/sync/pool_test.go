package sync

import (
	"sync"
	"testing"
)

func TestPool(t *testing.T) {
	p := &sync.Pool{
		New: func() any {
			t.Log("创建资源")
			return "hello"
		},
	}

	val := p.Get().(string)
	t.Log(val)

	p.Put(val)
	val1 := p.Get().(string)
	t.Log(val1)

}
