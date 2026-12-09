# Local runtime quality gate

The current observed integrated baseline is 62.3% statement coverage (Go's rounded report). The long-term target is 80%; do not assert that it is reached before measuring it. Raise the floor only in a reviewed change backed by a fresh report. The threshold is deliberately not reduced to make a failing run pass.

From runtime:

    go run . validate ..
    go vet ./...
    go test -race -count=1 ./...
    gofmt -l .
    go test -count=1 -coverprofile=/tmp/pstack-coverage.out .
    go run ./cmd/coveragegate -profile /tmp/pstack-coverage.out
    go tool cover -func=/tmp/pstack-coverage.out

The first four commands validate repository components, static analysis, tests and formatting. Formatting output must be empty. The profile intentionally covers the root runtime package only, so the gate utility itself cannot dilute or inflate the historical baseline. All packages, including the gate utility, must still pass tests. Windows users can replace /tmp/pstack-coverage.out with a writable path outside the checkout.

An explicit higher floor can be tested locally with -min 80. A missing/invalid coverage report or percentage below the floor produces a nonzero exit. Only use a freshly generated profile from the exact candidate; a profile is not proof of test execution on its own.

The existing manually dispatched Go CI workflow applies the same floor and does not gain any automatic triggers. It generates the profile from the race-enabled root tests and runs the gate's tests separately. No additional provider calls, release jobs or hosted-runner triggers are introduced.

Offline subprocess fixtures live only in Go _test.go files. They test the process and authorization boundary without launching real provider executables or contacting GitHub. They are not live acceptance evidence. Do not ship fixtures in the production binary; retain regression tests after live provider acceptance.
