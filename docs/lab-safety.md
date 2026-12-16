# Lab Safety, Authorization and Rules of Engagement

This curriculum is for legitimate security learning and authorized red-team engineering. Technical capability does not grant permission to test a system.

## Approved learning environments

Prefer your own code, localhost fixtures, isolated container networks, intentionally vulnerable apps deployed locally (for example OWASP Juice Shop or crAPI), and training platforms whose rules explicitly authorize the exercise. Test a client/employer environment only when written authorization and rules of engagement cover the exact targets and methods.

A public domain, familiar company, or bug bounty page does not by itself authorize testing. Read the current scope and prohibited-testing rules.

## Before any network test, document

- Owner and authorization: who owns the system and approved the test?
- Exact targets: hostnames, IPs, apps, accounts and environments.
- Allowed methods: protocols, ports, request types and test categories.
- Limits: rate, concurrency, volume, window and source IP.
- Exclusions: production data, third-party integrations and destructive tests.
- Stop conditions: instability, unexpected sensitive data, rate-limit warnings or scope ambiguity.
- Evidence handling: collection, storage, access and deletion requirements.
- Reporting: escalation contact, format, severity model and retest process.

If anything is unclear, stop and obtain clarification.

## Safe defaults for every network tool

- Require an explicit target or scope file; never silently expand scope.
- Reject out-of-scope targets before opening a socket.
- Default development and tests to localhost fixtures.
- Set connection/response timeouts and a total runtime limit.
- Bound concurrency, queue size, retries and response-body size.
- Support cancellation and stop promptly on Ctrl-C.
- Do not follow redirects outside approved scope.
- Do not log passwords, tokens, cookies, authorization headers or unnecessary personal data.
- Do not bypass rate limits or implement stealth/evasion.
- Prefer non-destructive, read-only checks.
- Record what was and was not tested.

## Out of scope for this learning path

Do not build stealth, persistence, evasion, credential theft, password spraying, destructive payloads, unauthorized exploitation, or indiscriminate internet scanning. Use synthetic accounts and data for authentication/authorization exercises.

## Evidence handling

Collect the minimum evidence needed. Use synthetic data wherever possible. Redact secrets and personal data before reporting or committing examples. Hash retained evidence and record tool version, timestamp, target identifier and test case. Keep sensitive evidence outside Git and follow engagement retention/deletion rules.

## Stop immediately if

- A target is not clearly in scope.
- A test causes instability or unexpected load.
- You encounter real sensitive or personal data.
- A third-party system is contacted unexpectedly.
- You cannot determine whether an action is safe and authorized.

Professional assessment is measured by evidence quality and safe execution, not request volume.
