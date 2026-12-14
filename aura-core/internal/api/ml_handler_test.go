package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMLEndpoints(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "secret-admin")
	router := NewRouter(h, "../../web")

	// 1. Test POST /api/ml/classify (Multinomial Naive Bayes)
	classifyBody := `{"query":"Berapa persen maksimal similarity Turnitin untuk sidang skripsi FTI UII?"}`
	req := httptest.NewRequest(http.MethodPost, "/api/ml/classify", bytes.NewBufferString(classifyBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/ml/classify, got %d: %s", rr.Code, rr.Body.String())
	}
	var clfResp struct {
		ClusterID  int     `json:"cluster_id"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &clfResp); err != nil {
		t.Fatalf("invalid classify json: %v", err)
	}
	if clfResp.ClusterID != 4 {
		t.Fatalf("expected cluster 4 (Turnitin), got %d", clfResp.ClusterID)
	}

	// 2. Test POST /api/ml/predict (KNN + Linear Regression)
	predictBody := `{"semester":6,"sks_lulus":116,"ipk":3.55,"ips_terakhir":3.60,"jumlah_nilai_d":0,"jumlah_nilai_e":0,"lulus_metopen":true}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/ml/predict", bytes.NewBufferString(predictBody))
	req2.Header.Set("Content-Type", "application/json")
	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/ml/predict, got %d: %s", rr2.Code, rr2.Body.String())
	}
	var predResp struct {
		RiskClass          int  `json:"risk_class"`
		MaxSKSNextSemester int  `json:"max_sks_next_semester"`
		EligibleSempro     bool `json:"eligible_sempro"`
	}
	if err := json.Unmarshal(rr2.Body.Bytes(), &predResp); err != nil {
		t.Fatalf("invalid predict json: %v", err)
	}
	if predResp.RiskClass != 0 || predResp.MaxSKSNextSemester != 24 || !predResp.EligibleSempro {
		t.Fatalf("unexpected prediction response: %+v", predResp)
	}

	// 3. Test GET /api/ml/metrics
	req3 := httptest.NewRequest(http.MethodGet, "/api/ml/metrics", nil)
	rr3 := httptest.NewRecorder()
	router.ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/ml/metrics, got %d", rr3.Code)
	}
}
