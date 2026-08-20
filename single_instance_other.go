//go:build !windows

package main

func acquireSingleInstance() bool {
	return true
}

func registerMailto(string) error {
	return nil
}

func openExternal(string) {}
