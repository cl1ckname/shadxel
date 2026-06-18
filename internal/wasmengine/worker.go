package wasmengine

import (
	"context"
	"encoding/binary"
	"fmt"
	"shadxel/internal/voxel"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type Worker struct {
	mod    api.Module
	drawFn api.Function
	outPtr uint32
}

// NewWorker создаёт изолированный воркер — удобно для тестов.
func NewWorker(wasmBytes []byte) (*Worker, error) {
	ctx := context.Background()
	rt, err := newRuntime(ctx, wasmBytes)
	if err != nil {
		return nil, err
	}
	compiled, err := rt.CompileModule(ctx, wasmBytes)
	if err != nil {
		rt.Close(ctx)
		return nil, fmt.Errorf("compile: %w", err)
	}
	return newWorkerFrom(ctx, rt, compiled)
}

// newRuntime создаёт wazero runtime с установленным хост-модулем env.
func newRuntime(ctx context.Context, _ []byte) (wazero.Runtime, error) {
	rt := wazero.NewRuntime(ctx)
	if err := installHostModule(ctx, rt); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	return rt, nil
}

// newWorkerFrom создаёт воркер из уже скомпилированного модуля (для Engine).
func newWorkerFrom(ctx context.Context, rt wazero.Runtime, compiled wazero.CompiledModule) (*Worker, error) {
	// Каждый воркер — отдельный безымянный экземпляр модуля.
	mod, err := rt.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		return nil, fmt.Errorf("instantiate: %w", err)
	}

	getPtrFn := mod.ExportedFunction("_getOutputPtr")
	if getPtrFn == nil {
		mod.Close(ctx)
		return nil, fmt.Errorf("_getOutputPtr not exported")
	}
	res, err := getPtrFn.Call(ctx)
	if err != nil {
		mod.Close(ctx)
		return nil, fmt.Errorf("_getOutputPtr: %w", err)
	}

	drawFn := mod.ExportedFunction("_drawRegion")
	if drawFn == nil {
		mod.Close(ctx)
		return nil, fmt.Errorf("_drawRegion not exported")
	}

	return &Worker{mod: mod, drawFn: drawFn, outPtr: uint32(res[0])}, nil
}

func (w *Worker) GenerateRegion(x0, y0, z0, x1, y1, z1, t int) (voxel.Grid, error) {
	ctx := context.Background()

	_, err := w.drawFn.Call(ctx,
		uint64(x0), uint64(y0), uint64(z0),
		uint64(x1), uint64(y1), uint64(z1),
		uint64(t),
	)
	if err != nil {
		return nil, fmt.Errorf("_drawRegion: %w", err)
	}

	sx, sy, sz := x1-x0+1, y1-y0+1, z1-z0+1
	raw, ok := w.mod.Memory().Read(w.outPtr, uint32(sx*sy*sz*4))
	if !ok {
		return nil, fmt.Errorf("memory read out of bounds")
	}

	grid := make(voxel.Grid, sy)
	for y := range grid {
		grid[y] = make([][]voxel.Voxel, sx)
		for x := range grid[y] {
			grid[y][x] = make([]voxel.Voxel, sz)
		}
	}

	i := 0
	for y := range sy {
		for x := range sx {
			for z := range sz {
				v := binary.LittleEndian.Uint32(raw[i*4:])
				grid[y][x][z] = voxel.NewVoxel(byte(v>>24), byte(v>>16), byte(v>>8), v&1 != 0)
				i++
			}
		}
	}
	return grid, nil
}

func (w *Worker) Close() {
	w.mod.Close(context.Background())
}

// installHostModule регистрирует заглушку env.abort, которую требует AssemblyScript.
func installHostModule(ctx context.Context, rt wazero.Runtime) error {
	_, err := rt.NewHostModuleBuilder("env").
		NewFunctionBuilder().
		WithFunc(func(_ context.Context, _ api.Module, _, _, _, _ uint32) {}).
		Export("abort").
		Instantiate(ctx)
	return err
}
