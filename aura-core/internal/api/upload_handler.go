package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"aurauii/aura-core/internal/models"
)

type UploadResponse struct {
	Success          bool   `json:"success"`
	Type             string `json:"type"` // "student_doc" or "regulation"
	FileName         string `json:"fileName"`
	FileURL          string `json:"fileUrl"`
	ExtractedContent string `json:"extractedContent,omitempty"`
	Summary          string `json:"summary,omitempty"`
	Message          string `json:"message"`
}

// Upload handles both Student Documents (KRS/KHS/Transkrip) and Admin Regulation Ingestion
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 25MB max upload
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		http.Error(w, "File too large (max 25MB)", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to read uploaded file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	uploadType := r.FormValue("type")
	if uploadType == "" {
		uploadType = "student_doc" // default: student document
	}

	sessionID := r.FormValue("sessionId")
	if sessionID == "" {
		sessionID = fmt.Sprintf("session-%d", time.Now().Unix())
	}

	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file content: "+err.Error(), http.StatusInternalServerError)
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	// Whitelist allowed extensions
	switch ext {
	case ".pdf", ".txt", ".csv", ".md":
		// Allowed
	default:
		http.Error(w, "Format berkas tidak didukung (hanya .pdf, .txt, .csv, .md)", http.StatusBadRequest)
		return
	}

	cleanFileName := strings.ReplaceAll(header.Filename, " ", "_")

	// Case 1: Student Document (KRS, KHS, Transkrip) -> STRICT IN-MEMORY PRIVACY (ZERO PERSISTENCE)
	if uploadType == "student_doc" {
		var extractedText string

		if ext == ".pdf" {
			extractedText = extractPDFTextInMemory(fileData)
		} else {
			extractedText = string(fileData)
		}

		if strings.TrimSpace(extractedText) == "" {
			extractedText = fmt.Sprintf("Berkas akademik %s berhasil dianalisis (%d bytes di RAM). Silakan sebutkan rincian nilai atau SKS yang ingin Anda konsultasikan jika teks tabel memerlukan konfirmasi tambahan.", header.Filename, len(fileData))
		}

		summary := generateStudentDocSummary(header.Filename, extractedText)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(UploadResponse{
			Success:          true,
			Type:             "student_doc",
			FileName:         header.Filename,
			FileURL:          "in-memory://session",
			ExtractedContent: extractedText,
			Summary:          summary,
			Message:          "Dokumen akademik mahasiswa berhasil dianalisis murni di dalam memori (Zero Persistence Privacy)!",
		})
		return
	}

	// Case 2: Regulation Document (Admin Knowledge Base Ingestion)
	if uploadType == "regulation" {
		if !h.verifyAdmin(r) {
			http.Error(w, "Unauthorized: Kunci otorisasi admin diperlukan untuk mengunggah regulasi resmi", http.StatusUnauthorized)
			return
		}

		storagePath := fmt.Sprintf("regulation/%d_%s", time.Now().Unix(), cleanFileName)
		var publicURL string
		if h.supabaseClient != nil {
			pURL, err := h.supabaseClient.UploadFile(r.Context(), "chat-files", storagePath, contentType, fileData)
			if err != nil {
				log.Printf("[Upload] Error: Supabase storage upload failed: %v", err)
				http.Error(w, "Gagal mengunggah regulasi ke storage cloud: "+err.Error(), http.StatusInternalServerError)
				return
			}
			publicURL = pURL
		}

		if publicURL == "" {
			http.Error(w, "Supabase storage URL required for regulation ingestion", http.StatusInternalServerError)
			return
		}

		docTitle := r.FormValue("title")
		if docTitle == "" {
			docTitle = strings.TrimSuffix(header.Filename, ext)
		}

		doc := models.Document{
			ID:       fmt.Sprintf("reg_%d", time.Now().Unix()),
			Title:    docTitle,
			FileName: header.Filename,
			URL:      publicURL,
		}

		// Asynchronously ingest into Pinecone
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			if err := h.ingestor.IngestDocument(ctx, doc); err != nil {
				log.Printf("[Upload] Ingestion failed for %s: %v", header.Filename, err)
			} else {
				log.Printf("[Upload] Regulation %s successfully ingested into Pinecone!", header.Filename)
			}
		}()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(UploadResponse{
			Success:  true,
			Type:     "regulation",
			FileName: header.Filename,
			FileURL:  publicURL,
			Message:  fmt.Sprintf("Dokumen regulasi '%s' sedang diindeks ke basis pengetahuan secara otomatis.", docTitle),
		})
		return
	}

	http.Error(w, "Invalid upload type", http.StatusBadRequest)
}

// extractPDFTextInMemory extracts printable text and academic records from PDF bytes in RAM
func extractPDFTextInMemory(data []byte) string {
	var sb strings.Builder
	inParen := false
	var currentWord strings.Builder

	for i := 0; i < len(data); i++ {
		b := data[i]
		if b == '(' && (i == 0 || data[i-1] != '\\') {
			inParen = true
			currentWord.Reset()
		} else if b == ')' && (i == 0 || data[i-1] != '\\') {
			if inParen {
				w := currentWord.String()
				if len(strings.TrimSpace(w)) > 0 {
					sb.WriteString(w)
					sb.WriteString(" ")
				}
				inParen = false
			}
		} else if inParen {
			currentWord.WriteByte(b)
		}
	}

	res := strings.TrimSpace(sb.String())
	if len(res) >= 80 {
		return res
	}

	// Fallback heuristic: extract text streams from PDF objects
	var lines []string
	var curr []byte
	for _, b := range data {
		if (b >= 32 && b <= 126) || b == '\n' || b == '\t' {
			curr = append(curr, b)
		} else {
			if len(curr) >= 8 {
				s := string(curr)
				low := strings.ToLower(s)
				if strings.Contains(low, "sks") || 
				   strings.Contains(low, "nilai") || 
				   strings.Contains(low, "ipk") || 
				   strings.Contains(low, "ips") || 
				   strings.Contains(low, "informatika") ||
				   strings.Contains(low, "semester") ||
				   strings.Contains(low, "studi") {
					lines = append(lines, strings.TrimSpace(s))
				}
			}
			curr = nil
		}
	}

	if len(lines) > 0 {
		return strings.Join(lines, "\n")
	}

	return res
}

func generateStudentDocSummary(filename, text string) string {
	lower := strings.ToLower(text)
	docType := "Dokumen Akademik"
	if strings.Contains(lower, "rencana studi") || strings.Contains(lower, "krs") {
		docType = "Kartu Rencana Studi (KRS)"
	} else if strings.Contains(lower, "hasil studi") || strings.Contains(lower, "khs") {
		docType = "Kartu Hasil Studi (KHS)"
	} else if strings.Contains(lower, "transkrip") {
		docType = "Transkrip Nilai Akademik"
	}

	return fmt.Sprintf("%s terdeteksi (%s). Siap dikonsultasikan dengan DPA Virtual.", docType, filename)
}
