# action-golangci-lint

This GitHub Action lints Upfluence Go projects. It runs golangci-lint with the shared `.golangci.yml` from this repository and posts the issues on the pull request as review comments through reviewdog. The action reports only issues on lines that the pull request adds.

The golangci-lint binary that the action runs is `uxgoffin`. It is golangci-lint v2.16.0 built with one extra module plugin, also named `uxgoffin`, which checks Upfluence whitespace and declaration rules that the standard linters do not cover.

## Add the action to a Go project

Create `.github/workflows/lint.yml`:

```yml
name: reviewdog
on: [pull_request]

jobs:
  linter:
    name: runner / golangci-lint
    runs-on: ubuntu-latest
    steps:
      - name: Check out code
        uses: actions/checkout@v6
      - name: golangci
        uses: upfluence/action-golangci-lint@master
        with:
          github_token: ${{ secrets.github_token }}
```

### Inputs

| Input | Default | Description |
| --- | --- | --- |
| `github_token` | `${{ github.token }}` | Token that reviewdog uses to post review comments. |
| `go-version` | `1.27.x` | Go version that `actions/setup-go` installs before the lint runs. |
| `uxgoffin-version` | `latest` | Release tag of the `uxgoffin` binary to download. When the download fails, the action builds the binary from `.custom-gcl.yml`, which adds about a minute to the job. |

## uxgoffin rules

The `uxgoffin` plugin provides four analyzers. Each analyzer reports a suggested fix, so `golangci-lint run --fix` applies the change.

| Analyzer | Rule | Fix |
| --- | --- | --- |
| `singlelinefunc` | A function, method, or interface method signature is on one line. | Collapses the receiver, type parameters, parameters, and results. The analyzer does not fix a signature that contains a comment or a field type that spans lines itself, such as a multi-line struct. |
| `varorder` | A `var (...)` block lists zero-value declarations first, then a blank line, then initialized declarations. | Inserts the blank line, or regroups the declarations. The analyzer does not regroup a block where a comment is not attached to a declaration, a declaration shares a line with another, or regrouping would change which declaration a name refers to. |
| `embedspacing` | A blank line separates embedded struct fields from the named fields that follow them. | Inserts the blank line. |
| `ifspacing` | A blank line precedes an `if` statement (including labeled `if` statements), unless the `if` is the first statement in its block. This includes `if err != nil` after the assignment of `err`. | Inserts the blank line above the `if`, its label, or the comments directly above it. |

Example of code that passes all four analyzers:

```go
type store struct {
	sync.Mutex

	codes map[int64]Code
}

func (s *store) Get(ids []int64) ([]Code, error) {
	var (
		codes   []Code
		missing []int64

		seen = make(map[int64]bool, len(ids))
	)

	for _, id := range ids {
		if seen[id] {
			continue
		}

		seen[id] = true

		code, ok := s.codes[id]

		if !ok {
			missing = append(missing, id)

			continue
		}

		codes = append(codes, code)
	}

	if len(missing) > 0 {
		return nil, errors.WithTags(errNotFound, map[string]any{"ids": missing})
	}

	return codes, nil
}
```

## Run uxgoffin locally

Download the release binary for the platform. Release assets exist for `linux-amd64`, `linux-arm64`, and `darwin-arm64`:

```bash
curl -fsSL -o ~/go/bin/uxgoffin \
  https://github.com/upfluence/action-golangci-lint/releases/latest/download/uxgoffin-darwin-arm64
chmod +x ~/go/bin/uxgoffin
```

Alternatively, build it from a clone of this repository. The build needs golangci-lint v2.16.0 on `PATH` and writes `bin/uxgoffin`:

```bash
golangci-lint custom
```

`uxgoffin` accepts the same commands and flags as golangci-lint. Run it from the Go project with the shared configuration:

```bash
uxgoffin run -c path/to/action-golangci-lint/.golangci.yml ./...
uxgoffin run -c path/to/action-golangci-lint/.golangci.yml --fix ./...
```

Because `uxgoffin` reports each spacing boundary on both neighboring lines and attaches the fix to only one of them, the first `--fix` run still prints the unfixed partner diagnostic even though the file is updated. Run it a second time to verify the result is clean. If results look stale after upgrading a custom binary, run `uxgoffin cache clean` first.

Editors that call `golangci-lint` can use `uxgoffin` by pointing their golangci-lint path setting at the binary.

## Development

The plugin is the Go module in `uxgoffin/`. Each analyzer is a file in `uxgoffin/analyzers/` with test data in `uxgoffin/analyzers/testdata/src/<analyzer>/`. A test data file marks each expected diagnostic with a `// want "message"` comment, and the `.golden` file next to it holds the source after the suggested fixes apply.

Run the tests:

```bash
cd uxgoffin
go test ./...
```

Lint the plugin with itself:

```bash
golangci-lint custom
cd uxgoffin
../bin/uxgoffin run -c ../.golangci.yml ./...
```

To add an analyzer, add its file and test data, register it in `uxgoffin/plugin.go`, and add a case to `TestAnalyzers` in `uxgoffin/analyzers/analyzers_test.go`.

## Release

The `ci` workflow runs the tests, builds `uxgoffin`, and lints the plugin on every push and pull request. On `master`, the workflow also computes the next version with `upfluence/actions/bump-version`, builds the release binaries, and publishes them with `upfluence/actions/create-github-release`. Consumers on `@master` download the newest release by default.

A configuration change that rejects code which passed before is a breaking change. Label the pull request accordingly and tell the Upfluence team before merging it.
