# Access decisions · Go

[Java 17–21 implementation](java/) · [Compare two recorded runs](https://wbdevkz.github.io/java-backend-lab/#Access)

A local policy decision service with exact resource scoping, explicit deny precedence and expiring grants. Built with Codex as an interview exercise. Go 1.23+, standard library only.

```sh
go test -race ./...
go run .
```

From another terminal:

```sh
curl --json '{"tenant":"demo","subject":"reviewer","action":"read","resource":"builds"}' http://127.0.0.1:8081/decisions
```

Change the tenant or action to see the default denial. A successful evaluation returns HTTP 200 regardless of the decision. Always check the **allowed** field. Invalid input returns HTTP 400. [Tests](main_test.go) cover rule ordering, the expiry boundary, cross-tenant isolation and rejection of caller-supplied policy fields.

The policy snapshot belongs to the service. An injected clock makes expiry deterministic. Linear evaluation keeps precedence simple for small snapshots. At scale, index by tenant and resource and version policy changes.

Local simulation only. This service assumes trusted inputs and does not authenticate users. A real gateway must derive subject and tenant from a verified identity, enforce the result, handle unavailable policy data by denying access, and record decisions without leaking identity data.
