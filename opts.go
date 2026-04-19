package clif

import "errors"

type Option func(opt *options) error

type options struct {
	ArgMin  int
	ArgMax  int
	ArgName string
	Prog    string
	Help    string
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
