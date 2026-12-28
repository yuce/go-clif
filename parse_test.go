package clif_test

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/yuce/go-utils/assert"

	"github.com/yuce/go-clif"
)

func TestParseBasic(t *testing.T) {
	type Flags struct {
		File []string `clif:"Specify input files"`
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"-File", "file1.txt", "-File", "file2.md"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(flags.File) != 2 {
		t.Errorf("Expected 2 files, got %d: %v", len(flags.File), len(flags.File))
	}

	if flags.File[0] != "file1.txt" || flags.File[1] != "file2.md" {
		t.Errorf("Files don't match: %v", len(flags.File))
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseWithPositionalArgs(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
		Verbose   bool
	}

	var flags Flags
	args := []string{"-Workspace", "/home/sam/ws", "-Verbose", "arg1", "arg2"}
	remaining, err := clif.ParseArgs(&flags, args, clif.WithArgMin(2))

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if flags.Workspace != "/home/sam/ws" {
		t.Errorf("Expected Workspace=/home/sam/ws, got %s", flags.Workspace)
	}

	if !flags.Verbose {
		t.Error("Expected Verbose=true")
	}

	if len(remaining) != 2 || remaining[0] != "arg1" || remaining[1] != "arg2" {
		t.Errorf("Expected remaining=[arg1 arg2], got %v", remaining)
	}
}

func TestParseShortcuts(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"-w", "/home/sam/ws"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if flags.Workspace != "/home/sam/ws" {
		t.Errorf("Expected Workspace=/home/sam/ws, got %s", flags.Workspace)
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseNilPointer(t *testing.T) {
	_, err := clif.Parse[*struct{}](nil, nil)

	if err == nil {
		t.Error("Expected error for nil pointer")
	}
}

func TestParseConflictingHelpField(t *testing.T) {
	type Flags struct {
		Help string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, nil)

	if err == nil {
		t.Error("Expected error when using 'Help' field name")
	}
}

func TestParseIntSlice(t *testing.T) {
	type Flags struct {
		Timeouts []int
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"-Timeouts", "10", "-Timeouts", "20", "-Timeouts", "30"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(flags.Timeouts) != 3 {
		t.Errorf("Expected 3 timeouts, got %d: %v", len(flags.Timeouts), flags.Timeouts)
	}

	if flags.Timeouts[0] != 10 || flags.Timeouts[1] != 20 || flags.Timeouts[2] != 30 {
		t.Errorf("Timeouts don't match: %v", len(flags.Timeouts))
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseFloatFlag(t *testing.T) {
	type Flags struct {
		Ratio float64 `clif:"The ratio value"`
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"-Ratio", "0.75"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if flags.Ratio != 0.75 {
		t.Errorf("Expected Ratio=0.75, got %f", flags.Ratio)
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseBoolFlagWithInlineValue(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	// Boolean flags can have inline values like -Verbose=true or just -Verbose
	remaining, err := clif.ParseArgs(&flags, []string{"-Verbose=true"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !flags.Verbose {
		t.Error("Expected Verbose=true")
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseAmbiguousShortcuts(t *testing.T) {
	type Flags struct {
		Workspace string // starts with w
		Write     string // also starts with w - should NOT get shortcut
	}
	var flags Flags
	// Neither field should get a shortcut because both start with 'w'
	remaining, err := clif.ParseArgs(&flags, []string{"-Workspace", "/ws", "-Write", "output.txt"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Workspace != "/ws" {
		t.Errorf("Expected Workspace=/ws, got %s", flags.Workspace)
	}
	if flags.Write != "output.txt" {
		t.Errorf("Expected Write=output.txt, got %s", flags.Write)
	}
	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseAmbiguousShortcuts_Error(t *testing.T) {
	type Flags struct {
		Workspace string // starts with w
		Write     string // also starts with w - should NOT get shortcut
	}
	var flags Flags
	// Neither field should get a shortcut because both start with 'w'
	_, err := clif.ParseArgs(&flags, []string{"-w", "shortcut"})
	if err == nil {
		t.Fatal("Expected error")
	}
}

func TestParseHelpFlag(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
		Verbose   bool
	}
	var flags Flags
	// Capture stdout by redirecting; we'll check that help is printed
	// and ErrHelp is returned
	_, err := clif.ParseArgs(&flags, []string{"-Help"})
	if err == nil {
		t.Fatal("Expected ErrHelp when -Help flag is given")
	}
	if err != clif.ErrHelp {
		t.Errorf("Expected ErrHelp, got %v", err)
	}
}

func TestParseHelpLongFlag(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags

	_, err := clif.ParseArgs(&flags, []string{"-Help"})

	if err == nil {
		t.Fatal("Expected ErrHelp when -Help flag is given")
	}

	if err != clif.ErrHelp {
		t.Errorf("Expected ErrHelp, got %v", err)
	}
}

func TestParseHelpLowercase(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags

	_, err := clif.ParseArgs(&flags, []string{"-help"})

	if err == nil {
		t.Fatal("Expected ErrHelp when -help flag is given (lowercase)")
	}

	if err != clif.ErrHelp {
		t.Errorf("Expected ErrHelp, got %v", err)
	}
}

func TestParseHelpWithOtherArgs(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags

	// Help should be processed even if there are other arguments before it
	_, err := clif.ParseArgs(&flags, []string{"-Workspace", "/test", "-Help"})

	if err == nil {
		t.Fatal("Expected ErrHelp when -Help flag is present among other args")
	}

	if err != clif.ErrHelp {
		t.Errorf("Expected ErrHelp, got %v", err)
	}
}

// TestParseHelpShortFlag verifies that -h works as a shortcut for -Help
func TestParseHelpShortFlag(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags

	_, err := clif.ParseArgs(&flags, []string{"-h"})

	if err == nil {
		t.Fatal("Expected ErrHelp when -h flag is given")
	}

	if err != clif.ErrHelp {
		t.Errorf("Expected ErrHelp, got %v", err)
	}
}

// TestAmbiguousShortcutsInHelp verifies that fields with ambiguous first letters
// don't show a misleading shortcut in the help output.
func TestAmbiguousShortcutsInHelp(t *testing.T) {
	type Flags struct {
		Workspace    string `clif:"Specify workspace directory"`
		LogPath      string `clif:"Path to log file"`
		LlamaVersion string `clif:"Llama model version"`
	}

	var flags Flags

	// Capture stdout by redirecting os.Stdout temporarily
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	_, err := clif.ParseArgs(&flags, []string{"-Help"})

	w.Close()
	os.Stdout = oldStdout

	if err == nil {
		t.Fatal("Expected ErrHelp when -Help flag is given")
	}

	if err != clif.ErrHelp {
		t.Errorf("Expected ErrHelp, got %v", err)
	}

	// Read captured output
	buf := new(bytes.Buffer)
	buf.ReadFrom(r)
	output := buf.String()

	// Verify that LogPath and LlamaVersion do NOT have shortcuts (both start with 'l')
	// They should only show -LogPath and -LlamaVersion without any -l/ prefix
	if strings.Contains(output, "-l/-LogPath") {
		t.Error("Expected LogPath to NOT have shortcut -l due to ambiguity with LlamaVersion")
	}

	if strings.Contains(output, "-l/-LlamaVersion") {
		t.Error("Expected LlamaVersion to NOT have shortcut -l due to ambiguity with LogPath")
	}

	// Workspace starts with 'w' which is unique, so it SHOULD have -w shortcut
	// The format is now long_flag/short_flag: -Workspace/-w
	if !strings.Contains(output, "-Workspace/-w") {
		t.Error("Expected Workspace to HAVE shortcut -w since it's unambiguous, format: -Workspace/-w")
	}
}

func TestParseUnknownLongFlag(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Unknown"})

	if err == nil {
		t.Error("Expected error for unknown long flag")
	}

	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected 'unknown flag' in error message, got: %v", err)
	}
}

func TestParseUnknownLongFlagWithValue(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Unknown=value"})

	if err == nil {
		t.Error("Expected error for unknown long flag with value")
	}

	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected 'unknown flag' in error message, got: %v", err)
	}
}

// TestParseDoubleDashedFlagRejected verifies that double-dashed flags like
// --Workspace are no longer accepted: only single-dashed flags (-Workspace)
// are recognized.
func TestParseDoubleDashedFlagRejected(t *testing.T) {
	type Flags struct {
		Workspace string
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"--Workspace", "/ws"})
	if err == nil {
		t.Fatal("Expected error for double-dashed flag --Workspace")
	}
	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected 'unknown flag' in error message, got: %v", err)
	}
	// The inline value form is rejected too.
	var flags2 Flags
	_, err = clif.ParseArgs(&flags2, []string{"--Workspace=/ws"})
	if err == nil {
		t.Fatal("Expected error for double-dashed flag --Workspace=/ws")
	}
	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected 'unknown flag' in error message, got: %v", err)
	}
}

// TestParseDoubleDashedHelpRejected verifies that --Help (double dashed) is no
// longer treated as the built-in help flag; it surfaces as an unknown flag.
func TestParseDoubleDashedHelpRejected(t *testing.T) {
	type Flags struct {
		Workspace string
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"--Help"})
	if err == nil {
		t.Fatal("Expected error for double-dashed flag --Help")
	}
	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected 'unknown flag' in error message, got: %v", err)
	}
}

func TestParseUnknownShortFlag(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-x"})

	if err == nil {
		t.Fatal("Expected error for unknown short flag")
	}

	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected 'unknown flag' in error message, got: %v", err)
	}
}

func TestParseUnknownShortFlagFullName(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Unknown"})

	if err == nil {
		t.Error("Expected error for unknown short flag with full name")
	}

	if !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected 'unknown flag' in error message, got: %v", err)
	}
}

func TestSingleRequiredFlagNotSpecified(t *testing.T) {
	var flags struct {
		Required1 string `clif:"This is a required flag"`
		Optional  string
	}
	_, err := clif.ParseArgs(&flags, []string{})
	if err == nil {
		t.Fatal("Expected an error")
	}
	targetErr := "required flag not set: -Required1"
	assert.StringEqual(targetErr, err.Error())
}

func TestMultipleRequiredFlagsNotSpecified(t *testing.T) {
	var flags struct {
		Required1        string `clif:"This is a required flag"`
		AnotherRequired2 string `clif:"This is another required flag"`
		Optional         string
	}
	_, err := clif.ParseArgs(&flags, []string{})
	if err == nil {
		t.Fatal("Expected an error")
	}
	targetErr := "required flags not set: -AnotherRequired2, -Required1"
	assert.StringEqual(targetErr, err.Error())
}

func TestSingleRequiredFlagSpecified(t *testing.T) {
	type Flags struct {
		Required1 string `clif:"This is a required flag"`
		Optional  string
	}
	var flags Flags
	// long flag
	_, err := clif.ParseArgs(&flags, []string{"-Required1", "foo"})
	if err != nil {
		t.Fatal(err)
	}
	target := Flags{
		Required1: "foo",
	}
	if !reflect.DeepEqual(target, flags) {
		t.Fatalf("%#v\n!=\n%#v", target, flags)
	}
	// short flag
	_, err = clif.ParseArgs(&flags, []string{"-r", "foo"})
	if err != nil {
		t.Fatal(err)
	}
	target = Flags{
		Required1: "foo",
	}
	if !reflect.DeepEqual(target, flags) {
		t.Fatalf("%#v\n!=\n%#v", target, flags)
	}
}

func TestMultipleRequiredFlagSpecified(t *testing.T) {
	type Flags struct {
		Required1        string `clif:"This is a required flag"`
		AnotherRequired2 string `clif:"Yet another required flag"`
		Optional         string
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Required1", "foo", "-a", "bar"})
	if err != nil {
		t.Fatal(err)
	}
	target := Flags{
		Required1:        "foo",
		AnotherRequired2: "bar",
	}
	if !reflect.DeepEqual(target, flags) {
		t.Fatalf("%#v\n!=\n%#v", target, flags)
	}
}

func TestRequiredFlagExists(t *testing.T) {
	type Flags struct {
		Req string `clif:"This is a required arg"`
	}
	flags := Flags{
		Req: "some-value",
	}
	_, err := clif.ParseArgs(&flags, nil)
	if err != nil {
		t.Fatal(err)
	}
	target := Flags{
		Req: "some-value",
	}
	if !reflect.DeepEqual(target, flags) {
		t.Fatalf("%#v\n!=\n%#v", target, flags)
	}
}

func TestWithVersion(t *testing.T) {
	var flags struct{}
	for _, flag := range []string{"-Version", "-v"} {
		t.Run(flag, func(t *testing.T) {
			buf := &bytes.Buffer{}
			_, err := clif.ParseArgs(&flags, []string{flag},
				clif.WithWriter(buf),
				clif.WithVersion("0.1.0"))
			if !errors.Is(err, clif.ErrVersion) {
				t.Fatalf("expected ErrVersion, got: %v", err)
			}
			assert.StringEqual("0.1.0\n", buf.String())
		})
	}
}

func TestWithBashCompletion(t *testing.T) {
	type Flags struct {
		File string
	}
	t.Run("completion flag prints script and returns ErrBashCompletionRequested", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-completion"},
			clif.WithWriter(buf),
			clif.WithProg("myprog"),
			clif.WithBashCompletion("completion"))
		if !errors.Is(err, clif.ErrBashCompletionRequested) {
			t.Fatalf("expected ErrBashCompletionRequested, got: %v", err)
		}
		if !clif.IsEarlyExit(err) {
			t.Error("expected IsEarlyExit to be true")
		}
		output := buf.String()
		if !strings.Contains(output, "bash completion for myprog") {
			t.Errorf("expected completion script, got: %q", output)
		}
		if !strings.Contains(output, "-File") || !strings.Contains(output, "-Help") || !strings.Contains(output, "-completion") {
			t.Errorf("expected completion script to contain flag words, got: %q", output)
		}
	})

	t.Run("completion flag is case-insensitive", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-Completion"},
			clif.WithWriter(buf),
			clif.WithBashCompletion("completion"))
		if !errors.Is(err, clif.ErrBashCompletionRequested) {
			t.Fatalf("expected ErrBashCompletionRequested, got: %v", err)
		}
	})

	t.Run("flag is inert without WithBashCompletion", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-completion"},
			clif.WithWriter(buf),
			clif.WithBashCompletion(""))
		if err == nil {
			t.Fatal("expected an error for unknown flag, got nil")
		}
		if errors.Is(err, clif.ErrBashCompletionRequested) {
			t.Fatalf("expected unknown flag error, got ErrBashCompletionRequested")
		}
	})

	t.Run("help together with completion flag prints activation help", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-Help", "-completion"},
			clif.WithWriter(buf),
			clif.WithProg("myprog"),
			clif.WithBashCompletion("completion"))
		if !errors.Is(err, clif.ErrHelp) {
			t.Fatalf("expected ErrHelp, got: %v", err)
		}
		if !clif.IsEarlyExit(err) {
			t.Error("expected IsEarlyExit to be true")
		}
		output := buf.String()
		if !strings.Contains(output, "Bash completion for myprog") {
			t.Errorf("expected completion activation help, got: %q", output)
		}
		if !strings.Contains(output, `eval "$(myprog -completion)"`) {
			t.Errorf("expected eval activation line, got: %q", output)
		}
		// The completion script itself must not be printed.
		if strings.Contains(output, "_myprog_completions()") {
			t.Errorf("did not expect the completion script, got: %q", output)
		}
	})

	t.Run("completion flag together with help prints activation help (reversed order)", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-completion", "-h"},
			clif.WithWriter(buf),
			clif.WithProg("myprog"),
			clif.WithBashCompletion("completion"))
		if !errors.Is(err, clif.ErrHelp) {
			t.Fatalf("expected ErrHelp, got: %v", err)
		}
		if !strings.Contains(buf.String(), "Bash completion for myprog") {
			t.Errorf("expected completion activation help, got: %q", buf.String())
		}
	})

	t.Run("help alone still prints regular help", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-h"},
			clif.WithWriter(buf),
			clif.WithProg("myprog"),
			clif.WithBashCompletion("completion"))
		if !errors.Is(err, clif.ErrHelp) {
			t.Fatalf("expected ErrHelp, got: %v", err)
		}
		output := buf.String()
		if !strings.Contains(output, "Options:") {
			t.Errorf("expected regular help, got: %q", output)
		}
		if strings.Contains(output, "Bash completion for") {
			t.Errorf("did not expect completion activation help, got: %q", output)
		}
	})

	t.Run("conflicting field name is rejected", func(t *testing.T) {
		type Conflicting struct {
			Completion string
		}
		var flags Conflicting
		_, err := clif.ParseArgs(&flags, nil, clif.WithBashCompletion("completion"))
		if err == nil {
			t.Fatal("expected conflict error, got nil")
		}
		if !strings.Contains(err.Error(), "conflicts") {
			t.Errorf("expected conflict error, got: %v", err)
		}
	})
}

// -- Regression tests for bugs in PROBLEMS.md --

// TestParseUintScalar verifies that scalar uint fields are parsed correctly (Bug #1).
func TestParseUintScalar(t *testing.T) {
	type Flags struct {
		Limit uint `clif:"Maximum limit"`
		Port  uint16
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Limit", "42", "-Port", "8080"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Limit != 42 {
		t.Errorf("Expected Limit=42, got %d", flags.Limit)
	}
	if flags.Port != 8080 {
		t.Errorf("Expected Port=8080, got %d", flags.Port)
	}
}

// TestParseUintScalarLongForm verifies uint parsing with -Flag=value form (Bug #1).
func TestParseUintScalarLongForm(t *testing.T) {
	type Flags struct {
		Limit uint
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Limit=99"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Limit != 99 {
		t.Errorf("Expected Limit=99, got %d", flags.Limit)
	}
}

// TestParseUintScalarInvalid verifies that an invalid uint value produces an error (Bug #1).
func TestParseUintScalarInvalid(t *testing.T) {
	type Flags struct {
		Limit uint
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Limit", "not-a-number"})
	if err == nil {
		t.Fatal("Expected error for invalid uint value")
	}
	if !strings.Contains(err.Error(), "invalid unsigned integer") {
		t.Errorf("Expected 'invalid unsigned integer' in error, got: %v", err)
	}
}

// TestHelpSliceTypes verifies that help output shows the correct type for slice fields (Bug #2).
func TestHelpSliceTypes(t *testing.T) {
	type Flags struct {
		Ints   []int     `clif:"Integer values"`
		Uints  []uint    `clif:"Unsigned integer values"`
		Floats []float64 `clif:"Float values"`
		Bools  []bool    `clif:"Boolean values"`
		Strs   []string  `clif:"String values"`
	}

	var flags Flags
	buf := &bytes.Buffer{}
	_, err := clif.ParseArgs(&flags, []string{"-Help"}, clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("Expected ErrHelp, got: %v", err)
	}

	output := buf.String()

	checks := []struct {
		flag string
		typ  string
	}{
		{"-Ints", "int"},
		{"-Uints", "uint"},
		{"-Floats", "float"},
		{"-Bools", "bool"},
		{"-Strs", "string"},
	}

	for _, c := range checks {
		// Find the line containing the flag and check it has the right type
		found := false
		for line := range strings.SplitSeq(output, "\n") {
			if strings.Contains(line, c.flag) && strings.Contains(line, "(can be repeated)") {
				found = true
				if !strings.Contains(line, "("+c.typ+")") {
					t.Errorf("Expected %s to show type (%s), got line: %s", c.flag, c.typ, line)
				}
				break
			}
		}
		if !found {
			t.Errorf("Expected flag %s in help output", c.flag)
		}
	}
}

// TestHelpScalarUintType verifies that help output shows "uint" for scalar uint fields (Bug #1 + #2).
func TestHelpScalarUintType(t *testing.T) {
	type Flags struct {
		Limit uint `clif:"Maximum limit"`
	}

	var flags Flags
	buf := &bytes.Buffer{}
	_, err := clif.ParseArgs(&flags, []string{"-Help"}, clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("Expected ErrHelp, got: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "(uint)") {
		t.Errorf("Expected help to show (uint) for uint field, got:\n%s", output)
	}
}

// TestRequiredFlagInlineLongForm verifies that -Flag=value clears the required flag (Bug #3).
func TestRequiredFlagInlineLongForm(t *testing.T) {
	type Flags struct {
		Req string `clif:"This is a required flag"`
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Req=foo"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Req != "foo" {
		t.Errorf("Expected Req=foo, got %s", flags.Req)
	}
}

// TestRequiredFlagLowercaseLongForm verifies that -lowercase clears the required flag (Bug #3).
func TestRequiredFlagLowercaseLongForm(t *testing.T) {
	type Flags struct {
		Req string `clif:"This is a required flag"`
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-req", "foo"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Req != "foo" {
		t.Errorf("Expected Req=foo, got %s", flags.Req)
	}
}

// TestRequiredFlagTitleCaseLongForm verifies that -Req (exact case) clears the required flag (Bug #3).
func TestRequiredFlagTitleCaseLongForm(t *testing.T) {
	type Flags struct {
		Req string `clif:"This is a required flag"`
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Req", "foo"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Req != "foo" {
		t.Errorf("Expected Req=foo, got %s", flags.Req)
	}
}

// -- Map[string]string tests --

func TestParseMapBasic(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string `clif:"Key-value pairs"`
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"-KeyValue", "key1=value1", "-KeyValue", "key2=value2"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"key1": "value1", "key2": "value2"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseMapLongForm(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KeyValue", "key1=value1"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"key1": "value1"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
}

func TestParseMapInlineLongForm(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KeyValue=key1=value1"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"key1": "value1"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
}

func TestParseMapShortcut(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-k", "key1=value1"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"key1": "value1"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
}

func TestParseMapShortcutInline(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-k=key1=value1"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"key1": "value1"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
}

func TestParseMapOverwriteKey(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KeyValue", "key=value1", "-KeyValue", "key=value2"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"key": "value2"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
}

func TestParseMapValueWithEquals(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KeyValue", "key=value=with=equals"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"key": "value=with=equals"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
}

func TestParseMapInvalidFormat(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KeyValue", "no-equals-sign"})

	if err == nil {
		t.Fatal("Expected error for invalid key=value format")
	}
	if !strings.Contains(err.Error(), "invalid key=value format") {
		t.Errorf("Expected 'invalid key=value format' in error, got: %v", err)
	}
}

func TestParseMapEmptyKey(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KeyValue", "=value"})

	if err == nil {
		t.Fatal("Expected error for empty key")
	}
	if !strings.Contains(err.Error(), "empty key") {
		t.Errorf("Expected 'empty key' in error, got: %v", err)
	}
}

func TestParseMapRequiresValue(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KeyValue"})

	if err == nil {
		t.Fatal("Expected error when map flag has no value")
	}
	if !strings.Contains(err.Error(), "requires a value") {
		t.Errorf("Expected 'requires a value' in error, got: %v", err)
	}
}

func TestParseUnsupportedMapType(t *testing.T) {
	type Flags struct {
		IntMap map[string]int
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, nil)

	if err == nil {
		t.Fatal("Expected error for unsupported map type")
	}
	if !strings.Contains(err.Error(), "unsupported map type") {
		t.Errorf("Expected 'unsupported map type' in error, got: %v", err)
	}
}

func TestParseMapHelpOutput(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string `clif:"Key-value pairs"`
	}

	var flags Flags
	buf := &bytes.Buffer{}
	_, err := clif.ParseArgs(&flags, []string{"-Help"}, clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("Expected ErrHelp, got: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "(key=value)") {
		t.Errorf("Expected help to show (key=value) for map field, got:\n%s", output)
	}
	if !strings.Contains(output, "(can be repeated)") {
		t.Errorf("Expected help to show (can be repeated) for map field, got:\n%s", output)
	}
}

func TestParseMapWithOtherFlags(t *testing.T) {
	type Flags struct {
		KeyValue  map[string]string
		Workspace string
		Verbose   bool
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{
		"-KeyValue", "a=1",
		"-Workspace", "/ws",
		"-Verbose",
		"positional",
	}, clif.WithArgMin(1))

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"a": "1"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
	if flags.Workspace != "/ws" {
		t.Errorf("Expected Workspace=/ws, got %s", flags.Workspace)
	}
	if !flags.Verbose {
		t.Error("Expected Verbose=true")
	}
	if len(remaining) != 1 || remaining[0] != "positional" {
		t.Errorf("Expected [positional], got %v", remaining)
	}
}

func TestParseMapMultipleKeysSameFlag(t *testing.T) {
	type Flags struct {
		KeyValue map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{
		"-KeyValue", "x=1",
		"-KeyValue", "y=2",
		"-KeyValue", "z=3",
	})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := map[string]string{"x": "1", "y": "2", "z": "3"}
	if !reflect.DeepEqual(expected, flags.KeyValue) {
		t.Errorf("Expected %v, got %v", expected, flags.KeyValue)
	}
}

// -- Tests for - (end of flags) --

func TestParseDoubleDashBasic(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"-Verbose", "--", "arg1", "arg2"}, clif.WithArgMin(1), clif.WithArgMax(2))

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !flags.Verbose {
		t.Error("Expected Verbose=true")
	}

	expected := []string{"arg1", "arg2"}
	if !reflect.DeepEqual(expected, remaining) {
		t.Errorf("Expected %v, got %v", expected, remaining)
	}
}

func TestParseDoubleDashFlagsAfter(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	// Arguments after -- should be treated as positional even if they look like flags
	remaining, err := clif.ParseArgs(&flags, []string{"--", "-not-a-flag", "--another"}, clif.WithArgMin(1), clif.WithArgMax(2))

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if flags.Verbose {
		t.Error("Expected Verbose=false (flag after -- should be positional)")
	}

	expected := []string{"-not-a-flag", "--another"}
	if !reflect.DeepEqual(expected, remaining) {
		t.Errorf("Expected %v, got %v", expected, remaining)
	}
}

func TestParseDoubleDashNoArgsAfter(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"-Verbose", "--"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !flags.Verbose {
		t.Error("Expected Verbose=true")
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseDoubleDashOnlyArg(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{"--"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if flags.Verbose {
		t.Error("Expected Verbose=false")
	}

	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

func TestParseDoubleDashWithMixedFlags(t *testing.T) {
	type Flags struct {
		Workspace string
		Verbose   bool
	}

	var flags Flags
	remaining, err := clif.ParseArgs(&flags, []string{
		"-Workspace", "/ws",
		"-Verbose",
		"--",
		"file1.txt",
		"-not-a-flag",
	}, clif.WithArgMin(2))

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if flags.Workspace != "/ws" {
		t.Errorf("Expected Workspace=/ws, got %s", flags.Workspace)
	}

	if !flags.Verbose {
		t.Error("Expected Verbose=true")
	}

	expected := []string{"file1.txt", "-not-a-flag"}
	if !reflect.DeepEqual(expected, remaining) {
		t.Errorf("Expected %v, got %v", expected, remaining)
	}
}

func TestParseDoubleDashRespectsArgMax(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"--", "arg1", "arg2", "arg3"}, clif.WithArgMax(2))

	if err == nil {
		t.Fatal("Expected error when too many positional args after -")
	}

	if !strings.Contains(err.Error(), "at most 2 arguments are accepted") {
		t.Errorf("Expected 'at most 2 arguments are accepted' in error, got: %v", err)
	}
}

func TestParseDoubleDashRespectsArgMin(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"--", "arg1"}, clif.WithArgMin(2))

	if err == nil {
		t.Fatal("Expected error when not enough positional args after -")
	}

	if !strings.Contains(err.Error(), "at least 2 arguments are required") {
		t.Errorf("Expected 'at least 2 arguments are required' in error, got: %v", err)
	}
}

func TestParseDoubleDashNoArgLimitError(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	// Without WithArgMin/WithArgMax, positional args after - should still error
	_, err := clif.ParseArgs(&flags, []string{"--", "arg1"})

	if err == nil {
		t.Fatal("Expected error when positional args exist without arg limits")
	}

	if !strings.Contains(err.Error(), "expected no arguments") {
		t.Errorf("Expected 'expected no arguments' in error, got: %v", err)
	}
}
func TestParseUnsupportedFieldType(t *testing.T) {
	type Flags struct {
		Conf struct{ A string } // named struct field: must be rejected, not panic
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, nil)

	if err == nil {
		t.Fatal("Expected error for unsupported field type")
	}
	if !strings.Contains(err.Error(), "unsupported field type") {
		t.Errorf("Expected 'unsupported field type' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "Conf") {
		t.Errorf("Expected field name 'Conf' in error, got: %v", err)
	}
}

func TestParseUnsupportedSliceElemType(t *testing.T) {
	type Flags struct {
		Items []map[string]string // slice of maps: unsupported element type
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, nil)

	if err == nil {
		t.Fatal("Expected error for unsupported slice element type")
	}
	if !strings.Contains(err.Error(), "unsupported slice element type") {
		t.Errorf("Expected 'unsupported slice element type' in error, got: %v", err)
	}
}

func TestParseUnsupportedEmbeddedLeafType(t *testing.T) {
	type Inner struct {
		Nested struct{ X int } // unsupported leaf inside an embedded struct
	}
	type Outer struct {
		Inner
		Bra string
	}

	var flags Outer
	_, err := clif.ParseArgs(&flags, nil)

	if err == nil {
		t.Fatal("Expected error for unsupported field type in embedded struct")
	}
	if !strings.Contains(err.Error(), "unsupported field type") {
		t.Errorf("Expected 'unsupported field type' in error, got: %v", err)
	}
}

// TestHelpShowsVersionFlag verifies that the built-in Version flag appears in
// the help output when WithVersion is set, and is absent otherwise.
func TestHelpShowsVersionFlag(t *testing.T) {
	type Flags struct {
		Verbose bool `clif:"Verbose output"`
	}

	t.Run("shown when enabled", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-Help"},
			clif.WithVersion("1.2.3"), clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "-Version/-v") {
			t.Errorf("Expected version flag in help output:\n%s", out)
		}
		if !strings.Contains(out, "Prints the version, and exits.") {
			t.Errorf("Expected version flag description in help output:\n%s", out)
		}
		// The built-in -Help entry comes first; -Version must not reorder it.
		helpIdx := strings.Index(out, "-Help/-h")
		versionIdx := strings.Index(out, "-Version/-v")
		if helpIdx == -1 || versionIdx == -1 || helpIdx > versionIdx {
			t.Errorf("Expected -Version listed after -Help:\n%s", out)
		}
	})

	t.Run("hidden when not enabled", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-Help"}, clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		if strings.Contains(buf.String(), "-Version") {
			t.Errorf("Version flag should not appear when WithVersion is not set:\n%s", buf.String())
		}
	})
}

// TestHelpShowsCompletionFlag verifies that the built-in Bash completion flag
// appears in the help output when WithBashCompletion is set, and is absent
// otherwise.
func TestHelpShowsCompletionFlag(t *testing.T) {
	type Flags struct {
		Verbose bool `clif:"Verbose output"`
	}

	t.Run("shown when enabled", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-Help"},
			clif.WithBashCompletion("completion"), clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "-completion") {
			t.Errorf("Expected completion flag in help output:\n%s", out)
		}
		if !strings.Contains(out, "Bash completion script") {
			t.Errorf("Expected completion flag description in help output:\n%s", out)
		}
	})

	t.Run("hidden when not enabled", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, err := clif.ParseArgs(&flags, []string{"-Help"}, clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		if strings.Contains(buf.String(), "-completion") {
			t.Errorf("Completion flag should not appear when WithBashCompletion is not set:\n%s", buf.String())
		}
	})
}

// -- Tests for duplicate flag rejection --

func TestParseDuplicateScalarFlagRejected(t *testing.T) {
	type Flags struct {
		File string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-File", "a.txt", "-File", "b.txt"})

	if err == nil || !strings.Contains(err.Error(), "flag -File specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}

func TestParseDuplicateBoolFlagRejected(t *testing.T) {
	type Flags struct {
		Verbose bool
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Verbose", "-Verbose"})

	if err == nil || !strings.Contains(err.Error(), "flag -Verbose specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}

func TestParseDuplicateFlagViaShortcutRejected(t *testing.T) {
	type Flags struct {
		File string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-f", "a.txt", "-File", "b.txt"})

	if err == nil || !strings.Contains(err.Error(), "flag -File specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}

func TestParseDuplicateHelpFlagRejected(t *testing.T) {
	type Flags struct {
		File string
	}

	var flags Flags
	var buf bytes.Buffer
	_, err := clif.ParseArgs(&flags, []string{"-Help", "-h"}, clif.WithWriter(&buf))

	if err == nil || !strings.Contains(err.Error(), "flag -Help specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}

func TestParseDuplicateSliceFlagAllowed(t *testing.T) {
	type Flags struct {
		File []string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-File", "a.txt", "-File", "b.txt", "-f", "c.md"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if !reflect.DeepEqual(flags.File, []string{"a.txt", "b.txt", "c.md"}) {
		t.Errorf("Expected [a.txt b.txt c.md], got %v", flags.File)
	}
}

func TestParseDuplicateMapFlagAllowed(t *testing.T) {
	type Flags struct {
		KV map[string]string
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-KV", "x=1", "-KV", "y=2"})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	expected := map[string]string{"x": "1", "y": "2"}
	if !reflect.DeepEqual(expected, flags.KV) {
		t.Errorf("Expected %v, got %v", expected, flags.KV)
	}
}
