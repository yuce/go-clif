package main

import (
	"fmt"
	"os"

	"github.com/yuce/go-clif"
)

type Flags struct {
	File   string `clif:"The file to read"`
	Output string `clif:"The output file to write to"`
	DryRun bool   `clif:"Do not make any changes"`
	Force  bool   `clif:"Overwrite existing files"`
}

func main() {
	// WithBashCompletion adds a built-in -Completion flag that prints the
	// Bash completion script (generated from the same flags struct) and
	// makes Parse return ErrBashCompletionRequested. Install the completion
	// with, for example:
	//
	//	eval "$(sample-prog -Completion)"
	var flags Flags
	args, err := clif.ParseArgs(&flags, os.Args[1:],
		clif.WithProg("sample-prog"),
		clif.WithVersion("1.0.0"),
		clif.WithBashCompletion("Completion"),
		clif.WithArgMin(0),
		clif.WithArgMax(2),
		clif.WithHelp("Some extra help lines.\nCan be useful."))
	if err != nil {
		if !clif.IsEarlyExit(err) {
			panic(err)
		}
		// help/version/completion script already printed
		os.Exit(0)
	}

	fmt.Println("flags:", flags)
	fmt.Println("args:", args)
}
