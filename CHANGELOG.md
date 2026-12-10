# Changelog

## Unreleased

## 0.1.2

- Build and validate with Go 1.27.5 and govulncheck v1.11.0.

- Document previewing, applying, and verifying public mirror updates through the local HTTPS helper.

- Retire the superseded Gitea GitHub mirror workflow. Public mirrors use the authenticated local sync helper.

## 0.1.1

- PR #3: Organize implementation and tests into render and reference packages and preserve published root APIs through thin aliases.
- Add functional-package examples and directory-based contribution guidance; preserve behavior and typed errors.

## 0.1.0

- PR #2: Introduce reviewed SQL fragment rendering, namespaced references and annotation contracts with compatibility tests and a runnable example.
- Document API limits, comment conventions, validation and source/public-copy delivery.
