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
// described by the given struct (or pointer to a struct), taking the
// given options into account. The script completes the long form of
// every flag (-FlagName), including the built-in -Help flag. When
// WithVersion is used, the built-in -Version flag is completed as
// well. WithProg overrides the program name used in the script (the
// default is derived from os.Args[0]). When positional arguments are
// allowed (WithArgMin/WithArgMax), flags are only completed while the
// current word starts with a dash, so that the shell falls back to
// its default completion for positional arguments.
//
// Example:
//
//	type Flags struct {
//	    File   string `clif:"The file to read"`
//	    DryRun bool   `clif:"Do not make any changes"`
//	}
//	script, err := clif.CreateBashCompletion(Flags{}, clif.WithArgMin(1))
//
// The returned script can be installed with, for example:
//
//	eval "$(myprog -completion)"
//
// or saved into a file that is sourced by the shell.
func CreateBashCompletion(flags any, opts ...Option) (string, error) {
	var op options
	for _, o := range opts {
		if err := o(&op); err != nil {
			return "", err
		}
	}
	op.ApplyDefaults()
	return buildBashCompletionScript(flags, op)
}

// buildBashCompletionScript builds the completion script for the flags
// described by flags (a struct or a pointer to a struct), using the already
// resolved options op.
func buildBashCompletionScript(flags any, op options) (string, error) {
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
	if op.Version != "" {
		if _, exists := fieldInfoMap["version"]; exists {
			return "", fmt.Errorf("field name 'Version' conflicts with built-in -Version flag")
		}
	}
	if op.BashCompletion != "" {
		if _, exists := fieldInfoMap[strings.ToLower(op.BashCompletion)]; exists {
			return "", fmt.Errorf("field name '%s' conflicts with built-in -%s flag", fieldInfoMap[strings.ToLower(op.BashCompletion)].longName, op.BashCompletion)
		}
	}

	// Collect the words to complete, including the built-in -Help flag,
	// the built-in -Version flag when a version is configured, and the
	// built-in Bash completion flag when one is configured.
	words := make([]string, 0, len(fieldInfoMap)+3)
	words = append(words, "-Help")
	if op.Version != "" {
		words = append(words, "-Version")
	}
	if op.BashCompletion != "" {
		words = append(words, "-"+op.BashCompletion)
	}
	for _, info := range fieldInfoMap {
		words = append(words, "-"+info.longName)
	}
	slices.Sort(words)

	prog := op.Prog
	if prog == "" {
		prog = filepath.Base(os.Args[0])
	}
	wordList := strings.Join(words, " ")
	var sb strings.Builder
	fmt.Fprintf(&sb, "# bash completion for %s\n", prog)
	fmt.Fprintf(&sb, "_%s_completions() {\n", bashSafeName(prog))
	sb.WriteString("    local cur\n")
	sb.WriteString("    cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	if op.ArgMax > 0 {
		// The program accepts positional arguments. Only complete
		// flags while the current word starts with a dash, so the
		// shell falls back to its default completion for positional
		// arguments.
		sb.WriteString("    if [[ \"$cur\" == -* ]]; then\n")
		fmt.Fprintf(&sb, "        COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n", wordList)
		sb.WriteString("    else\n")
		sb.WriteString("        COMPREPLY=()\n")
		sb.WriteString("    fi\n")
	} else {
		fmt.Fprintf(&sb, "    COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n", wordList)
	}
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

// buildActionsBashCompletionScript builds the completion script for an action
// program. It completes the built-in flags, every action name, the reserved
// "help" action, and every flag of every action. When positional arguments are
// allowed (WithArgMin/WithArgMax), flags are only completed while the current
// word starts with a dash, so the shell falls back to its default completion
// for positional arguments.
func buildActionsBashCompletionScript(as *actionStruct, op options) (string, error) {
	words := make([]string, 0, len(as.actions)+1)
	words = append(words, reservedAction)
	for _, ai := range as.actions {
		words = append(words, ai.name)
	}
	// flags collects the built-in flags (Help, Version when configured, the
	// Bash completion flag itself) and every flag of every action.
	var flags []string
	n := 3
	for _, ai := range as.actions {
		n += len(ai.fieldInfoMap)
	}
	if as.hasGlobal {
		n += len(as.globalMap)
	}
	flags = make([]string, 0, n)
	flags = append(flags, "-Help")
	if op.Version != "" {
		flags = append(flags, "-Version")
	}
	if op.BashCompletion != "" {
		flags = append(flags, "-"+op.BashCompletion)
	}
	for _, ai := range as.actions {
		for _, info := range ai.fieldInfoMap {
			flags = append(flags, "-"+info.longName)
		}
	}
	if as.hasGlobal {
		for _, info := range as.globalMap {
			flags = append(flags, "-"+info.longName)
		}
	}
	slices.Sort(flags)
	// Deduplicate: the same flag name may be shared by several actions.
	flags = slices.Compact(flags)
	wordList := strings.Join(flags, " ")

	prog := op.Prog
	if prog == "" {
		prog = filepath.Base(os.Args[0])
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "# bash completion for %s\n", prog)
	fmt.Fprintf(&sb, "_%s_completions() {\n", bashSafeName(prog))
	sb.WriteString("    local cur\n")
	sb.WriteString("    cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
	if op.ArgMax > 0 {
		// The program accepts positional arguments. Only complete
		// flags while the current word starts with a dash, so the
		// shell falls back to its default completion for positional
		// arguments.
		sb.WriteString("    if [[ \"$cur\" == -* ]]; then\n")
		fmt.Fprintf(&sb, "        COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n", wordList)
		sb.WriteString("    else\n")
		sb.WriteString("        COMPREPLY=()\n")
		sb.WriteString("    fi\n")
	} else {
		// Without positional arguments, complete the action names (and the
		// reserved "help" action) right after the program name; once the
		// action word is in place, complete its flags. A first word that
		// already starts with a dash completes flags.
		fmt.Fprintf(&sb, "    if [[ $COMP_CWORD -eq 1 && \"$cur\" != -* ]]; then\n")
		fmt.Fprintf(&sb, "        COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n", strings.Join(words, " "))
		sb.WriteString("    elif [[ \"$cur\" == -* ]]; then\n")
		fmt.Fprintf(&sb, "        COMPREPLY=($(compgen -W \"%s\" -- \"$cur\"))\n", wordList)
		sb.WriteString("    else\n")
		sb.WriteString("        COMPREPLY=()\n")
		sb.WriteString("    fi\n")
	}
	sb.WriteString("}\n")
	fmt.Fprintf(&sb, "complete -F _%s_completions %s\n", bashSafeName(prog), prog)
	return sb.String(), nil
}
