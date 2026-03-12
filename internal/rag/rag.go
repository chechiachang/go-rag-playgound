// Package rag provides minimal chunking and retrieval helpers for demos.
package rag

import (
	"fmt"
	"sort"
	"strings"
)

// Chunk is a minimal retrievable text unit.
type Chunk struct {
	ID   int
	Text string
}

// ChunkText splits input into fixed-size word chunks.
func ChunkText(input string, chunkSize int) []Chunk {
	if chunkSize <= 0 {
		chunkSize = 40
	}

	words := strings.Fields(input)
	if len(words) == 0 {
		return nil
	}

	out := make([]Chunk, 0, (len(words)+chunkSize-1)/chunkSize)
	for i, id := 0, 1; i < len(words); i, id = i+chunkSize, id+1 {
		end := i + chunkSize
		if end > len(words) {
			end = len(words)
		}
		out = append(out, Chunk{
			ID:   id,
			Text: strings.Join(words[i:end], " "),
		})
	}
	return out
}

// RetrieveTopK returns top-k chunks by token overlap with the query.
func RetrieveTopK(chunks []Chunk, query string, k int) []Chunk {
	if k <= 0 || len(chunks) == 0 {
		return nil
	}

	terms := tokenSet(query)
	if len(terms) == 0 {
		return nil
	}

	type scored struct {
		chunk Chunk
		score int
	}
	scoredChunks := make([]scored, 0, len(chunks))
	for _, ch := range chunks {
		score := overlapScore(ch.Text, terms)
		if score == 0 {
			continue
		}
		scoredChunks = append(scoredChunks, scored{chunk: ch, score: score})
	}

	sort.Slice(scoredChunks, func(i, j int) bool {
		if scoredChunks[i].score == scoredChunks[j].score {
			return scoredChunks[i].chunk.ID < scoredChunks[j].chunk.ID
		}
		return scoredChunks[i].score > scoredChunks[j].score
	})
	if len(scoredChunks) == 0 {
		return nil
	}

	if k > len(scoredChunks) {
		k = len(scoredChunks)
	}
	out := make([]Chunk, 0, k)
	for _, item := range scoredChunks[:k] {
		out = append(out, item.chunk)
	}
	return out
}

// BuildAnswer is a simple answer stub that echoes retrieved contexts.
func BuildAnswer(question string, contexts []Chunk) string {
	if len(contexts) == 0 {
		return "No relevant context found."
	}

	lines := make([]string, 0, len(contexts)+1)
	lines = append(lines, fmt.Sprintf("Question: %s", question))
	for _, c := range contexts {
		lines = append(lines, fmt.Sprintf("- [chunk %d] %s", c.ID, c.Text))
	}
	return strings.Join(lines, "\n")
}

func overlapScore(text string, terms map[string]struct{}) int {
	score := 0
	for tok := range tokenSet(text) {
		if _, ok := terms[tok]; ok {
			score++
		}
	}
	return score
}

func tokenSet(s string) map[string]struct{} {
	toks := strings.Fields(strings.ToLower(s))
	set := make(map[string]struct{}, len(toks))
	for _, tok := range toks {
		set[strings.Trim(tok, ".,!?;:()[]{}\"'")] = struct{}{}
	}
	delete(set, "")
	return set
}
