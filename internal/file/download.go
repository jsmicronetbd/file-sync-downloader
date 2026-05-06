package file

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type Downloader interface {
	Download(url string, path string) error
}

type downloader struct{}

func NewDownloader() Downloader {
	return &downloader{}
}

func (d *downloader) Download(url string, path string) error {
	// Create file
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()

	// Get the data
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	// Check server response
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", res.Status)
	}

	// Writer the body to file
	_, err = io.Copy(out, res.Body)
	if err != nil {
		return err
	}

	return nil
}
