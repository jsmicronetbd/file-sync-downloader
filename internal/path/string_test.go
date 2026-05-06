package path

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSanitizeString(t *testing.T) {
	var cases = [][]string{
		{"x\\|:?<>*\"abc", "x ---()'abc"},
		{"abc- ", "abc"},
		{"-a-test ?", "a-test"},
	}

	for _, c := range cases {
		assert.Equal(t, c[1], sanitizeString(c[0]))
	}
}
