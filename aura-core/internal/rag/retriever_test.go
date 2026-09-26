package rag

import (
	"testing"
	"unicode/utf8"

	"aurauii/aura-core/internal/models"
)

func TestTruncate_ASCII(t *testing.T) {
	shortStr := "Short string"
	if got := truncate(shortStr, 20); got != shortStr {
		t.Errorf("expected %q, got %q", shortStr, got)
	}

	longStr := "This is a longer string that should be truncated properly."
	got := truncate(longStr, 10)
	if got != "This is a ..." {
		t.Errorf("expected 'This is a ...', got %q", got)
	}
}

func TestTruncate_Unicode_Runes(t *testing.T) {
	// String with smart quotes and em-dash: "“Pedoman Akademik”—Fakultas Teknologi Industri"
	unicodeStr := "“Pedoman Akademik”—Fakultas Teknologi Industri UII"
	
	// Truncate at 18 runes
	truncated := truncate(unicodeStr, 18)

	// Verify that the resulting string is valid UTF-8 and does not have broken bytes
	if !utf8.ValidString(truncated) {
		t.Errorf("truncate produced invalid UTF-8 string: %q", truncated)
	}

	// Verify with emoji string (4-byte UTF-8)
	emojiStr := "🎓 Mahasiswa Informatika UII Angkatan 2023"
	truncEmoji := truncate(emojiStr, 5)
	if !utf8.ValidString(truncEmoji) {
		t.Errorf("truncate produced invalid UTF-8 with emoji: %q", truncEmoji)
	}
}

func TestExtractSources_Deduplication(t *testing.T) {
	candidates := []models.RetrievalCandidate{
		{
			ID:    "chunk_1",
			Text:  "Pasal 1 tentang SKS.",
			Score: 0.95,
			Metadata: map[string]interface{}{
				"title":     "Buku Pedoman FTI",
				"file_name": "pedoman_fti.pdf",
			},
		},
		{
			ID:    "chunk_2",
			Text:  "Pasal 2 tentang IPK.",
			Score: 0.88,
			Metadata: map[string]interface{}{
				"title":     "Buku Pedoman FTI",
				"file_name": "pedoman_fti.pdf",
			},
		},
		{
			ID:    "chunk_3",
			Text:  "Informasi beasiswa.",
			Score: 0.75,
			Metadata: map[string]interface{}{
				"title":     "Panduan Beasiswa",
				"file_name": "beasiswa.pdf",
			},
		},
	}

	sources := extractSources(candidates)

	// Should deduplicate "Buku Pedoman FTI" from 2 chunks into 1 source citation
	if len(sources) != 2 {
		t.Fatalf("expected 2 deduplicated sources, got %d", len(sources))
	}

	if sources[0].Title != "Buku Pedoman FTI" {
		t.Errorf("expected first source title 'Buku Pedoman FTI', got %s", sources[0].Title)
	}
	if sources[1].Title != "Panduan Beasiswa" {
		t.Errorf("expected second source title 'Panduan Beasiswa', got %s", sources[1].Title)
	}
}
