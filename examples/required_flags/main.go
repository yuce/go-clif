package main

import (
	"errors"
	"fmt"
	"os"

	"codeberg.org/yuce/go-clif"
)

type Flags struct {
	Required1 string `clif:"This is a required flag"`
	Optional  string
}

func main1() error {
	var flags Flags
	if _, err := clif.Parse(&flags, os.Args[1:]); err != nil {
		if errors.Is(err, clif.ErrHelp) {
			return nil
		}
		return err
	}
	fmt.Printf("Flags: %#v\n", flags)
	return nil
}

func main() {
	if err := main1(); err != nil {
		_, _ = fmt.Printf("ERR: %v\n", err)
		os.Exit(1)
	}
}
