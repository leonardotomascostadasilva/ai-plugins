# Repository guidance

- Before changing an agent or skill, read [component design](docs/component-design.md) and use [templates](templates/).
- Prefer reuse, one responsibility, least privilege and progressive disclosure. A new role needs an evidenced boundary; a new rule needs an observed failure or test.
- Preserve approval and verification requirements. Keep provider roles aligned.
- From runtime, run `go run . validate ..`, `go test ./...`, `go vet ./...` and check `gofmt -l .`. Do not claim runtime success from static checks.

- For authorized card implementation, follow [card delivery and quality policy](docs/card-delivery.md). Use one branch and one PR per card; never merge automatically unless separately authorized.
