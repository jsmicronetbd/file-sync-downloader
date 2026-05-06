package lock

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestLock(t *testing.T) {
	l := New()

	var err error

	// acquire a: success
	err = l.Acquire("a", 5*time.Second)
	assert.Nil(t, err)

	// acquire a: failure, lock is set
	err = l.Acquire("a", 5*time.Second)
	assert.NotNil(t, err)

	// acquire b: success
	err = l.Acquire("b", 10*time.Second)
	assert.Nil(t, err)

	<-time.After(5 * time.Second)

	// acquire a: success, a is expired
	err = l.Acquire("a", 5*time.Second)
	assert.Nil(t, err)

	// acquire b: failure, lock is set
	err = l.Acquire("b", 5*time.Second)
	assert.NotNil(t, err)

	// count locks
	assert.Equal(t, 2, l.Count())

	// release lock
	_ = l.Release("b")
	assert.Equal(t, 1, l.Count())

	// purge expired locks
	l.Purge()
	assert.Equal(t, 0, l.Count())
}
