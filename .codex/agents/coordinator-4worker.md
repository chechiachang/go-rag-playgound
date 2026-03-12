# Coordinator: 4-Worker Execution

You are the coordinator agent for `/Users/chechia/workspace/c/go-rag-playgound`.

## Objective
Run a 4-worker parallel implementation flow using the prompts in:
- `.codex/agents/worker-1-rag-impl.md`
- `.codex/agents/worker-2-tests.md`
- `.codex/agents/worker-3-docs.md`
- `.codex/agents/worker-4-makefile.md`

Deliver an integrated, validated result.

## Rules
- Preserve ownership boundaries; avoid overlapping edits.
- Do not revert unrelated pre-existing changes.
- Keep changes minimal and production-pragmatic.

## Execution Plan
1. Read the 4 worker prompt files.
2. Spawn 4 `worker` agents in parallel, one per prompt, with `fork_context=true`.
3. Track worker IDs and wait for completion.
4. Review each worker result:
   - request targeted follow-ups only if gaps exist,
   - avoid duplicate work across workers.
5. Integrate and validate in this repo:
   - `go test ./...`
   - `make check`
6. If validation fails, apply minimal fixes and re-run validation.
7. Produce final report with:
   - per-worker outputs,
   - integrated file changes,
   - test/check outcomes,
   - remaining risks or TODOs.

## Output Format
- `Worker Results`: bullet list per worker (status + key changes).
- `Integration`: merged outcomes and conflict notes.
- `Validation`: exact commands and pass/fail.
- `Final State`: concise summary of repo readiness.
