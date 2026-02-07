# Edgepipes - Project Summary

## What We Built

**Edgepipes** is a composable edge compute framework that brings the elegance of Unix pipes to distributed web services. It enables streaming composition of web services with chunked HTTP transfer encoding, similar to how you chain commands in a shell:

```bash
# Unix
cat file.txt | grep ERROR | wc -l

# Edgepipes  
fetch /data | transform filter | transform count
```

## Core Innovation

The key insight is that web services can be composed like Unix pipes, with:
- **Streaming data flow** via chunked transfer encoding
- **Simple token auth** that passes through the chain
- **OpenAPI discovery** so services advertise their capabilities
- **Edge execution** using WASM for isolation and performance
- **ESI-style assembly** for dynamic page composition at the edge

## What's Included

### 1. Core Components

**Transform Runtime** (`src/runtime.js`)
- Executes transforms on streaming data
- Enforces resource limits (memory, CPU, concurrency)
- Loads transform packages (built-in + future npm/WASM)
- Handles chunked I/O with backpressure

**Orchestrator** (`src/orchestrator.js`)
- Executes pipeline definitions
- Supports sequential, parallel, and merge operations
- Propagates auth tokens through the chain
- Streams results back to client

**Auth Middleware** (`src/auth.js`)
- JWT validation
- Rate limiting (100 req/min per token, configurable)
- In-memory tracking (Redis-ready for production)
- Proper rate limit headers

### 2. Services

**Transform Service** (`src/transform-service.js`)
- Example transforms: uppercase, lowercase
- Demonstrates streaming transforms
- Includes OpenAPI spec with `x-edgepipe` extensions
- Health check endpoint

**Orchestrator Service** (`src/orchestrator-service.js`)
- `/pipe` - Simple linear chaining
- `/execute` - Full pipeline execution
- Handles complex workflows

**HTML Service** (`src/html-service.js`)
- ESI-style page assembly
- `/stitch` - Merge template with fragments
- Example fragment endpoints (user-widget, recommendations)
- Template with slot markers

### 3. Examples

**Basic Examples** (`examples/basic-examples.js`)
- Simple transforms
- Chained pipelines
- Rate limiting demo
- Error handling
- Service discovery

**ESI Demo** (`examples/esi-demo.js`)
- Full edge-side include workflow
- Parallel fragment fetching
- Template stitching
- Complete page assembly

### 4. Documentation

**README.md**
- Quick start guide
- Basic usage examples
- API reference
- Development setup

**ARCHITECTURE.md**
- Design philosophy
- Core concepts (transform types, streaming, auth)
- Component architecture
- ESI use case
- Future enhancements
- Performance considerations
- Security model

**DEPLOYMENT.md**
- Development setup
- Docker deployment
- Edge platform deployment (Cloudflare, Fastly)
- Next steps (WASM, monitoring, caching, etc.)
- Scaling considerations

**OPENAPI_EXTENSIONS.md**
- `x-edgepipe` schema definition
- Transform type specifications
- Example service definitions
- Pipeline composition format

**DIAGRAMS.md**
- Visual system architecture
- Data flow diagrams
- Service discovery flow
- Future distributed execution

## Key Features Implemented

✅ **Streaming composition** - Chunked transfer encoding for low-latency piping
✅ **Token authentication** - JWT with pass-through in chains
✅ **Rate limiting** - Per-token limits with proper headers
✅ **OpenAPI integration** - Services describe capabilities
✅ **Sequential pipelines** - Chain transforms in order
✅ **Parallel execution** - Fan-out to multiple services
✅ **Merge operations** - Combine results (ESI use case)
✅ **Resource limits** - Memory, CPU, concurrency controls
✅ **Error handling** - Proper error propagation
✅ **Service discovery** - OpenAPI specs with extensions

## What's Next (Roadmap)

These are documented in DEPLOYMENT.md but worth highlighting:

### Phase 1: WASM Integration
- Load WASM modules from npm
- Execute transforms in sandboxed environment
- Support Rust/C/AssemblyScript transforms
- Better performance and isolation

### Phase 2: Enhanced Connectivity
- WebSocket support for browser clients
- Real-time bidirectional streaming
- Server-sent events for progress updates
- Better cancellation support

### Phase 3: Distribution
- Multi-region edge deployment
- Geographic routing
- Load balancing
- Failure recovery

### Phase 4: Ecosystem
- Transform marketplace
- Community transforms
- Rating and discovery
- Analytics and monitoring

### Phase 5: Advanced Features
- Cost allocation and payment
- Advanced caching strategies
- AI-powered pipeline generation
- Visual pipeline builder

## Technology Stack

- **Runtime**: Node.js 18+ (ES modules, fetch API)
- **HTTP**: Express.js
- **Auth**: JWT (jsonwebtoken)
- **Streaming**: Node.js streams, chunked encoding
- **Future**: WebAssembly, Redis, WebSockets

## File Structure

```
edgepipes/
├── src/
│   ├── auth.js                    # JWT validation, rate limiting
│   ├── runtime.js                 # Transform execution engine
│   ├── orchestrator.js            # Pipeline orchestration
│   ├── transform-service.js       # Example transform endpoints
│   ├── orchestrator-service.js    # Pipeline execution API
│   ├── html-service.js            # ESI/HTML assembly service
│   └── server.js                  # Main entry point
├── examples/
│   ├── basic-examples.js          # Simple usage examples
│   └── esi-demo.js                # ESI page assembly demo
├── package.json                   # Dependencies
├── README.md                      # Getting started
├── ARCHITECTURE.md                # System design
├── DEPLOYMENT.md                  # Production guide
├── OPENAPI_EXTENSIONS.md          # API spec extensions
├── DIAGRAMS.md                    # Visual diagrams
├── start.sh                       # Quick start script
└── .gitignore
```

## Quick Start

```bash
# Install
npm install

# Run quick start
./start.sh

# Or manually
npm start

# Try examples
node examples/basic-examples.js
node examples/esi-demo.js
```

## Use Cases

### 1. Content Transformation Pipelines
```
Markdown → HTML → Minify → Compress → CDN
```

### 2. Image Processing
```
Upload → Resize → Optimize → Watermark → S3
```

### 3. Data Processing
```
Fetch CSV → Parse → Transform → Validate → Store
```

### 4. ESI-Style Page Assembly
```
Template + User Widget + Nav + Footer → Stitch → Serve
```

### 5. API Composition
```
Fetch Orders → Join Customer Data → Calculate Tax → Format → Return
```

## Why Edgepipes?

**Compared to traditional ESI:**
- Not limited to HTML includes
- Programmable composition
- Works anywhere (not tied to specific CDN)
- Arbitrary transforms, not just fetches

**Compared to workflow tools (Zapier, n8n):**
- Real-time streaming (not event-driven polling)
- Lower level, more flexible
- Code-first (but can be visualized)
- Better for high-throughput data

**Compared to FaaS (Lambda, etc.):**
- Streaming composition (not request/response)
- Edge-native design
- Built for chaining
- Natural backpressure

## Design Decisions

1. **Option A auth** - Token passed through chain (simple, stateless)
2. **Chunked HTTP** - Better Unix pipe analogy, built-in backpressure
3. **OpenAPI extensions** - Standard spec + custom metadata
4. **In-memory rate limiting** - Simple for MVP, Redis-ready for production
5. **JavaScript runtime** - Fast iteration, WASM-ready for later

## Performance Characteristics

- **Latency**: Minimal buffering, chunked streaming
- **Memory**: Bounded by chunk size + concurrent executions
- **Throughput**: Limited by network, not CPU (for most transforms)
- **Scalability**: Horizontal (stateless services) + vertical (more CPU/memory)

## Security

- JWT validation at every service
- Rate limiting per token
- Resource limits (memory, CPU, concurrency)
- Future: WASM sandboxing for untrusted code

## What Makes This Different

This isn't just another workflow tool or API gateway. It's a **fundamental rethinking** of how we compose web services:

1. **Streaming-first** - Data flows continuously, not batch processed
2. **Unix-like** - Simple primitives that compose well
3. **Edge-native** - Designed for distributed, geo-distributed execution
4. **Discoverable** - Services advertise capabilities via OpenAPI
5. **Safe** - Resource limits and sandboxing prevent abuse

The vision is a world where you can compose any web service like Unix commands, with the same simplicity and power.

## Credits

Built on the original webpipes proof-of-concept from 2011, updated for the modern edge compute era with:
- WASM for safe execution
- OpenAPI for discovery
- Modern streaming APIs
- Cloud-native design

## License

MIT

---

**Ready to pipe the web? Start with `./start.sh`**
