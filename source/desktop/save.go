package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// A nil launch callback means save only. The bool describes whether a complete
// file was saved, independently of whether the associated app started.
func saveReview(session Session, choose func() (string, error), launch func(string) bool) (bool, error) {
	data, err := buildReport(session)
	if err != nil {
		return false, err
	}
	path, err := choose()
	if err != nil || path == "" {
		return false, err
	}
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".html") {
		return false, errors.New("Choose a new HTML file ending in .html.")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if os.IsExist(err) {
		return false, errors.New("That name is already in use. Choose a different file name.")
	}
	if err != nil {
		return false, errors.New("Could not create the review. Choose a writable folder.")
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return false, errors.New("Could not finish writing the review. Check available space and save another copy.")
	}
	if launch != nil && !launch(path) {
		return true, fmt.Errorf("The review was saved, but Windows could not open it automatically. Open this file in your browser.\n\n%s", path)
	}
	return true, nil
}
