package ai

// Suggestion is the structured command the model must return.
type Suggestion struct {
	Command     string  `json:"command"`
	Explanation string  `json:"explanation"`
	Dangerous   bool    `json:"dangerous"`
	Confidence  float64 `json:"confidence"`
}
