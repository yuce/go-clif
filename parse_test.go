package clif_test

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/yuce/go-utils/assert"

	"codeberg.org/yuce/go-clif"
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
	args := []string{"--Workspace", "/home/sam/ws", "-Verbose", "arg1", "arg2"}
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
	remaining, err := clif.ParseArgs(&flags, []string{"--Ratio", "0.75"})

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
	remaining, err := clif.ParseArgs(&flags, []string{"--Workspace", "/ws", "--Write", "output.txt"})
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

	_, err := clif.ParseArgs(&flags, []string{"--Help"})

	if err == nil {
		t.Fatal("Expected ErrHelp when --Help flag is given")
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

// TestParseHelpShortFlag verifies that -h works as a shortcut for --Help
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

	_, err := clif.ParseArgs(&flags, []string{"--Help"})

	w.Close()
	os.Stdout = oldStdout

	if err == nil {
		t.Fatal("Expected ErrHelp when --Help flag is given")
	}

	if err != clif.ErrHelp {
		t.Errorf("Expected ErrHelp, got %v", err)
	}

	// Read captured output
	buf := new(bytes.Buffer)
	buf.ReadFrom(r)
	output := buf.String()

	// Verify that LogPath and LlamaVersion do NOT have shortcuts (both start with 'l')
	// They should only show --LogPath and --LlamaVersion without any -l/ prefix
	if strings.Contains(output, "-l/--LogPath") {
		t.Error("Expected LogPath to NOT have shortcut -l due to ambiguity with LlamaVersion")
	}

	if strings.Contains(output, "-l/--LlamaVersion") {
		t.Error("Expected LlamaVersion to NOT have shortcut -l due to ambiguity with LogPath")
	}

	// Workspace starts with 'w' which is unique, so it SHOULD have -w shortcut
	// The format is now long_flag/short_flag: --Workspace/-w
	if !strings.Contains(output, "--Workspace/-w") {
		t.Error("Expected Workspace to HAVE shortcut -w since it's unambiguous, format: --Workspace/-w")
	}
}

func TestParseUnknownLongFlag(t *testing.T) {
	type Flags struct {
		Workspace string `clif:"Specify the workspace directory."`
	}

	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"--Unknown"})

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
	_, err := clif.ParseArgs(&flags, []string{"--Unknown=value"})

	if err == nil {
		t.Error("Expected error for unknown long flag with value")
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
