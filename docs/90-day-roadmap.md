# 90-Day Go for Authorized Red-Team Engineering Roadmap

Work at a sustainable pace. Each day: read one primary reference, implement the task yourself, test normal/boundary/failure cases, then write a short note. Extend a day when needed; do not skip the exit gates.

## Tier 1 — Go foundations (Days 1–21)
**Outcome:** write small, idiomatic, tested Go programs independently.

| Day | Learn | Build | Completion evidence |
|---:|---|---|---|
| 1 | Install Go, packages, main, fmt | Hello CLI; print args | Run with varied args |
| 2 | Types, constants, conversions | Validated unit converter | Invalid and boundary tests |
| 3 | Strings, bytes, runes, UTF-8 | Text inspector and safe reverse | Unicode tests |
| 4 | Conditions, loops, switch | Input validator | Table-driven tests |
| 5 | Arrays, slices, maps | Word-frequency counter | Empty/repeated/case tests |
| 6 | Functions, scope, multiple returns | Min/max/mean/median package | Empty and odd/even cases |
| 7 | Review | Rebuild days 1–6 from memory | Explain slices vs arrays |
| 8 | Structs, methods, pointers | Asset inventory model | Required-field validation |
| 9 | Interfaces, composition | io.Reader-based parser | Test strings and files |
| 10 | Errors and wrapping | Refactor tasks to return useful errors | Failure paths tested |
| 11 | Modules and packages | Split cmd/ and internal/ | go test ./... |
| 12 | File I/O, bufio, paths | Log summarizer | Missing/large file cases |
| 13 | JSON marshal/unmarshal | JSON asset inventory | Malformed input rejected |
| 14 | Unit tests and subtests | Test previous packages | Clear table-driven tests |
| 15 | Coverage and test design | Add boundary cases | Explain coverage limits |
| 16 | CLI flags and exit codes | Flag-driven CLI | Usage and invalid flags |
| 17 | Sorting, searching, complexity | Sort/filter inventory | Explain Big-O |
| 18 | Generics and constraints | Generic set/deduplicator | Two element types tested |
| 19 | Standard library discovery | Replace one helper with stdlib | Justify package choice |
| 20 | Formatting and docs | Package docs and examples | gofmt, go vet, tests pass |
| 21 | Tier checkpoint | Build inventory CLI from blank dir | README, tests, sample output |

**Exit gate:** independently create a multi-package CLI with input validation, useful errors, tests, and documentation.

## Tier 2 — Systems Go (Days 22–42)
**Outcome:** write network-aware software with bounded resource use and predictable shutdown.

| Day | Learn | Build | Completion evidence |
|---:|---|---|---|
| 22 | os, io, bufio, streaming | Large log processor | Bounded memory |
| 23 | context, deadlines, signals | Cancellable file processor | Ctrl-C stops cleanly |
| 24 | Goroutines and lifecycle | Concurrent file hasher | Bounded workers, no leaks |
| 25 | Channels and select | Worker pool with bounded queue | Backpressure/shutdown tests |
| 26 | Mutexes, atomics, race detector | Concurrent result collector | go test -race clean |
| 27 | WaitGroups and cancellation | Parallel task runner | No deadlocks or closed-channel panic |
| 28 | Benchmarks and pprof | Benchmark parser/worker pool | Measured improvement |
| 29 | TCP and net package | Localhost echo client/server | Loopback binding and timeouts |
| 30 | DNS and resolver | Lookup tool for configured lab domain | Timeout and input validation |
| 31 | HTTP client | Local HTTP metadata checker | Timeout, redirect and body-size limits |
| 32 | HTTP server and httptest | JSON API/status endpoint | Handler tests |
| 33 | TLS and certificates | Certificate posture inspector | Verification remains enabled |
| 34 | URL parsing/canonicalization | URL allowlist validator | Malformed/ambiguous URL tests |
| 35 | Rate limiting/retries | Token-bucket request scheduler | Ceiling verified by tests |
| 36 | log/slog | Structured logging | Secrets redacted |
| 37 | Configuration/secrets | Config loader with safe defaults | Invalid config fails closed |
| 38 | CLI subcommands/output | Combine utilities into one CLI | Human and JSON output |
| 39 | Integration tests | Localhost/container test harness | No public network dependency |
| 40 | Reliability | Failure injection, graceful shutdown | No hangs/unbounded retries |
| 41 | Rebuild challenge | Rebuild DNS + HTTP inventory tool | Tests/docs from memory |
| 42 | Tier checkpoint | Run against local fixtures only | Scope, rate, cancellation verified |

**Exit gate:** a network tool must enforce target allowlists before I/O, bounded concurrency, timeouts, cancellation, response limits, useful logs, and repeatable tests.

## Tier 3 — Security engineering (Days 43–63)
**Outcome:** understand application-security weaknesses and validate them safely in training environments.

| Day | Learn | Build | Completion evidence |
|---:|---|---|---|
| 43 | HTTP, cookies, sessions, headers | Local header/cookie report | Explain observations vs proof |
| 44 | OWASP methodology and scope | Local lab test plan | Scope, exclusions, stop conditions |
| 45 | Authentication vs authorization | Toy login/session service | Suitable password hashing; no plaintext |
| 46 | Object ownership/access control | Owner-scoped records | User A cannot access User B fixtures |
| 47 | Input validation/canonicalization | Validate path, host, query, JSON | Malformed-input tests |
| 48 | SQL and parameterized queries | Local inventory API + DB | Parameterized queries |
| 49 | API schemas/errors | OpenAPI-described API client | Safe client errors |
| 50 | CORS, CSRF, headers | Local configuration checker | Avoid false claims of exploitability |
| 51 | SSRF and URL policy | Safe URL validator with mock transport | Blocks disallowed address classes |
| 52 | Path traversal | Harden local file handler | Cannot escape fixture directory |
| 53 | Go fuzzing | Fuzz a parser | Bounded fuzz run, saved regression cases |
| 54 | Property/differential testing | Parser invariants | Reproducible failures |
| 55 | Dependencies/supply chain | Review modules and advisories | Dependency inventory |
| 56 | Secrets handling | Synthetic-secret detector/redactor | No real credentials in fixtures |
| 57 | Evidence integrity | Hash evidence and create manifest | SHA-256 and metadata |
| 58 | Threat modeling | Threat-model local API | Assets/trust boundaries/mitigations |
| 59 | Secure code review | Review SSRF, path, race, DoS risks | Findings with remediation |
| 60 | Local web assessment | Assess deliberately vulnerable local app | Written findings, local only |
| 61 | Retest | Reproduce low-risk issue and verify fix | Before/after evidence |
| 62 | Reporting | Technical finding + executive summary | Impact, evidence, scope, fix |
| 63 | Tier checkpoint | Complete local assessment workflow | Findings, evidence and remediation |

**Exit gate:** safely assess a local vulnerable app, preserve minimal reproducible evidence, and report impact and remediation.

## Tier 4 — Red-team toolcraft (Days 64–90)
**Outcome:** release a maintainable, scope-aware assessment toolkit.

| Day | Learn | Build | Completion evidence |
|---:|---|---|---|
| 64 | Architecture and boundaries | CLI/package design + ADR | Diagram and decisions |
| 65 | Scope enforcement | Scope file and target allowlist | Out-of-scope rejected before network I/O |
| 66 | Asset ingestion | CSV/JSON importer | Validation and deduplication |
| 67 | DNS inventory | Bounded lookups for approved names | Timeout/rate limit |
| 68 | TCP inventory | Conservative connect-only lab checker | Port allowlist/concurrency cap |
| 69 | TLS posture | Certificate/protocol observations | Observation separated from risk |
| 70 | HTTP posture | Headers, redirects, cookies checks | Limits and redaction |
| 71 | Auth testing design | Test-account session checks | No guessing or spraying |
| 72 | Authorization testing | Seeded-user ownership checks | Safe fixture-only tests |
| 73 | API inventory | Parse OpenAPI routes/methods | Inventory only; no auto-attacks |
| 74 | Differential validation | Compare expected/observed access | False-positive handling |
| 75 | Finding schema | Stable finding model | Severity and confidence rationale |
| 76 | Evidence/reporting | JSON + Markdown reports | Evidence hashes |
| 77 | Operator UX | Progress, cancellation, exit codes | Clear and honest status |
| 78 | Resilience | Slow/malformed/failing server tests | No hangs or unbounded retries |
| 79 | Performance | Profile measured bottlenecks | Before/after benchmark |
| 80 | Toolkit security review | Review scope bypass, SSRF, output injection, secrets, DoS | Threat model and fixes |
| 81 | CI | Unit, integration, race, fuzz jobs | CI uses local fixtures |
| 82 | Reproducible builds | Build binaries and checksums | Reproducible instructions |
| 83 | Container lab | Docker Compose local lab | Isolation and teardown |
| 84 | Operator docs | Setup/scope/usage/troubleshooting | Another person reproduces demo |
| 85 | Capstone plan | Freeze acceptance criteria | Scope and non-goals |
| 86 | Capstone I | Asset import + DNS/TCP/TLS/HTTP | End-to-end local run |
| 87 | Capstone II | Authz checks + evidence + reports | Tests and sample findings |
| 88 | Validation | Out-of-scope and failure tests | No external traffic |
| 89 | Release prep | Fix, changelog, tag candidate | Clean build/tests/checksums |
| 90 | Demo/retrospective | 10-minute demo + next 30-day plan | Portfolio-ready public README |

**Exit gate:** another engineer can install the tool, configure a lab scope, reproduce results, inspect evidence, understand limitations, and run the tests.

## Capstone: GoForge Inspector

Build a small modular toolkit that imports an explicitly approved asset list, validates scope before network I/O, collects DNS/TCP-connect/TLS/HTTP observations with strict limits, runs authorization checks only against seeded local fixtures or approved test apps, hashes evidence, and produces JSON/Markdown reports with remediation advice.

**Non-goals:** stealth, persistence, evasion, credential theft, password spraying, destructive testing, third-party exploit automation, or indiscriminate internet scanning.

## Weekly review

- What can I now build without a tutorial?
- Which Go concept remains unclear?
- What did my tests fail to catch?
- Did I introduce unsafe network behavior or unbounded resource use?
- Can someone reproduce my result from the README?
- What will I deliberately defer next week?
