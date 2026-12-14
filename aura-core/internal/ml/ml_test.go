package ml

import (
	"testing"
)

func TestNaiveBayesClassifierAndCV(t *testing.T) {
	corpus, err := LoadEmbeddedTopicCorpus()
	if err != nil {
		t.Fatalf("failed to load embedded corpus: %v", err)
	}
	if len(corpus) < 60 {
		t.Fatalf("expected >= 60 labeled scenarios, got %d", len(corpus))
	}

	metrics := EvaluateNaiveBayesCV(corpus, 5)
	t.Logf("Naive Bayes 5-fold CV: Acc=%.4f, MacroP=%.4f, MacroR=%.4f, MacroF1=%.4f, Vocab=%d",
		metrics.Accuracy, metrics.MacroPrecision, metrics.MacroRecall, metrics.MacroF1, metrics.VocabSize)

	if metrics.Accuracy < 0.75 {
		t.Fatalf("expected Naive Bayes CV accuracy >= 0.75, got %.4f", metrics.Accuracy)
	}

	nb := NewNaiveBayesClassifier(1.0)
	nb.Fit(corpus)

	tests := []struct {
		query           string
		expectedCluster int
	}{
		{"Berapa minimal SKS untuk daftar seminar proposal skripsi?", 1},
		{"IPS semester lalu 3.20, maksimal ambil berapa SKS?", 2},
		{"Berapa lama masa berlaku SK dosen pembimbing skripsi?", 3},
		{"Batas maksimal persentase similarity Turnitin skripsi berapa persen?", 4},
		{"Syarat kelulusan yudisium sarjana berapa total SKS dan nilai D?", 5},
	}

	for _, tc := range tests {
		pred := nb.Predict(tc.query)
		if pred.ClusterID != tc.expectedCluster {
			t.Errorf("query %q: expected cluster %d, got %d (%s, conf=%.2f)",
				tc.query, tc.expectedCluster, pred.ClusterID, pred.ClusterName, pred.Confidence)
		}
	}
}

func TestAcademicPredictorKNNAndLinearRegression(t *testing.T) {
	data := GenerateAcademicDataset()
	if len(data) != 180 {
		t.Fatalf("expected 180 academic records, got %d", len(data))
	}

	metrics := EvaluateAcademicCV(data, 5, 5)
	t.Logf("KNN 5-fold CV: Acc=%.4f, MacroF1=%.4f | LinReg: RMSE=%.4f, MAE=%.4f, R2=%.4f",
		metrics.KNNAccuracy, metrics.KNNMacroF1, metrics.RegressionRMSE, metrics.RegressionMAE, metrics.RegressionR2)

	if metrics.KNNAccuracy < 0.85 {
		t.Fatalf("expected KNN CV accuracy >= 0.85, got %.4f", metrics.KNNAccuracy)
	}
	if metrics.RegressionR2 < 0.80 {
		t.Fatalf("expected Linear Regression R2 >= 0.80, got %.4f", metrics.RegressionR2)
	}

	ap := NewAcademicPredictor(5)
	ap.Fit(data)

	// On-track student -> Risk 0, Eligible Sempro
	safePred := ap.Predict(AcademicProfile{
		Semester:     6,
		SKSLulus:     118,
		IPK:          3.65,
		IPSTerakhir:  3.70,
		JumlahNilaiD: 0,
		JumlahNilaiE: 0,
		LulusMetopen: true,
	})
	if safePred.RiskClass != 0 {
		t.Errorf("expected RiskClass 0 for strong student, got %d (%s)", safePred.RiskClass, safePred.RiskLabel)
	}
	if !safePred.EligibleSempro {
		t.Errorf("expected EligibleSempro true, got blockers: %v", safePred.SemproBlockers)
	}
	if safePred.MaxSKSNextSemester != 24 {
		t.Errorf("expected 24 max SKS, got %d", safePred.MaxSKSNextSemester)
	}

	// High-risk student -> Risk 2, Not Eligible
	riskPred := ap.Predict(AcademicProfile{
		Semester:     8,
		SKSLulus:     72,
		IPK:          1.78,
		IPSTerakhir:  1.65,
		JumlahNilaiD: 5,
		JumlahNilaiE: 3,
		LulusMetopen: false,
	})
	if riskPred.RiskClass != 2 {
		t.Errorf("expected RiskClass 2 for high-risk student, got %d (%s)", riskPred.RiskClass, riskPred.RiskLabel)
	}
	if riskPred.EligibleSempro {
		t.Errorf("expected EligibleSempro false for high-risk student")
	}
}
