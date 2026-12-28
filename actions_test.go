package clif_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/yuce/go-utils/assert"

	"github.com/yuce/go-clif"
)

type actRunFlags struct {
	Input  string
	Output string
}

type actInfoFlags struct {
	Verbose bool
}

type actActionFlags struct {
	Run  actRunFlags  `action:"run,Runs the thing"`
	Info actInfoFlags `action:"info,Shows info about the thing"`
}

func TestActionsBasic(t *testing.T) {
	var flags actActionFlags
	action, args, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if len(args) != 0 {
		t.Errorf("Expected no args, got %v", args)
	}
	if flags.Run != (actRunFlags{}) {
		t.Errorf("Expected zero-valued Run flags, got %#v", flags.Run)
	}
}

func TestActionsFlagsAfterAction(t *testing.T) {
	var flags actActionFlags
	action, args, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Input", "in.txt", "-Output=out.txt"})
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
	if len(args) != 0 {
		t.Errorf("Expected no args, got %v", args)
	}
}

func TestActionsBoolFlagAndShortcut(t *testing.T) {
	var flags actActionFlags
	action, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"info", "-Verbose"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "info" {
		t.Errorf("Expected action=info, got %s", action)
	}
	if !flags.Info.Verbose {
		t.Error("Expected Verbose=true")
	}
	// shortcut -v is free inside action flags (no built-in Version handling there)
	var flags2 actActionFlags
	_, _, err = clif.ParseActionsWithArgs(&flags2, nil, []string{"info", "-v"}, clif.WithVersion("1.2.3"))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if !flags2.Info.Verbose {
		t.Error("Expected -v to set Verbose=true inside action flags")
	}
}

func TestActionsPositionalArgs(t *testing.T) {
	var flags actActionFlags
	action, args, err := clif.ParseActionsWithArgs(&flags, nil,
		[]string{"run", "-Input=in.txt", "f1", "f2"},
		clif.WithArgMin(2))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if flags.Run.Input != "in.txt" {
		t.Errorf("Expected Input=in.txt, got %s", flags.Run.Input)
	}
	assert.StringEqual("f1 f2", strings.Join(args, " "))
}

func TestActionsNoActionShowsTopLevelHelp(t *testing.T) {
	for _, tt := range [][]string{
		{},
		{"-Help"},
		{"-h"},
		{"-help"},
		{"help"},
		{"fly"}, // unknown action
	} {
		var flags actActionFlags
		buf := &bytes.Buffer{}
		action, args, err := clif.ParseActionsWithArgs(&flags, nil, tt,
			clif.WithProg("myapp"), clif.WithWriter(buf))
		if !errors.Is(err, clif.ErrHelp) {
			t.Errorf("args=%v: expected ErrHelp, got %v", tt, err)
		}
		if action != "" || args != nil {
			t.Errorf("args=%v: expected empty action and nil args, got %q %v", tt, action, args)
		}
		if !clif.IsEarlyExit(err) {
			t.Errorf("args=%v: IsEarlyExit should be true", tt)
		}
	}
}

func TestActionsTopLevelHelpOutput(t *testing.T) {
	var flags actActionFlags
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil,
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	want := `myapp ACTION [options]

Actions:
    help
        Shows this help screen and exits
    info
        Shows info about the thing
    run
        Runs the thing
`
	assert.StringEqual(want, buf.String())
}

func TestActionsTopLevelHelpWithExtraHelpText(t *testing.T) {
	var flags actActionFlags
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"bogus"},
		clif.WithProg("myapp"), clif.WithWriter(buf), clif.WithHelp("Do not panic."))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	want := `myapp ACTION [options]

Actions:
    help
        Shows this help screen and exits
    info
        Shows info about the thing
    run
        Runs the thing

Do not panic.
`
	assert.StringEqual(want, buf.String())
}

func TestActionsPerActionHelpViaFlag(t *testing.T) {
	var flags actActionFlags
	buf := &bytes.Buffer{}
	action, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Help"},
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	want := `myapp run [options]

Options:
	-Help/-h
		Prints the help, and exits.
	-Input/-i (string)
	-Output/-o (string)
`
	assert.StringEqual(want, buf.String())
}

func TestActionsPerActionHelpViaHelpAction(t *testing.T) {
	var flags actActionFlags
	buf := &bytes.Buffer{}
	action, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"help", "run"},
		clif.WithProg("myapp"), clif.WithWriter(buf),
		clif.WithArgMin(1), clif.WithArgName("file"))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	want := `myapp run [options] [file...]

Options:
	-Help/-h
		Prints the help, and exits.
	-Input/-i (string)
	-Output/-o (string)

Positional arguments:
    file...
`
	assert.StringEqual(want, buf.String())
}

func TestActionsHelpUnknownTargetShowsTopLevel(t *testing.T) {
	var flags actActionFlags
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"help", "nope"},
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	want := `myapp ACTION [options]

Actions:
    help
        Shows this help screen and exits
    info
        Shows info about the thing
    run
        Runs the thing
`
	assert.StringEqual(want, buf.String())
}

func TestActionsVersionDuringGlobalScan(t *testing.T) {
	for _, flag := range []string{"-Version", "-v", "-version"} {
		var flags actActionFlags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{flag},
			clif.WithProg("myapp"), clif.WithWriter(buf), clif.WithVersion("0.1.0"))
		if !errors.Is(err, clif.ErrVersion) {
			t.Errorf("flag=%s: expected ErrVersion, got %v", flag, err)
		}
		assert.StringEqual("0.1.0\n", buf.String())
	}
}

func TestActionsGlobals(t *testing.T) {
	type GlobalFlags struct {
		Config string `clif:"Configuration file path"`
		Debug  bool
	}
	var flags actActionFlags
	var globals GlobalFlags
	action, _, err := clif.ParseActionsWithArgs(&flags, &globals,
		[]string{"-Config", "app.toml", "-Debug", "run", "-Input", "in.txt"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if globals.Config != "app.toml" {
		t.Errorf("Expected Config=app.toml, got %s", globals.Config)
	}
	if !globals.Debug {
		t.Error("Expected Debug=true")
	}
	if flags.Run.Input != "in.txt" {
		t.Errorf("Expected Input=in.txt, got %s", flags.Run.Input)
	}
}

func TestActionsGlobalsRequired(t *testing.T) {
	type GlobalFlags struct {
		Token string `clif:"required auth token"`
	}
	var flags actActionFlags
	var globals GlobalFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, &globals, []string{"run"})
	if err == nil {
		t.Fatal("Expected error for missing required global flag")
	}
	assert.StringEqual("required flag not set: -Token", err.Error())
	// Providing it works
	_, _, err = clif.ParseActionsWithArgs(&flags, &globals, []string{"-Token", "abc", "run"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
}

func TestActionsGlobalsHelpGoesToTopLevel(t *testing.T) {
	type GlobalFlags struct {
		Config string
	}
	var flags actActionFlags
	var globals GlobalFlags
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, &globals, []string{"-c", "x", "-Help"},
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	if !strings.HasPrefix(buf.String(), "myapp ACTION [options]\n\nActions:\n") {
		t.Errorf("Expected top-level action help, got:\n%s", buf.String())
	}
}

func TestActionsRequiredInActionStruct(t *testing.T) {
	type StrictFlags struct {
		Must string `clif:"this is required"`
	}
	type Actions struct {
		Go StrictFlags `action:"go,Go action"`
	}
	var flags Actions
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"go"})
	if err == nil {
		t.Fatal("Expected error for missing required action flag")
	}
	assert.StringEqual("required flag not set: -Must", err.Error())
	_, _, err = clif.ParseActionsWithArgs(&flags, nil, []string{"go", "-Must", "x"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Go.Must != "x" {
		t.Errorf("Expected Must=x, got %s", flags.Go.Must)
	}
}

func TestActionsDoubleDashBeforeAction(t *testing.T) {
	var flags actActionFlags
	action, args, err := clif.ParseActionsWithArgs(&flags, nil,
		[]string{"--", "run", "-Input", "not-a-flag"},
		clif.WithArgMin(1), clif.WithArgMax(3))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if len(args) != 2 || args[0] != "-Input" || args[1] != "not-a-flag" {
		t.Errorf("Expected raw tail [-Input not-a-flag], got %v", args)
	}
	if flags.Run.Input != "" {
		t.Errorf("Expected Input to stay empty (no flag parsing after -), got %s", flags.Run.Input)
	}
}

func TestActionsDoubleDashInsideActionFlags(t *testing.T) {
	var flags actActionFlags
	action, args, err := clif.ParseActionsWithArgs(&flags, nil,
		[]string{"run", "-Input", "in.txt", "--", "-weird", "pos"},
		clif.WithArgMin(2))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if flags.Run.Input != "in.txt" {
		t.Errorf("Expected Input=in.txt, got %s", flags.Run.Input)
	}
	if len(args) != 2 || args[0] != "-weird" || args[1] != "pos" {
		t.Errorf("Expected [-weird pos], got %v", args)
	}
}

func TestActionsPositionalLimits(t *testing.T) {
	var flags actActionFlags
	// No limits -> extra positional args are an error
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "extra"})
	if err == nil || !strings.Contains(err.Error(), "expected no arguments") {
		t.Errorf("Expected 'expected no arguments' error, got %v", err)
	}
	// Too many
	_, _, err = clif.ParseActionsWithArgs(&flags, nil, []string{"run", "a", "b"}, clif.WithArgMax(1))
	if err == nil || !strings.Contains(err.Error(), "at most 1 arguments are accepted") {
		t.Errorf("Expected 'at most 1' error, got %v", err)
	}
	// Too few
	_, _, err = clif.ParseActionsWithArgs(&flags, nil, []string{"run", "a"}, clif.WithArgMin(2))
	if err == nil || !strings.Contains(err.Error(), "at least 2 arguments are required") {
		t.Errorf("Expected 'at least 2' error, got %v", err)
	}
}

func TestActionsEmptyFlagStruct(t *testing.T) {
	type Actions struct {
		Wipe struct{} `action:"wipe,Wipes everything"`
	}
	var flags Actions
	action, args, err := clif.ParseActionsWithArgs(&flags, nil, []string{"wipe"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "wipe" || len(args) != 0 {
		t.Errorf("Expected wipe with no args, got %q %v", action, args)
	}
}

func TestActionsSliceMapInsideAction(t *testing.T) {
	type BuildFlags struct {
		Tags []string
		Vars map[string]string
		Jobs int
	}
	type Actions struct {
		Build BuildFlags `action:"build,Builds stuff"`
	}
	var flags Actions
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{
		"build", "-Tags", "a", "-Tags", "b", "-Vars", "k=v", "-Jobs", "4",
	})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	assert.StringEqual("a b", strings.Join(flags.Build.Tags, " "))
	if flags.Build.Vars["k"] != "v" {
		t.Errorf("Expected Vars[k]=v, got %v", flags.Build.Vars)
	}
	if flags.Build.Jobs != 4 {
		t.Errorf("Expected Jobs=4, got %d", flags.Build.Jobs)
	}
}

func TestActionsUnknownFlagBeforeAction(t *testing.T) {
	type GlobalFlags struct {
		Config string
	}
	var flags actActionFlags
	var g GlobalFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, &g, []string{"-Foo", "bar", "run"})
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Errorf("Expected unknown flag error, got %v", err)
	}
	// Without a globals struct, an unknown pre-action token is taken as the
	// action word and surfaces as the friendly top-level help screen.
	buf := &bytes.Buffer{}
	_, _, err = clif.ParseActionsWithArgs(&flags, nil, []string{"-Foo", "bar", "run"},
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Errorf("Expected ErrHelp (unknown action), got %v", err)
	}
}

func TestActionsValidationErrors(t *testing.T) {
	t.Run("field without action tag", func(t *testing.T) {
		type Bad struct {
			Run  actRunFlags `action:"run,x"`
			Note string
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run"})
		if err == nil || !strings.Contains(err.Error(), "unexpected field Note in action struct") {
			t.Errorf("Expected unexpected-field error, got %v", err)
		}
	})
	t.Run("empty name", func(t *testing.T) {
		type Bad struct {
			Run actRunFlags `action:",Runs the thing"`
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "action name cannot be empty") {
			t.Errorf("Expected empty-name error, got %v", err)
		}
	})
	t.Run("name with comma via second segment ignored but whitespace rejected", func(t *testing.T) {
		type Bad struct {
			Run actRunFlags `action:"run now,x"`
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "cannot contain whitespace") {
			t.Errorf("Expected whitespace error, got %v", err)
		}
	})
	t.Run("reserved help name", func(t *testing.T) {
		type Bad struct {
			Run actRunFlags `action:"help,x"`
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "reserved") {
			t.Errorf("Expected reserved-name error, got %v", err)
		}
	})
	t.Run("duplicate names", func(t *testing.T) {
		type Bad struct {
			A actRunFlags  `action:"dup,first"`
			B actInfoFlags `action:"dup,second"`
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "duplicate action name") {
			t.Errorf("Expected duplicate-name error, got %v", err)
		}
	})
	t.Run("non-struct action field", func(t *testing.T) {
		type Bad struct {
			A string `action:"str,not a struct"`
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "must be a struct") {
			t.Errorf("Expected must-be-struct error, got %v", err)
		}
	})
	t.Run("nil action struct pointer", func(t *testing.T) {
		_, _, err := clif.ParseActions[*actActionFlags](nil)
		if err == nil || !strings.Contains(err.Error(), "struct pointer cannot be nil") {
			t.Errorf("Expected nil-pointer error, got %v", err)
		}
	})
	t.Run("bad globals", func(t *testing.T) {
		var flags actActionFlags
		notAPointer := 42
		_, _, err := clif.ParseActionsWithArgs(&flags, notAPointer, nil)
		if err == nil || !strings.Contains(err.Error(), "globals must be a non-nil pointer to a struct") {
			t.Errorf("Expected globals error, got %v", err)
		}
		var nilPtr *actRunFlags
		_, _, err = clif.ParseActionsWithArgs(&flags, nilPtr, nil)
		if err == nil || !strings.Contains(err.Error(), "globals must be a non-nil pointer to a struct") {
			t.Errorf("Expected globals error for nil pointer, got %v", err)
		}
	})
	t.Run("Help field in action struct rejected eagerly", func(t *testing.T) {
		type Bad struct {
			A struct {
				Help string
			} `action:"a,A action"`
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "'Help' conflicts") {
			t.Errorf("Expected Help-conflict error, got %v", err)
		}
	})
	t.Run("Version field in globals rejected eagerly when WithVersion set", func(t *testing.T) {
		type Globals struct {
			Version string
		}
		var flags actActionFlags
		var g Globals
		_, _, err := clif.ParseActionsWithArgs(&flags, &g, nil, clif.WithVersion("1.0"))
		if err == nil || !strings.Contains(err.Error(), "'Version' conflicts") {
			t.Errorf("Expected Version-conflict error, got %v", err)
		}
	})
	t.Run("unsupported map type in action struct rejected eagerly", func(t *testing.T) {
		type Bad struct {
			A struct {
				M map[string]int
			} `action:"a,A action"`
		}
		var flags Bad
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "unsupported map type") {
			t.Errorf("Expected unsupported-map error, got %v", err)
		}
	})
}

func TestActionsGlobalsRequiredCheckedBeforeHelpAction(t *testing.T) {
	type GlobalFlags struct {
		Token string `clif:"required auth token"`
	}
	var flags actActionFlags
	var g GlobalFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, &g, []string{"help"},
		clif.WithWriter(&bytes.Buffer{}))
	if err == nil || !strings.Contains(err.Error(), "required flag not set: -Token") {
		t.Errorf("Expected required-flag error even for help action, got %v", err)
	}
}

func TestActionsUnexportedFieldsIgnored(t *testing.T) {
	type Actions struct {
		Run  actRunFlags `action:"run,Runs the thing"`
		priv actInfoFlags
	}
	var flags Actions
	action, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
}

func TestActionsShortcutsIndependentPerStruct(t *testing.T) {
	// Both globals and action have a field starting with 'c'; shortcuts must be
	// computed independently so each gets -c.
	type GlobalFlags struct {
		Config string
	}
	type ActFlags struct {
		Cache string
	}
	type Actions struct {
		Go ActFlags `action:"go,Go action"`
	}
	var flags Actions
	var g GlobalFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, &g, []string{"-c", "cfg.toml", "go", "-c", "yes"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if g.Config != "cfg.toml" {
		t.Errorf("Expected Config=cfg.toml, got %s", g.Config)
	}
	if flags.Go.Cache != "yes" {
		t.Errorf("Expected Cache=yes, got %s", flags.Go.Cache)
	}
}

func TestActionsOptionError(t *testing.T) {
	var flags actActionFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run"}, clif.WithArgMin(-1))
	if err == nil || !strings.Contains(err.Error(), "minArgs must be non-negative") {
		t.Errorf("Expected option error, got %v", err)
	}
}

func TestActionsEmptyHelpTextOmitsDescription(t *testing.T) {
	type Actions struct {
		Run  actRunFlags  `action:"run"`
		Info actInfoFlags `action:"info,"`
	}
	var flags Actions
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil,
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	want := `myapp ACTION [options]

Actions:
    help
        Shows this help screen and exits
    info
    run
`
	assert.StringEqual(want, buf.String())
}

func TestActionsNameWithCommaRejected(t *testing.T) {
	// A tag whose name segment contains a comma is impossible via the grammar,
	// but an empty name (tag starting with comma) is covered elsewhere; here we
	// check that whitespace-only names are rejected too.
	type Bad struct {
		A actRunFlags `action:" ,x"`
	}
	var flags Bad
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "cannot contain whitespace") {
		t.Errorf("Expected whitespace error, got %v", err)
	}
}

func TestActionsSliceMapBoolHelpRendering(t *testing.T) {
	type MixFlags struct {
		Tags   []string          `clif:"build tags"`
		Vars   map[string]string `clif:"vars"`
		Jobs   int
		Ratio  float64
		Limit  uint
		Strict bool
	}
	type Actions struct {
		Build MixFlags `action:"build,Builds stuff"`
	}
	var flags Actions
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"build", "-h"},
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	want := `myapp build [options]

Options:
	-Help/-h
		Prints the help, and exits.
	-Jobs/-j (int)
	-Limit/-l (uint)
	-Ratio/-r (float)
	-Strict/-s
	-Tags/-t (string) (can be repeated)
		build tags
	-Vars/-v (key=value) (can be repeated)
		vars
`
	assert.StringEqual(want, buf.String())
}

func TestActionsGlobalsMapError(t *testing.T) {
	type Globals struct {
		M map[string]int
	}
	var flags actActionFlags
	var g Globals
	_, _, err := clif.ParseActionsWithArgs(&flags, &g, nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported map type") {
		t.Errorf("Expected unsupported map error for globals, got %v", err)
	}
}

func TestActionsGlobalEdgeCases(t *testing.T) {
	type GlobalFlags struct {
		Config string
	}
	// "-Config run" simply consumes "run" as the value; with no action word
	// left, the user sees the top-level help (spec: an action is mandatory).
	var flags actActionFlags
	var g GlobalFlags
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, &g, []string{"-Config", "run"},
		clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Errorf("Expected ErrHelp, got %v", err)
	}
	if g.Config != "run" {
		t.Errorf("Expected Config=run, got %s", g.Config)
	}
	// "-Config x -- run": Config=x is parsed, then "--" makes "run" the action
	// word even though it would otherwise be one too; everything after it is
	// raw positional input for the action.
	action, args2, err := clif.ParseActionsWithArgs(&flags, &g,
		[]string{"-Config", "x", "--", "run", "-Input", "raw"},
		clif.WithArgMin(2))
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if g.Config != "x" {
		t.Errorf("Expected Config=x, got %s", g.Config)
	}
	if action != "run" {
		t.Errorf("Expected action=run, got %s", action)
	}
	if len(args2) != 2 || args2[0] != "-Input" || args2[1] != "raw" {
		t.Errorf("Expected raw tail [-Input raw], got %v", args2)
	}
}

func TestActionsGlobalShortcutsAndMapFlags(t *testing.T) {
	type GlobalFlags struct {
		Config string `clif:"Configuration file path"`
		Vars   map[string]string
		Debug  bool
	}
	var flags actActionFlags
	var g GlobalFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, &g,
		[]string{"-c", "app.toml", "-V", "k=v", "-d", "run"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if g.Config != "app.toml" {
		t.Errorf("Expected Config=app.toml, got %s", g.Config)
	}
	if g.Vars["k"] != "v" {
		t.Errorf("Expected Vars[k]=v, got %v", g.Vars)
	}
	if !g.Debug {
		t.Error("Expected Debug=true")
	}
}

func TestActionsInlineEqualsFormsAndBadValues(t *testing.T) {
	var flags actActionFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Input=x"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags.Run.Input != "x" {
		t.Errorf("Expected Input=x, got %s", flags.Run.Input)
	}
	// bool inline value inside action flags
	var flags2 actActionFlags
	_, _, err = clif.ParseActionsWithArgs(&flags2, nil, []string{"info", "-Verbose=false"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if flags2.Info.Verbose {
		t.Error("Expected Verbose=false")
	}
	// invalid int value surfaces as an error
	type NumFlags struct {
		Jobs int
	}
	type Actions struct {
		Go NumFlags `action:"go,Go action"`
	}
	var num Actions
	_, _, err = clif.ParseActionsWithArgs(&num, nil, []string{"go", "-Jobs", "not-a-number"})
	if err == nil || !strings.Contains(err.Error(), "invalid integer") {
		t.Errorf("Expected invalid integer error, got %v", err)
	}
	// flag at end of input requires a value
	_, _, err = clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Input"})
	if err == nil || !strings.Contains(err.Error(), "requires a value") {
		t.Errorf("Expected requires-a-value error, got %v", err)
	}
}

func TestActionsAmbiguousShortcutInActionHelp(t *testing.T) {
	type AmbFlags struct {
		Workspace string `clif:"ws dir"`
		Write     string
	}
	type Actions struct {
		Go AmbFlags `action:"go,Go action"`
	}
	var flags Actions
	buf := &bytes.Buffer{}
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"go", "-h"},
		clif.WithProg("myapp"), clif.WithWriter(buf))
	if !errors.Is(err, clif.ErrHelp) {
		t.Fatalf("expected ErrHelp, got %v", err)
	}
	want := `myapp go [options]

Options:
	-Help/-h
		Prints the help, and exits.
	-Workspace (string)
		ws dir
	-Write (string)
`
	assert.StringEqual(want, buf.String())
}

func TestActionsExtraPositionalAfterFlagValue(t *testing.T) {
	// "-Input in.txt" consumes in.txt as the value; "extra" becomes positional.
	var flags actActionFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Input", "in.txt", "extra"})
	if err == nil || !strings.Contains(err.Error(), "expected no arguments") {
		t.Errorf("Expected 'expected no arguments' error, got %v", err)
	}
}

func TestActionsExactCaseMatching(t *testing.T) {
	var flags actActionFlags
	// Action names are matched exactly; "RUN" is unknown -> top-level help.
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"RUN"},
		clif.WithProg("myapp"), clif.WithWriter(&bytes.Buffer{}))
	if !errors.Is(err, clif.ErrHelp) {
		t.Errorf("Expected ErrHelp for wrong-case action name, got %v", err)
	}
}
func TestActionsBashCompletion(t *testing.T) {
	t.Run("completion flag before the action word prints the script", func(t *testing.T) {
		var flags actActionFlags
		buf := &bytes.Buffer{}
		action, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-Completion"},
			clif.WithProg("myapp"), clif.WithWriter(buf), clif.WithBashCompletion("Completion"))
		if !errors.Is(err, clif.ErrBashCompletionRequested) {
			t.Fatalf("expected ErrBashCompletionRequested, got: %v", err)
		}
		if action != "" {
			t.Errorf("expected empty action, got %q", action)
		}
		if !clif.IsEarlyExit(err) {
			t.Error("expected IsEarlyExit to be true")
		}
		output := buf.String()
		for _, want := range []string{
			"# bash completion for myapp",
			"_myapp_completions()",
			"help", // reserved action
			"run", "info",
			"-Help", "-Completion",
			"-Input", "-Output", // flags of the run action
			"-Verbose", // flag of the info action
		} {
			if !strings.Contains(output, want) {
				t.Errorf("expected %q in completion script, got: %q", want, output)
			}
		}
	})

	t.Run("completion flag after the action word is rejected", func(t *testing.T) {
		var flags actActionFlags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Completion"},
			clif.WithProg("myapp"), clif.WithWriter(buf), clif.WithBashCompletion("Completion"))
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if errors.Is(err, clif.ErrBashCompletionRequested) {
			t.Fatalf("expected rejection, got ErrBashCompletionRequested")
		}
		if !strings.Contains(err.Error(), "only accepted before the action") {
			t.Errorf("expected a descriptive rejection, got: %v", err)
		}
		if buf.String() != "" {
			t.Errorf("expected no output, got: %q", buf.String())
		}
	})

	t.Run("completion flag after -- before the action word is verbatim", func(t *testing.T) {
		var flags actActionFlags
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"--", "run", "-Completion"},
			clif.WithProg("myapp"), clif.WithWriter(&bytes.Buffer{}), clif.WithBashCompletion("Completion"), clif.WithArgMax(1))
		if err != nil {
			t.Fatalf("expected no error for raw tail, got: %v", err)
		}
	})

	t.Run("completion flag with help prints activation help", func(t *testing.T) {
		var flags actActionFlags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-Help", "-Completion"},
			clif.WithProg("myapp"), clif.WithWriter(buf), clif.WithBashCompletion("Completion"))
		if !errors.Is(err, clif.ErrHelp) {
			t.Fatalf("expected ErrHelp, got: %v", err)
		}
		output := buf.String()
		if !strings.Contains(output, "Bash completion for myapp") {
			t.Errorf("expected completion activation help, got: %q", output)
		}
		if !strings.Contains(output, `eval "$(myapp -Completion)"`) {
			t.Errorf("expected eval activation line, got: %q", output)
		}
		if strings.Contains(output, "_myapp_completions()") {
			t.Errorf("did not expect the completion script, got: %q", output)
		}
	})

	t.Run("completion flag inert without WithBashCompletion", func(t *testing.T) {
		var flags actActionFlags
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-Completion"},
			clif.WithProg("myapp"), clif.WithWriter(&bytes.Buffer{}))
		if errors.Is(err, clif.ErrBashCompletionRequested) {
			t.Fatal("expected unknown action, got ErrBashCompletionRequested")
		}
		if !errors.Is(err, clif.ErrHelp) {
			t.Errorf("expected ErrHelp (unknown action), got: %v", err)
		}
	})

	t.Run("global flags struct recognizes completion flag", func(t *testing.T) {
		var flags actActionFlags
		var globals struct {
			Config string
		}
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, &globals, []string{"-Completion"},
			clif.WithProg("myapp"), clif.WithWriter(buf), clif.WithBashCompletion("Completion"))
		if !errors.Is(err, clif.ErrBashCompletionRequested) {
			t.Fatalf("expected ErrBashCompletionRequested, got: %v", err)
		}
		if !strings.Contains(buf.String(), "-Config") {
			t.Errorf("expected global flag -Config in completion script, got: %q", buf.String())
		}
	})

	t.Run("conflicting field name is rejected", func(t *testing.T) {
		type ConflictingActionFlags struct {
			Run struct {
				Completion string
			} `action:"run"`
		}
		var flags ConflictingActionFlags
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run"},
			clif.WithBashCompletion("Completion"))
		if err == nil || !strings.Contains(err.Error(), "conflicts") {
			t.Errorf("expected conflict error, got: %v", err)
		}
	})
}

// TestActionHelpShowsCompletionFlag verifies that the built-in Bash completion
// flag appears in the top-level actions help when WithBashCompletion is set,
// and is deliberately absent from the per-action help screens: the completion
// flag applies to the program as a whole, not to individual actions.
func TestActionHelpShowsCompletionFlag(t *testing.T) {
	type Flags struct {
		Run struct {
			Verbose bool `clif:"Verbose output"`
		} `action:"run,Runs the thing"`
	}

	t.Run("top-level help", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-Help"},
			clif.WithBashCompletion("completion"), clif.WithProg("myapp"), clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "Actions:") {
			t.Errorf("Expected top-level help:\n%s", out)
		}
		if !strings.Contains(out, "-completion") {
			t.Errorf("Expected completion flag in top-level help:\n%s", out)
		}
	})

	t.Run("per-action help", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Help"},
			clif.WithBashCompletion("completion"), clif.WithProg("myapp"), clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		out := buf.String()
		if strings.Contains(out, "-completion") {
			t.Errorf("Completion flag should not appear in per-action help:\n%s", out)
		}
		if !strings.Contains(out, "-Help/-h") {
			t.Errorf("Expected per-action help:\n%s", out)
		}
	})

	t.Run("top-level help shows version flag when WithVersion is set", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-Help"},
			clif.WithVersion("1.2.3"), clif.WithProg("myapp"), clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "-Version/-v") {
			t.Errorf("Expected version flag in top-level help:\n%s", out)
		}
		if !strings.Contains(out, "Options:") {
			t.Errorf("Expected Options block in top-level help:\n%s", out)
		}
	})

	t.Run("top-level help hides version flag when WithVersion is not set", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-Help"},
			clif.WithProg("myapp"), clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		out := buf.String()
		if strings.Contains(out, "-Version") {
			t.Errorf("Version flag should not appear when WithVersion is not set:\n%s", out)
		}
		if strings.Contains(out, "Options:") {
			t.Errorf("Options block should not appear when neither version nor completion is enabled:\n%s", out)
		}
	})

	t.Run("top-level help lists both version and completion flags together", func(t *testing.T) {
		var flags Flags
		buf := &bytes.Buffer{}
		_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-Help"},
			clif.WithVersion("1.2.3"), clif.WithBashCompletion("completion"),
			clif.WithProg("myapp"), clif.WithWriter(buf))
		if err != clif.ErrHelp {
			t.Fatalf("Expected ErrHelp, got %v", err)
		}
		out := buf.String()
		versionIdx := strings.Index(out, "-Version/-v")
		completionIdx := strings.Index(out, "-completion")
		if versionIdx == -1 || completionIdx == -1 {
			t.Fatalf("Expected both -Version and -completion in top-level help:\n%s", out)
		}
		// Exactly one Options block, listing version first then completion.
		if strings.Count(out, "Options:") != 1 {
			t.Errorf("Expected a single Options block:\n%s", out)
		}
		if versionIdx > completionIdx {
			t.Errorf("Expected -Version listed before -completion:\n%s", out)
		}
	})
}

// -- Tests for duplicate flag rejection --

func TestActionsDuplicateActionFlagRejected(t *testing.T) {
	var flags actActionFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Input", "a", "-Input", "b"})
	if err == nil || !strings.Contains(err.Error(), "flag -Input specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}

func TestActionsDuplicateHelpFlagRejected(t *testing.T) {
	var flags actActionFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"run", "-Help", "-h"})
	if err == nil || !strings.Contains(err.Error(), "flag -Help specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}

func TestActionsDuplicateGlobalFlagRejected(t *testing.T) {
	type globals struct {
		Dir string
	}
	var g globals
	var flags actActionFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, &g, []string{"-Dir", "x", "-Dir", "y", "run"})
	if err == nil || !strings.Contains(err.Error(), "flag -Dir specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}

func TestActionsDuplicateHelpBeforeActionRejected(t *testing.T) {
	var flags actActionFlags
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{"-h", "-Help", "run"})
	if err == nil || !strings.Contains(err.Error(), "flag -Help specified multiple times") {
		t.Errorf("Expected duplicate flag error, got %v", err)
	}
}
