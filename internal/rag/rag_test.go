package rag

import (
	"reflect"
	"testing"
)

func TestChunkText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		chunkSize int
		want      []Chunk
	}{
		{
			name:      "empty input",
			input:     "",
			chunkSize: 2,
			want:      nil,
		},
		{
			name:      "splits by chunk size",
			input:     "a b c d e",
			chunkSize: 2,
			want: []Chunk{
				{ID: 1, Text: "a b"},
				{ID: 2, Text: "c d"},
				{ID: 3, Text: "e"},
			},
		},
		{
			name:      "uses default chunk size when invalid",
			input:     "a b c",
			chunkSize: 0,
			want: []Chunk{
				{ID: 1, Text: "a b c"},
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ChunkText(tc.input, tc.chunkSize)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ChunkText() mismatch\nwant: %#v\ngot:  %#v", tc.want, got)
			}
		})
	}
}

func TestRetrieveTopK(t *testing.T) {
	t.Parallel()

	chunks := []Chunk{
		{ID: 1, Text: "go rag retrieval"},
		{ID: 2, Text: "retrieval grounding context"},
		{ID: 3, Text: "unrelated sentence"},
	}

	tests := []struct {
		name   string
		query  string
		k      int
		wantID []int
	}{
		{
			name:   "orders by overlap score",
			query:  "retrieval context",
			k:      2,
			wantID: []int{2, 1},
		},
		{
			name:   "empty query returns nothing",
			query:  "",
			k:      2,
			wantID: nil,
		},
		{
			name:   "non-positive k returns nothing",
			query:  "retrieval",
			k:      0,
			wantID: nil,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := RetrieveTopK(chunks, tc.query, tc.k)
			var gotIDs []int
			for _, ch := range got {
				gotIDs = append(gotIDs, ch.ID)
			}
			if !reflect.DeepEqual(gotIDs, tc.wantID) {
				t.Fatalf("RetrieveTopK() ids mismatch\nwant: %#v\ngot:  %#v", tc.wantID, gotIDs)
			}
		})
	}
}

func TestBuildAnswer(t *testing.T) {
	t.Parallel()

	if got := BuildAnswer("q", nil); got != "No relevant context found." {
		t.Fatalf("unexpected empty-context answer: %q", got)
	}
}
