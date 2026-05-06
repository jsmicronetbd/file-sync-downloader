package logic

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExtractPrimaryDir(t *testing.T) {
	var cases = [][]any{
		{"storage/a/b", "a/b", nil},
		{"storage/a/b/c/d", "a/b", nil},
		{"storage/a", "", errTooShort},
		{"store/a/c", "", errOutOfStoragePath},
		{"storage//b/c/d", "", errOutOfStoragePath},
	}

	for _, c := range cases {
		received, err := extractPrimaryDir(c[0].(string))
		assert.Equal(t, c[1], received)
		if err != nil {
			assert.Equal(t, true, errors.Is(err, c[2].(error)))
		} else {
			assert.Nil(t, c[2])
		}
	}
}
