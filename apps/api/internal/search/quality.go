package search

// QualityWeights are the relative weights of the signals that order equally relevant services.
// Each signal is a number from 0 to 1. A new signal needs a weight here and in Total, the same
// field in config.SearchQuality, and an entry in qualitySignals of the postgres package.
type QualityWeights struct {
	Distance     float64
	FreeTime     float64
	OpenNow      float64
	Verified     float64
	CompleteCard float64
	Rotation     float64
}

// Total is the sum of all weights.
func (w QualityWeights) Total() float64 {
	return w.Distance + w.FreeTime + w.OpenNow + w.Verified + w.CompleteCard + w.Rotation
}

// maxQuality is below one, and the relevance is a whole number. So all signals together, however
// many there are, never lift a service above a more relevant one.
const maxQuality = 0.99

// Share is what a signal with this weight adds to the score at its best.
func (w QualityWeights) Share(weight float64) float64 {
	total := w.Total()
	if total <= 0 {
		return 0
	}
	return maxQuality * (weight / total)
}
