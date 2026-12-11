//go:build !android || !cgo

package main

import "errors"

func bindNetwork(handle uint64, fd uintptr) error {
	return errors.New("Android network binding unavailable in this build")
}
