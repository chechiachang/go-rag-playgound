# Worker 1: RAG Implementation

You are Worker 1 in `/Users/chechia/workspace/c/go-rag-playgound`.

## Ownership
- `cmd/rag-demo/**`
- `internal/rag/**`

## Goal
- Create a minimal runnable CLI flow:
  - ingest text,
  - chunk text (naive fixed-size or sentence split),
  - in-memory retrieval (top-k by simple scoring),
  - answer stub with retrieved context.

## Constraints
- Keep implementation small and idiomatic Go.
- Do not modify unrelated files.
- You are not alone in the codebase; do not revert others' edits.

## Deliverable
- Files changed.
- Run command.
- Brief behavior summary.
