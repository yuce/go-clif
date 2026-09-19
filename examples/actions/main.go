package main

import (
	"fmt"
	"os"

	"codeberg.org/yuce/go-clif"
)

type RunFlags struct {
	Input  string
	Output string
}

type InfoFlags struct {
	Verbose bool
}

type ActionFlags struct {
	Run  RunFlags  `action:"run,Runs the thing"`
	Info InfoFlags `action:"info,Shows info about the thing"`
}

func doRun(flags RunFlags, args []string) {
	fmt.Println("run", flags, args)
}

func doInfo(flags InfoFlags) {
	fmt.Println("info", flags)
}

func main() {
	var flags ActionFlags
	action, args, err := clif.ParseActions(&flags, clif.WithProg("myapp"))
	if err != nil {
		if !clif.IsEarlyExit(err) {
			panic(err)
		}
		os.Exit(0) // help/version already printed
	}
	switch action {
	// action is never the blank string, because ParseActions returns ErrHelp if action is not specified by the user
	case "run":
		doRun(flags.Run, args)
	case "info":
		doInfo(flags.Info)
	default:
		panic(fmt.Errorf("invalid action: %s", action))
	}
}
