# Multi-Agent RAG Bootstrap Task

Use this runbook to coordinate a 4-worker Codex session in this repo.

## Step 1: Spawn workers
- Worker 1 prompt: `.codex/agents/worker-1-rag-impl.md`
- Worker 2 prompt: `.codex/agents/worker-2-tests.md`
- Worker 3 prompt: `.codex/agents/worker-3-docs.md`
- Worker 4 prompt: `.codex/agents/worker-4-makefile.md`

## Step 2: Wait and collect
- Wait for all workers to complete.
- Ask follow-up refinement only where needed.

## Step 3: Validate integration
- `go test ./...`
- `make check`

## Step 4: Finalize
- Resolve merge/conflicts if any.
- Summarize changes by ownership track.

## Notes
- Keep ownership boundaries to reduce merge conflicts.
- Prefer one integration pass at the end over frequent rebases.
