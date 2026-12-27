package store

import (
	"context"
	"errors"
	"sync"

	badger "github.com/dgraph-io/badger/v4"
)

// Historical handles are shared by all requests. A caller only borrows
// one handle for a page. Rotation and deletion never hold the pool mutex
// while waiting for a snapshot.
const maxReaders = 2

type historicalDB struct {
	id      uint64
	db      *badger.DB
	readers int
	used    uint64
}

type readerPool struct {
	mu      sync.Mutex
	handles [maxReaders]historicalDB
	changed chan struct{}
	clock   uint64
}

func (p *readerPool) borrow(ctx context.Context, id uint64, open func() (*badger.DB, error)) (*historicalDB, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p.clock++
		var idle *historicalDB
		for i := range p.handles {
			h := &p.handles[i]
			if h.id == id && h.db != nil {
				h.readers++
				h.used = p.clock
				return h, nil
			}
			if h.readers == 0 && (idle == nil || h.used < idle.used) {
				idle = h
			}
		}
		if idle != nil {
			if err := idle.close(); err != nil {
				return nil, err
			}
			db, err := open()
			if err != nil {
				return nil, err
			}
			*idle = historicalDB{id: id, db: db, readers: 1, used: p.clock}
			return idle, nil
		}
		if p.changed == nil {
			p.changed = make(chan struct{})
		}
		ready := p.changed
		p.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-ready:
		}
		p.mu.Lock()
	}
}

func (h *historicalDB) close() error {
	if h.db == nil {
		return nil
	}
	if h.readers != 0 {
		return errors.New("historical handle still in use")
	}
	err := h.db.Close()
	*h = historicalDB{}
	return err
}

func (p *readerPool) release(h *historicalDB) {
	p.mu.Lock()
	defer p.mu.Unlock()
	h.readers--
	if h.readers == 0 && p.changed != nil {
		close(p.changed)
		p.changed = nil
	}
}

// evict runs after the final snapshot reference. ID zero closes the pool.
func (p *readerPool) evict(id uint64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var err error
	for i := range p.handles {
		h := &p.handles[i]
		if id == 0 || h.id == id {
			err = errors.Join(err, h.close())
		}
	}
	return err
}
