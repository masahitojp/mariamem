// go_module_zip builds a proxy fixture using the Go module ZIP rules.
package main

import (
	"fmt"
	"os"

	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

func run() error {
	if len(os.Args) != 7 {
		return fmt.Errorf("usage: go_module_zip output module version repository commit subdirectory")
	}
	output, err := os.Create(os.Args[1])
	if err != nil {
		return err
	}
	version := module.Version{Path: os.Args[2], Version: os.Args[3]}
	err = zip.CreateFromVCS(output, version, os.Args[4], os.Args[5], os.Args[6])
	closeErr := output.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
