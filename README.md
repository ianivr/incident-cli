# incident-cli

A small command-line tool for tracking incidents: create them, list and filter
them, inspect one, and close it. Incidents are stored in a local JSON file, with
no database or server.

## Installation

Requires Go 1.26 or later.

```bash
go install github.com/ianivr/incident-cli/cmd/incident@latest
```

Or build from source:

```bash
git clone https://github.com/ianivr/incident-cli.git
cd incident-cli
go build -o incident ./cmd/incident
```

## Usage

### Create an incident

`--severity` is required: `low`, `medium`, `high` or `critical`.

```console
$ incident create "Database latency spike" --severity critical --description "p99 above 2s on primary"
Created incident "Database latency spike" with ID 1

$ incident create "Typo on login page" --severity low
Created incident "Typo on login page" with ID 2

$ incident create "Payment webhook retries failing" --severity high
Created incident "Payment webhook retries failing" with ID 3
```

### List incidents

```console
$ incident list
ID  STATUS  SEVERITY  TITLE
1   open    critical  Database latency spike
2   closed  low       Typo on login page
3   open    high      Payment webhook retries failing
```

Filter by `--status` (`open`, `in_progress`, `closed`) and/or `--severity`:

```console
$ incident list --status open --severity critical
ID  STATUS  SEVERITY  TITLE
1   open    critical  Database latency spike
```

### Show an incident

```console
$ incident show 1
ID: 1
Title: Database latency spike
Description: p99 above 2s on primary
Severity: critical
Status: open
Created At: 2026-12-15 05:53:14
Updated At: 2026-12-15 05:53:14
```

### Close an incident

```console
$ incident close 2
Closed incident with ID 2

$ incident show 2
ID: 2
Title: Typo on login page
Severity: low
Status: closed
Created At: 2026-12-15 05:53:14
Updated At: 2026-12-15 05:53:14
Closed At: 2026-12-15 05:53:14
```

Closing an incident that is already closed is an error.

### Errors

Errors are printed to stderr and the command exits with status 1:

```console
$ incident show 99
error: get incident 99: incident not found
```

## Storage

By default incidents are saved to `~/.incident/incidents.json`. The directory
is created on first use. The file is readable only by your user (`0600`).

Use the global `--file` flag to point at a different file:

```bash
incident --file ./work-incidents.json list
```

The file is plain, indented JSON, so it can be inspected or versioned by hand.
It is validated on load: unknown severities or statuses, duplicate IDs and
inconsistent closed dates are reported as errors instead of being silently
accepted.

## Development

```bash
go run ./cmd/incident <command>   # run without installing
go test ./... -cover              # tests with coverage
golangci-lint run                 # linters
```

Project layout:

```
cmd/incident/        # entrypoint (main.go): wires the JSON store into the CLI
internal/incident/   # domain: Incident, Severity, Status, Filter and validation
internal/store/      # JSON file implementation of the store
internal/cli/        # cobra commands and the Store interface they consume
```

The only external dependency is [cobra](https://github.com/spf13/cobra).

## Why this project

This is the first of four projects I'm building to move from TypeScript/Node
to backend development in Go. The scope is deliberately small so the focus
stays on writing idiomatic Go rather than on features. The main concepts it
made me practice:

- **Zero values as a design tool.** `Severity` and `Status` are typed `iota`
  enums where `0` is reserved for `Unknown`, so an uninitialized value is
  always invalid and never silently means "low" or "open". The same idea makes
  an empty `Filter` mean "no filter".
- **Errors as values.** No exceptions: every error is returned, wrapped with
  context using `%w`, and checked with `errors.Is` against sentinel errors such
  as `ErrNotFound` or `ErrAlreadyClosed`.
- **Small interfaces, defined by the consumer.** The `Store` interface lives in
  the `cli` package that uses it, not next to the JSON implementation. The
  concrete store is injected from `main`, which keeps the commands testable
  with an in-memory fake.
- **Table-driven tests.** Every package is covered with `t.Run` subtests,
  `t.TempDir()` for anything that touches the filesystem, and regression
  tests for bugs found along the way.
