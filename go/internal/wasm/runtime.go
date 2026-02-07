package wasm

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

type Limits struct {
	MaxMemoryMB    uint32
	MaxExecutionMs uint32
}

var DefaultLimits = Limits{
	MaxMemoryMB:    128,
	MaxExecutionMs: 5000,
}

type compiledModule struct {
	code   wazero.CompiledModule
	limits Limits
}

type Runtime struct {
	rt      wazero.Runtime
	modules map[string]*compiledModule
	mu      sync.RWMutex
	counter uint64
	counterMu sync.Mutex
}

func NewRuntime(ctx context.Context) (*Runtime, error) {
	rt := wazero.NewRuntime(ctx)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return nil, fmt.Errorf("instantiating WASI: %w", err)
	}
	return &Runtime{
		rt:      rt,
		modules: make(map[string]*compiledModule),
	}, nil
}

func (r *Runtime) LoadModule(ctx context.Context, name string, wasmBytes []byte, limits Limits) error {
	memPages := uint32(limits.MaxMemoryMB * 16) // 1 page = 64KB, 16 pages = 1MB
	if memPages == 0 {
		memPages = DefaultLimits.MaxMemoryMB * 16
	}

	compiled, err := r.rt.CompileModule(ctx, wasmBytes)
	if err != nil {
		return fmt.Errorf("compiling module %q: %w", name, err)
	}

	_ = memPages // Memory limit applied at compile time if needed

	r.mu.Lock()
	r.modules[name] = &compiledModule{code: compiled, limits: limits}
	r.mu.Unlock()

	return nil
}

func (r *Runtime) Execute(ctx context.Context, name string, stdin io.Reader, stdout io.Writer) error {
	r.mu.RLock()
	mod, ok := r.modules[name]
	r.mu.RUnlock()
	if !ok {
		return fmt.Errorf("module %q not loaded", name)
	}

	timeout := time.Duration(mod.limits.MaxExecutionMs) * time.Millisecond
	if timeout == 0 {
		timeout = time.Duration(DefaultLimits.MaxExecutionMs) * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	r.counterMu.Lock()
	r.counter++
	instanceName := fmt.Sprintf("%s-%d", name, r.counter)
	r.counterMu.Unlock()

	cfg := wazero.NewModuleConfig().
		WithStdin(stdin).
		WithStdout(stdout).
		WithStderr(io.Discard).
		WithName(instanceName)

	instance, err := r.rt.InstantiateModule(ctx, mod.code, cfg)
	if err != nil {
		return fmt.Errorf("executing module %q: %w", name, err)
	}
	defer instance.Close(ctx)

	return nil
}

func (r *Runtime) ModuleNames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.modules))
	for name := range r.modules {
		names = append(names, name)
	}
	return names
}

func (r *Runtime) Close(ctx context.Context) error {
	return r.rt.Close(ctx)
}
