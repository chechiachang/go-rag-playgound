# AGENTS.md

Repository-level instructions for Codex and multi-agent collaboration.

## Scope
- Applies to this repository and subdirectories.
- Prefer small, reviewable changes with clear ownership per agent.

## Multi-Agent Workflow
- Split work into independent tracks with disjoint file ownership.
- Assign one worker per track and avoid overlapping edits.
- Use a coordinator agent to:
  - spawn workers,
  - collect results,
  - run validation (`go test ./...`, `make check`),
  - integrate final touches.

## Local Conventions
- Language: Go.
- Prefer table-driven tests.
- Keep `README.md` commands accurate and copy-pastable.
- Avoid introducing new tooling unless needed.

## Suggested Ownership Split
- Worker 1: `cmd/` and `internal/rag/` implementation.
- Worker 2: tests for `internal/rag/` and behavior verification.
- Worker 3: `README.md` and usage docs.
- Worker 4: `Makefile` and quality/CI targets.

## Reusable Prompts
- See `.codex/agents/` for ready-to-use worker prompts.
- See `.codex/tasks/multi-agent-rag-bootstrap.md` for end-to-end runbook.
