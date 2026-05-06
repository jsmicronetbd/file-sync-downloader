package lock

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Locker interface {
	Acquire(name string, duration time.Duration) error
	Release(name string) error
	Purge()
	Count() int
}

var LockedError = errors.New("could not acquire lock")

type Lock struct {
	mx    sync.Mutex
	store map[string]time.Time
}

func New() Locker {
	return &Lock{
		mx:    sync.Mutex{},
		store: make(map[string]time.Time),
	}
}

func (l *Lock) Acquire(name string, duration time.Duration) error {
	l.mx.Lock()
	defer l.mx.Unlock()

	if t, ok := l.store[name]; ok {
		if time.Now().Before(t) {
			return fmt.Errorf("%w: unlocks at %v", LockedError, t)
		}
	}

	l.store[name] = time.Now().Add(duration)
	return nil
}

func (l *Lock) Release(name string) error {
	l.mx.Lock()
	defer l.mx.Unlock()

	delete(l.store, name)
	return nil
}

func (l *Lock) Purge() {
	l.mx.Lock()
	defer l.mx.Unlock()

	for name, t := range l.store {
		if time.Now().Before(t) {
			delete(l.store, name)
		}
	}
}

func (l *Lock) Count() int {
	l.mx.Lock()
	defer l.mx.Unlock()

	return len(l.store)
}
