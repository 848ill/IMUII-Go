package ml

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// AcademicProfile represents student academic input features for ML prediction.
type AcademicProfile struct {
	Semester     int     `json:"semester"`
	SKSLulus     int     `json:"sks_lulus"`
	IPK          float64 `json:"ipk"`
	IPSTerakhir  float64 `json:"ips_terakhir"`
	JumlahNilaiD int     `json:"jumlah_nilai_d"`
	JumlahNilaiE int     `json:"jumlah_nilai_e"`
	LulusMetopen bool    `json:"lulus_metopen"`
}

// AcademicTrainingRecord is one labeled student profile in the training set.
type AcademicTrainingRecord struct {
	Profile              AcademicProfile
	RiskClass            int     // 0: Lulus Tepat Waktu, 1: Perlu Pendampingan DPA, 2: Berisiko Evaluasi / DO
	ExpectedGradSemester float64 // Target variable for Multiple Linear Regression
}

// NeighborInfo describes one of the K nearest training profiles used in KNN.
type NeighborInfo struct {
	Semester     int     `json:"semester"`
	SKSLulus     int     `json:"sks_lulus"`
	IPK          float64 `json:"ipk"`
	RiskLabel    string  `json:"risk_label"`
	GradSemester float64 `json:"grad_semester"`
	Distance     float64 `json:"distance"`
}

// AcademicPrediction is the combined KNN + Linear Regression + UII Regulatory response.
type AcademicPrediction struct {
	Input                   AcademicProfile    `json:"input"`
	RiskClass               int                `json:"risk_class"`
	RiskLabel               string             `json:"risk_label"`
	Confidence              float64            `json:"confidence"`
	ClassProbabilities      map[string]float64 `json:"class_probabilities"`
	PredictedGradSemester   float64            `json:"predicted_grad_semester"`
	EstimatedRemainingSem   float64            `json:"estimated_remaining_semesters"`
	MaxSKSNextSemester      int                `json:"max_sks_next_semester"`
	EligibleSempro          bool               `json:"eligible_sempro"`
	SemproBlockers          []string           `json:"sempro_blockers"`
	Recommendations         []string           `json:"recommendations"`
	NearestNeighbors        []NeighborInfo     `json:"nearest_neighbors"`
	ClassificationAlgorithm string             `json:"classification_algorithm"`
	RegressionAlgorithm     string             `json:"regression_algorithm"`
}

// AcademicModelMetrics summarizes cross-validation performance of KNN and Linear Regression.
type AcademicModelMetrics struct {
	DatasetSize         int     `json:"dataset_size"`
	Folds               int     `json:"folds"`
	KNNAlgorithm        string  `json:"knn_algorithm"`
	KNNAccuracy         float64 `json:"knn_accuracy"`
	KNNMacroF1          float64 `json:"knn_macro_f1"`
	RegressionAlgorithm string  `json:"regression_algorithm"`
	RegressionRMSE      float64 `json:"regression_rmse"`
	RegressionMAE       float64 `json:"regression_mae"`
	RegressionR2        float64 `json:"regression_r2"`
}

var riskLabels = map[int]string{
	0: "Lulus Tepat Waktu (Aman)",
	1: "Perlu Pendampingan DPA (Waspada)",
	2: "Berisiko Evaluasi / DO (Kritis)",
}

const numAcademicFeatures = 7

func profileToFeatures(p AcademicProfile) [numAcademicFeatures]float64 {
	metopen := 0.0
	if p.LulusMetopen {
		metopen = 1.0
	}
	return [numAcademicFeatures]float64{
		float64(p.Semester),
		float64(p.SKSLulus),
		p.IPK,
		p.IPSTerakhir,
		float64(p.JumlahNilaiD),
		float64(p.JumlahNilaiE),
		metopen,
	}
}

// AcademicPredictor combines Standardized K-Nearest Neighbors (KNN) and OLS Multiple Linear Regression.
type AcademicPredictor struct {
	k       int
	records []AcademicTrainingRecord
	means   [numAcademicFeatures]float64
	stds    [numAcademicFeatures]float64
	normX   [][numAcademicFeatures]float64
	// Linear Regression coefficients: y = bias + sum(w_i * z_i)
	regWeights []float64 // index 0 is intercept, 1..7 are weights for standardized features
}

// NewAcademicPredictor builds and trains KNN (k=5) + Multiple Linear Regression on the domain corpus.
func NewAcademicPredictor(k int) *AcademicPredictor {
	if k < 1 {
		k = 5
	}
	return &AcademicPredictor{k: k}
}

// GenerateAcademicDataset builds a deterministic 180-sample dataset grounded in UII FTI academic regulations.
func GenerateAcademicDataset() []AcademicTrainingRecord {
	rng := rand.New(rand.NewSource(23523270)) // Deterministic seed (NIM)
	records := make([]AcademicTrainingRecord, 0, 180)

	// Class 0: Lulus Tepat Waktu (60 profiles) - on-track SKS pace (>= 18 SKS/sem), IPK >= 2.85, 0 nilai E
	for i := 0; i < 60; i++ {
		sem := 2 + rng.Intn(7) // Sem 2..8
		pace := 18.5 + rng.Float64()*4.0
		sks := int(math.Min(144, math.Round(float64(sem)*pace)))
		ipk := clamp(2.85+rng.Float64()*1.10, 2.85, 4.00)
		ips := clamp(ipk+(rng.Float64()-0.45)*0.40, 2.60, 4.00)
		nilaiD := rng.Intn(2) // 0..1
		nilaiE := 0
		metopen := sem >= 6
		if sem == 5 && rng.Float64() > 0.5 {
			metopen = true
		}

		remSKS := math.Max(0, 144.0-float64(sks))
		sksPerSem := 21.0
		if ips < 3.0 {
			sksPerSem = 18.5
		}
		gradSem := math.Max(7.5, float64(sem)+remSKS/sksPerSem)
		if !metopen && sem >= 7 {
			gradSem += 0.5
		}
		gradSem = clamp(gradSem+(rng.Float64()-0.5)*0.35, 7.0, 9.0)

		records = append(records, AcademicTrainingRecord{
			Profile: AcademicProfile{
				Semester:     sem,
				SKSLulus:     sks,
				IPK:          round2(ipk),
				IPSTerakhir:  round2(ips),
				JumlahNilaiD: nilaiD,
				JumlahNilaiE: nilaiE,
				LulusMetopen: metopen,
			},
			RiskClass:            0,
			ExpectedGradSemester: round2(gradSem),
		})
	}

	// Class 1: Perlu Pendampingan DPA (60 profiles) - slightly behind SKS pace, IPK 2.15..2.85, or 1 nilai E / several D
	for i := 0; i < 60; i++ {
		sem := 3 + rng.Intn(8) // Sem 3..10
		pace := 13.5 + rng.Float64()*4.0
		sks := int(math.Min(138, math.Round(float64(sem)*pace)))
		ipk := clamp(2.15+rng.Float64()*0.72, 2.10, 2.90)
		ips := clamp(ipk+(rng.Float64()-0.5)*0.55, 1.85, 3.15)
		nilaiD := 1 + rng.Intn(4) // 1..4
		nilaiE := 0
		if rng.Float64() < 0.45 {
			nilaiE = 1
		}
		metopen := sem >= 7 && rng.Float64() > 0.35

		remSKS := math.Max(6, 144.0-float64(sks)+float64(nilaiE)*3.0)
		sksPerSem := 17.0
		if ips < 2.25 {
			sksPerSem = 14.5
		}
		gradSem := float64(sem) + remSKS/sksPerSem + float64(nilaiE)*0.4
		if !metopen {
			gradSem += 0.5
		}
		gradSem = clamp(gradSem+(rng.Float64()-0.5)*0.45, 9.0, 12.2)

		records = append(records, AcademicTrainingRecord{
			Profile: AcademicProfile{
				Semester:     sem,
				SKSLulus:     sks,
				IPK:          round2(ipk),
				IPSTerakhir:  round2(ips),
				JumlahNilaiD: nilaiD,
				JumlahNilaiE: nilaiE,
				LulusMetopen: metopen,
			},
			RiskClass:            1,
			ExpectedGradSemester: round2(gradSem),
		})
	}

	// Class 2: Berisiko Evaluasi / DO (60 profiles) - fails UII eval thresholds (Sem>=4 <48 SKS, Sem>=8 <96 SKS, IPK<2.0, >=2 nilai E)
	for i := 0; i < 60; i++ {
		sem := 4 + rng.Intn(9) // Sem 4..12
		pace := 7.5 + rng.Float64()*4.2
		sks := int(math.Min(115, math.Round(float64(sem)*pace)))
		ipk := clamp(1.25+rng.Float64()*0.85, 1.15, 2.15)
		ips := clamp(ipk+(rng.Float64()-0.55)*0.55, 1.00, 2.20)
		nilaiD := 3 + rng.Intn(6) // 3..8
		nilaiE := 1 + rng.Intn(4) // 1..4
		metopen := sem >= 9 && rng.Float64() > 0.65

		remSKS := math.Max(18, 144.0-float64(sks)+float64(nilaiE)*3.0)
		sksPerSem := 13.0
		if ips < 1.75 {
			sksPerSem = 11.0
		}
		gradSem := float64(sem) + remSKS/sksPerSem + float64(nilaiE)*0.35
		gradSem = clamp(gradSem+(rng.Float64()-0.5)*0.5, 11.5, 15.0)

		records = append(records, AcademicTrainingRecord{
			Profile: AcademicProfile{
				Semester:     sem,
				SKSLulus:     sks,
				IPK:          round2(ipk),
				IPSTerakhir:  round2(ips),
				JumlahNilaiD: nilaiD,
				JumlahNilaiE: nilaiE,
				LulusMetopen: metopen,
			},
			RiskClass:            2,
			ExpectedGradSemester: round2(gradSem),
		})
	}

	return records
}

// Fit standardizes features, stores KNN reference points, and solves OLS Multiple Linear Regression.
func (ap *AcademicPredictor) Fit(records []AcademicTrainingRecord) {
	ap.records = records
	n := len(records)
	if n == 0 {
		return
	}

	raw := make([][numAcademicFeatures]float64, n)
	for i, rec := range records {
		raw[i] = profileToFeatures(rec.Profile)
	}

	// Compute mean & std per feature for Z-score standardization
	for j := 0; j < numAcademicFeatures; j++ {
		sum := 0.0
		for i := 0; i < n; i++ {
			sum += raw[i][j]
		}
		mean := sum / float64(n)
		ap.means[j] = mean

		sq := 0.0
		for i := 0; i < n; i++ {
			d := raw[i][j] - mean
			sq += d * d
		}
		std := math.Sqrt(sq / float64(n))
		if std < 1e-9 {
			std = 1.0
		}
		ap.stds[j] = std
	}

	ap.normX = make([][numAcademicFeatures]float64, n)
	for i := 0; i < n; i++ {
		for j := 0; j < numAcademicFeatures; j++ {
			ap.normX[i][j] = (raw[i][j] - ap.means[j]) / ap.stds[j]
		}
	}

	// Solve Ridge-stabilized OLS Normal Equation: (X^T X + lambda*I) w = X^T y
	p := numAcademicFeatures + 1 // bias + 7 features
	xtx := make([][]float64, p)
	for i := range xtx {
		xtx[i] = make([]float64, p)
	}
	xty := make([]float64, p)

	for i := 0; i < n; i++ {
		row := make([]float64, p)
		row[0] = 1.0
		for j := 0; j < numAcademicFeatures; j++ {
			row[j+1] = ap.normX[i][j]
		}
		y := records[i].ExpectedGradSemester
		for a := 0; a < p; a++ {
			xty[a] += row[a] * y
			for b := 0; b < p; b++ {
				xtx[a][b] += row[a] * row[b]
			}
		}
	}

	// Small L2 ridge term on weights (not bias) for numerical stability
	for a := 1; a < p; a++ {
		xtx[a][a] += 1e-4
	}

	ap.regWeights = solveLinearSystem(xtx, xty)
}

func (ap *AcademicPredictor) standardize(p AcademicProfile) [numAcademicFeatures]float64 {
	raw := profileToFeatures(p)
	var z [numAcademicFeatures]float64
	for j := 0; j < numAcademicFeatures; j++ {
		z[j] = (raw[j] - ap.means[j]) / ap.stds[j]
	}
	return z
}

func (ap *AcademicPredictor) predictRaw(p AcademicProfile) (riskClass int, probs map[int]float64, gradSem float64, neighbors []NeighborInfo) {
	z := ap.standardize(p)

	type distItem struct {
		idx  int
		dist float64
	}
	dists := make([]distItem, len(ap.records))
	for i := range ap.records {
		sumSq := 0.0
		for j := 0; j < numAcademicFeatures; j++ {
			d := z[j] - ap.normX[i][j]
			sumSq += d * d
		}
		dists[i] = distItem{idx: i, dist: math.Sqrt(sumSq)}
	}

	sort.Slice(dists, func(i, j int) bool {
		return dists[i].dist < dists[j].dist
	})

	k := ap.k
	if k > len(dists) {
		k = len(dists)
	}

	// Distance-weighted KNN voting
	votes := map[int]float64{0: 0, 1: 0, 2: 0}
	totalWeight := 0.0
	neighbors = make([]NeighborInfo, 0, k)

	for i := 0; i < k; i++ {
		rec := ap.records[dists[i].idx]
		w := 1.0 / (dists[i].dist + 1e-3)
		votes[rec.RiskClass] += w
		totalWeight += w
		neighbors = append(neighbors, NeighborInfo{
			Semester:     rec.Profile.Semester,
			SKSLulus:     rec.Profile.SKSLulus,
			IPK:          rec.Profile.IPK,
			RiskLabel:    riskLabels[rec.RiskClass],
			GradSemester: rec.ExpectedGradSemester,
			Distance:     round4(dists[i].dist),
		})
	}

	probs = make(map[int]float64, 3)
	bestClass := 0
	bestProb := -1.0
	for c := 0; c < 3; c++ {
		pr := 0.0
		if totalWeight > 0 {
			pr = votes[c] / totalWeight
		}
		probs[c] = pr
		if pr > bestProb {
			bestProb = pr
			bestClass = c
		}
	}

	// Linear Regression prediction
	gradSem = 8.0
	if len(ap.regWeights) == numAcademicFeatures+1 {
		pred := ap.regWeights[0]
		for j := 0; j < numAcademicFeatures; j++ {
			pred += ap.regWeights[j+1] * z[j]
		}
		gradSem = clamp(pred, float64(p.Semester), 16.0)
	}

	return bestClass, probs, round2(gradSem), neighbors
}

// Predict executes KNN classification, Linear Regression graduation estimation, and UII policy cross-checks.
func (ap *AcademicPredictor) Predict(p AcademicProfile) AcademicPrediction {
	if p.Semester < 1 {
		p.Semester = 1
	}
	p.IPK = clamp(p.IPK, 0.0, 4.0)
	p.IPSTerakhir = clamp(p.IPSTerakhir, 0.0, 4.0)

	riskClass, probs, gradSem, neighbors := ap.predictRaw(p)

	maxSKS := CalculateMaxSKSFromIPS(p.IPSTerakhir)
	semproEligible, blockers := EvaluateSemproEligibility(p)
	recs := BuildAcademicRecommendations(p, riskClass, maxSKS, semproEligible, blockers)

	namedProbs := map[string]float64{
		riskLabels[0]: round4(probs[0]),
		riskLabels[1]: round4(probs[1]),
		riskLabels[2]: round4(probs[2]),
	}

	remaining := math.Max(0, round2(gradSem-float64(p.Semester)))

	return AcademicPrediction{
		Input:                   p,
		RiskClass:               riskClass,
		RiskLabel:               riskLabels[riskClass],
		Confidence:              round4(probs[riskClass]),
		ClassProbabilities:      namedProbs,
		PredictedGradSemester:   gradSem,
		EstimatedRemainingSem:   remaining,
		MaxSKSNextSemester:      maxSKS,
		EligibleSempro:          semproEligible,
		SemproBlockers:          blockers,
		Recommendations:         recs,
		NearestNeighbors:        neighbors,
		ClassificationAlgorithm: fmt.Sprintf("K-Nearest Neighbors (KNN, k=%d, Distance-Weighted, Z-Score Standardized)", ap.k),
		RegressionAlgorithm:     "Multiple Linear Regression (OLS Normal Equation)",
	}
}

// EvaluateAcademicCV runs 5-fold stratified cross-validation for both KNN and Linear Regression.
func EvaluateAcademicCV(records []AcademicTrainingRecord, k int, folds int) AcademicModelMetrics {
	if folds < 2 {
		folds = 5
	}

	byClass := make(map[int][]AcademicTrainingRecord)
	for _, r := range records {
		byClass[r.RiskClass] = append(byClass[r.RiskClass], r)
	}

	buckets := make([][]AcademicTrainingRecord, folds)
	for c := 0; c < 3; c++ {
		for idx, r := range byClass[c] {
			buckets[idx%folds] = append(buckets[idx%folds], r)
		}
	}

	cm := make([][]int, 3)
	for i := range cm {
		cm[i] = make([]int, 3)
	}

	correct := 0
	total := 0
	var actualY, predY []float64

	for f := 0; f < folds; f++ {
		var train, test []AcademicTrainingRecord
		for j := 0; j < folds; j++ {
			if j == f {
				test = append(test, buckets[j]...)
			} else {
				train = append(train, buckets[j]...)
			}
		}

		model := NewAcademicPredictor(k)
		model.Fit(train)
		for _, item := range test {
			cPred, _, yPred, _ := model.predictRaw(item.Profile)
			cm[item.RiskClass][cPred]++
			if cPred == item.RiskClass {
				correct++
			}
			actualY = append(actualY, item.ExpectedGradSemester)
			predY = append(predY, yPred)
			total++
		}
	}

	macroF1 := 0.0
	for c := 0; c < 3; c++ {
		tp := float64(cm[c][c])
		var fp, fn float64
		for i := 0; i < 3; i++ {
			if i != c {
				fp += float64(cm[i][c])
				fn += float64(cm[c][i])
			}
		}
		p, r, f1 := 0.0, 0.0, 0.0
		if tp+fp > 0 {
			p = tp / (tp + fp)
		}
		if tp+fn > 0 {
			r = tp / (tp + fn)
		}
		if p+r > 0 {
			f1 = 2 * p * r / (p + r)
		}
		macroF1 += f1
	}

	// Regression metrics (RMSE, MAE, R^2)
	meanY := 0.0
	for _, y := range actualY {
		meanY += y
	}
	if len(actualY) > 0 {
		meanY /= float64(len(actualY))
	}

	ssRes, ssTot, sumAbs := 0.0, 0.0, 0.0
	for i := range actualY {
		diff := actualY[i] - predY[i]
		ssRes += diff * diff
		sumAbs += math.Abs(diff)
		dMean := actualY[i] - meanY
		ssTot += dMean * dMean
	}

	rmse, mae, r2 := 0.0, 0.0, 0.0
	if len(actualY) > 0 {
		rmse = math.Sqrt(ssRes / float64(len(actualY)))
		mae = sumAbs / float64(len(actualY))
	}
	if ssTot > 0 {
		r2 = 1.0 - ssRes/ssTot
	}

	return AcademicModelMetrics{
		DatasetSize:         len(records),
		Folds:               folds,
		KNNAlgorithm:        fmt.Sprintf("K-Nearest Neighbors (k=%d, Euclidean, Z-Score)", k),
		KNNAccuracy:         round4(float64(correct) / float64(total)),
		KNNMacroF1:          round4(macroF1 / 3.0),
		RegressionAlgorithm: "Multiple Linear Regression (OLS Normal Equation)",
		RegressionRMSE:      round4(rmse),
		RegressionMAE:       round4(mae),
		RegressionR2:        round4(r2),
	}
}

// CalculateMaxSKSFromIPS maps IPS to maximum next-semester SKS according to UII Academic Regulations.
func CalculateMaxSKSFromIPS(ips float64) int {
	switch {
	case ips >= 3.00:
		return 24
	case ips >= 2.50:
		return 21
	case ips >= 2.00:
		return 18
	case ips >= 1.50:
		return 15
	default:
		return 12
	}
}

// EvaluateSemproEligibility checks deterministic UII FTI Seminar Proposal requirements.
func EvaluateSemproEligibility(p AcademicProfile) (bool, []string) {
	var blockers []string
	if p.SKSLulus < 110 {
		blockers = append(blockers, fmt.Sprintf("SKS lulus baru %d (minimal 110 SKS untuk Seminar Proposal FTI UII)", p.SKSLulus))
	}
	if p.IPK < 2.00 {
		blockers = append(blockers, fmt.Sprintf("IPK saat ini %.2f (minimal IPK >= 2.00)", p.IPK))
	}
	if p.JumlahNilaiE > 0 {
		blockers = append(blockers, fmt.Sprintf("Masih terdapat %d mata kuliah bernilai E (syarat wajib 0 nilai E)", p.JumlahNilaiE))
	}
	if !p.LulusMetopen {
		blockers = append(blockers, "Belum lulus mata kuliah prasyarat Metodologi Penelitian (minimal nilai C)")
	}
	return len(blockers) == 0, blockers
}

// BuildAcademicRecommendations generates tactical DPA recommendations based on ML prediction and regulations.
func BuildAcademicRecommendations(p AcademicProfile, riskClass int, maxSKS int, semproEligible bool, blockers []string) []string {
	var recs []string
	recs = append(recs, fmt.Sprintf("Berdasarkan IPS terakhir %.2f, jatah maksimal pengambilan beban studi semester depan adalah %d SKS [Pedoman Akademik UII].", p.IPSTerakhir, maxSKS))

	if semproEligible {
		recs = append(recs, "Anda SUDAH MEMENUHI seluruh syarat administratif Seminar Proposal Skripsi FTI UII (≥110 SKS, IPK ≥2.00, 0 nilai E, lulus Metopen). Segera ajukan proposal ke dosen pembimbing.")
	} else if len(blockers) > 0 {
		recs = append(recs, fmt.Sprintf("Belum memenuhi syarat Sempro (%d kendala): prioritaskan penyelesaian %s.", len(blockers), blockers[0]))
	}

	if p.JumlahNilaiE > 0 {
		recs = append(recs, fmt.Sprintf("Prioritas tinggi: ulangi %d mata kuliah bernilai E pada semester terdekat agar tidak menghambat Sempro dan Yudisium.", p.JumlahNilaiE))
	}

	if p.Semester >= 4 && p.SKSLulus < 48 {
		recs = append(recs, "PERINGATAN EVALUASI SEMESTER 4: Akumulasi SKS di bawah ambang 48 SKS. Segera jadwalkan konsultasi langsung dengan DPA.")
	} else if p.Semester >= 8 && p.SKSLulus < 96 {
		recs = append(recs, "PERINGATAN EVALUASI SEMESTER 8: Akumulasi SKS di bawah ambang 96 SKS. Susun rencana percepatan studi bersama DPA dan Kaprodi.")
	}

	if riskClass == 0 {
		recs = append(recs, "Laju studi berada di jalur optimal. Pertahankan IPS ≥3.00 dan mulai siapkan sertifikasi CEPT (≥450) serta hafalan DPPAI sebelum yudisium.")
	} else if riskClass == 2 {
		recs = append(recs, "Status risiko tinggi terdeteksi oleh model KNN: hindari mengambil SKS berlebih, fokus pada perbaikan nilai E/D dan mata kuliah wajib prodi.")
	}

	return recs
}

// solveLinearSystem solves A * x = b using Gaussian elimination with partial pivoting.
func solveLinearSystem(a [][]float64, b []float64) []float64 {
	n := len(b)
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = make([]float64, n+1)
		copy(aug[i], a[i])
		aug[i][n] = b[i]
	}

	for col := 0; col < n; col++ {
		pivot := col
		for row := col + 1; row < n; row++ {
			if math.Abs(aug[row][col]) > math.Abs(aug[pivot][col]) {
				pivot = row
			}
		}
		aug[col], aug[pivot] = aug[pivot], aug[col]

		diag := aug[col][col]
		if math.Abs(diag) < 1e-12 {
			continue
		}
		for j := col; j <= n; j++ {
			aug[col][j] /= diag
		}
		for row := 0; row < n; row++ {
			if row == col {
				continue
			}
			factor := aug[row][col]
			for j := col; j <= n; j++ {
				aug[row][j] -= factor * aug[col][j]
			}
		}
	}

	x := make([]float64, n)
	for i := 0; i < n; i++ {
		x[i] = aug[i][n]
	}
	return x
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
