# go-rag-playgound

Go playground for retrieval-augmented generation (RAG) experiments.

## Quick Start

Install dependencies and run tests:

```sh
go mod tidy
go test ./...
```

## Run Demo

Run the minimal RAG CLI:

```sh
go run ./cmd/rag-demo \
  -input "RAG uses retrieval to ground generation and improve factuality." \
  -question "How does RAG help?"
```

Expected output shape:

```text
Total chunks: <n>
Retrieved:
  [<id>] <chunk text>
Answer:
Question: <question>
- [chunk <id>] <chunk text>
```

## Make Targets

A Makefile is provided with common commands:

```sh
make check    # format, vet, and test
make check-ci # format, vet, lint, and test
make coverage # run tests and generate coverage report
```

## Project Layout

- `cmd/rag-demo`: runnable CLI demo.
- `internal/rag`: chunking, retrieval, and answer stub logic.
- `internal/rag/*_test.go`: unit tests for behavior.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
