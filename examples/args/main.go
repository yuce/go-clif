package main

import (
	"errors"
	"fmt"
	"os"

	"codeberg.org/yuce/go-clif"
)

type Flags struct {
	Name   string   `clif:"some name"`
	Tags   []string `clif:"tags"`
	Enable bool     `clif:"enable something"`
	Max    int
}

func main1() error {
	var flags Flags
	args, err := clif.Parse(&flags, os.Args[1:],
		clif.WithProg("sample-prog"),
		clif.WithArgMin(0),
		clif.WithArgMax(5),
		clif.WithArgName("file"),
		clif.WithHelp("Some extra help lines.\nCan be useful."))
	if err != nil {
		if errors.Is(err, clif.ErrHelp) {
			return nil
		}
		return err
	}
	fmt.Println("args", args)
	return nil
}

func main() {
	if err := main1(); err != nil {
		panic(err)
	}
}
