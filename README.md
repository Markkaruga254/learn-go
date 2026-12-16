# GoForge — Go for Authorized Red-Team Engineering

A practical, daily learning path for becoming productive in Go and using it to build reliable security-assessment tools. The goal is not to memorise syntax or collect scripts: it is to understand Go deeply enough to design, test, explain, and maintain tools used during **explicitly authorized** security work.

This repository is a curriculum and lab notebook. Work through the tiers in order. Each day has a learning target, a build task, and evidence that you can explain what you made.

## Outcomes

By the end of the 90-day path, you should be able to:

- Write idiomatic Go programs, packages, CLIs, tests, benchmarks, and documentation.
- Use interfaces, errors, contexts, goroutines, channels, synchronization, and profiling safely.
- Build network-aware tools using HTTP, DNS, TCP, TLS, and structured data.
- Assess web applications and APIs in local or explicitly authorized environments.
- Build defensive-quality recon, validation, evidence collection, and reporting utilities.
- Review your own code for security, resource exhaustion, unsafe defaults, and data leakage.
- Present a reproducible portfolio project with scope controls, tests, and clear operator documentation.

## The four tiers

| Tier | Days | Focus | Exit gate |
|---|---:|---|---|
| 1 — Go foundations | 1–21 | Language, tooling, tests, data structures, files and CLI design | Build a tested CLI from a blank directory |
| 2 — Systems Go | 22–42 | Errors, packages, concurrency, networking, HTTP, DNS and TLS | Build a bounded, cancellable network inventory tool |
| 3 — Security engineering | 43–63 | Web/API assessment, parsing, fuzzing, auth, evidence and safe testing | Assess a deliberately vulnerable local app and produce evidence |
| 4 — Red-team toolcraft | 64–90 | Tool architecture, reliability, operational safety, capstone and reporting | Release a documented, tested assessment toolkit |

The detailed day-by-day syllabus is in [the 90-day roadmap](docs/90-day-roadmap.md). Use [the resource library](docs/resources.md) alongside it and follow [the lab safety rules](docs/lab-safety.md).

## Daily routine (about 3–4 hours)

1. **Learn — 45–60 min:** read the day's primary reference and take short notes.
2. **Implement — 75–100 min:** write the task yourself; type examples rather than copy/paste.
3. **Test and explain — 30–45 min:** add tests, run the tool, inspect failures, and explain the design aloud.
4. **Review — 20–30 min:** write what you learned, record a bug or trade-off, commit your work.

If you have less time, do the learning and the smallest meaningful implementation. Do not skip testing repeatedly to keep pace. A consistent 90-minute day is better than an unsustainable sprint.

### Daily completion checklist

- [ ] I can explain the concept without reading the source.
- [ ] I implemented the task myself.
- [ ] I added tests for normal, boundary, and failure cases.
- [ ] I ran `gofmt`, `go vet ./...`, and `go test ./...` where applicable.
- [ ] I documented assumptions, limitations, and safe-use boundaries.
- [ ] I committed the work with a meaningful message.

## Start here

Install a current stable Go release from [go.dev/dl](https://go.dev/dl), then verify:

```bash
go version
go env GOMOD GOPATH
```

Create your workspace:

```bash
mkdir -p goforge && cd goforge
go mod init example.com/goforge
mkdir -p cmd internal docs notes
```

For each day, create a directory such as `days/day01` (or use the structure you choose), keep runnable programs in `cmd/` when they become reusable, and add tests beside the package they test. This repository currently provides the syllabus and references; it does not assume a pre-existing Makefile or test harness.

Useful baseline commands:

```bash
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
go test -bench=. -benchmem ./...
```

## Learning rules

- **No AI-written solutions in your daily exercises or tools.** Use documentation and hints, then close them and reproduce the solution yourself. You may use AI after an attempt for code review, test ideas, or explanations—but verify every claim.
- Prefer the Go standard library before adding dependencies. Explain why every third-party package is needed.
- Every network tool must have explicit target scope, timeouts, bounded concurrency, cancellation, and a conservative request rate.
- Default to localhost, loopback, containers, intentionally vulnerable training applications, or systems for which you have written authorization.
- Never run discovery or testing against public IP ranges, domains, school/employer networks, or third-party services without explicit written permission and agreed scope.
- Do not build stealth, persistence, credential theft, destructive payloads, or evasion features. Focus on assessment, validation, evidence, and remediation-quality reporting.

See [Lab safety and rules of engagement](docs/lab-safety.md).

## Assessment and portfolio standard

A task is not complete merely because it runs once. For every substantial tool, include:

- A README with purpose, supported platforms, build/run instructions, examples, and limitations.
- A scope/authorization statement and safe defaults.
- Unit tests, integration tests where practical, and negative/boundary cases.
- Structured logs and machine-readable output where useful.
- Context cancellation, timeouts, and bounded resource use for network operations.
- A sample report generated from a local lab (with secrets and personal data removed).
- A short design note explaining trade-offs and what you would improve next.

## Progress tracking

Use [the weekly review template](docs/weekly-review.md) every seven days. Do not advance past a tier's exit gate until you can complete it without following a tutorial line by line.

## Primary links

- [Go documentation](https://go.dev/doc/)
- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Go standard library](https://pkg.go.dev/std)
- [OWASP Web Security Testing Guide](https://owasp.org/www-project-web-security-testing-guide/)
- [PortSwigger Web Security Academy](https://portswigger.net/web-security)
- [OWASP API Security Top 10](https://owasp.org/www-project-api-security/)

---

**Principle:** learn the language, understand the system, test within scope, preserve evidence, and communicate risk clearly.
