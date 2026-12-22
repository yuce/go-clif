package clif_test

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/yuce/go-utils/assert"

	"github.com/yuce/go-clif"
)

type EmbInnerFlags struct {
	Abra string
	Cada int
}

type EmbOuterFlags struct {
	EmbInnerFlags
	Bra string
}

// TestParseEmbeddedStruct mirrors the example from the feature request: an
// embedded struct contributes flags for its own fields, not a flag for itself.
func TestParseEmbeddedStruct(t *testing.T) {
	var flags EmbOuterFlags
	remaining, err := clif.ParseArgs(&flags, []string{"-Abra", "value1", "-Cada", "3", "-Bra", "5"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	want := EmbOuterFlags{
		Abra: "value1", Cada: 3,
		Bra: "5",
	}
	if !reflect.DeepEqual(want, flags) {
		t.Errorf("%#v\n!=\n%#v", want, flags)
	}
	if len(remaining) != 0 {
		t.Errorf("Expected no remaining args, got %v", remaining)
	}
}

// TestParseEmbeddedStructLongForm verifies -Flag and -Flag=value forms reach
// embedded fields too.
func TestParseEmbeddedStructLongForm(t *testing.T) {
	var flags EmbOuterFlags
	_, err := clif.ParseArgs(&flags, []string{"-Abra=x", "-Cada", "7", "-Bra=y"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Abra != "x" {
		t.Errorf("Expected Abra=x, got %s", flags.Abra)
	}
	if flags.Cada != 7 {
		t.Errorf("Expected Cada=7, got %d", flags.Cada)
	}
	if flags.Bra != "y" {
		t.Errorf("Expected Bra=y, got %s", flags.Bra)
	}
}

// TestParseEmbeddedStructShortcuts verifies that shortcuts are computed across
// embedded and outer fields as if they were all declared in one flat struct.
func TestParseEmbeddedStructShortcuts(t *testing.T) {
	// abra -> -a, cada -> -c, bra -> -b : all unambiguous first letters.
	var flags EmbOuterFlags
	_, err := clif.ParseArgs(&flags, []string{"-a", "hello", "-c", "42", "-b", "world"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Abra != "hello" || flags.Cada != 42 || flags.Bra != "world" {
		t.Errorf("Expected {hello 42 world}, got %#v", flags)
	}
}

// TestParseEmbeddedStructAmbiguousShortcutAcrossBoundary verifies that a field
// in an embedded struct can collide with an outer field's first letter, making
// both shortcuts ambiguous.
func TestParseEmbeddedStructAmbiguousShortcutAcrossBoundary(t *testing.T) {
	type Inner struct {
		Alpha string
	}
	type Outer struct {
		Inner
		Aws string
	}
	var flags Outer
	// Full names still work.
	_, err := clif.ParseArgs(&flags, []string{"-Alpha", "a", "-Aws", "b"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Alpha != "a" || flags.Aws != "b" {
		t.Errorf("Expected Alpha=a Aws=b, got %#v", flags)
	}
	// The single-letter shortcut is now ambiguous and must fail.
	if _, err := clif.ParseArgs(&flags, []string{"-a", "x"}); err == nil {
		t.Error("Expected ambiguous-shortcut error for -a")
	}
}

// TestParseEmbeddedBoolAndSlice covers bool/slice/map fields inside an embedded
// struct, exercising the setFieldBool / slice / map code paths through the
// flattened index.
func TestParseEmbeddedBoolAndSlice(t *testing.T) {
	type Inner struct {
		Tags    []string
		Vars    map[string]string
		Verbose bool
	}
	type Outer struct {
		Inner
		Name string
	}
	var flags Outer
	_, err := clif.ParseArgs(&flags, []string{
		"-Tags", "a", "-Tags", "b",
		"-Vars", "k=v",
		"-Verbose",
		"-Name", "thing",
	})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if !reflect.DeepEqual(flags.Tags, []string{"a", "b"}) {
		t.Errorf("Expected Tags=[a b], got %v", flags.Tags)
	}
	if flags.Vars["k"] != "v" {
		t.Errorf("Expected Vars[k]=v, got %v", flags.Vars)
	}
	if !flags.Verbose {
		t.Error("Expected Verbose=true")
	}
	if flags.Name != "thing" {
		t.Errorf("Expected Name=thing, got %s", flags.Name)
	}
}

// TestParseEmbeddedRequiredFlag verifies required-flag detection works for
// fields living in an embedded struct.
func TestParseEmbeddedRequiredFlag(t *testing.T) {
	type Inner struct {
		Token string `clif:"required auth token"`
	}
	type Outer struct {
		Inner
		Debug bool
	}
	var flags Outer
	_, err := clif.ParseArgs(&flags, []string{})
	if err == nil {
		t.Fatal("Expected error for missing required embedded flag")
	}
	assert.StringEqual("required flag not set: -Token", err.Error())

	// Providing it clears the requirement.
	var flags2 Outer
	_, err = clif.ParseArgs(&flags2, []string{"-Token", "abc"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags2.Token != "abc" {
		t.Errorf("Expected Token=abc, got %s", flags2.Token)
	}
}

// TestParseDeeplyNestedEmbedded verifies that flattening recurses through
// multiple levels of embedding.
func TestParseDeeplyNestedEmbedded(t *testing.T) {
	type Level3 struct {
		Deep string
	}
	type Level2 struct {
		Level3
		Mid string
	}
	type Level1 struct {
		Level2
		Top string
	}
	var flags Level1
	_, err := clif.ParseArgs(&flags, []string{"-Deep", "d", "-Mid", "m", "-Top", "t"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Deep != "d" || flags.Mid != "m" || flags.Top != "t" {
		t.Errorf("Expected {d m t}, got %#v", flags)
	}
}

// TestParseNamedStructFieldNotFlattened verifies that only anonymous (embedded)
// structs are flattened; a named struct-typed field is not a flag at all. Since
// named struct fields aren't supported as flags, their use is rejected up front
// by buildFieldInfo with a descriptive error (previously this panicked at
// runtime when the flag was set).
func TestParseNamedStructFieldNotFlattened(t *testing.T) {
	type Inner struct {
		Abra string
	}
	type Outer struct {
		Conf Inner // named, NOT embedded
		Bra  string
	}
	var flags Outer
	// A named struct field is unsupported and must be rejected up front,
	// not silently registered as a panicking flag.
	_, err := clif.ParseArgs(&flags, []string{"-Bra", "y"})
	if err == nil || !strings.Contains(err.Error(), "unsupported field type") {
		t.Errorf("Expected unsupported field type error for named struct field, got %v", err)
	}
	// A named struct field's inner names must not become flags either.
	_, err = clif.ParseArgs(&flags, []string{"-Abra", "x"})
	if err == nil || !strings.Contains(err.Error(), "unsupported field type") {
		t.Errorf("Expected unsupported field type error, got %v", err)
	}
	// The same struct without the unsupported field parses fine.
	type Outer2 struct {
		Bra string
	}
	var flags2 Outer2
	_, err = clif.ParseArgs(&flags2, []string{"-Bra", "y"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags2.Bra != "y" {
		t.Errorf("Expected Bra=y, got %s", flags2.Bra)
	}
}

// TestParseEmbeddedHelpConflict verifies that an embedded field named Help is
// rejected just like a top-level one.
func TestParseEmbeddedHelpConflict(t *testing.T) {
	type Inner struct {
		Help string
	}
	type Outer struct {
		Inner
	}
	var flags Outer
	_, err := clif.ParseArgs(&flags, nil)
	if err == nil || !strings.Contains(err.Error(), "'Help' conflicts") {
		t.Errorf("Expected Help-conflict error from embedded field, got %v", err)
	}
}

// TestParseEmbeddedHelpOutput verifies embedded fields appear in the generated
// help screen alongside outer fields.
func TestParseEmbeddedHelpOutput(t *testing.T) {
	var flags EmbOuterFlags
	buf := &bytes.Buffer{}
	_, err := clif.ParseArgs(&flags, []string{"-Help"}, clif.WithWriter(buf), clif.WithProg("myapp"))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	out := buf.String()
	for _, want := range []string{"-Abra/-a", "-Cada/-c", "-Bra/-b"} {
		if !strings.Contains(out, want) {
			t.Errorf("Expected help to contain %q, got:\n%s", want, out)
		}
	}
}

// TestParseEmbeddedUnsupportedMap verifies that an unsupported map type inside
// an embedded struct surfaces as an error during field discovery.
func TestParseEmbeddedUnsupportedMap(t *testing.T) {
	type Inner struct {
		M map[string]int
	}
	type Outer struct {
		Inner
	}
	var flags Outer
	_, err := clif.ParseArgs(&flags, nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported map type") {
		t.Errorf("Expected unsupported map type error from embedded field, got %v", err)
	}
}

// -- Embedded structs within actions and globals --

type EmbActInner struct {
	Input  string
	Output string
}

type EmbActRun struct {
	EmbActInner
	Dry bool
}

type EmbActions struct {
	Run EmbActRun `action:"run,Runs the thing"`
}

func TestActionsEmbeddedFlags(t *testing.T) {
	var flags EmbActions
	action, _, err := clif.ParseActionsWithArgs(&flags, nil,
		[]string{"run", "-Input", "in.txt", "-Output=out.txt", "-Dry"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if flags.Run.Input != "in.txt" {
		t.Errorf("Expected Input=in.txt, got %s", flags.Run.Input)
	}
	if flags.Run.Output != "out.txt" {
		t.Errorf("Expected Output=out.txt, got %s", flags.Run.Output)
	}
	if !flags.Run.Dry {
		t.Error("Expected Dry=true")
	}
}

func TestActionsEmbeddedGlobals(t *testing.T) {
	type EmbGInner struct {
		Config string
	}
	type GlobalFlags struct {
		EmbGInner
		Debug bool
	}
	var flags EmbActions
	var g GlobalFlags
	action, _, err := clif.ParseActionsWithArgs(&flags, &g,
		[]string{"-Config", "app.toml", "-Debug", "run", "-Input", "x"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if g.Config != "app.toml" {
		t.Errorf("Expected Config=app.toml, got %s", g.Config)
	}
	if !g.Debug {
		t.Error("Expected Debug=true")
	}
	if flags.Run.Input != "x" {
		t.Errorf("Expected Input=x, got %s", flags.Run.Input)
	}
}
