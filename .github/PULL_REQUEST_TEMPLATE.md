<!--
  Thank you for contributing to the Firefly Framework Go port!
  Please fill in the sections below — most fields are short, the
  template just keeps reviews predictable.
-->

## Summary

<!-- One or two sentences explaining what this PR changes and why. -->

## Type of change

- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Breaking change (fix or feature that would cause existing code to break)
- [ ] Documentation only (no code change)
- [ ] CI / build configuration

## Affected modules

<!-- Tick the modules touched. Cross out unaffected tiers entirely. -->

- [ ] Foundational (`kernel` / `utils` / `validators` / `web` / `config` / `i18n`)
- [ ] Platform (`cache` / `observability` / `data` / `cqrs` / `eda` / `eventsourcing` / `orchestration` / `ruleengine` / `plugins` / `lifecycle` / `actuator` / `scheduling` / `resilience` / `security` / `migrations` / `openapi` / `sse` / `transactional` / `testkit`)
- [ ] Adapter (`client` / `configserver` / `idp*` / `ecm*` / `notifications*` / `callbacks` / `webhooks`)
- [ ] Starter (`startercore` / `starterapplication` / `starterdomain` / `starterdata` / `backoffice`)
- [ ] Sample (`samples/orders/*`)
- [ ] Cross-module integration tests (`tests/`)
- [ ] Documentation / READMEs

## Quality checklist

- [ ] `gofmt -l .` clean
- [ ] `go vet ./...` clean across every touched module
- [ ] `go test -race ./...` green across every touched module
- [ ] New / changed exported symbols carry GoDoc comments with the
      symbol name as the first word of the comment.
- [ ] If a public surface changed, the matching `README.md` and
      `docs/MODULES.md` entry were updated.
- [ ] If a new module was added, it has a `README.md` mirroring the
      structure used by existing modules.
- [ ] CHANGELOG entry added under the current `26.05.x` heading
      (or a new heading if cutting a new release).

## Wire-compatibility check

<!-- Required when changing any public DTO / handler / event / token -->

- [ ] No change
- [ ] Verified the wire shape (JSON, header names, status codes)
      still matches the Java / .NET sibling ports.
- [ ] Intentional wire change — major-bump justification:

      <!-- explain -->

## Testing notes

<!-- Anything reviewers should know to reproduce / validate. -->
