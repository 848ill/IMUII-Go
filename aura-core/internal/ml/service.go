package ml

import "log"

// MetricsSummary bundles evaluation results for all trained classical ML models.
type MetricsSummary struct {
	TopicClassifier   ClassificationMetrics `json:"topic_classifier"`
	AcademicPredictor AcademicModelMetrics  `json:"academic_predictor"`
}

// Service manages trained Naive Bayes, KNN, and Multiple Linear Regression models in memory.
type Service struct {
	topicClassifier   *NaiveBayesClassifier
	academicPredictor *AcademicPredictor
	metrics           MetricsSummary
}

// NewService trains all classical ML models on startup and computes 5-fold cross-validation metrics.
func NewService() *Service {
	// 1. Train Multinomial Naive Bayes on embedded UII regulation queries
	corpus, err := LoadEmbeddedTopicCorpus()
	if err != nil {
		log.Printf("[ML] Warning: failed to load embedded topic corpus: %v", err)
	}
	nb := NewNaiveBayesClassifier(1.0)
	nb.Fit(corpus)
	nbMetrics := EvaluateNaiveBayesCV(corpus, 5)

	// 2. Train Standardized KNN (k=5) + OLS Multiple Linear Regression on UII academic profile corpus
	academicData := GenerateAcademicDataset()
	ap := NewAcademicPredictor(5)
	ap.Fit(academicData)
	apMetrics := EvaluateAcademicCV(academicData, 5, 5)

	log.Printf("[ML] Models ready | Naive Bayes 5-fold CV Acc=%.2f%% (F1=%.2f%%) | KNN Acc=%.2f%% | LinReg R2=%.4f RMSE=%.3f",
		nbMetrics.Accuracy*100, nbMetrics.MacroF1*100,
		apMetrics.KNNAccuracy*100, apMetrics.RegressionR2, apMetrics.RegressionRMSE,
	)

	return &Service{
		topicClassifier:   nb,
		academicPredictor: ap,
		metrics: MetricsSummary{
			TopicClassifier:   nbMetrics,
			AcademicPredictor: apMetrics,
		},
	}
}

// ClassifyTopic classifies an academic regulation question into one of the 5 UII clusters.
func (s *Service) ClassifyTopic(query string) TopicPrediction {
	return s.topicClassifier.Predict(query)
}

// PredictAcademic predicts study risk tier (KNN) and graduation semester (Linear Regression).
func (s *Service) PredictAcademic(profile AcademicProfile) AcademicPrediction {
	return s.academicPredictor.Predict(profile)
}

// GetMetrics returns cached 5-fold cross-validation metrics for all models.
func (s *Service) GetMetrics() MetricsSummary {
	return s.metrics
}
