package infrastructure

import (
	"context"
	"errors"
	"sync"
)

type CloseFunc func(context.Context) error

type Closer struct {
	mu    sync.Mutex
	funcs []CloseFunc
}

func NewCloser() *Closer {
	return &Closer{}
}

func (c *Closer) Add(fn CloseFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.funcs = append(c.funcs, fn)
}

func (c *Closer) Close(ctx context.Context) error {
	c.mu.Lock()
	funcs := make([]CloseFunc, len(c.funcs))
	copy(funcs, c.funcs)
	c.mu.Unlock()

	var result error
	for i := len(funcs) - 1; i >= 0; i-- {
		if err := funcs[i](ctx); err != nil {
			result = errors.Join(result, err)
		}
	}
	return result
}
