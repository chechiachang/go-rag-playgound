// Command rag-demo runs a minimal in-memory RAG example.
package main

import (
	"flag"
	"fmt"

	"github.com/chechiachang/go-rag-playgound/internal/rag"
)

func main() {
	var (
		input     string
		question  string
		chunkSize int
		topK      int
	)

	flag.StringVar(&input, "input", "", "source text to ingest")
	flag.StringVar(&question, "question", "What is this text about?", "query to retrieve context")
	flag.IntVar(&chunkSize, "chunk-size", 20, "words per chunk")
	flag.IntVar(&topK, "top-k", 3, "number of chunks to retrieve")
	flag.Parse()

	if input == "" {
		input = "Retrieval augmented generation uses retrieval to ground model outputs. " +
			"It can improve factuality by bringing external context into prompts. " +
			"A minimal prototype can chunk text and retrieve by token overlap."
	}

	chunks := rag.ChunkText(input, chunkSize)
	retrieved := rag.RetrieveTopK(chunks, question, topK)
	answer := rag.BuildAnswer(question, retrieved)

	fmt.Printf("Total chunks: %d\n", len(chunks))
	fmt.Println("Retrieved:")
	for _, ch := range retrieved {
		fmt.Printf("  [%d] %s\n", ch.ID, ch.Text)
	}
	fmt.Println("Answer:")
	fmt.Println(answer)
}
