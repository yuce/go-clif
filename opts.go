package clif

import (
	"errors"
	"io"
	"os"
)

type Option func(opt *options) error

type options struct {
	ArgMin         int
	ArgMax         int
	ArgName        string
	Prog           string
	Help           string
	Version        string
	BashCompletion string
	Writer         io.Writer
}

func (o *options) ApplyDefaults() {
	if o.ArgMin > o.ArgMax {
		o.ArgMax = o.ArgMin
	}
	if o.Writer == nil {
		o.Writer = os.Stdout
	}
}

func WithArgMin(value int) Option {
	return func(opt *options) error {
		if value < 0 {
			return errors.New("minArgs must be non-negative")
		}
		opt.ArgMin = value
		return nil
	}
}

func WithArgMax(value int) Option {
	return func(opt *options) error {
		if value < 0 {
			return errors.New("maxArgs must be non-negative")
		}
		opt.ArgMax = value
		return nil
	}
}

func WithArgName(name string) Option {
	return func(opt *options) error {
		opt.ArgName = name
		return nil
	}
}

func WithProg(name string) Option {
	return func(opt *options) error {
		opt.Prog = name
		return nil
	}
}

func WithHelp(help string) Option {
	return func(opt *options) error {
		opt.Help = help
		return nil
	}
}

func WithVersion(version string) Option {
	return func(opt *options) error {
		opt.Version = version
		return nil
	}
}

// WithBashCompletion enables the built-in Bash completion flag. The flag
// -flagName prints the Bash completion script (see CreateBashCompletion) to
// the writer and makes Parse/ParseArgs return ErrBashCompletionRequested.
func WithBashCompletion(flagName string) Option {
	return func(opt *options) error {
		opt.BashCompletion = flagName
		return nil
	}
}

func WithWriter(writer io.Writer) Option {
	return func(opt *options) error {
		opt.Writer = writer
		return nil
	}
}
