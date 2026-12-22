# go-clif

`go-clif` is a Go library for parsing command-line arguments into Go structs using generics.
It provides type-safe CLI argument parsing with automatic help generation.

The library exposes two generic functions:

```go
func Parse[T any](v *T, opts ...Option) ([]string, error)
func ParseArgs[T any](v *T, args []string, opts ...Option) ([]string, error)
```

- **`Parse`** parses `os.Args[1:]` into the struct pointer.
- **`ParseArgs`** parses an explicit arguments slice (useful for testing).

**Parameters:**
- `v`: A pointer to a struct that will be populated with parsed flag values
- `args`: Command-line arguments to parse (only for `ParseArgs`)
- `opts`: Optional functional options (see [Options](#options))

**Returns:**
- Positional arguments (those not consumed as flags)
- Error if parsing fails

## Error Handling

When `-Help`/`-h` is encountered, the library prints help and returns `ErrHelp`.
When `-Version`/`-v` is encountered (only if `WithVersion` is set), it prints the version and returns `ErrVersion`.
When the Bash completion flag is encountered (only if `WithBashCompletion(flagName)` is set), it prints the completion script and returns `ErrBashCompletionRequested`.

Use `IsEarlyExit(err)` to check whether the error represents a normal early exit:

```go
if err := main(); err != nil {
    if !clif.IsEarlyExit(err) {
        panic(err) // or os.Exit(1)
    }
}
```

## Struct Field Mapping

Each **exported** field in the target struct corresponds to a command-line flag. Unexported fields are skipped.

| Struct Field | Flag Name | Behavior |
|-------------|-----------|----------|
| `StringArg string` | `-StringArg value` | String flag requiring a value |
| `Count int` | `-Count value` | Integer flag requiring a value |
| `Ratio float64` | `-Ratio value` | Float flag requiring a value |
| `Verbose bool` | `-Verbose` | Boolean flag (no value required) |
| `Target []string` | `-Target value` (repeatable) | Slice of strings, flag can be repeated |
| `Timeouts []int` | `-Timeouts value` (repeatable) | Slice of ints, flag can be repeated |
| `KeyValue map[string]string` | `-KeyValue key=value` (repeatable) | Map of string to string, each occurrence adds a key-value pair |

### Supported Types

#### Scalar Types
- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`
- `float32`, `float64`
- `bool`

#### Slice Types
- `[]string`
- `[]int`, `[]int8`, `[]int16`, `[]int32`, `[]int64`
- `[]uint`, `[]uint8`, `[]uint16`, `[]uint32`, `[]uint64`
- `[]float32`, `[]float64`
- `[]bool`

#### Map Types
- `map[string]string` — each flag occurrence expects a `key=value` argument. The flag can be repeated to add multiple entries. If the same key is used multiple times, the last value wins.

### Unsupported Field Types

Any other exported field type is not supported and is rejected with a descriptive error (e.g. `unsupported field type for field Conf: struct { A string}`) when parsing, rather than panicking at runtime. This includes *named* (non-embedded) struct-typed fields and slices whose element type is not a supported scalar (e.g. `[]map[string]string`). Keep your flag structs flat (or use embedded structs, which are flattened).

### Integer Value Formats (Tickle)

Integer flags (`int`, `uint` and all sized variants, including slices thereof) accept values in a rich "Tickle" number format:

- **Plain decimal**: `42`, `+3`; signed values are also accepted for signed types: `-17`
- **Hexadecimal** (unsigned): `0xff`, `0xFF`
- **Octal** (unsigned): `0o77`
- **Explicit decimal** (unsigned): `0d42`
- **Size suffixes** (unsigned): `1kb`, `512mb`, `1gb`, `1tb`, `1pb`, `1eb` (powers of 1024)
- **Time suffixes** (unsigned): `100ns`, `5us`, `250ms`, `30s`, `1m`, `2h`

Base prefixes and suffixes can be combined (e.g., `0x1Fkb`, `0o7ms`). Negative values are rejected for unsigned types; values out of range are reported as errors.

### Embedded Structs

An **embedded** (anonymous) struct field is flattened: instead of creating a single flag for the struct itself, a flag is created for each of its exported fields, as if those fields were declared directly in the outer struct. Flattening is applied recursively through any number of embedded levels. Only anonymous struct fields are flattened — a *named* struct-typed field is **not** flattened and is not supported as a flag (see [Unsupported Field Types](#unsupported-field-types) below).

```go
type InnerFlags struct {
    Abra string
    Cada int
}

type OuterFlags struct {
    InnerFlags // embedded
    Bra string
}

var flags OuterFlags
// prog -Abra value1 -Cada 3 -Bra 5
// flags.Abra == "value1"
// flags.Cada == 3
// flags.Bra == 5
// flags.InnerFlags == InnerFlags{Abra: "value1", Cada: 3}
```

Embedded fields participate fully in flag behavior: shortcuts are computed across embedded and outer fields together (so an embedded field and an outer field that share a first letter make both shortcuts ambiguous), required-flag detection works on embedded fields, and they appear in the generated help output. This applies to action structs and global-flag structs too.

### Flag Syntax

Flags can be specified in multiple ways. All flags start with a single dash; double-dashed flags (e.g., `--Workspace`) are not accepted. Flag names and shortcuts are matched case-insensitively, so `-Workspace`, `-workspace`, and `-WORKSPACE` are equivalent (likewise `-w` and `-W`):

```bash
# Full flag name
-Workspace /home/sam/ws
-TimeoutSeconds 10

# Inline value with equals sign
-Workspace=/home/sam/ws
-TimeoutSeconds=10

# Boolean flags can also use inline values
-Verbose=true
-Verbose=false

# Map flags (key=value format)
-KeyValue key1=value1
-KeyValue key2=value2
-KeyValue key3=value3
```

## Shortcuts

Flags automatically receive shortcuts based on their first letter:

- If only one field starts with a given lowercase letter, it gets a shortcut flag
- The shortcut is the lower-case version of the first letter
- Example: Only `Workspace` field exists → shortcut is `-w`
- Example: Both `Workspace` and `Write` exist → no shortcut for either (ambiguous)

## Help Functionality

### Built-in Flags

The library provides built-in flags that cannot be overridden or disabled:

| Flag | Description |
|------|-------------|
| `-Help`, `-h` | Prints usage information, returns `ErrHelp` |
| `-Version`, `-v` | Prints version string, returns `ErrVersion` (only active if `WithVersion` is set) |
| `-{flagName}` | Prints the Bash completion script, returns `ErrBashCompletionRequested` (only active if `WithBashCompletion(flagName)` is set) |

> **Note:** A struct field named `Help` will cause an error. A field named `Version` will cause an error when `WithVersion` is used. A field named like the completion flag will cause an error when `WithBashCompletion` is used.

When `WithBashCompletion` is set, the completion flag also appears in the options list of the help output (for plain `Parse`, and for the top-level help of action-based programs), so users can discover it without consulting the README. In action-based programs it is deliberately **not** listed in the per-action help screens, since the completion flag applies to the program as a whole, not to individual actions. Similarly, when `WithVersion` is set, `-Version/-v` is listed in the help output: in plain `Parse` help (right after `-Help/-h`), and in the `Options:` block of the top-level help of action-based programs — never in per-action help screens, since the built-in `-Version` is not recognized inside action flags.

### Help Annotation

Fields can include help descriptions using the `clif` tag:

```go
type Flags struct {
    Workspace string `clif:"Specify the workspace directory. The directory must exist."`
}
```

## Required Flags

A field can be marked as required by including the word `"required"` in its `clif` tag:

```go
type Flags struct {
    Output string `clif:"Output file path (required)"`
    Verbose bool  `clif:"Enable verbose output"`
}
```

If a required non-bool field is still at its zero value after parsing, an error is returned listing all missing required flags (sorted alphabetically):

```
required flag not set: -Output
```

## Positional Arguments

Arguments that are not consumed as flags are returned as the first return value. The behavior depends on the options:

- If neither `WithArgMin` nor `WithArgMax` is set and positional args exist, it's an error (`"expected no arguments, see -Help"`).
- If `WithArgMin(n)` is set, at least `n` positional args are required.
- If `WithArgMax(n)` is set, at most `n` positional args are accepted.
- If `ArgMin > ArgMax`, then `ArgMax` is set to `ArgMin` (i.e., exactly that many args are required).

### End of Flags (`--`)

The special argument `--` signals the end of flags. When encountered, it is discarded and all subsequent arguments are treated as positional arguments, even if they start with a dash:

```bash
# Everything after -- is positional, even if it looks like a flag
$ mycommand -Verbose -- -not-a-flag another-arg

# remainingArgs = ["-not-a-flag", "another-arg"]
```

## Options

The following options are supported:

| Option | Description |
|--------|-------------|
| `WithArgMin(int)` | Set minimum required positional arguments. Must be non-negative. |
| `WithArgMax(int)` | Set maximum accepted positional arguments. Must be non-negative. |
| `WithArgName(string)` | Name for positional args in help output (default: `"arg"`). |
| `WithProg(string)` | Program name to display in help (overrides `os.Args[0]`). |
| `WithHelp(string)` | Extra help text appended to the help output. |
| `WithVersion(string)` | Enables `-Version`/`-v` flag with the given version string. |
| `WithBashCompletion(string)` | Enables a `-{flagName}` flag that prints the Bash completion script and returns `ErrBashCompletionRequested`. |
| `WithWriter(io.Writer)` | Writer for help/version output (defaults to `os.Stdout`). |

## Usage Examples

### Basic Usage

```go
package main

import (
    "fmt"

    "github.com/yuce/go-clif"
)

type Flags struct {
    File           []string
    TimeoutSeconds int
    Workspace      string `clif:"Specify the workspace directory. The directory must exist."`
    Verbose        bool
}

func main() {
    var flags Flags

    // Parse command-line arguments (os.Args[1:])
    remainingArgs, err := clif.Parse(&flags,
        clif.WithArgMin(1),
        clif.WithArgName("file"),
    )
    if err != nil {
        if !clif.IsEarlyExit(err) {
            panic(err)
        }
        return
    }

    // Use parsed values
    fmt.Printf("Files: %v\n", flags.File)
    fmt.Printf("Timeout: %d seconds\n", flags.TimeoutSeconds)
    fmt.Printf("Workspace: %s\n", flags.Workspace)
    fmt.Printf("Verbose: %v\n", flags.Verbose)
    fmt.Printf("Remaining args: %v\n", remainingArgs)
}
```

### Running with Arguments

```bash
# With all options
$ mycommand -File file1.txt -File file2.md -Workspace /home/sam/ws -TimeoutSeconds 10 -Verbose arg1 arg2

# Flags populate:
# flags.File = []string{"file1.txt", "file2.md"}
# flags.TimeoutSeconds = 10
# flags.Workspace = "/home/sam/ws"
# flags.Verbose = true
# remainingArgs = []string{"arg1", "arg2"}

# Using shortcuts
$ mycommand -w /home/sam/ws -t 10 -V arg1

# Shortcuts used:
# -w for -Workspace
# -t for -TimeoutSeconds
# -V for -Verbose

# Help output
$ mycommand -Help

# Version (if WithVersion is set)
$ mycommand -Version
```

### Map Flags

```go
package main

import (
    "fmt"

    "github.com/yuce/go-clif"
)

type Flags struct {
    KeyValue map[string]string `clif:"Key-value pairs in key=value format"`
}

func main() {
    var flags Flags

    _, err := clif.Parse(&flags)
    if err != nil {
        if !clif.IsEarlyExit(err) {
            panic(err)
        }
        return
    }

    fmt.Printf("KeyValues: %v\n", flags.KeyValue)
}
```

```bash
$ mycommand -KeyValue key1=value1 -KeyValue key2=value2

# Flags populate:
# flags.KeyValue = map[string]string{"key1": "value1", "key2": "value2"}
```

## Actions

For programs that dispatch on a sub-command (e.g., `git commit`, `docker build`), the library provides action-based parsing in addition to the flat struct parsing described above. The library exposes two functions:

```go
func ParseActions[T any](v *T, opts ...Option) (action string, args []string, err error)
func ParseActionsWithArgs[T any](v *T, globals any, args []string, opts ...Option) (action string, outArgs []string, err error)
```

- **`ParseActions`** parses `os.Args[1:]`.
- **`ParseActionsWithArgs`** parses an explicit arguments slice and accepts an optional global-flags struct (`globals`). It is useful for testing. When there are no global flags, pass `nil`.

**Parameters:**
- `v`: A pointer to the *action struct* (see below).
- `globals`: An optional non-nil pointer to a struct of global flags shared across all actions, or `nil` for none.
- `args`: Command-line arguments to parse (only for `ParseActionsWithArgs`).
- `opts`: The same functional options as described in [Options](#options).

**Returns:**
- The selected action name (never the empty string; if no action is given, the top-level help is printed and `ErrHelp` is returned).
- Positional arguments remaining after the action's flags were consumed.
- An error if parsing fails.

### Action Struct

The target struct holds one field per action. Every **exported** field must:

1. Have an `action:"name,help"` tag. The name is the sub-command; the help text (after the comma) is shown in the top-level help screen. A field without an `action` tag is an error.
2. Be a struct whose fields are parsed as that action's flags (using the same rules described in [Struct Field Mapping](#struct-field-mapping)).

Action names are matched **exactly** (case-sensitive), cannot contain a comma or whitespace, and must not be the reserved name `help`. Duplicate action names are an error. Unexported fields in the action struct are skipped.

```go
type RunFlags struct {
    Input  string
    Output string
}

type InfoFlags struct {
    Verbose bool
}

type ActionFlags struct {
    Run  RunFlags  `action:"run,Runs the thing"`
    Info InfoFlags `action:"info,Shows info about the thing"`
}
```

### Parsing Semantics

Parsing is a two-phase scan:

- **Global flags** appear *before* the action word and populate the `globals` struct (if one was supplied). Without a globals struct, only the built-in `-Help`/`-Version` tokens are recognized before the action word; every other token is treated as the candidate action word.
- The **first non-flag argument** names the selected action.
- **Action flags** appear *after* the action word and populate that action's struct.

An action is mandatory: if no action word is present, the top-level help is printed and `ErrHelp` is returned. An unknown action name also prints the top-level help and returns `ErrHelp`.

```bash
# Global flag, then action, then action flags
$ myapp -Config app.toml run -Input in.txt -Output=out.txt

# Action only
$ myapp info -Verbose
```

### Built-in Flags and the Reserved `help` Action

- `-Help`/`-h` before the action word prints the top-level help (the list of actions) and returns `ErrHelp`.
- `-Version`/`-v` before the action word (only if `WithVersion` is set) prints the version and returns `ErrVersion`.
- The Bash completion flag (only if `WithBashCompletion(flagName)` is set) prints the completion script and returns `ErrBashCompletionRequested`. It is a **top-level flag only**: use it before the action word (`prog -Completion`); after the action word it is rejected with an error ("only accepted before the action"). See [Completion for Actions](#completion-for-actions).
- Inside action flags, `-Help`/`-h` prints that action's per-action help. The built-in `-Version` is **not** recognized inside action flags, so `-v` is free to be a shortcut there.
- The reserved action name `help` behaves like the built-in help flag: `prog help` shows the top-level help, and `prog help <action>` shows that action's help. Everything after the target word is ignored.

```bash
$ myapp help          # top-level help (list of actions)
$ myapp help run      # per-action help for "run"
$ myapp run -Help     # per-action help for "run"
```

### Global Flags and Required Flags

Global flags support the same field mapping, shortcuts, and `clif` tag conventions as action flags. Shortcuts are computed **independently** per struct, so a global flag and an action flag that share a first letter each get their own shortcut.

Required flags (via the `"required"` keyword in the `clif` tag) work for both globals and action flags. Global required flags are enforced before any help screen rendered from the action phase, so a misconfiguration surfaces consistently even when the user asks for help:

```go
type GlobalFlags struct {
    Token string `clif:"required auth token"`
}
```

### End of Flags (`--`)

The special argument `--` signals the end of flags in both phases:

- A `--` **before** the action word forces the next token to be the action word even if it starts with a dash. Everything after the action word is then passed verbatim as positional input (no flag interpretation).
- A `--` **inside** action flags ends flag parsing; everything after it is treated as positional arguments.

```bash
# -- before the action word: "-Input" is positional, not a flag
$ myapp -- run -Input raw
# action = "run", remainingArgs = ["-Input", "raw"], Run.Input stays empty
```

### Positional Arguments

Positional arguments are those following the action's flags (or the `--` separator). They follow the same rules described in [Positional Arguments](#positional-arguments): if neither `WithArgMin` nor `WithArgMax` is set and positional args exist, it's an error (`"expected no arguments, see -Help"`); otherwise the min/max limits apply to the action's positional args.

### Help Output

The top-level help lists all actions (sorted by name) with their help text:

```text
myapp ACTION [options]

Actions:
    help
        Shows this help screen and exits
    info
        Shows info about the thing
    run
        Runs the thing

Options:
    -Version/-v
        Prints the version, and exits.
    -Completion
        Prints the Bash completion script for this command, and exits.
        Combine with -Help (e.g. -Help -Completion) for installation instructions.
```

(The `Options:` block is only shown when `WithVersion` and/or `WithBashCompletion` is set. `-Version/-v` is listed only when `WithVersion` is set; `-Completion` only when `WithBashCompletion` is set. The built-in `-Help`/`-h` is always available but not listed in this screen, since the `help` action above it serves the same purpose.)

Each action's help screen shows its usage line, option table (with shortcuts), and — when applicable — a "Positional arguments:" block:

```text
myapp run [options] [file...]

Options:
	-Help/-h
		Prints the help, and exits.
	-Input/-i (string)
	-Output/-o (string)

Positional arguments:
    file...
```

### Usage Example

```go
package main

import (
    "fmt"
    "os"

    "github.com/yuce/go-clif"
)

type RunFlags struct {
    Input  string
    Output string
}

type InfoFlags struct {
    Verbose bool
}

type ActionFlags struct {
    Run  RunFlags  `action:"run,Runs the thing"`
    Info InfoFlags `action:"info,Shows info about the thing"`
}

func main() {
    var flags ActionFlags
    action, args, err := clif.ParseActions(&flags, clif.WithProg("myapp"))
    if err != nil {
        if !clif.IsEarlyExit(err) {
            panic(err)
        }
        os.Exit(0) // help/version already printed
    }
    switch action {
    case "run":
        fmt.Println("run", flags.Run, args)
    case "info":
        fmt.Println("info", flags.Info)
    default:
        panic(fmt.Errorf("invalid action: %s", action))
    }
}
```

## Bash Completion

The library can generate a Bash completion script from your flags struct:

```go
func CreateBashCompletion(flags any, opts ...Option) (string, error)
```

- **`flags`**: The flags struct (or a pointer to it) describing the flags to complete. The same struct you pass to `Parse`/`ParseActions` works as-is.
- **`opts`**: The same functional options as described in [Options](#options). `WithProg` overrides the program name used in the script (the default is derived from `os.Args[0]`).

**Returns:**
- The completion script as a string
- Error if the struct is invalid (e.g., nil, not a struct, or a field conflicting with a built-in flag)

The script completes the long form of every flag (`-FlagName`), including the built-in `-Help` flag. When `WithVersion` is set, the built-in `-Version` flag is completed as well. Embedded structs are flattened just like during parsing, so their flags are completed too.

When positional arguments are allowed (via `WithArgMin`/`WithArgMax`), flags are only completed while the current word starts with a dash, so the shell falls back to its default completion for positional arguments.

### Completion for Actions

Bash completion also works with action-based programs (see [Actions](#actions)). When an action struct (or a globals struct) is used with `WithBashCompletion(flagName)`, the generated script:

- Completes the **action names** plus the reserved `help` action as the first word after the program name (`prog <TAB>` → `add delete list help`).
- Completes **every flag** — the built-in flags (`-Help`, `-Version`/`-v` when `WithVersion` is set, and the completion flag itself), all flags of **every action**, and the global flags when a globals struct is supplied — whenever the current word starts with a dash (`prog add -<TAB>` → all matching flags across all actions, deduplicated).
- Falls back to the shell's default completion for positional arguments when `WithArgMin`/`WithArgMax` allows them.

The completion flag is a **top-level flag only**: it is recognized before the action word (`prog -Completion` prints the script), and combining it with `-Help`/`-h` there prints help about how to activate the completion. After the action word it is rejected with an error (`prog run -Completion` fails with "flag -Completion is only accepted before the action"); the generated script still completes the completion flag itself, since it lives before the action word. A field named after the completion flag is rejected in action structs and in the globals struct.

### Example

```go
type Flags struct {
    File   string `clif:"The file to read"`
    DryRun bool   `clif:"Do not make any changes"`
}

script, err := clif.CreateBashCompletion(Flags{}, clif.WithProg("myprog"))
if err != nil {
    panic(err)
}
fmt.Print(script)
```

### Installing the Completion

The easiest way is to use the built-in `WithBashCompletion` option, which adds a
`-{flagName}` flag that prints the script (and returns `ErrBashCompletionRequested`):

```go
_, err := clif.Parse(&flags,
    clif.WithBashCompletion("completion"),
)
if err != nil {
    if !clif.IsEarlyExit(err) {
        panic(err)
    }
    os.Exit(0) // help/version/completion already printed
}
```

Then, in your shell:

```bash
$ eval "$(myprog -completion)"
```

Or save it into a file that your shell sources, e.g.:

```bash
$ myprog -completion > /etc/bash_completion.d/myprog
```

After installation, typing `myprog -<TAB>` completes flag names such as `-DryRun`, `-File`, and `-Help`.

### Actions Example

For an action-based program, pass the action struct to `ParseActions` along with `WithBashCompletion` (see [`examples/actions_completion`](examples/actions_completion/main.go) for the full program):

```go
type ActionFlags struct {
    Add    AddFlags    `action:"add,Adds the thing"`
    Delete DeleteFlags `action:"delete,Deletes the thing"`
    List   ListFlags   `action:"list,Lists the thing"`
}

var flags ActionFlags
action, args, err := clif.ParseActions(&flags,
    clif.WithProg("sample-prog"),
    clif.WithVersion("1.0.0"),
    clif.WithBashCompletion("Completion"))
if err != nil {
    if !clif.IsEarlyExit(err) {
        panic(err)
    }
    os.Exit(0) // help/version/completion script already printed
}
```

After installing the script with `eval "$(sample-prog -Completion)"`:

```bash
$ sample-prog <TAB>        # completes: help add delete list
$ sample-prog d<TAB>       # completes: delete
$ sample-prog add -<TAB>   # completes: -All -Completion -DryRun -File -Force ...
```

## License

Apache 2.0