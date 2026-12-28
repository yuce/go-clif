package clif

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yuce/go-utils/types"
)

var (
	// ErrHelp is returned when the -Help flag
	ErrHelp = errors.New("help requested")
	// ErrVersion is returned when the -Version flag
	ErrVersion = errors.New("version requested")
	// ErrBashCompletionRequested is returned when the built-in Bash
	// completion flag (enabled via WithBashCompletion) is used. The
	// completion script has been printed by then.
	ErrBashCompletionRequested = errors.New("bash completion requested")
)

func IsEarlyExit(err error) bool {
	return errors.Is(err, ErrHelp) || errors.Is(err, ErrVersion) || errors.Is(err, ErrBashCompletionRequested)
}

// Parse parses command-line arguments into a struct pointer v using generics.
// It returns the remaining positional arguments (those not consumed as flags)
// and an error if parsing fails.
func Parse[T any](v *T, opts ...Option) ([]string, error) {
	return ParseArgs(v, os.Args[1:], opts...)
}

// ParseArgs parses the given arguments into a struct pointer v using generics.
// It returns the remaining positional arguments (those not consumed as flags)
// and an error if parsing fails.
func ParseArgs[T any](v *T, args []string, opts ...Option) ([]string, error) {
	if v == nil {
		return nil, fmt.Errorf("struct pointer cannot be nil")
	}
	var op options
	for _, o := range opts {
		if err := o(&op); err != nil {
			return nil, err
		}
	}
	op.ApplyDefaults()
	val := reflect.ValueOf(v).Elem()
	fieldInfoMap, err := buildFieldInfo(v)
	if err != nil {
		return nil, err
	}
	// Check for conflicts with Help flag
	if _, exists := fieldInfoMap["help"]; exists {
		return nil, fmt.Errorf("field name 'Help' conflicts with built-in -Help flag")
	}
	if op.Version != "" {
		// Check for conflicts with Version flag
		if _, exists := fieldInfoMap["version"]; exists {
			return nil, fmt.Errorf("field name 'Version' conflicts with built-in -Version flag")
		}
	}
	// Check for conflicts with the built-in Bash completion flag
	if op.BashCompletion != "" {
		if _, exists := fieldInfoMap[strings.ToLower(op.BashCompletion)]; exists {
			return nil, fmt.Errorf("field name '%s' conflicts with built-in -%s flag", fieldInfoMap[strings.ToLower(op.BashCompletion)].longName, op.BashCompletion)
		}
	}
	// Determine shortcuts (only when unambiguous)
	shortcuts, flagToShortcuts := calculateShortcuts(fieldInfoMap)
	positional, nextIdx, requiredFlags, early, err := scanFlags(val, args, 0, fieldInfoMap, shortcuts, op.Version != "", true, op.BashCompletion)
	if err != nil {
		return nil, err
	}
	switch early {
	case earlyHelp:
		printHelp(op.Writer, os.Args[0], fieldInfoMap, flagToShortcuts, op)
		return nil, ErrHelp
	case earlyVersion:
		fmt.Fprintln(op.Writer, op.Version)
		return nil, ErrVersion
	case earlyBashCompletion:
		script, err := buildBashCompletionScript(v, op)
		if err != nil {
			return nil, err
		}
		fmt.Fprint(op.Writer, script)
		return nil, ErrBashCompletionRequested
	case earlyHelpWithCompletion:
		printCompletionHelp(op.Writer, os.Args[0], op)
		return nil, ErrHelp
	}
	// Everything from the stopping point on is positional. The "--"
	// separator, if present, is discarded.
	if nextIdx < len(args) {
		start := nextIdx
		if args[nextIdx] == "--" {
			start = nextIdx + 1
		}
		positional = append(positional, args[start:]...)
	}
	if op.ArgMin == 0 && op.ArgMax == 0 && len(positional) > 0 {
		return nil, fmt.Errorf("expected no arguments, see -Help")
	}
	if len(positional) < op.ArgMin {
		return nil, fmt.Errorf("at least %d arguments are required, got %d", op.ArgMin, len(positional))
	}
	if len(positional) > op.ArgMax {
		return nil, fmt.Errorf("at most %d arguments are accepted, got %d", op.ArgMax, len(positional))
	}
	if len(requiredFlags) > 0 {
		return nil, requiredFlagsError(requiredFlags)
	}
	return positional, nil
}

// requiredFlagsError returns an aggregated error for the missing required flags.
func requiredFlagsError(requiredFlags types.Set[string]) error {
	fs := requiredFlags.Slice()
	slices.Sort(fs)
	var sb strings.Builder
	sb.WriteString("required flag")
	if len(fs) > 1 {
		sb.WriteString("s")
	}
	sb.WriteString(" not set: ")
	sb.WriteString("-")
	sb.WriteString(fs[0])
	for _, f := range fs[1:] {
		sb.WriteString(", -")
		sb.WriteString(f)
	}
	return errors.New(sb.String())
}

// earlyResult encodes an early-exit request detected while scanning flags.
type earlyResult int

const (
	earlyNone earlyResult = iota
	earlyHelp
	earlyVersion
	earlyBashCompletion
	// earlyHelpWithCompletion is requested when the built-in -Help flag
	// (-Help/-help/-h) is given together with the built-in Bash completion
	// flag. Instead of the regular help, the caller prints help about how
	// to activate the Bash completion.
	earlyHelpWithCompletion
)

// scanFlags consumes flags from args starting at index start, setting fields
// described by fieldInfoMap on val. It stops at the first token that is not a
// flag or a flag value, returning the positional tokens seen before that
// point, the index of the first unconsumed token (nextIdx == len(args) if
// input was fully consumed), the set of required flags still unset, and any
// early-exit request (help/version). When nextIdx < len(args), the token at
// args[nextIdx] is either "--" or a non-flag token: everything from args[i:]
// onwards is returned verbatim in positional (the "--" itself is not
// included; callers decide how to treat the "--" separator). In action mode
// the caller treats such tokens as the action word plus the action's raw
// tail.
// scanFlags does not print help or version itself; it only reports them via
// earlyResult so callers decide how to react.
func scanFlags(val reflect.Value, args []string, start int,
	fieldInfoMap map[string]*fieldInfo,
	shortcuts map[rune]struct{},
	checkVersion bool,
	// bashCompletionFlag names the built-in Bash completion flag (empty when
	// WithBashCompletion is not set). It is passed even when checkCompletion
	// is false so that a flag named after it can be rejected with a
	// descriptive error instead of being reported as an unknown flag.
	// checkCompletion reports whether the completion flag is recognized
	// during this scan. In action mode the per-action scan passes false: the
	// completion flag is top-level only and is rejected after the action
	// word.
	checkCompletion bool,
	bashCompletionFlag string,
) (positional []string, nextIdx int, requiredFlags types.Set[string], early earlyResult, err error) {
	requiredFlags = types.NewSet[string]()
	for _, info := range fieldInfoMap {
		if info.required && info.fieldValue(val).IsZero() {
			requiredFlags.Add(info.longName)
		}
	}
	// seenFlags records the flags already given in this scan. A flag may be
	// given only once, except slice (and map) fields, which accumulate across
	// repetitions. Keys are the lower-case field names (for user flags) or
	// "help" for the built-in help flag.
	seenFlags := types.NewSet[string]()
	// markSeen records longName as given, returning an error if it was seen
	// before.
	markSeen := func(longName string) error {
		if seenFlags.Contains(longName) {
			return fmt.Errorf("flag -%s specified multiple times", longName)
		}
		seenFlags.Add(longName)
		return nil
	}
	// sawHelp records whether the built-in -Help flag (-Help/-help/-h) has
	// been seen yet. When the Bash completion flag also appears later in
	// the same scan, the caller prints help about activating the Bash
	// completion instead of the regular help.
	sawHelp := false
	for i := start; i < len(args); i++ {
		arg := args[i]
		// If "--" is encountered, stop here and let the caller handle it.
		if arg == "--" {
			if sawHelp {
				return nil, i, requiredFlags, earlyHelp, nil
			}
			return nil, i, requiredFlags, earlyNone, nil
		}
		// Double-dashed flags are not accepted; only single-dashed flags are.
		if strings.HasPrefix(arg, "--") {
			return nil, i, requiredFlags, earlyNone, fmt.Errorf("unknown flag %s", arg)
		}
		// Handle flags starting with a single dash (e.g., -File or -f).
		// Double-dashed flags are no longer accepted.
		if strings.HasPrefix(arg, "-") && len(arg) > 1 && arg[1] != '-' {
			shortPart := arg[1:]
			// Check if there's an inline value (e.g., -Verbose=true or -w/path)
			var inlineValue string
			if idx := strings.IndexRune(shortPart, '='); idx != -1 {
				inlineValue = shortPart[idx+1:]
				shortPart = shortPart[:idx]
			}
			// Check for built-in Help flag first (-Help, -help, or -h)
			if strings.EqualFold(shortPart, "help") || shortPart == "h" {
				if err := markSeen("Help"); err != nil {
					return nil, i, requiredFlags, earlyNone, err
				}
				sawHelp = true
				continue
			}
			if checkVersion {
				// Check for built-in Version flag first (-Version, -version, or -v)
				if strings.EqualFold(shortPart, "version") || shortPart == "v" {
					return nil, i, requiredFlags, earlyVersion, nil
				}
			}
			if bashCompletionFlag != "" && strings.EqualFold(shortPart, bashCompletionFlag) {
				if !checkCompletion {
					return nil, i, requiredFlags, earlyNone, fmt.Errorf("flag -%s is only accepted before the action", bashCompletionFlag)
				}
				// Check for the built-in Bash completion flag (enabled via
				// WithBashCompletion). If -Help was also given (before or
				// after this flag in the same scan), print help about
				// activating the completion instead of the script.
				if sawHelp || helpRequestedLater(args[i+1:]) {
					return nil, i, requiredFlags, earlyHelpWithCompletion, nil
				}
				return nil, i, requiredFlags, earlyBashCompletion, nil
			}
			// First check if it's a shortcut (single letter + optional value)
			if len(shortPart) == 1 {
				found := false
				shortcutChar := strings.ToLower(shortPart)
				_, ok := shortcuts[rune(shortcutChar[0])]
				if !ok {
					// ambiguous flag
					return nil, i, requiredFlags, earlyNone, fmt.Errorf("unknown flag %s", arg)
				}
				for _, info := range fieldInfoMap {
					if info.shortName == shortcutChar {
						found = true
						if !info.isSlice && !info.isMap {
							if err := markSeen(info.longName); err != nil {
								return nil, i, requiredFlags, earlyNone, err
							}
						}
						requiredFlags.Remove(info.longName)
						if info.isSlice || info.isMap {
							value := inlineValue
							if value == "" {
								if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
									value = args[i+1]
									i++
								} else {
									return nil, i, requiredFlags, earlyNone, fmt.Errorf("flag -%s requires a value", shortcutChar)
								}
							}
							if err := setFieldFromValue(info.fieldValue(val), value, info); err != nil {
								return nil, i, requiredFlags, earlyNone, fmt.Errorf("invalid value for -%s: %v", shortcutChar, err)
							}
						} else if info.isBool {
							// For boolean flags, inline value like -Verbose=false is possible
							if inlineValue != "" {
								b, err := strconv.ParseBool(inlineValue)
								if err != nil {
									return nil, i, requiredFlags, earlyNone, fmt.Errorf("invalid boolean value for -%s: %v", shortcutChar, err)
								}
								info.fieldValue(val).SetBool(b)
							} else {
								setFieldBool(info.fieldValue(val))
							}
						} else {
							value := inlineValue
							if value == "" {
								if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
									value = args[i+1]
									i++
								} else {
									return nil, i, requiredFlags, earlyNone, fmt.Errorf("flag -%s requires a value", shortcutChar)
								}
							}
							if err := setScalarValue(info.fieldValue(val), value, info); err != nil {
								return nil, i, requiredFlags, earlyNone, fmt.Errorf("invalid value for -%s: %v", shortcutChar, err)
							}
						}
						break
					}
				}
				if !found {
					return nil, i, requiredFlags, earlyNone, fmt.Errorf("unknown flag %s", arg)
				}
				continue
			}
			// Check if it's a full field name like -File or -Verbose
			info, exists := fieldInfoMap[strings.ToLower(shortPart)]
			if exists {
				if !info.isSlice && !info.isMap {
					if err := markSeen(info.longName); err != nil {
						return nil, i, requiredFlags, earlyNone, err
					}
				}
				requiredFlags.Remove(info.longName)
				if info.isSlice || info.isMap {
					// Slice and map fields need a value from next argument
					value := inlineValue
					if value == "" {
						if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
							return nil, i, requiredFlags, earlyNone, fmt.Errorf("flag -%s requires a value", shortPart)
						}
						nextArg := args[i+1]
						i++ // Skip the next argument since we're using it as value
						value = nextArg
					}
					if err := setFieldFromValue(info.fieldValue(val), value, info); err != nil {
						return nil, i, requiredFlags, earlyNone, fmt.Errorf("invalid value for -%s: %v", shortPart, err)
					}
					continue
				}
				if info.isBool {
					// Boolean flag with optional inline value
					if inlineValue != "" {
						b, err := strconv.ParseBool(inlineValue)
						if err != nil {
							return nil, i, requiredFlags, earlyNone, fmt.Errorf("invalid boolean value for -%s: %v", shortPart, err)
						}
						info.fieldValue(val).SetBool(b)
					} else {
						setFieldBool(info.fieldValue(val))
					}
					continue
				}
				// Scalar non-bool - needs a value from next argument
				value := inlineValue
				if value == "" {
					if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
						return nil, i, requiredFlags, earlyNone, fmt.Errorf("flag -%s requires a value", shortPart)
					}
					nextArg := args[i+1]
					i++ // Skip the next argument since we're using it as value
					value = nextArg
				}
				if err := setScalarValue(info.fieldValue(val), value, info); err != nil {
					return nil, i, requiredFlags, earlyNone, fmt.Errorf("invalid value for -%s: %v", shortPart, err)
				}
				continue
			}
			return nil, i, requiredFlags, earlyNone, fmt.Errorf("unknown flag %s", arg)
		}
		// Not a flag: stop here; the caller decides what to do with args[i:].
		if sawHelp {
			return positional, i, requiredFlags, earlyHelp, nil
		}
		return positional, i, requiredFlags, earlyNone, nil
	}
	if sawHelp {
		return nil, len(args), requiredFlags, earlyHelp, nil
	}
	return nil, len(args), requiredFlags, earlyNone, nil
}

type scalarType int

const (
	scalarString scalarType = iota
	scalarInt
	scalarFloat
	scalarBool
	scalarUint
)

type sliceType int

const (
	sliceString sliceType = iota
	sliceInt
	sliceUint
	sliceFloat
	sliceBool
	sliceUnsupported
)

type fieldInfo struct {
	name       string
	shortName  string
	longName   string
	fieldIdx   int
	index      []int // path for reflect.Value.FieldByIndex; equals []int{fieldIdx} for top-level fields
	helpText   string
	isBool     bool
	isSlice    bool
	isMap      bool
	required   bool
	scalarType scalarType
	sliceType  sliceType
}

// fieldValue returns the settable reflect.Value that this field info points to,
// resolving any embedded-struct path relative to root (the flag struct value).
func (info *fieldInfo) fieldValue(root reflect.Value) reflect.Value {
	return root.FieldByIndex(info.index)
}

// buildFieldInfo analyzes the exported fields of the struct pointed to by
// structPtr (which must be a non-nil pointer to a struct) and returns the
// field info map, keyed by lower-case flag name.
//
// Embedded (anonymous) struct fields are flattened: instead of creating a flag
// for the struct itself, flags are created for each of its exported fields, as
// if those fields were declared directly in the outer struct. This flattening
// is applied recursively. A named (non-embedded) struct field is not flattened;
// only anonymous struct fields are.
func buildFieldInfo(structPtr any) (map[string]*fieldInfo, error) {
	val := reflect.ValueOf(structPtr).Elem()
	fieldInfoMap := make(map[string]*fieldInfo)
	if err := collectFields(val.Type(), val, nil, fieldInfoMap); err != nil {
		return nil, err
	}
	return fieldInfoMap, nil
}

// collectFields walks the fields of the struct type typ (with value val, kept
// for CanSet checks) appending an entry to dst for every settable leaf field.
// prefix is the index path from the root struct to typ's first field. Anonymous
// struct fields recurse with their own index appended; all other fields become
// leaf entries whose index is the full path.
func collectFields(typ reflect.Type, val reflect.Value, prefix []int, dst map[string]*fieldInfo) error {
	for i := 0; i < typ.NumField(); i++ {
		fieldTyp := typ.Field(i)
		fieldVal := val.Field(i)
		if !fieldVal.CanSet() {
			continue // Skip unexported fields
		}
		index := append(append([]int{}, prefix...), i)
		if fieldTyp.Anonymous && fieldTyp.Type.Kind() == reflect.Struct {
			if err := collectFields(fieldTyp.Type, fieldVal, index, dst); err != nil {
				return err
			}
			continue
		}
		switch fieldTyp.Type.Kind() {
		case reflect.Bool, reflect.String,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64,
			reflect.Slice, reflect.Map:
			// Supported leaf kinds; Slice/Map element and key types are validated below.
		default:
			return fmt.Errorf("unsupported field type for field %s: %s (supported types: string, bool, numeric types, slices of those, and map[string]string)", fieldTyp.Name, fieldTyp.Type)
		}
		tag := fieldTyp.Tag.Get("clif")
		isb := fieldTyp.Type.Kind() == reflect.Bool
		info := &fieldInfo{
			name:      strings.ToLower(fieldTyp.Name),
			shortName: strings.ToLower(string(fieldTyp.Name[0])),
			longName:  fieldTyp.Name,
			fieldIdx:  i,
			index:     index,
			helpText:  tag,
			isBool:    isb,
		}
		info.required = !isb && strings.Contains(tag, "required")
		switch fieldTyp.Type.Kind() {
		case reflect.Slice:
			info.isSlice = true
			elemKind := fieldTyp.Type.Elem().Kind()
			if getSliceType(elemKind) == sliceUnsupported {
				return fmt.Errorf("unsupported slice element type for field %s: %s (supported slice types: []string, []int, []uint, []float, []bool and sized variants)", fieldTyp.Name, fieldTyp.Type)
			}
			info.sliceType = getSliceType(elemKind)
		case reflect.Map:
			if fieldTyp.Type.Key().Kind() == reflect.String && fieldTyp.Type.Elem().Kind() == reflect.String {
				info.isMap = true
			} else {
				return fmt.Errorf("unsupported map type for field %s: only map[string]string is supported", fieldTyp.Name)
			}
		default:
			info.scalarType = getScalarType(fieldTyp.Type.Kind())
		}
		dst[info.name] = info
	}
	return nil
}

func calculateShortcuts(fieldInfoMap map[string]*fieldInfo) (shortcuts map[rune]struct{}, flagToShortcut map[string]string) {
	firstLetters := map[rune][]string{}
	for _, info := range fieldInfoMap {
		r := rune(info.name[0])
		firstLetters[r] = append(firstLetters[r], info.name)
	}
	shortcuts = map[rune]struct{}{}
	flagToShortcut = map[string]string{}
	for r, names := range firstLetters {
		if len(names) == 1 {
			flagToShortcut[names[0]] = strings.ToLower(string(r))
			shortcuts[r] = struct{}{}
		}
	}
	return shortcuts, flagToShortcut
}

func getScalarType(kind reflect.Kind) scalarType {
	switch kind {
	case reflect.String:
		return scalarString
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return scalarInt
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return scalarUint
	case reflect.Float32, reflect.Float64:
		return scalarFloat
	case reflect.Bool:
		return scalarBool
	default:
		return scalarString
	}
}

func getSliceType(kind reflect.Kind) sliceType {
	switch kind {
	case reflect.String:
		return sliceString
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return sliceInt
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return sliceUint
	case reflect.Float32, reflect.Float64:
		return sliceFloat
	case reflect.Bool:
		return sliceBool
	default:
		return sliceUnsupported
	}
}

// setFieldFromValue sets a field from a value string, handling scalar, slice, and map types
func setFieldFromValue(fieldVal reflect.Value, value string, info *fieldInfo) error {
	if info.isSlice {
		return appendSliceValue(fieldVal, value, info)
	}
	if info.isMap {
		return setMapValue(fieldVal, value)
	}
	return setScalarValue(fieldVal, value, info)
}

func setScalarValue(fieldVal reflect.Value, value string, info *fieldInfo) error {
	switch info.scalarType {
	case scalarString:
		fieldVal.SetString(value)
	case scalarInt:
		i, err := parseTickleInt(value)
		if err != nil {
			return fmt.Errorf("invalid integer: %v", err)
		}
		fieldVal.SetInt(i)
	case scalarUint:
		u, err := parseTickleUint(value)
		if err != nil {
			return fmt.Errorf("invalid unsigned integer: %v", err)
		}
		fieldVal.SetUint(u)
	case scalarFloat:
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("invalid float: %v", err)
		}
		fieldVal.SetFloat(f)
	case scalarBool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("invalid boolean value: %v", err)
		}
		fieldVal.SetBool(b)
	default:
		return fmt.Errorf("unsupported type")
	}
	return nil
}

func appendSliceValue(fieldVal reflect.Value, value string, info *fieldInfo) error {
	elemType := fieldVal.Type().Elem()
	newElem := reflect.Zero(elemType)
	switch info.sliceType {
	case sliceString:
		newElem = reflect.ValueOf(value).Convert(elemType)
	case sliceInt:
		i, err := parseTickleInt(value)
		if err != nil {
			return fmt.Errorf("invalid integer: %v", err)
		}
		newElem = reflect.ValueOf(int(i)).Convert(elemType)
	case sliceUint:
		u, err := parseTickleUint(value)
		if err != nil {
			return fmt.Errorf("unsigned integer: %v", err)
		}
		newElem = reflect.ValueOf(uint(u)).Convert(elemType)
	case sliceFloat:
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("invalid float: %v", err)
		}
		newElem = reflect.ValueOf(f).Convert(elemType)
	case sliceBool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("invalid boolean value: %v", err)
		}
		newElem = reflect.ValueOf(b).Convert(elemType)
	default:
		return fmt.Errorf("unsupported slice type")
	}
	fieldVal.Set(reflect.Append(fieldVal, newElem))
	return nil
}

func setMapValue(fieldVal reflect.Value, value string) error {
	key, val, found := strings.Cut(value, "=")
	if !found {
		return fmt.Errorf("invalid key=value format: %q (expected key=value)", value)
	}
	if key == "" {
		return fmt.Errorf("empty key in key=value pair: %q", value)
	}
	if fieldVal.IsNil() {
		fieldVal.Set(reflect.MakeMap(fieldVal.Type()))
	}
	fieldVal.SetMapIndex(reflect.ValueOf(key), reflect.ValueOf(val))
	return nil
}

func setFieldBool(fieldVal reflect.Value) {
	fieldVal.SetBool(true)
}

// tickleBasePrefixes maps Tickle base prefixes to their radix.
var tickleBasePrefixes = []struct {
	prefix string
	radix  int
}{
	{"0x", 16},
	{"0o", 8},
	{"0d", 10},
}

// tickleSuffixes lists Tickle number suffixes with their multipliers, sorted
// by suffix length (longest first) to avoid ambiguous matches.
var tickleSuffixes = []struct {
	suffix     string
	multiplier uint64
}{
	{"kb", 1 << 10},
	{"mb", 1 << 20},
	{"gb", 1 << 30},
	{"tb", 1 << 40},
	{"pb", 1 << 50},
	{"eb", 1 << 60},
	{"ns", 1},
	{"us", 1_000},
	{"ms", 1_000_000},
	{"s", 1_000_000_000},
	{"m", 60_000_000_000},
	{"h", 3_600_000_000_000},
}

// parseTickleInt parses a Tickle-style integer value and returns it as int64.
// Supported formats:
//   - Plain signed decimal: "42", "-17", "+3"
//   - Hexadecimal (unsigned): "0xff"
//   - Octal (unsigned): "0o77"
//   - Explicit decimal (unsigned): "0d42"
//   - Size suffixes (unsigned): "1kb", "512mb", etc.
//   - Time suffixes (unsigned): "100ms", "30s", etc.
func parseTickleInt(value string) (int64, error) {
	if strings.HasPrefix(value, "-") {
		digits := value[1:]
		if digits == "" {
			return 0, fmt.Errorf("missing digits after '-' in %q", value)
		}
		for _, c := range digits {
			if c < '0' || c > '9' {
				return 0, fmt.Errorf("invalid signed integer: %q", value)
			}
		}
		n, err := strconv.ParseInt(digits, 10, 64)
		if err != nil {
			return 0, err
		}
		return -n, nil
	}
	u, err := parseTickleUnsigned(value)
	if err != nil {
		return 0, err
	}
	if u > math.MaxInt64 {
		return 0, fmt.Errorf("value out of range: %s", value)
	}
	return int64(u), nil
}

// parseTickleUint parses a Tickle-style unsigned integer value and returns it
// as uint64. Negative values are rejected.
func parseTickleUint(value string) (uint64, error) {
	if strings.HasPrefix(value, "-") {
		return 0, fmt.Errorf("negative value not allowed: %q", value)
	}
	return parseTickleUnsigned(value)
}

// parseTickleUnsigned parses a non-negative Tickle-style number (with optional
// base prefix and/or suffix) and returns it as uint64.
func parseTickleUnsigned(value string) (uint64, error) {
	value = strings.TrimPrefix(value, "+")
	if value == "" {
		return 0, errors.New("empty value")
	}

	radix := 10
	multiplier := uint64(1)

	for _, bp := range tickleBasePrefixes {
		if strings.HasPrefix(value, bp.prefix) {
			radix = bp.radix
			value = value[len(bp.prefix):]
			break
		}
	}

	for _, ts := range tickleSuffixes {
		if strings.HasSuffix(value, ts.suffix) {
			multiplier = ts.multiplier
			value = value[:len(value)-len(ts.suffix)]
			break
		}
	}

	if value == "" {
		return 0, errors.New("missing digits")
	}

	for _, c := range value {
		if !isDigitForRadix(c, radix) {
			return 0, fmt.Errorf("invalid digit %q in %q", c, value)
		}
	}

	n, err := strconv.ParseUint(value, radix, 64)
	if err != nil {
		return 0, err
	}

	if multiplier > 1 && n > math.MaxUint64/multiplier {
		return 0, fmt.Errorf("value out of range: %s", value)
	}

	return n * multiplier, nil
}

// isDigitForRadix reports whether c is a valid digit in the given radix.
func isDigitForRadix(c rune, radix int) bool {
	if c >= '0' && c < '0'+rune(radix) {
		return true
	}
	if radix > 10 {
		if c >= 'a' && c < 'a'+rune(radix-10) {
			return true
		}
		if c >= 'A' && c < 'A'+rune(radix-10) {
			return true
		}
	}
	return false
}

func printHelp(w io.Writer, commandName string, fieldInfoMap map[string]*fieldInfo, shortcuts map[string]string, opts options) {
	argName := opts.ArgName
	if argName == "" {
		argName = "arg"
	}
	if opts.ArgMin == 0 {
		switch opts.ArgMax {
		case 0:
			argName = ""
		case 1:
			argName = fmt.Sprintf("[%s]", argName)
		default:
			argName = fmt.Sprintf("[%s...]", argName)
		}
	} else if opts.ArgMax > 1 {
		argName = fmt.Sprintf("[%s...]", argName)
	}
	if opts.Prog != "" {
		commandName = opts.Prog
	}
	fmt.Fprintf(w, "%s [options] %s\n\n", commandName, argName)
	fmt.Fprintln(w, "Options:")
	// Collect all field names and sort them by long flag name (TitleCase)
	type nameEntry struct {
		longName string
		info     *fieldInfo
	}
	entries := make([]nameEntry, 0, len(fieldInfoMap))
	for _, info := range fieldInfoMap {
		entries = append(entries, nameEntry{longName: info.longName, info: info})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].longName < entries[j].longName
	})
	// Print Help first (built-in), then other fields in alphabetical order by long name
	fmt.Fprintf(w, "\t-Help/-h\n\t\tPrints the help, and exits.\n")
	if opts.Version != "" {
		fmt.Fprintf(w, "\t-Version/-v\n\t\tPrints the version, and exits.\n")
	}
	if opts.BashCompletion != "" {
		fmt.Fprintf(w, "\t-%s\n\t\tPrints the Bash completion script for this command, and exits.\n\t\tCombine with -Help (e.g. -Help -%s) for installation instructions.\n", opts.BashCompletion, opts.BashCompletion)
	}
	for _, entry := range entries {
		info := entry.info
		// Build flag display with both short and long flags
		var longFlag string
		if shortcut, ok := shortcuts[info.name]; ok {
			// Only show shortcut if it exists (unambiguous)
			longFlag = fmt.Sprintf("\t-%s/-%s", info.longName, shortcut)
		} else {
			// No valid shortcut due to ambiguity - only show long flag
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
	if opts.Help != "" {
		fmt.Fprintf(w, "\n%s\n", opts.Help)
	}
}

// helpRequestedLater reports whether the built-in -Help flag
// (-Help/-help/-h) appears among the remaining args. Flag values never
// start with a dash, so any such token encountered before a "--"
// separator would be interpreted as the help flag by scanFlags.
func helpRequestedLater(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if !strings.HasPrefix(arg, "-") || len(arg) < 2 {
			continue
		}
		shortPart := arg[1:]
		if idx := strings.IndexRune(shortPart, '='); idx != -1 {
			shortPart = shortPart[:idx]
		}
		if strings.EqualFold(shortPart, "help") || shortPart == "h" {
			return true
		}
	}
	return false
}

// printCompletionHelp prints help about how to activate the Bash completion
// when the built-in -Help flag is given together with the built-in Bash
// completion flag.
func printCompletionHelp(w io.Writer, commandName string, opts options) {
	prog := opts.Prog
	if prog == "" {
		prog = commandName
	}
	completionFlag := "-" + opts.BashCompletion
	fmt.Fprintf(w, "Bash completion for %s\n\n", prog)
	fmt.Fprintf(w, "This program supports Bash completion through the built-in %s flag.\n\n", completionFlag)
	fmt.Fprintf(w, "Print the completion script and activate it for the current shell:\n\n")
	fmt.Fprintf(w, "\teval \"$(%s %s)\"\n\n", prog, completionFlag)
	fmt.Fprintf(w, "Or install it permanently by saving the script somewhere on your\n")
	fmt.Fprintf(w, "completion path, for example:\n\n")
	fmt.Fprintf(w, "\t%s %s > /etc/bash_completion.d/%s\n\n", prog, completionFlag, prog)
	fmt.Fprintf(w, "and sourcing it from your shell (or starting a new shell).\n")
}

func getTypeString(scalar scalarType, slice sliceType, isSlice bool) string {
	if isSlice {
		switch slice {
		case sliceString:
			return "string"
		case sliceInt:
			return "int"
		case sliceUint:
			return "uint"
		case sliceFloat:
			return "float"
		case sliceBool:
			return "bool"
		default:
			return "unknown"
		}
	}
	switch scalar {
	case scalarString:
		return "string"
	case scalarInt:
		return "int"
	case scalarUint:
		return "uint"
	case scalarFloat:
		return "float"
	case scalarBool:
		return "bool"
	default:
		return "unknown"
	}
}
