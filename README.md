# Edgepipes

Composable edge compute pipelines with streaming transforms. Chain together web services like UNIX pipes.

## Concept

Edgepipes enables you to compose web services together in a streaming, pipe-like fashion:

```bash
# UNIX pipes
cat file.txt | grep ERROR | wc -l

# Edgepipes
fetch /data | transform uppercase | transform minify | save
```

## Features

- **Streaming transforms** - Data flows through services with chunked transfer encoding
- **OpenAPI integration** - Services describe their capabilities using standard OpenAPI + extensions
- **Token auth** - Simple JWT-based authentication with rate limiting
- **Type safety** - Content-type matching ensures compatible service chaining
- **Edge-ready** - Designed for WASM transforms at edge locations
- **ESI-style assembly** - Build pages by stitching fragments at the edge

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                   Orchestrator                      │
│  - Executes pipelines                              │
│  - Handles parallel/merge operations               │
│  - Passes auth tokens through chain                │
└─────────────────────────────────────────────────────┘
                         │
                         ▼
         ┌───────────────────────────────┐
         │                               │
    ┌────▼────┐    ┌────────┐    ┌─────▼─────┐
    │Transform│───▶│Transform│───▶│Transform  │
    │Service A│    │Service B│    │Service C  │
    └─────────┘    └─────────┘    └───────────┘
         │              │               │
         ▼              ▼               ▼
    WASM Module    WASM Module    WASM Module
```

## Quick Start

### Installation

```bash
npm install
```

### Generate a test token

```bash
node -e "import('./src/auth.js').then(m => console.log(m.generateTestToken()))"
```

Save this token as `$TOKEN` for the examples below.

### Start services

```bash
npm start
```

This starts:
- Transform service on port 3001
- Orchestrator service on port 3000

### Basic transform

```bash
export TOKEN="your-jwt-token"

echo "hello world" | curl -X POST http://localhost:3001/uppercase \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: text/plain" \
  --data-binary @-
```

Output: `HELLO WORLD`

### Chain transforms

```bash
curl -X POST http://localhost:3000/pipe \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "input": "Hello World",
    "chain": [
      "http://localhost:3001/uppercase",
      "http://localhost:3001/lowercase"
    ]
  }'
```

Output: `hello world`

## Pipeline Definition

### Simple chain

```json
{
  "name": "text-processing",
  "input": "Hello World",
  "steps": [
    {
      "id": "upper",
      "type": "transform",
      "endpoint": "http://localhost:3001/uppercase"
    },
    {
      "id": "lower",
      "type": "transform",
      "endpoint": "http://localhost:3001/lowercase"
    }
  ]
}
```

### ESI-style page assembly

```json
{
  "name": "personalized-page",
  "steps": [
    {
      "id": "template",
      "type": "fetch",
      "url": "https://cms.example.com/page-template"
    },
    {
      "id": "fragments",
      "type": "parallel",
      "inputs": [
        {
          "endpoint": "https://edge.example.com/user-widget",
          "output": "user_widget"
        },
        {
          "endpoint": "https://edge.example.com/recommendations",
          "output": "recommendations"
        }
      ]
    },
    {
      "id": "stitch",
      "type": "merge",
      "endpoint": "https://edge.example.com/stitch",
      "inputs": {
        "template": "template",
        "fragments": {
          "user": "user_widget",
          "recs": "recommendations"
        }
      }
    },
    {
      "id": "optimize",
      "type": "transform",
      "endpoint": "https://edge.example.com/minify-html"
    }
  ]
}
```

## OpenAPI Extensions

Services expose their capabilities via OpenAPI with `x-edgepipe` extensions:

```yaml
paths:
  /uppercase:
    post:
      x-edgepipe:
        type: transform
        streaming: true
        runtime: wasm
        package: "npm:@edgepipes/uppercase@1.0.0"
        pipeCompatible: true
        limits:
          maxMemoryMB: 128
          maxExecutionMs: 5000
          maxConcurrent: 10
```

See [OPENAPI_EXTENSIONS.md](./OPENAPI_EXTENSIONS.md) for full spec.

## Creating Transforms

### JavaScript transform

```javascript
import { TransformRuntime } from './runtime.js';

const runtime = new TransformRuntime();

app.post('/my-transform', authMiddleware(), async (req, res) => {
  const transformFn = (chunk) => {
    // Your transform logic here
    return Buffer.from(chunk.toString().toUpperCase());
  };
  
  const outputStream = await runtime.execute(transformFn, req);
  outputStream.pipe(res);
});
```

### WASM transform (future)

```javascript
// Load WASM module
const wasmModule = await runtime.loadPackage('npm:@edgepipes/markdown@2.1.0');

// Execute
const outputStream = await runtime.execute(wasmModule, req);
```

## Rate Limiting

Rate limits are enforced per-token:
- Default: 100 requests per minute
- Headers returned: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`
- 429 response when exceeded

## Security

- **Token auth** - JWT bearer tokens required for all transform endpoints
- **Resource limits** - Memory, execution time, and concurrency limits per transform
- **Sandboxing** - WASM provides isolation (future implementation)

## Roadmap

- [ ] WASM runtime integration
- [ ] Package manager support (npm, cargo)
- [ ] WebSocket support for browser clients
- [ ] Distributed execution across edge locations
- [ ] Built-in transforms library
- [ ] Pipeline visualization
- [ ] Monitoring and metrics
- [ ] Transitive token authorization
- [ ] Cost allocation and payment distribution

## License

MIT

## Credits

Inspired by Unix pipes and the original webpipes proof-of-concept (2011).
