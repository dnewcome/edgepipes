package transform

type OpenAPISpec struct {
	OpenAPI string                 `json:"openapi"`
	Info    OpenAPIInfo            `json:"info"`
	Paths   map[string]OpenAPIPath `json:"paths"`
}

type OpenAPIInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type OpenAPIPath map[string]OpenAPIOperation // method -> operation

type OpenAPIOperation struct {
	Summary     string               `json:"summary"`
	Description string               `json:"description,omitempty"`
	XEdgepipe   *XEdgepipe           `json:"x-edgepipe,omitempty"`
	RequestBody *OpenAPIRequestBody  `json:"requestBody,omitempty"`
	Responses   map[string]OpenAPIResponse `json:"responses"`
}

type XEdgepipe struct {
	Type           string     `json:"type"`
	Streaming      bool       `json:"streaming"`
	Runtime        string     `json:"runtime"`
	PipeCompatible bool       `json:"pipeCompatible"`
	Limits         XEdgeLimits `json:"limits"`
}

type XEdgeLimits struct {
	MaxMemoryMB    int `json:"maxMemoryMB"`
	MaxExecutionMs int `json:"maxExecutionMs"`
	MaxConcurrent  int `json:"maxConcurrent"`
}

type OpenAPIRequestBody struct {
	Content map[string]OpenAPIMediaType `json:"content"`
}

type OpenAPIMediaType struct {
	Schema OpenAPISchema `json:"schema"`
}

type OpenAPISchema struct {
	Type   string `json:"type"`
	Format string `json:"format,omitempty"`
}

type OpenAPIResponse struct {
	Description string                     `json:"description"`
	Content     map[string]OpenAPIMediaType `json:"content,omitempty"`
}

func BuildOpenAPISpec(transforms []string) OpenAPISpec {
	paths := make(map[string]OpenAPIPath)

	for _, name := range transforms {
		paths["/"+name] = OpenAPIPath{
			"post": OpenAPIOperation{
				Summary: name + " transform",
				XEdgepipe: &XEdgepipe{
					Type:           "transform",
					Streaming:      true,
					Runtime:        "wasm",
					PipeCompatible: true,
					Limits: XEdgeLimits{
						MaxMemoryMB:    128,
						MaxExecutionMs: 5000,
						MaxConcurrent:  10,
					},
				},
				RequestBody: &OpenAPIRequestBody{
					Content: map[string]OpenAPIMediaType{
						"text/plain": {
							Schema: OpenAPISchema{Type: "string"},
						},
						"application/octet-stream": {
							Schema: OpenAPISchema{Type: "string", Format: "binary"},
						},
					},
				},
				Responses: map[string]OpenAPIResponse{
					"200": {
						Description: "Transformed output",
						Content: map[string]OpenAPIMediaType{
							"text/plain": {
								Schema: OpenAPISchema{Type: "string"},
							},
						},
					},
					"401": {Description: "Unauthorized"},
					"429": {Description: "Rate limit exceeded"},
					"500": {Description: "Transform execution error"},
				},
			},
		}
	}

	// Add health endpoint
	paths["/health"] = OpenAPIPath{
		"get": OpenAPIOperation{
			Summary: "Health check",
			Responses: map[string]OpenAPIResponse{
				"200": {
					Description: "Service is healthy",
					Content: map[string]OpenAPIMediaType{
						"application/json": {
							Schema: OpenAPISchema{Type: "object"},
						},
					},
				},
			},
		},
	}

	return OpenAPISpec{
		OpenAPI: "3.0.3",
		Info: OpenAPIInfo{
			Title:   "Edgepipes Transform Service",
			Version: "1.0.0",
		},
		Paths: paths,
	}
}
