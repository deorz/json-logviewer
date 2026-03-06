# LogCLI MVP Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build an MVP `logcli` that streams stdin lines, parses JSON safely, supports one `--filter`, `--fields`, `--pretty`, and explicit `--color/--no-color`.

**Architecture:** Use a thin CLI layer in `cmd/logcli` and a testable processing package in `internal/logcli`. Each line is handled independently with no history buffering, preserving streaming behavior and O(1) memory per line.

**Tech Stack:** Go (standard library: `flag`, `bufio`, `encoding/json`, `strings`, `io`, `os`).

---

### Task 1: Bootstrap module and CLI surface

**Files:**
- Create: `go.mod`
- Create: `cmd/logcli/main.go`
- Create: `internal/logcli/options.go`
- Test: `internal/logcli/options_test.go`

**Step 1: Write the failing test**
- Add tests for parsing flags and defaults:
- default `NoColor=true`, `Color=false`
- `--color` forces color on
- `--filter` requires `key=value`
- `--fields` split by comma preserving order.

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL because parser is not implemented.

**Step 3: Write minimal implementation**
- Implement `Options` and parse/validate helpers.

**Step 4: Run test to verify it passes**
Run: `go test ./internal/logcli -run TestParseOptions`
Expected: PASS.

**Step 5: Commit**
```bash
git add go.mod cmd/logcli/main.go internal/logcli/options.go internal/logcli/options_test.go
git commit -m "feat: add cli option parsing for logcli mvp"
```

### Task 2: Implement line processor core

**Files:**
- Create: `internal/logcli/processor.go`
- Test: `internal/logcli/processor_test.go`

**Step 1: Write the failing test**
- Add tests for:
- invalid JSON passthrough;
- filter hit/miss with nested keys;
- fields output order and missing field as empty string;
- pretty vs compact JSON.

**Step 2: Run test to verify it fails**
Run: `go test ./internal/logcli -run TestProcessor`
Expected: FAIL due to missing processor.

**Step 3: Write minimal implementation**
- Parse each line into JSON.
- Apply filter with dot-notation traversal.
- Apply field extraction.
- Format output according to options.

**Step 4: Run test to verify it passes**
Run: `go test ./internal/logcli -run TestProcessor`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/logcli/processor.go internal/logcli/processor_test.go
git commit -m "feat: add streaming line processor with filter and fields"
```

### Task 3: Add optional color formatting

**Files:**
- Modify: `internal/logcli/processor.go`
- Test: `internal/logcli/processor_test.go`

**Step 1: Write the failing test**
- Add tests asserting ANSI sequences appear only when `Color=true` and output is JSON mode.

**Step 2: Run test to verify it fails**
Run: `go test ./internal/logcli -run TestProcessorColor`
Expected: FAIL because colorizer is absent.

**Step 3: Write minimal implementation**
- Add lightweight colorizer for JSON object keys and scalar values.

**Step 4: Run test to verify it passes**
Run: `go test ./internal/logcli -run TestProcessorColor`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/logcli/processor.go internal/logcli/processor_test.go
git commit -m "feat: add optional ansi coloring for json output"
```

### Task 4: Wire stdin streaming runner

**Files:**
- Create: `internal/logcli/run.go`
- Modify: `cmd/logcli/main.go`
- Test: `internal/logcli/run_test.go`

**Step 1: Write the failing test**
- Add integration-style test: multi-line input with JSON+non-JSON in stream and assert stable output.

**Step 2: Run test to verify it fails**
Run: `go test ./internal/logcli -run TestRun`
Expected: FAIL because runner is missing.

**Step 3: Write minimal implementation**
- Scan stdin line-by-line.
- Process each line independently.
- Write to stdout immediately.

**Step 4: Run test to verify it passes**
Run: `go test ./internal/logcli -run TestRun`
Expected: PASS.

**Step 5: Commit**
```bash
git add cmd/logcli/main.go internal/logcli/run.go internal/logcli/run_test.go
git commit -m "feat: wire stdin streaming execution path"
```

### Task 5: Verify acceptance criteria

**Files:**
- Modify: `README.md`

**Step 1: Write a failing check mindset**
- Define acceptance command matrix for each flag combination.

**Step 2: Run verification commands**
Run:
- `go test ./...`
- `go test -race ./...`
- quick throughput smoke with generated 10k lines.

**Step 3: Write minimal docs**
- Add usage examples and flag behavior table.

**Step 4: Re-run verification**
Run: `go test ./...`
Expected: PASS.

**Step 5: Commit**
```bash
git add README.md
git commit -m "docs: add usage examples and mvp behavior"
```
