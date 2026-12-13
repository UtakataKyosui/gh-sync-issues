# Go test cache in CI

CI skips Go tests whose inputs have not changed since an earlier run. It relies on Go's built-in content-addressed test result cache, not on AEL.

## How it works

`go test ./...` stores each package's result in `GOCACHE` (`~/.cache/go-build` on the runner). The cache key is a hash of the test binary, which covers the package sources, the dependencies in `go.mod` and `go.sum`, and the Go toolchain version. It also covers the files the test opened and the environment variables it read through `os.Getenv`. When the key matches, Go prints `(cached)` and replays the earlier result without running the test.

Both `.github/workflows/ci.yml` and `.github/workflows/ael.yml` run `go test ./...` without `-count=1`. Each restores `~/.cache/go-build` and `~/go/pkg/mod` with `actions/cache`.

- The key is `go-test-<os>-<hash of go.mod and go.sum>-<job>-<commit sha>`. Every commit saves a new entry, so results from the latest run are always available to the next one.
- `restore-keys` is the same string without the job and commit sha. A new commit or PR starts from the newest cache for the same dependencies. PRs can also read caches saved on the default branch.
- `actions/setup-go` runs with `cache: false`. Its built-in cache is keyed only on `go.sum`, so it would be saved once and never refreshed with new test results.
- Each test step prints how many packages reported `(cached)` and writes the count to the job summary. The count is informational and does not affect the result.

Changes that leave the compiled test binary identical, such as comments or unused functions that the linker removes, keep the cached result. That is correct, because the executed code is unchanged.

## Forcing a full run

The cache is only a speed-up. To run every test regardless of the cache, for example locally before a release, use:

```sh
go test -count=1 ./...
```

`go clean -testcache` discards all cached results.

## Cache safety of this repository's tests

Go tracks only files that the test process opens and variables it reads with `os.Getenv`. The tests were checked for inputs outside that tracking.

- The unit tests use a fake `ghCommand` and `t.TempDir()`. They do not use the network, wall-clock time or files outside the module. The property tests use fixed seeds.
- `TestAELCLIContract` runs `go build` and a fake `gh` script through `exec`, and Go cannot see what those child processes read. The built source is the same package as the test binary, so editing any `.go` file or `go.mod` changes the test binary and invalidates the cache. It also reads `PATH`, which Go tracks. Only variables that change the child `go build` without changing the test binary, such as `GOFLAGS`, go unobserved. Treat that as acceptable because CI does not vary them, and use `-count=1` when changing the environment.

## Why AEL is not used for this

`.ael/ael.lock` records the signatures of bound functions and the names of verifier tests, not function bodies. A function can keep its signature while its behavior changes, so AEL cannot decide that a test is safe to skip. The AEL check still runs on every PR as the drift check. Go's cache hashes the compiled test binary, so it reruns tests after any body change.
