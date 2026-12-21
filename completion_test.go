package clif_test

import (
	"strings"
	"testing"

	"github.com/yuce/go-clif"
)

func TestCreateBashCompletionBasic(t *testing.T) {
	type Flags struct {
		File   string `clif:"The file to read"`
		DryRun bool   `clif:"Do not make any changes"`
	}

	script, err := clif.CreateBashCompletion(Flags{})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	for _, want := range []string{
		"compgen -W",
		"--Help",
		"--DryRun",
		"--File",
		"complete -F",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("Expected script to contain %q, got:\n%s", want, script)
		}
	}

	// Flags should be sorted lexicographically in the completion word list.
	dryRunIdx := strings.Index(script, "--DryRun")
	fileIdx := strings.Index(script, "--File")
	helpIdx := strings.Index(script, "--Help")
	if !(dryRunIdx < fileIdx && fileIdx < helpIdx) {
		t.Errorf("Expected flags sorted (--DryRun, --File, --Help), got:\n%s", script)
	}
}

func TestCreateBashCompletionPointer(t *testing.T) {
	type Flags struct {
		Verbose bool `clif:"Verbose output"`
	}

	script, err := clif.CreateBashCompletion(&Flags{})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if !strings.Contains(script, "--Verbose") {
		t.Errorf("Expected script to contain --Verbose, got:\n%s", script)
	}
}

func TestCreateBashCompletionEmbedded(t *testing.T) {
	type Common struct {
		Verbose bool `clif:"Verbose output"`
	}
	type Flags struct {
		Common
		File string `clif:"The file to read"`
	}

	script, err := clif.CreateBashCompletion(Flags{})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if !strings.Contains(script, "--Verbose") || !strings.Contains(script, "--File") {
		t.Errorf("Expected script to contain --Verbose and --File, got:\n%s", script)
	}
}

func TestCreateBashCompletionErrors(t *testing.T) {
	type Flags struct {
		Help string `clif:"conflicting field"`
	}

	if _, err := clif.CreateBashCompletion(nil); err == nil {
		t.Errorf("Expected error for nil flags")
	}
	if _, err := clif.CreateBashCompletion("not a struct"); err == nil {
		t.Errorf("Expected error for non-struct flags")
	}
	if _, err := clif.CreateBashCompletion(Flags{}); err == nil {
		t.Errorf("Expected error for conflicting Help field")
	}
}
