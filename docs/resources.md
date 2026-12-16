# Go and Security Learning Resources

Use the official source first, then a tutorial or lab to reinforce it. You do not need to read everything; choose one primary reference per day.

## Go language and standard library

| Resource | Best use |
|---|---|
| [A Tour of Go](https://go.dev/tour/) | Syntax, methods, interfaces, generics and concurrency |
| [Go documentation](https://go.dev/doc/) | Official guides and toolchain |
| [Effective Go](https://go.dev/doc/effective_go) | Idiomatic style |
| [Go by Example](https://gobyexample.com/) | Short examples to recreate from memory |
| [Standard library](https://pkg.go.dev/std) | API contracts; prefer stdlib before dependencies |
| [Go blog](https://go.dev/blog/) | Deeper language/runtime explanations |
| [Code Review Comments](https://go.dev/wiki/CodeReviewComments) | Common correctness and style issues |
| [Go memory model](https://go.dev/ref/mem) | Concurrency correctness |
| [Fuzzing tutorial](https://go.dev/doc/tutorial/fuzz) | Native fuzz testing |
| [Race detector](https://go.dev/doc/articles/race_detector) | Finding data races |
| [Diagnostics](https://go.dev/doc/diagnostics) | Profiling and tracing |
| [Module reference](https://go.dev/ref/mod) | Dependency and module behavior |

## Networking and systems packages

- [net](https://pkg.go.dev/net) — TCP, UDP, DNS and listeners.
- [net/http](https://pkg.go.dev/net/http) — HTTP clients, servers and transports.
- [crypto/tls](https://pkg.go.dev/crypto/tls) — TLS configuration and connection state.
- [context](https://pkg.go.dev/context) — deadlines and cancellation.
- [os/signal](https://pkg.go.dev/os/signal) — graceful Ctrl-C handling.
- [log/slog](https://pkg.go.dev/log/slog) — structured logging.

## Application security and authorized labs

| Resource | Best use |
|---|---|
| [OWASP Web Security Testing Guide](https://owasp.org/www-project-web-security-testing-guide/) | Structured web application test methodology |
| [OWASP API Security Top 10](https://owasp.org/www-project-api-security/) | API risk categories |
| [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/) | Defensive implementation guidance |
| [PortSwigger Web Security Academy](https://portswigger.net/web-security) | Free interactive web-security labs |
| [OWASP Juice Shop](https://owasp.org/www-project-juice-shop/) | Intentionally vulnerable training app; run locally |
| [OWASP crAPI](https://owasp.org/www-project-crapi/) | API security training environment |
| [OWASP ASVS](https://owasp.org/www-project-application-security-verification-standard/) | Turn verification requirements into tests |
| [OWASP Threat Modeling](https://owasp.org/www-community/Threat_Modeling) | Identify assets, trust boundaries and abuse cases |

## Go security and supply chain

- [Go security](https://go.dev/security) — official security information.
- [govulncheck guidance](https://go.dev/doc/security/vuln/) — known vulnerabilities in code and dependencies.
- [Go vulnerability database](https://vuln.go.dev/) — Go module vulnerability data.
- [SLSA](https://slsa.dev/) — build provenance concepts.
- [OpenSSF Scorecard](https://scorecard.dev/) — repository security posture checks.

## Algorithms and problem solving

- [Exercism Go track](https://exercism.org/tracks/go) — idiomatic Go exercises.
- [LeetCode](https://leetcode.com/problemset/) — selected arrays, strings, maps, stacks, queues, trees and graphs.
- [Go Wiki: Learn](https://go.dev/wiki/Learn) — additional Go learning material.

Treat DSA as supporting practice, not the centre of this security curriculum. Implement the algorithm, write tests, state time/space complexity, and check whether the standard library already offers a better solution.

## A repeatable learning loop

1. Read the official language/package reference.
2. Recreate a small example without copy/paste.
3. Build the day's task.
4. Test malformed input, boundaries and failure paths.
5. Read one relevant security reference and apply it.
6. Record: what can go wrong, how will I detect it, and how will I constrain it?

Do not collect resources as a substitute for implementation.
