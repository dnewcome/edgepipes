package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

type Executor struct {
	client *http.Client
}

func NewExecutor() *Executor {
	return &Executor{
		client: &http.Client{},
	}
}

// ExecuteChain runs a simple linear chain: input → step1 → step2 → ... → output
func (e *Executor) ExecuteChain(chain ChainRequest, authToken string) (io.ReadCloser, error) {
	var body io.Reader = strings.NewReader(chain.Input)

	for i, endpoint := range chain.Chain {
		req, err := http.NewRequest("POST", endpoint, body)
		if err != nil {
			return nil, fmt.Errorf("step %d: creating request: %w", i, err)
		}
		req.Header.Set("Content-Type", "text/plain")
		if authToken != "" {
			req.Header.Set("Authorization", "Bearer "+authToken)
		}

		resp, err := e.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("step %d (%s): %w", i, endpoint, err)
		}
		if resp.StatusCode != http.StatusOK {
			respBody, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return nil, fmt.Errorf("step %d (%s): status %d: %s", i, endpoint, resp.StatusCode, string(respBody))
		}

		// The response body becomes the input for the next step.
		// For the last step, we return it directly to the caller.
		if i < len(chain.Chain)-1 {
			// Read intermediate results fully so we can close the response
			data, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("step %d: reading response: %w", i, err)
			}
			body = bytes.NewReader(data)
		} else {
			return resp.Body, nil
		}
	}

	// No steps in chain
	return io.NopCloser(strings.NewReader(chain.Input)), nil
}

// ExecutePipeline runs a full pipeline definition with sequential, parallel, fetch, and merge steps.
func (e *Executor) ExecutePipeline(p Pipeline, authToken string) (io.ReadCloser, error) {
	// results stores the output of each step by ID
	results := make(map[string][]byte)
	var lastOutput []byte

	if p.Input != "" {
		lastOutput = []byte(p.Input)
	}

	for i, step := range p.Steps {
		switch step.Type {
		case StepTransform:
			out, err := e.doPost(step.Endpoint, lastOutput, authToken)
			if err != nil {
				return nil, fmt.Errorf("step %d (%s): %w", i, step.ID, err)
			}
			results[step.ID] = out
			lastOutput = out

		case StepFetch:
			url := step.URL
			if url == "" {
				url = step.Endpoint
			}
			out, err := e.doGet(url, authToken)
			if err != nil {
				return nil, fmt.Errorf("step %d (%s): %w", i, step.ID, err)
			}
			results[step.ID] = out
			lastOutput = out

		case StepParallel:
			var inputs []ParallelInput
			if err := json.Unmarshal(step.Inputs, &inputs); err != nil {
				return nil, fmt.Errorf("step %d (%s): parsing parallel inputs: %w", i, step.ID, err)
			}

			parallelResults, err := e.doParallel(inputs, lastOutput, authToken)
			if err != nil {
				return nil, fmt.Errorf("step %d (%s): %w", i, step.ID, err)
			}

			for outputName, data := range parallelResults {
				results[outputName] = data
			}

		case StepMerge:
			var mergeInputs MergeInputs
			if err := json.Unmarshal(step.Inputs, &mergeInputs); err != nil {
				return nil, fmt.Errorf("step %d (%s): parsing merge inputs: %w", i, step.ID, err)
			}

			mergePayload := map[string]interface{}{}

			// Resolve template reference
			if tpl, ok := results[mergeInputs.Template]; ok {
				mergePayload["template"] = string(tpl)
			}

			// Resolve fragment references
			fragments := map[string]string{}
			for slotName, stepRef := range mergeInputs.Fragments {
				if data, ok := results[stepRef]; ok {
					fragments[slotName] = string(data)
				}
			}
			mergePayload["fragments"] = fragments

			payloadBytes, err := json.Marshal(mergePayload)
			if err != nil {
				return nil, fmt.Errorf("step %d (%s): marshaling merge payload: %w", i, step.ID, err)
			}

			out, err := e.doPostJSON(step.Endpoint, payloadBytes, authToken)
			if err != nil {
				return nil, fmt.Errorf("step %d (%s): %w", i, step.ID, err)
			}
			results[step.ID] = out
			lastOutput = out

		default:
			return nil, fmt.Errorf("step %d (%s): unknown type %q", i, step.ID, step.Type)
		}
	}

	return io.NopCloser(bytes.NewReader(lastOutput)), nil
}

func (e *Executor) doPost(endpoint string, body []byte, authToken string) ([]byte, error) {
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/plain")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
	}

	return io.ReadAll(resp.Body)
}

func (e *Executor) doPostJSON(endpoint string, body []byte, authToken string) ([]byte, error) {
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
	}

	return io.ReadAll(resp.Body)
}

func (e *Executor) doGet(url, authToken string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
	}

	return io.ReadAll(resp.Body)
}

func (e *Executor) doParallel(inputs []ParallelInput, body []byte, authToken string) (map[string][]byte, error) {
	type result struct {
		name string
		data []byte
		err  error
	}

	results := make(chan result, len(inputs))
	var wg sync.WaitGroup

	for _, input := range inputs {
		wg.Add(1)
		go func(pi ParallelInput) {
			defer wg.Done()
			data, err := e.doPost(pi.Endpoint, body, authToken)
			results <- result{name: pi.Output, data: data, err: err}
		}(input)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make(map[string][]byte)
	for r := range results {
		if r.err != nil {
			return nil, fmt.Errorf("parallel branch %q: %w", r.name, r.err)
		}
		out[r.name] = r.data
	}

	return out, nil
}
