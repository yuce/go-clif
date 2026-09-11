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
| `StringArg string` | `-StringArg value` or `--StringArg value` | String flag requiring a value |
| `Count int` | `-Count value` or `--Count value` | Integer flag requiring a value |
| `Ratio float64` | `-Ratio value` or `--Ratio value` | Float flag requiring a value |
| `Verbose bool` | `-Verbose` or `--Verbose` | Boolean flag (no value required) |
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

### Flag Syntax

Flags can be specified in multiple ways:

```bash
# Long form (double dash)
--Workspace /home/sam/ws
--TimeoutSeconds 10

# Short form (single dash, full name)
-Workspace /home/sam/ws
-TimeoutSeconds 10

# Inline value with equals sign
--Workspace=/home/sam/ws
-TimeoutSeconds=10

# Boolean flags can also use inline values
-Verbose=true
-Verbose=false

# Map flags (key=value format)
-KeyValue key1=value1
-KeyValue key2=value2
--KeyValue key3=value3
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
| `-Help`, `-h`, `--Help`, `--help` | Prints usage information, returns `ErrHelp` |
| `-Version`, `-v`, `--Version`, `--version` | Prints version string, returns `ErrVersion` (only active if `WithVersion` is set) |

> **Note:** A struct field named `Help` will cause an error. A field named `Version` will cause an error when `WithVersion` is used.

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

- If neither `WithArgMin` nor `WithArgMax` is set and positional args exist, it's an error (`"expected no arguments"`).
- If `WithArgMin(n)` is set, at least `n` positional args are required.
- If `WithArgMax(n)` is set, at most `n` positional args are accepted.
- If `ArgMin > ArgMax`, then `ArgMax` is set to `ArgMin` (i.e., exactly that many args are required).

### End of Flags (`--`)

The special argument `--` signals the end of flags. When encountered, it is discarded and all subsequent arguments are treated as positional arguments, even if they start with a dash:

```bash
# Everything after -- is positional, even if it looks like a flag
$ mycommand --Verbose -- -not-a-flag another-arg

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
| `WithWriter(io.Writer)` | Writer for help/version output (defaults to `os.Stdout`). |

## Usage Examples

### Basic Usage

```go
package main

import (
    "fmt"

    "codeberg.org/yuce/go-clif"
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
$ mycommand --File file1.txt --File file2.md --Workspace /home/sam/ws --TimeoutSeconds 10 --Verbose arg1 arg2

# Flags populate:
# flags.File = []string{"file1.txt", "file2.md"}
# flags.TimeoutSeconds = 10
# flags.Workspace = "/home/sam/ws"
# flags.Verbose = true
# remainingArgs = []string{"arg1", "arg2"}

# Using shortcuts
$ mycommand -w /home/sam/ws -t 10 -V arg1

# Shortcuts used:
# -w for --Workspace
# -t for --TimeoutSeconds
# -V for --Verbose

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

    "codeberg.org/yuce/go-clif"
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

## License

Apache 2.0
