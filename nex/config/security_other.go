//go:build !windows

package config

import "errors"

// CheckDir rejects policy administration outside Windows.
func CheckDir() error        { return checkPath(Dir) }
func checkPath(string) error { return errors.New("Windows policy required") }

func protect(path string) error { return checkPath(path) }
