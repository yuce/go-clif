package clif_test

import (
	"strings"
	"testing"

	"codeberg.org/yuce/go-clif"
)

func TestTickleIntDecimal(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"42", 42},
		{"0", 0},
		{"+3", 3},
		{"999999", 999999},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntNegative(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"-17", -17},
		{"-1", -1},
		{"-999999", -999999},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"--Value=" + tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntHex(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"0xff", 255},
		{"0xFF", 255},
		{"0x1A", 26},
		{"0x0", 0},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntOctal(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"0o77", 63},
		{"0o10", 8},
		{"0o0", 0},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntExplicitDecimal(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"0d42", 42},
		{"0d0", 0},
		{"0d999", 999},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntSizeSuffixes(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"1kb", 1 << 10},
		{"2kb", 2 << 10},
		{"1mb", 1 << 20},
		{"512mb", 512 << 20},
		{"1gb", 1 << 30},
		{"1tb", 1 << 40},
		{"1pb", 1 << 50},
		{"1eb", 1 << 60},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntTimeSuffixes(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"100ns", 100},
		{"5us", 5_000},
		{"250ms", 250_000_000},
		{"30s", 30_000_000_000},
		{"1m", 60_000_000_000},
		{"2h", 7_200_000_000_000},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleUintDecimal(t *testing.T) {
	type Flags struct {
		Value uint
	}
	for _, tc := range []struct {
		input string
		want  uint
	}{
		{"42", 42},
		{"0", 0},
		{"+3", 3},
		{"999999", 999999},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleUintHex(t *testing.T) {
	type Flags struct {
		Value uint
	}
	for _, tc := range []struct {
		input string
		want  uint
	}{
		{"0xff", 255},
		{"0xFF", 255},
		{"0xdeadbeef", 0xdeadbeef},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleUintSizeSuffixes(t *testing.T) {
	type Flags struct {
		Value uint64
	}
	for _, tc := range []struct {
		input string
		want  uint64
	}{
		{"1kb", 1 << 10},
		{"1gb", 1 << 30},
		{"1tb", 1 << 40},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleUintTimeSuffixes(t *testing.T) {
	type Flags struct {
		Value uint64
	}
	for _, tc := range []struct {
		input string
		want  uint64
	}{
		{"100ms", 100_000_000},
		{"30s", 30_000_000_000},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntSlice(t *testing.T) {
	type Flags struct {
		Values []int
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{
		"-Values", "10",
		"-Values", "0xff",
		"-Values", "2kb",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int{10, 255, 2 << 10}
	if len(flags.Values) != len(want) {
		t.Fatalf("expected %d values, got %d: %v", len(want), len(flags.Values), flags.Values)
	}
	for i := range want {
		if flags.Values[i] != want[i] {
			t.Errorf("index %d: expected %d, got %d", i, want[i], flags.Values[i])
		}
	}
}

func TestTickleUintSlice(t *testing.T) {
	type Flags struct {
		Values []uint
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{
		"-Values", "0x10",
		"-Values", "3kb",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []uint{16, 3 << 10}
	if len(flags.Values) != len(want) {
		t.Fatalf("expected %d values, got %d: %v", len(want), len(flags.Values), flags.Values)
	}
	for i := range want {
		if flags.Values[i] != want[i] {
			t.Errorf("index %d: expected %d, got %d", i, want[i], flags.Values[i])
		}
	}
}

func TestTickleIntInlineLongForm(t *testing.T) {
	type Flags struct {
		Value int
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"--Value=0xff"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if flags.Value != 255 {
		t.Errorf("expected 255, got %d", flags.Value)
	}
}

func TestTickleIntErrors(t *testing.T) {
	type Flags struct {
		Value int
	}
	for _, tc := range []struct {
		input   string
		errPart string
	}{
		{"abc", "invalid integer"},
		{"0xG", "invalid integer"},
		{"0o8", "invalid integer"},
		{"0d1.5", "invalid integer"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err == nil {
				t.Fatalf("expected error for input %q", tc.input)
			}
			if !strings.Contains(err.Error(), tc.errPart) {
				t.Errorf("expected error containing %q, got: %v", tc.errPart, err)
			}
		})
	}
}

func TestTickleUintErrors(t *testing.T) {
	type Flags struct {
		Value uint
	}
	for _, tc := range []struct {
		input   string
		errPart string
	}{
		{"abc", "invalid unsigned integer"},
		{"0xG", "invalid unsigned integer"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err == nil {
				t.Fatalf("expected error for input %q", tc.input)
			}
			if !strings.Contains(err.Error(), tc.errPart) {
				t.Errorf("expected error containing %q, got: %v", tc.errPart, err)
			}
		})
	}
	// Negative value rejected for uint (use inline form since -5 looks like a flag)
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"--Value=-5"})
	if err == nil {
		t.Fatal("expected error for negative uint value")
	}
	if !strings.Contains(err.Error(), "invalid unsigned integer") {
		t.Errorf("expected 'invalid unsigned integer' in error, got: %v", err)
	}
}

func TestTickleIntOutOfRange(t *testing.T) {
	type Flags struct {
		Value int64
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Value", "99999999999999999999"})
	if err == nil {
		t.Fatal("expected out of range error")
	}
	if !strings.Contains(err.Error(), "out of range") {
		t.Errorf("expected 'out of range' in error, got: %v", err)
	}
}

func TestTickleUintOutOfRange(t *testing.T) {
	type Flags struct {
		Value uint64
	}
	var flags Flags
	_, err := clif.ParseArgs(&flags, []string{"-Value", "99999999999999999999"})
	if err == nil {
		t.Fatal("expected out of range error")
	}
	if !strings.Contains(err.Error(), "out of range") {
		t.Errorf("expected 'out of range' in error, got: %v", err)
	}
}

func TestTickleSuffixDisambiguation(t *testing.T) {
	type Flags struct {
		Value int64
	}
	// "ms" (milliseconds) vs "m" (minutes) - 2-char suffixes must win
	for _, tc := range []struct {
		input string
		want  int64
	}{
		{"1ms", 1_000_000},         // 1 millisecond = 1,000,000 ns
		{"1m", 60_000_000_000},     // 1 minute = 60,000,000,000 ns
		{"5mb", 5 << 20},           // 5 megabytes (not 5 minutes)
		{"5m", 5 * 60_000_000_000}, // 5 minutes
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleBasePrefixWithSuffix(t *testing.T) {
	type Flags struct {
		Value int64
	}
	for _, tc := range []struct {
		input string
		want  int64
	}{
		{"0x1Fkb", 31 << 10}, // hex 0x1F = 31, times 1kb
		{"0o7ms", 7_000_000}, // octal 0o7 = 7, times 1ms
	} {
		t.Run(tc.input, func(t *testing.T) {
			var flags Flags
			_, err := clif.ParseArgs(&flags, []string{"-Value", tc.input})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if flags.Value != tc.want {
				t.Errorf("expected %d, got %d", tc.want, flags.Value)
			}
		})
	}
}

func TestTickleIntWithAction(t *testing.T) {
	type BuildFlags struct {
		Jobs int
		Mem  uint64
	}
	type Actions struct {
		Build BuildFlags `action:"build,Builds stuff"`
	}
	var flags Actions
	_, _, err := clif.ParseActionsWithArgs(&flags, nil, []string{
		"build", "-Jobs", "0x4", "-Mem", "512mb",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if flags.Build.Jobs != 4 {
		t.Errorf("expected Jobs=4, got %d", flags.Build.Jobs)
	}
	if flags.Build.Mem != 512<<20 {
		t.Errorf("expected Mem=%d, got %d", uint64(512)<<20, flags.Build.Mem)
	}
}
