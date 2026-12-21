package clif

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// CreateBashCompletion creates a Bash completion script for the flags
// described by the given struct (or pointer to a struct). The script
// completes the long form of every flag (--FlagName), including the
// built-in --Help flag.
//
// Example:
//
//	type Flags struct {
//	    File   string `clif:"The file to read"`
//	    DryRun bool   `clif:"Do not make any changes"`
//	}
//	script, err := clif.CreateBashCompletion(Flags{})
//
// The returned script can be installed with, for example:
//
//	eval "$(myprog --completion)"
//
// or saved into a file that is sourced by the shell. The program name
// is derived from os.Args[0].
func CreateBashCompletion(flags any) (string, error) {
	v := reflect.ValueOf(flags)
	if !v.IsValid() {
		return "", fmt.Errorf("flags cannot be nil")
	}
	switch {
	case v.Kind() == reflect.Pointer && !v.IsNil() && v.Elem().Kind() == reflect.Struct:
		// Already a pointer to a struct; use it as-is.
	case v.Kind() == reflect.Struct:
		// Take the address of a copy so buildFieldInfo can work with a pointer.
		v = reflect.New(v.Type())
	default:
		return "", fmt.Errorf("flags must be a struct or a pointer to a struct, got %s", v.Type())
	}
	fieldInfoMap, err := buildFieldInfo(v.Interface())
	if err != nil {
		return "", err
	}
	if _, exists := fieldInfoMap["help"]; exists {
		return "", fmt.Errorf("field name 'Help' conflicts with built-in -Help flag")
	}

	// Collect the words to complete, including the built-in --Help flag.
	words := make([]string, 0, len(fieldInfoMap)+1)
	words = append(words, "--Help")
	for _, info := range fieldInfoMap {
		words = append(words, "--"+info.longName)
	}
	slices.Sort(words)

	prog := filepath.Base(os.Args[0])
	var sb strings.Builder
	fmt.Fprintf(&sb, "# bash completion for %s\n", prog)
	fmt.Fprintf(&sb, "_%s_completions() {\n", bashSafeName(prog))
	sb.WriteString("    local cur\n")
	sb.WriteString("    cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	fmt.Fprintf(&sb, "    COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n", strings.Join(words, " "))
	sb.WriteString("}\n")
	fmt.Fprintf(&sb, "complete -F _%s_completions %s\n", bashSafeName(prog), prog)
	return sb.String(), nil
}

// bashSafeName maps name to a string that is safe to use as part of a
// Bash function name.
func bashSafeName(name string) string {
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			return r
		default:
			return '_'
		}
	}, name)
	if name == "" {
		return "prog"
	}
	return name
}
