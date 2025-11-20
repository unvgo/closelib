package closelib

import (
	"context"
	_ "embed"
	"os"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

//go:embed libaddrs.wasm
var libaddrswasm []byte
var libaddrswasmOnce sync.Once
var wasmAdd api.Function

func initWasm() {
	ctx := context.Background()
	runtime := wazero.NewRuntime(ctx)

	wasi_snapshot_preview1.MustInstantiate(ctx, runtime)
	compiled, err := runtime.CompileModule(ctx, libaddrswasm)
	if err != nil {
		panic(err)
	}
	module, err := runtime.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().WithStdout(os.Stdout).WithStderr(os.Stderr))
	if err != nil {
		panic(err)
	}

	wasmAdd = module.ExportedFunction("add")
}

func AddRsWasm(a, b int) int {
	libaddrswasmOnce.Do(initWasm)
	ctx := context.Background()
	results, err := wasmAdd.Call(ctx, uint64(a), uint64(b))
	if err != nil {
		panic(err)
	}
	return int(results[0])
}
