package clif

import (
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/yuce/go-utils/types"
)

// reservedAction is the built-in action name that shows help.
const reservedAction = "help"

// actionInfo holds the metadata for a single action declared in the action
// struct via an `action:"name,help"` tag.
type actionInfo struct {
	name            string
	helpText        string
	fieldIdx        int
	fieldInfoMap    map[string]*fieldInfo
	shortcuts       map[rune]struct{}
	flagToShortcuts map[string]string
}

// actionStruct is the validated representation of the action-flags struct and
// the optional global-flags struct, together with everything needed to parse
// and render help for each action.
type actionStruct struct {
	val       reflect.Value // value of the action struct (v Elem)
	actions   []*actionInfo // user actions, sorted by name
	byName    map[string]*actionInfo
	hasGlobal bool
	globalVal reflect.Value // valid only if hasGlobal
	globalMap map[string]*fieldInfo
	globalSC  map[rune]struct{}
	globalFS  map[string]string
}

// ParseActions parses os.Args[1:] into an action-flags struct v.
// It is equivalent to ParseActionsWithArgs(v, nil, os.Args[1:], opts...).
func ParseActions[T any](v *T, opts ...Option) (action string, args []string, err error) {
	return ParseActionsWithArgs(v, nil, os.Args[1:], opts...)
}

// ParseActionsWithArgs parses the given args into an action-flags struct v and
// an optional global-flags struct globals.
// globals may be nil when there are no global flags. When non-nil it must be a
// non-nil pointer to a struct.
//
// The first non-flag argument names the selected action. Flags appearing
// before the action configure global options; flags appearing after the action
// configure that action's options. It returns the chosen action name, the
// positional arguments remaining after the action's flags were consumed, and
// an error. ErrHelp/ErrVersion keep working through IsEarlyExit.
func ParseActionsWithArgs[T any](v *T, globals any, args []string, opts ...Option) (action string, outArgs []string, err error) {
	var op options
	for _, o := range opts {
		if err := o(&op); err != nil {
			return "", nil, err
		}
	}
	op.ApplyDefaults()
	as, err := buildActionStruct(v, globals, &op)
	if err != nil {
		return "", nil, err
	}
	return as.parse(args, &op)
}

// buildActionStruct validates the action struct (and optional globals struct)
// up front and prepares the per-action flag tables. All configuration mistakes
// surface here, before any parsing happens.
func buildActionStruct(v any, globals any, op *options) (*actionStruct, error) {
	vval := reflect.ValueOf(v)
	if !vval.IsValid() || (vval.Kind() == reflect.Pointer && vval.IsNil()) {
		return nil, fmt.Errorf("struct pointer cannot be nil")
	}
	if vval.Kind() != reflect.Pointer {
		return nil, fmt.Errorf("action struct must be a pointer to a struct")
	}
	elem := vval.Elem()
	if elem.Kind() != reflect.Struct {
		return nil, fmt.Errorf("action struct must be a pointer to a struct")
	}
	typ := elem.Type()
	as := &actionStruct{
		val:    elem,
		byName: map[string]*actionInfo{},
	}
	names := types.NewSet[string]()
	for i := 0; i < typ.NumField(); i++ {
		ft := typ.Field(i)
		fv := elem.Field(i)
		if !fv.CanSet() {
			continue // skip unexported fields
		}
		tag, hasTag := ft.Tag.Lookup("action")
		if !hasTag {
			return nil, fmt.Errorf("unexpected field %s in action struct; all fields must have an action tag", ft.Name)
		}
		name, helpText, _ := strings.Cut(tag, ",")
		if err := validateActionName(name); err != nil {
			return nil, fmt.Errorf("field %s: %w", ft.Name, err)
		}
		if ft.Type.Kind() != reflect.Struct {
			return nil, fmt.Errorf("field %s: action field must be a struct", ft.Name)
		}
		if names.Contains(name) {
			return nil, fmt.Errorf("duplicate action name %q", name)
		}
		names.Add(name)
		info := &actionInfo{name: name, helpText: helpText, fieldIdx: i}
		// Build the flag table for this action's struct eagerly so unsupported
		// map types and Help/Version conflicts surface up front.
		fmap, err := buildFieldInfo(fv.Addr().Interface())
		if err != nil {
			return nil, fmt.Errorf("action %q: %w", name, err)
		}
		if err := checkFlagConflicts(fmap, op); err != nil {
			return nil, fmt.Errorf("action %q: %w", name, err)
		}
		info.fieldInfoMap = fmap
		info.shortcuts, info.flagToShortcuts = calculateShortcuts(fmap)
		as.actions = append(as.actions, info)
		as.byName[name] = info
	}
	sort.Slice(as.actions, func(i, j int) bool { return as.actions[i].name < as.actions[j].name })

	if globals != nil {
		gv := reflect.ValueOf(globals)
		if gv.Kind() != reflect.Pointer || gv.IsNil() {
			return nil, fmt.Errorf("globals must be a non-nil pointer to a struct")
		}
		if gv.Elem().Kind() != reflect.Struct {
			return nil, fmt.Errorf("globals must be a pointer to a struct")
		}
		gmap, err := buildFieldInfo(globals)
		if err != nil {
			return nil, fmt.Errorf("globals: %w", err)
		}
		if err := checkFlagConflicts(gmap, op); err != nil {
			return nil, fmt.Errorf("globals: %w", err)
		}
		as.hasGlobal = true
		as.globalVal = gv.Elem()
		as.globalMap = gmap
		as.globalSC, as.globalFS = calculateShortcuts(gmap)
	}
	return as, nil
}

// validateActionName enforces the rules for an action name from the `action`
// tag: non-empty, no comma, no whitespace, not the reserved "help".
func validateActionName(name string) error {
	if name == "" {
		return fmt.Errorf("action name cannot be empty")
	}
	if strings.ContainsRune(name, ',') {
		return fmt.Errorf("action name %q cannot contain a comma", name)
	}
	if strings.ContainsAny(name, " \t\n\r\v\f") {
		return fmt.Errorf("action name %q cannot contain whitespace", name)
	}
	if name == reservedAction {
		return fmt.Errorf("action name %q is reserved", name)
	}
	return nil
}

// checkFlagConflicts rejects fields named Help, and Version when WithVersion is
// set, mirroring the checks done by ParseArgs.
func checkFlagConflicts(fieldInfoMap map[string]*fieldInfo, op *options) error {
	if _, exists := fieldInfoMap["help"]; exists {
		return fmt.Errorf("field name 'Help' conflicts with built-in -Help flag")
	}
	if op.Version != "" {
		if _, exists := fieldInfoMap["version"]; exists {
			return fmt.Errorf("field name 'Version' conflicts with built-in -Version flag")
		}
	}
	if op.BashCompletion != "" {
		if info, exists := fieldInfoMap[strings.ToLower(op.BashCompletion)]; exists {
			return fmt.Errorf("field name '%s' conflicts with built-in -%s flag", info.longName, op.BashCompletion)
		}
	}
	return nil
}

// parse runs the two-phase scan described in the spec: global flags before the
// action word, action flags after it.
func (as *actionStruct) parse(args []string, op *options) (string, []string, error) {
	checkVersion := op.Version != ""
	// Phase 1: scan global flags until the first non-flag token (the action
	// word). Without a globals struct, only the built-in -Help/-Version tokens
	// are recognized before the action word; every other token becomes the
	// candidate action word.
	var nextIdx int
	var leaked []string
	var globalRequired types.Set[string]
	early := earlyNone
	if len(args) > 0 {
		if as.hasGlobal {
			pos, idx, req, e, err := scanFlags(as.globalVal, args, 0, as.globalMap, as.globalSC, checkVersion, true, op.BashCompletion)
			if err != nil {
				return "", nil, err
			}
			nextIdx, globalRequired, early = idx, req, e
			// The global scan stops at a non-flag token (the action word) or
			// at "--", returning everything from that point on verbatim. None
			// of it may be consumed as a global positional argument.
			leaked = pos
		} else {
			idx, e, err := scanForActionWord(args, checkVersion, op.BashCompletion)
			if err != nil {
				return "", nil, err
			}
			nextIdx, early = idx, e
		}
	}
	switch early {
	case earlyHelp:
		as.printTopLevelHelp(op)
		return "", nil, ErrHelp
	case earlyVersion:
		fmt.Fprintln(op.Writer, op.Version)
		return "", nil, ErrVersion
	case earlyBashCompletion:
		script, err := buildActionsBashCompletionScript(as, *op)
		if err != nil {
			return "", nil, err
		}
		fmt.Fprint(op.Writer, script)
		return "", nil, ErrBashCompletionRequested
	case earlyHelpWithCompletion:
		printCompletionHelp(op.Writer, os.Args[0], *op)
		return "", nil, ErrHelp
	}
	if len(leaked) > 0 {
		// The global scan stopped at a non-flag token and consumed the rest of
		// the input verbatim (this happens when "--" appears after a
		// positional-looking token). Global flags never take positional
		// arguments.
		return "", nil, fmt.Errorf("global flags do not accept positional arguments: unexpected %q", leaked[0])
	}
	if nextIdx >= len(args) {
		// No action word present: an action is mandatory.
		as.printTopLevelHelp(op)
		return "", nil, ErrHelp
	}
	// A "--" encountered during the global scan forces the next token to be
	// the action word even if it starts with "-". Everything after the action
	// word is then raw input for the action (no flag interpretation), matching
	// the end-of-flags semantics.
	actionIdx := nextIdx
	rawTail := false
	if args[nextIdx] == "--" {
		rawTail = true
		if nextIdx+1 >= len(args) {
			as.printTopLevelHelp(op)
			return "", nil, ErrHelp
		}
		actionIdx = nextIdx + 1
	}
	actionWord := args[actionIdx]

	// Enforce global required flags before any help screen is rendered from
	// the action phase, so misconfiguration surfaces consistently.
	if len(globalRequired) > 0 {
		return "", nil, requiredFlagsError(globalRequired)
	}

	// The special built-in "help" action: `prog help` shows the top-level
	// help, `prog help <action>` shows the per-action help. Everything after
	// the target word is ignored (it's still an early exit).
	if actionWord == reservedAction {
		if rest := args[actionIdx+1:]; len(rest) > 0 {
			if ai, ok := as.byName[rest[0]]; ok {
				as.printActionHelp(ai, op)
				return ai.name, nil, ErrHelp
			}
		}
		as.printTopLevelHelp(op)
		return "", nil, ErrHelp
	}
	ai, ok := as.byName[actionWord]
	if !ok {
		// Unknown action: show what's available.
		as.printTopLevelHelp(op)
		return "", nil, ErrHelp
	}

	// Phase 2: scan action flags over the tokens following the action word.
	// Built-in -Version is deliberately NOT recognized here.
	rest := args[actionIdx+1:]
	actVal := as.val.Field(ai.fieldIdx)
	var actPositional []string
	var actRequired types.Set[string]
	if rawTail {
		// "--" before the action word ends flag parsing for good: everything
		// following the action word is passed to the action verbatim.
		actPositional = append(actPositional, rest...)
	} else {
		pos, idx, req, e, err := scanFlags(actVal, rest, 0, ai.fieldInfoMap, ai.shortcuts, false, false, op.BashCompletion)
		if err != nil {
			return "", nil, err
		}
		switch e {
		case earlyHelp:
			as.printActionHelp(ai, op)
			return ai.name, nil, ErrHelp
		}
		// earlyVersion cannot happen here: built-in -Version is not recognized
		// inside action flags (checkVersion was passed as false).
		if idx < len(rest) {
			// The scan stopped at "--" or a positional token. If it's "--",
			// discard the separator; everything after it is verbatim.
			start := idx
			if rest[idx] == "--" {
				start = idx + 1
			}
			pos = append(pos, rest[start:]...)
		}
		actPositional, actRequired = pos, req
	}
	if len(actPositional) > 0 {
		if op.ArgMin == 0 && op.ArgMax == 0 {
			return "", nil, fmt.Errorf("expected no arguments, see -Help")
		}
		if len(actPositional) < op.ArgMin {
			return "", nil, fmt.Errorf("at least %d arguments are required, got %d", op.ArgMin, len(actPositional))
		}
		if len(actPositional) > op.ArgMax {
			return "", nil, fmt.Errorf("at most %d arguments are accepted, got %d", op.ArgMax, len(actPositional))
		}
	}
	if len(actRequired) > 0 {
		return "", nil, requiredFlagsError(actRequired)
	}
	return ai.name, actPositional, nil
}

// scanForActionWord scans args without a target struct, purely to find the
// first non-flag token (the action word). Only the built-in -Help/-h,
// -Version/-v (version only when WithVersion was set) and the built-in Bash
// completion flag (when enabled via WithBashCompletion) tokens are treated as
// flags; every other dash-prefixed token is taken as the action word, since
// without a globals struct no other flag can be valid there. Unknown action
// names then surface as the top-level help screen.
func scanForActionWord(args []string, checkVersion bool, bashCompletionFlag string) (nextIdx int, early earlyResult, err error) {
	// sawHelp records whether the built-in -Help flag has been seen yet, so
	// that -Help together with the completion flag yields the completion
	// activation help instead of the regular help.
	sawHelp := false
	for i := range args {
		arg := args[i]
		if arg == "--" {
			if sawHelp {
				return i, earlyHelp, nil
			}
			return i, earlyNone, nil
		}
		if strings.HasPrefix(arg, "-") && len(arg) > 1 && arg[1] != '-' {
			shortPart := arg[1:]
			if idx := strings.IndexRune(shortPart, '='); idx != -1 {
				shortPart = shortPart[:idx]
			}
			if strings.EqualFold(shortPart, "help") || shortPart == "h" {
				if sawHelp {
					return i, earlyNone, fmt.Errorf("flag -Help specified multiple times")
				}
				sawHelp = true
				continue
			}
			if checkVersion && (strings.EqualFold(shortPart, "version") || shortPart == "v") {
				return i, earlyVersion, nil
			}
			if bashCompletionFlag != "" && strings.EqualFold(shortPart, bashCompletionFlag) {
				if sawHelp || helpRequestedLater(args[i+1:]) {
					return i, earlyHelpWithCompletion, nil
				}
				return i, earlyBashCompletion, nil
			}
			return i, earlyNone, nil
		}
		return i, earlyNone, nil
	}
	if sawHelp {
		return len(args), earlyHelp, nil
	}
	return len(args), earlyNone, nil
}

// printTopLevelHelp renders the actions list screen.
func (as *actionStruct) printTopLevelHelp(op *options) {
	fmt.Fprintf(op.Writer, "%s ACTION [options]\n\n", progName(op))
	fmt.Fprintln(op.Writer, "Actions:")
	fmt.Fprintf(op.Writer, "    %s\n        Shows this help screen and exits\n", reservedAction)
	for _, ai := range as.actions {
		fmt.Fprintf(op.Writer, "    %s\n", ai.name)
		if ai.helpText != "" {
			fmt.Fprintf(op.Writer, "        %s\n", ai.helpText)
		}
	}
	if op.Version != "" {
		// The built-in -Version flag is recognized before the action word
		// when WithVersion is set, so it is listed here alongside the
		// program-level completion flag.
		fmt.Fprintf(op.Writer, "\nOptions:\n")
		fmt.Fprintf(op.Writer, "\t-Version/-v\n\t\tPrints the version, and exits.\n")
	}
	if op.BashCompletion != "" {
		// The Bash completion flag is a program-level flag: it is recognized
		// before the action word, so it is listed here in the top-level help
		// and deliberately NOT in the per-action help screens.
		if op.Version == "" {
			fmt.Fprintf(op.Writer, "\nOptions:\n")
		}
		fmt.Fprintf(op.Writer, "\t-%s\n\t\tPrints the Bash completion script for this command, and exits.\n\t\tCombine with -Help (e.g. -Help -%s) for installation instructions.\n", op.BashCompletion, op.BashCompletion)
	}
	if op.Help != "" {
		fmt.Fprintf(op.Writer, "\n%s\n", op.Help)
	}
}

// printActionHelp renders the per-action help screen.
func (as *actionStruct) printActionHelp(ai *actionInfo, op *options) {
	printActionHelpScreen(op, progName(op)+" "+ai.name, ai)
}

func progName(op *options) string {
	if op.Prog != "" {
		return op.Prog
	}
	return os.Args[0]
}

// printActionHelpScreen prints the usage line for a single action, its option
// table (rendered like printHelp), and optionally a "Positional arguments:"
// block derived from ArgMin/ArgMax/ArgName.
func printActionHelpScreen(op *options, commandName string, ai *actionInfo) {
	w := op.Writer
	fmt.Fprintf(w, "%s [options]%s\n\n", commandName, actionArgSuffix(op))
	fmt.Fprintln(w, "Options:")
	type nameEntry struct {
		longName string
		info     *fieldInfo
	}
	entries := make([]nameEntry, 0, len(ai.fieldInfoMap))
	for _, info := range ai.fieldInfoMap {
		entries = append(entries, nameEntry{longName: info.longName, info: info})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].longName < entries[j].longName })
	fmt.Fprintf(w, "\t-Help/-h\n\t\tPrints the help, and exits.\n")
	// The Bash completion flag is intentionally not listed here: it is a
	// program-level flag shown in the top-level help (printTopLevelHelp),
	// not an action-level option.
	for _, entry := range entries {
		info := entry.info
		var longFlag string
		if shortcut, ok := ai.flagToShortcuts[info.name]; ok {
			longFlag = fmt.Sprintf("\t-%s/-%s", info.longName, shortcut)
		} else {
			longFlag = fmt.Sprintf("\t-%s", info.longName)
		}
		if info.isMap {
			fmt.Fprintf(w, "%s (key=value) (can be repeated)\n", longFlag)
		} else if info.isSlice {
			typeStr := getTypeString(info.scalarType, info.sliceType, info.isSlice)
			fmt.Fprintf(w, "%s (%s) (can be repeated)\n", longFlag, typeStr)
		} else if info.isBool {
			fmt.Fprintf(w, "%s\n", longFlag)
		} else {
			typeStr := getTypeString(info.scalarType, info.sliceType, info.isSlice)
			fmt.Fprintf(w, "%s (%s)\n", longFlag, typeStr)
		}
		if info.helpText != "" {
			fmt.Fprintf(w, "\t\t%s\n", info.helpText)
		}
	}
	if op.ArgMin > 0 || op.ArgMax > 0 {
		argName := op.ArgName
		if argName == "" {
			argName = "arg"
		}
		fmt.Fprintf(w, "\nPositional arguments:\n    %s...\n", argName)
	}
}

// actionArgSuffix computes the "[arg...]" style suffix appended to the usage
// line of a per-action help screen, matching the existing printHelp convention.
func actionArgSuffix(op *options) string {
	if op.ArgMin == 0 && op.ArgMax == 0 {
		return ""
	}
	argName := op.ArgName
	if argName == "" {
		argName = "arg"
	}
	if op.ArgMin == 0 {
		switch op.ArgMax {
		case 1:
			return fmt.Sprintf(" [%s]", argName)
		default:
			return fmt.Sprintf(" [%s...]", argName)
		}
	}
	return fmt.Sprintf(" [%s...]", argName)
}
