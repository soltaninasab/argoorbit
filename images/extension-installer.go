package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if err := installBundle("/bundle/extension-argoorbit.js", "/target/extension-argoorbit.js"); err != nil {
		fmt.Fprintln(os.Stderr, "Install extension:", err)
		os.Exit(1)
	}
}

// Write within the shared volume and replace the old bundle only after the new
// file is complete. A failed initialization must not leave a partial bundle.
func installBundle(source, target string) error {
	bundle, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(target), ".argoorbit-extension-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(bundle); err != nil {
		file.Close()
		return err
	}
	if err := file.Chmod(0644); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), target)
}
