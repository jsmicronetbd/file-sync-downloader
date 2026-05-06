package logic

import (
	"github.com/micronetbd/file-sync-downloader/internal/models/exchange"
	"github.com/stretchr/testify/assert"
	"testing"
)

type FolderStructureItem = exchange.FolderStructureItem

func TestPrepareSubDirs(t *testing.T) {
	var cases = [][]any{
		{
			[]FolderStructureItem{
				{Name: "a", Subfolders: []FolderStructureItem{
					{Name: "b", Subfolders: []FolderStructureItem{}},
					{Name: "c", Subfolders: []FolderStructureItem{
						{Name: "d", Subfolders: []FolderStructureItem{}},
					}},
				}},
			}, []string{
				"storage/a/b",
				"storage/a/c/d",
			},
		},
	}

	for _, c := range cases {
		assert.Equal(t, c[1], prepareSubDirs("storage", c[0].([]FolderStructureItem)))
	}
}
