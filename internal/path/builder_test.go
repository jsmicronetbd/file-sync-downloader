package path

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestPrepareDir(t *testing.T) {
	m := NewMockFileManager(
		[]string{"a/b", "a/b_1/c"},
		[]string{"a/b_1/c_1", "a/b_2/c"},
	)

	p := NewProcessor(m)

	var cases = [][]string{
		{"a/b/c", "a/b/c"},
		{"a/b_1/c", "a/b_1/c"},
		{"a/b_2/c", "a/b_2/c_1"},
		{"a/b_3/c", "a/b_3/c"},
	}

	for _, c := range cases {
		path, err := p.PrepareDir(c[0])
		if err != nil {
			assert.Nil(t, err)
		}
		assert.Equal(t, c[1], path)
	}
}

func TestPrepareFileName(t *testing.T) {
	m := NewMockFileManager(
		[]string{"b/a"},
		[]string{"b/a.pdf", "b/a_1.pdf"},
	)

	p := NewProcessor(m)

	var cases = [][]string{
		{"b/c.pdf", "b/c.pdf"},
		{"b/a.pdf", "b/a_2.pdf"},
		{"b/a", "b/a_1"},
	}

	for _, c := range cases {
		path, err := p.PrepareFilePath(c[0])
		if err != nil {
			assert.Nil(t, err)
		}
		assert.Equal(t, c[1], path)
	}
}
