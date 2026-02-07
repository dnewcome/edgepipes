package pipeline

import "encoding/json"

type StepType string

const (
	StepTransform StepType = "transform"
	StepFetch     StepType = "fetch"
	StepParallel  StepType = "parallel"
	StepMerge     StepType = "merge"
)

type Pipeline struct {
	Name  string `json:"name"`
	Input string `json:"input"`
	Steps []Step `json:"steps"`
}

type Step struct {
	ID       string          `json:"id"`
	Type     StepType        `json:"type"`
	Endpoint string          `json:"endpoint,omitempty"`
	URL      string          `json:"url,omitempty"`
	Inputs   json.RawMessage `json:"inputs,omitempty"`
	Output   string          `json:"output,omitempty"`
}

// ChainRequest is the simple linear pipe format: POST /pipe
type ChainRequest struct {
	Input string   `json:"input"`
	Chain []string `json:"chain"`
}

// ParallelInput is one branch of a parallel step
type ParallelInput struct {
	Endpoint string `json:"endpoint"`
	Output   string `json:"output"`
}

// MergeInputs is the inputs for a merge step
type MergeInputs struct {
	Template  string            `json:"template"`
	Fragments map[string]string `json:"fragments"`
}
