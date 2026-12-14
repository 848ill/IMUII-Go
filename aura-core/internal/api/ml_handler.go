package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"aurauii/aura-core/internal/ml"
)

// MLClassify classifies an academic query into one of 5 UII regulation clusters using Multinomial Naive Bayes.
func (h *Handler) MLClassify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.mlService == nil {
		http.Error(w, "ML service unavailable", http.StatusServiceUnavailable)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		http.Error(w, "Query is required", http.StatusBadRequest)
		return
	}

	result := h.mlService.ClassifyTopic(req.Query)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

// MLPredict predicts study risk (KNN) and graduation semester (Linear Regression) from student academic features.
func (h *Handler) MLPredict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.mlService == nil {
		http.Error(w, "ML service unavailable", http.StatusServiceUnavailable)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var profile ml.AcademicProfile
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		http.Error(w, "Invalid JSON payload: "+err.Error(), http.StatusBadRequest)
		return
	}

	if profile.Semester < 1 || profile.Semester > 14 {
		http.Error(w, "Semester harus berada di antara 1 sampai 14", http.StatusBadRequest)
		return
	}
	if profile.SKSLulus < 0 || profile.SKSLulus > 200 {
		http.Error(w, "SKS lulus tidak valid (0-200)", http.StatusBadRequest)
		return
	}

	result := h.mlService.PredictAcademic(profile)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

// MLMetrics returns 5-fold cross-validation metrics for Naive Bayes, KNN, and Multiple Linear Regression.
func (h *Handler) MLMetrics(w http.ResponseWriter, r *http.Request) {
	if h.mlService == nil {
		http.Error(w, "ML service unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(h.mlService.GetMetrics())
}
