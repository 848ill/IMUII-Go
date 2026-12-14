package ml

import (
	"embed"
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strings"
)

//go:embed data/uii_bench_50.json data/study_cases_15.json
var embeddedDatasets embed.FS

// TopicSample represents one labeled academic regulation query.
type TopicSample struct {
	ID          string `json:"id"`
	Cluster     int    `json:"cluster"`
	ClusterName string `json:"cluster_name"`
	Query       string `json:"query"`
}

type datasetWrapper struct {
	Scenarios []TopicSample `json:"scenarios"`
}

// ClusterProbability represents a predicted class and its posterior probability.
type ClusterProbability struct {
	ClusterID   int     `json:"cluster_id"`
	ClusterName string  `json:"cluster_name"`
	Probability float64 `json:"probability"`
}

// TopicPrediction holds the Multinomial Naive Bayes classification result.
type TopicPrediction struct {
	Query         string               `json:"query"`
	Algorithm     string               `json:"algorithm"`
	ClusterID     int                  `json:"cluster_id"`
	ClusterName   string               `json:"cluster_name"`
	Confidence    float64              `json:"confidence"`
	Probabilities []ClusterProbability `json:"probabilities"`
	TokensUsed    []string             `json:"tokens_used"`
}

// ClassificationMetrics stores 5-fold cross-validation metrics for Naive Bayes.
type ClassificationMetrics struct {
	Algorithm       string  `json:"algorithm"`
	DatasetSize     int     `json:"dataset_size"`
	NumClasses      int     `json:"num_classes"`
	VocabSize       int     `json:"vocab_size"`
	Folds           int     `json:"folds"`
	Accuracy        float64 `json:"accuracy"`
	MacroPrecision  float64 `json:"macro_precision"`
	MacroRecall     float64 `json:"macro_recall"`
	MacroF1         float64 `json:"macro_f1"`
	ConfusionMatrix [][]int `json:"confusion_matrix"`
}

var canonicalClusterNames = map[int]string{
	1: "Prasyarat Seminar Proposal Skripsi",
	2: "Beban SKS Semester & IPS",
	3: "Masa Berlaku SK & Dosen Pembimbing",
	4: "Batas Turnitin & Plagiarisme",
	5: "Yudisium & Evaluasi Batas Studi",
}

var indonesianStopwords = map[string]bool{
	"yang": true, "dan": true, "di": true, "ke": true, "dari": true, "untuk": true,
	"dengan": true, "pada": true, "adalah": true, "ini": true, "itu": true, "saya": true,
	"apakah": true, "bisa": true, "dapat": true, "jika": true, "atau": true, "tidak": true,
	"ada": true, "sudah": true, "belum": true, "masih": true, "kalau": true, "tapi": true,
	"tetapi": true, "harus": true, "boleh": true, "bolehkah": true, "berapa": true, "apa": true,
	"saja": true, "bagaimana": true, "kapan": true, "dimana": true, "siapa": true, "akan": true,
	"telah": true, "oleh": true, "dalam": true, "sebagai": true, "nya": true, "ku": true,
	"sekarang": true, "saat": true, "lalu": true, "dulu": true, "karena": true, "maka": true,
	"hanya": true, "sangat": true, "lebih": true, "kurang": true, "tepat": true, "persis": true,
	"ingin": true, "tahu": true, "mau": true, "bisakah": true, "diperbolehkan": true,
	"mahasiswa": true, "uii": true, "fti": true, "informatika": true,
}

var nonAlphaNumRe = regexp.MustCompile(`[^a-z0-9]+`)

// Tokenize normalizes Indonesian text into unigram + domain bigram features.
func Tokenize(text string) []string {
	lower := strings.ToLower(text)
	cleaned := nonAlphaNumRe.ReplaceAllString(lower, " ")
	raw := strings.Fields(cleaned)

	var unigrams []string
	for _, tok := range raw {
		if len(tok) < 2 {
			continue
		}
		if indonesianStopwords[tok] {
			continue
		}
		unigrams = append(unigrams, tok)
	}

	tokens := make([]string, 0, len(unigrams)*2)
	tokens = append(tokens, unigrams...)
	// Add bigrams to capture phrases like "nilai_e", "seminar_proposal", "masa_berlaku"
	for i := 0; i+1 < len(unigrams); i++ {
		tokens = append(tokens, unigrams[i]+"_"+unigrams[i+1])
	}
	return tokens
}

// NaiveBayesClassifier implements Multinomial Naive Bayes with Laplace smoothing.
type NaiveBayesClassifier struct {
	alpha            float64
	classes          []int
	classDocCount    map[int]int
	classTokenCount  map[int]int
	tokenFreqByClass map[int]map[string]int
	vocab            map[string]bool
	totalDocs        int
}

// NewNaiveBayesClassifier creates a new Multinomial Naive Bayes classifier.
func NewNaiveBayesClassifier(alpha float64) *NaiveBayesClassifier {
	if alpha <= 0 {
		alpha = 1.0
	}
	return &NaiveBayesClassifier{
		alpha:            alpha,
		classDocCount:    make(map[int]int),
		classTokenCount:  make(map[int]int),
		tokenFreqByClass: make(map[int]map[string]int),
		vocab:            make(map[string]bool),
	}
}

// Fit trains the Multinomial Naive Bayes model on labeled samples.
func (nb *NaiveBayesClassifier) Fit(samples []TopicSample) {
	nb.classDocCount = make(map[int]int)
	nb.classTokenCount = make(map[int]int)
	nb.tokenFreqByClass = make(map[int]map[string]int)
	nb.vocab = make(map[string]bool)
	nb.totalDocs = len(samples)

	classSet := make(map[int]bool)
	for _, s := range samples {
		c := s.Cluster
		classSet[c] = true
		nb.classDocCount[c]++
		if nb.tokenFreqByClass[c] == nil {
			nb.tokenFreqByClass[c] = make(map[string]int)
		}
		for _, tok := range Tokenize(s.Query) {
			nb.vocab[tok] = true
			nb.tokenFreqByClass[c][tok]++
			nb.classTokenCount[c]++
		}
	}

	nb.classes = make([]int, 0, len(classSet))
	for c := range classSet {
		nb.classes = append(nb.classes, c)
	}
	sort.Ints(nb.classes)
}

// Predict returns the most probable academic cluster and calibrated posterior probabilities.
func (nb *NaiveBayesClassifier) Predict(query string) TopicPrediction {
	tokens := Tokenize(query)
	vocabSize := float64(len(nb.vocab))
	if vocabSize == 0 || nb.totalDocs == 0 {
		return TopicPrediction{
			Query:       query,
			Algorithm:   "Multinomial Naive Bayes (Laplace Smoothing)",
			ClusterID:   1,
			ClusterName: canonicalClusterNames[1],
			Confidence:  0.2,
		}
	}

	logProbs := make(map[int]float64, len(nb.classes))
	maxLogProb := math.Inf(-1)

	for _, c := range nb.classes {
		prior := math.Log(float64(nb.classDocCount[c]) / float64(nb.totalDocs))
		denom := float64(nb.classTokenCount[c]) + nb.alpha*vocabSize
		lp := prior
		for _, tok := range tokens {
			count := float64(nb.tokenFreqByClass[c][tok])
			lp += math.Log((count + nb.alpha) / denom)
		}
		logProbs[c] = lp
		if lp > maxLogProb {
			maxLogProb = lp
		}
	}

	// Numerically stable softmax from log-posteriors
	sumExp := 0.0
	exps := make(map[int]float64, len(nb.classes))
	for _, c := range nb.classes {
		e := math.Exp(logProbs[c] - maxLogProb)
		exps[c] = e
		sumExp += e
	}

	probs := make([]ClusterProbability, 0, len(nb.classes))
	bestCluster := nb.classes[0]
	bestProb := -1.0
	for _, c := range nb.classes {
		p := exps[c] / sumExp
		name := canonicalClusterNames[c]
		probs = append(probs, ClusterProbability{
			ClusterID:   c,
			ClusterName: name,
			Probability: round4(p),
		})
		if p > bestProb {
			bestProb = p
			bestCluster = c
		}
	}

	sort.Slice(probs, func(i, j int) bool {
		return probs[i].Probability > probs[j].Probability
	})

	// Deduplicate unigrams for readable explanation
	seen := make(map[string]bool)
	var cleanTokens []string
	for _, tok := range tokens {
		if !strings.Contains(tok, "_") && !seen[tok] {
			seen[tok] = true
			cleanTokens = append(cleanTokens, tok)
		}
	}

	return TopicPrediction{
		Query:         query,
		Algorithm:     "Multinomial Naive Bayes (Laplace Smoothing α=1.0)",
		ClusterID:     bestCluster,
		ClusterName:   canonicalClusterNames[bestCluster],
		Confidence:    round4(bestProb),
		Probabilities: probs,
		TokensUsed:    cleanTokens,
	}
}

// LoadEmbeddedTopicCorpus loads the 65 real labeled scenarios from UII-Bench-50 and Study-Cases-15.
func LoadEmbeddedTopicCorpus() ([]TopicSample, error) {
	files := []string{"data/uii_bench_50.json", "data/study_cases_15.json"}
	var all []TopicSample
	for _, f := range files {
		raw, err := embeddedDatasets.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var w datasetWrapper
		if err := json.Unmarshal(raw, &w); err != nil {
			return nil, err
		}
		all = append(all, w.Scenarios...)
	}
	return all, nil
}

// EvaluateNaiveBayesCV runs stratified k-fold cross-validation on the corpus.
func EvaluateNaiveBayesCV(samples []TopicSample, folds int) ClassificationMetrics {
	if folds < 2 {
		folds = 5
	}

	// Group indices by class for stratified splitting
	byClass := make(map[int][]TopicSample)
	for _, s := range samples {
		byClass[s.Cluster] = append(byClass[s.Cluster], s)
	}

	foldBuckets := make([][]TopicSample, folds)
	for c := 1; c <= 5; c++ {
		for idx, s := range byClass[c] {
			foldBuckets[idx%folds] = append(foldBuckets[idx%folds], s)
		}
	}

	cm := make([][]int, 5)
	for i := range cm {
		cm[i] = make([]int, 5)
	}

	correct := 0
	total := 0

	for f := 0; f < folds; f++ {
		var train, test []TopicSample
		for j := 0; j < folds; j++ {
			if j == f {
				test = append(test, foldBuckets[j]...)
			} else {
				train = append(train, foldBuckets[j]...)
			}
		}

		clf := NewNaiveBayesClassifier(1.0)
		clf.Fit(train)
		for _, item := range test {
			pred := clf.Predict(item.Query)
			actualIdx := item.Cluster - 1
			predIdx := pred.ClusterID - 1
			if actualIdx >= 0 && actualIdx < 5 && predIdx >= 0 && predIdx < 5 {
				cm[actualIdx][predIdx]++
			}
			if pred.ClusterID == item.Cluster {
				correct++
			}
			total++
		}
	}

	var macroP, macroR, macroF1 float64
	for c := 0; c < 5; c++ {
		tp := float64(cm[c][c])
		var fp, fn float64
		for i := 0; i < 5; i++ {
			if i != c {
				fp += float64(cm[i][c])
				fn += float64(cm[c][i])
			}
		}
		p := 0.0
		if tp+fp > 0 {
			p = tp / (tp + fp)
		}
		r := 0.0
		if tp+fn > 0 {
			r = tp / (tp + fn)
		}
		f1 := 0.0
		if p+r > 0 {
			f1 = 2 * p * r / (p + r)
		}
		macroP += p
		macroR += r
		macroF1 += f1
	}

	full := NewNaiveBayesClassifier(1.0)
	full.Fit(samples)

	acc := 0.0
	if total > 0 {
		acc = float64(correct) / float64(total)
	}

	return ClassificationMetrics{
		Algorithm:       "Multinomial Naive Bayes (Unigram + Bigram, α=1.0)",
		DatasetSize:     len(samples),
		NumClasses:      5,
		VocabSize:       len(full.vocab),
		Folds:           folds,
		Accuracy:        round4(acc),
		MacroPrecision:  round4(macroP / 5.0),
		MacroRecall:     round4(macroR / 5.0),
		MacroF1:         round4(macroF1 / 5.0),
		ConfusionMatrix: cm,
	}
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
