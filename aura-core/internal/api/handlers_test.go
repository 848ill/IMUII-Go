package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "test-admin-key")
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()

	h.Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode health response: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("expected status 'ok', got %v", body["status"])
	}
}

func TestVerifyAdmin_Success(t *testing.T) {
	adminSecret := "super-secure-key-12345"
	h := NewHandler(nil, nil, nil, nil, adminSecret)

	// Via X-Admin-Key header
	req1 := httptest.NewRequest(http.MethodPost, "/api/ingest", nil)
	req1.Header.Set("X-Admin-Key", adminSecret)
	if !h.verifyAdmin(req1) {
		t.Error("expected verifyAdmin to return true with valid X-Admin-Key")
	}

	// Via Authorization: Bearer
	req2 := httptest.NewRequest(http.MethodPost, "/api/ingest", nil)
	req2.Header.Set("Authorization", "Bearer "+adminSecret)
	if !h.verifyAdmin(req2) {
		t.Error("expected verifyAdmin to return true with valid Bearer token")
	}
}

func TestVerifyAdmin_Fail_Closed(t *testing.T) {
	// When adminKey is empty string, all requests MUST be rejected (Fail-Closed)
	hEmpty := NewHandler(nil, nil, nil, nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/ingest", nil)
	req.Header.Set("X-Admin-Key", "")
	if hEmpty.verifyAdmin(req) {
		t.Error("CRITICAL: verifyAdmin must return false when adminKey is unconfigured (fail-closed)")
	}

	// When wrong key is provided
	hConfigured := NewHandler(nil, nil, nil, nil, "valid-secret")
	reqWrong := httptest.NewRequest(http.MethodPost, "/api/ingest", nil)
	reqWrong.Header.Set("X-Admin-Key", "wrong-password")
	if hConfigured.verifyAdmin(reqWrong) {
		t.Error("expected verifyAdmin to return false with wrong key")
	}
}

func TestChat_Validation(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "test-admin")

	// GET method not allowed
	reqGet := httptest.NewRequest(http.MethodGet, "/api/chat", nil)
	recGet := httptest.NewRecorder()
	h.Chat(recGet, reqGet)
	if recGet.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 MethodNotAllowed, got %d", recGet.Code)
	}

	// Empty query returns Bad Request
	reqEmpty := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(`{"query":""}`))
	reqEmpty.Header.Set("Content-Type", "application/json")
	recEmpty := httptest.NewRecorder()
	h.Chat(recEmpty, reqEmpty)
	if recEmpty.Code != http.StatusBadRequest {
		t.Errorf("expected 400 BadRequest for empty query, got %d", recEmpty.Code)
	}
}

func TestUpload_InvalidExtension(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "test-admin")

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "malicious_script.exe")
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	_, _ = part.Write([]byte("malicious binary content"))
	_ = writer.WriteField("type", "student_doc")
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	h.Upload(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 BadRequest for unallowed .exe extension, got %d", rec.Code)
	}
}

func TestUpload_StudentDoc_InMemory(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "test-admin")

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "khs_semester_6.txt")
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	khsContent := "Kartu Hasil Studi (KHS)\nNama: Mahasiswa UII\nTotal SKS: 114\nIPK: 3.25\nNilai: A"
	_, _ = io.WriteString(part, khsContent)
	_ = writer.WriteField("type", "student_doc")
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	h.Upload(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for student_doc upload, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp UploadResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode upload response: %v", err)
	}

	if !resp.Success {
		t.Error("expected success=true")
	}
	if resp.FileURL != "in-memory://session" {
		t.Errorf("expected in-memory URL 'in-memory://session', got %s", resp.FileURL)
	}
	if !strings.Contains(resp.ExtractedContent, "Total SKS: 114") {
		t.Errorf("expected extracted content to contain SKS info, got: %s", resp.ExtractedContent)
	}
}

func TestUpload_Regulation_Unauthorized(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "correct-admin-key")

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "pedoman_2026.pdf")
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	_, _ = io.WriteString(part, "%PDF-1.4 mock pdf content")
	_ = writer.WriteField("type", "regulation")
	_ = writer.Close()

	// Request without admin key
	req := httptest.NewRequest(http.MethodPost, "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	h.Upload(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized for regulation upload without admin key, got %d", rec.Code)
	}
}
