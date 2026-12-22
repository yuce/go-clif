package main

import (
	"fmt"
	"os"

	"github.com/yuce/go-clif"
)

type AddFlags struct {
	DryRun bool   `clif:"Do not make any changes"`
	Force  bool   `clif:"Overwrite existing files"`
	File   string `clif:"The file to read"`
}

type DeleteFlags struct {
	Force  bool `clif:"Skip confirmation"`
	Ignore bool `clif:"Ignore errors"`
	Path   string
}

type ListFlags struct {
	Long   bool `clif:"Use the long listing format"`
	All    bool `clif:"Do not ignore hidden entries"`
	SortBy string
}

type ActionFlags struct {
	Add    AddFlags    `action:"add,Adds the thing"`
	Delete DeleteFlags `action:"delete,Deletes the thing"`
	List   ListFlags   `action:"list,Lists the thing"`
}

func doAdd(flags AddFlags, args []string) {
	fmt.Println("add", flags, args)
}

func doDelete(flags DeleteFlags, args []string) {
	fmt.Println("delete", flags, args)
}

func doList(flags ListFlags, args []string) {
	fmt.Println("list", flags, args)
}

func main() {
	// WithBashCompletion adds a built-in -Completion flag that prints the
	// Bash completion script (completing the action names and every flag of
	// every action) and makes ParseActions return
	// ErrBashCompletionRequested. Install the completion with, for example:
	//
	//	eval "$(sample-prog -Completion)"
	var flags ActionFlags
	action, args, err := clif.ParseActions(&flags,
		clif.WithProg("sample-prog"),
		clif.WithVersion("1.0.0"),
		clif.WithBashCompletion("Completion"))
	if err != nil {
		if !clif.IsEarlyExit(err) {
			panic(err)
		}
		// help/version/completion script already printed
		os.Exit(0)
	}
	switch action {
	// action is never the blank string, because ParseActions returns
	// ErrHelp if action is not specified by the user.
	case "add":
		doAdd(flags.Add, args)
	case "delete":
		doDelete(flags.Delete, args)
	case "list":
		doList(flags.List, args)
	default:
		panic(fmt.Errorf("invalid action: %s", action))
	}
}
