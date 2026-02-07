# Edgepipes - Documentation Index

Welcome to **Edgepipes** - composable edge compute pipelines that bring Unix pipe elegance to web services.

## 📚 Documentation Guide

### Start Here
1. **[PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)** - High-level overview of what we built and why
2. **[README.md](README.md)** - Quick start guide and basic usage

### Understanding the System
3. **[ARCHITECTURE.md](ARCHITECTURE.md)** - Deep dive into design philosophy and components
4. **[DIAGRAMS.md](DIAGRAMS.md)** - Visual system architecture and data flows
5. **[OPENAPI_EXTENSIONS.md](OPENAPI_EXTENSIONS.md)** - API specification extensions

### Building & Deploying
6. **[DEPLOYMENT.md](DEPLOYMENT.md)** - Production deployment and next steps

## 🚀 Quick Start

```bash
# Install dependencies
npm install

# Start all services
./start.sh

# Or manually
npm start
```

## 📖 Examples

```bash
# Basic transforms and chaining
node examples/basic-examples.js

# ESI-style page assembly
node examples/esi-demo.js
```

## 🏗️ Project Structure

```
edgepipes/
├── 📚 Documentation
│   ├── INDEX.md                    ← You are here
│   ├── PROJECT_SUMMARY.md          ← Start here for overview
│   ├── README.md                   ← Quick start guide
│   ├── ARCHITECTURE.md             ← System design deep dive
│   ├── DIAGRAMS.md                 ← Visual architecture
│   ├── DEPLOYMENT.md               ← Production guide
│   └── OPENAPI_EXTENSIONS.md       ← API spec details
│
├── 🔧 Source Code
│   └── src/
│       ├── server.js               ← Main entry point
│       ├── auth.js                 ← JWT & rate limiting
│       ├── runtime.js              ← Transform execution
│       ├── orchestrator.js         ← Pipeline engine
│       ├── transform-service.js    ← Example transforms
│       ├── orchestrator-service.js ← Pipeline API
│       └── html-service.js         ← ESI assembly
│
├── 📝 Examples
│   └── examples/
│       ├── basic-examples.js       ← Simple usage
│       └── esi-demo.js             ← Page assembly
│
└── 🚀 Utilities
    ├── package.json                ← Dependencies
    ├── start.sh                    ← Quick start script
    └── .gitignore
```

## 🎯 Key Concepts

### Transform Types
- **Transform** (1:1) - Process input stream to output stream
- **Source** (0:1) - Generate data from nothing
- **Merge** (N:1) - Combine multiple streams
- **Split** (1:N) - Fan out to multiple destinations

### Authentication
- JWT bearer tokens
- Pass-through in chains
- Rate limiting (100 req/min per token)

### Streaming
- Chunked transfer encoding
- Natural backpressure
- Low memory footprint

## 🌐 Services (when running)

- **Transform Service**: http://localhost:3001
  - `/uppercase` - Convert to uppercase
  - `/lowercase` - Convert to lowercase
  - `/openapi.json` - API spec

- **Orchestrator**: http://localhost:3000
  - `/pipe` - Simple chaining
  - `/execute` - Full pipelines

- **HTML Service**: http://localhost:3002
  - `/stitch` - Merge fragments
  - `/template` - Example template
  - `/user-widget` - Example fragment
  - `/recommendations` - Example fragment

## 🔑 Getting a Test Token

```bash
node -e "import('./src/auth.js').then(m => console.log(m.generateTestToken()))"
```

## 💡 Example Usage

### Simple Transform
```bash
export TOKEN="your-jwt-token"

echo "hello world" | curl -X POST http://localhost:3001/uppercase \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: text/plain" \
  --data-binary @-
```

### Chain Transforms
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

## 🛠️ Next Steps

1. Read **[PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)** for the big picture
2. Run `./start.sh` to get services running
3. Try the examples in `examples/`
4. Read **[ARCHITECTURE.md](ARCHITECTURE.md)** to understand the design
5. Check **[DEPLOYMENT.md](DEPLOYMENT.md)** for production deployment

## 📞 Support

This is an open-source proof-of-concept. For questions or contributions:
- Read the documentation
- Check the examples
- Experiment with the code!

## 🎯 Vision

**Edgepipes makes web services as composable as Unix commands.**

```bash
# Unix pipes
cat file.txt | grep ERROR | wc -l

# Edgepipes
fetch /data | filter errors | count
```

Simple. Powerful. Distributed.

---

**Happy piping! 🚀**
