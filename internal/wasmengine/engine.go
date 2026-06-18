package wasmengine

import (
	"context"
	"fmt"
	"shadxel/internal/voxel"
)

const chunkSize = 16

type chunk struct {
	x0, y0, z0 int
	x1, y1, z1 int
}

type result struct {
	x, z int
	grid voxel.Grid
	err  error
}

type Engine struct {
	workers []*Worker
}

func NewEngine(wasmBytes []byte, numWorkers int) (*Engine, error) {
	if numWorkers == 0 {
		return nil, fmt.Errorf("workers must be > 0")
	}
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

	workers := make([]*Worker, numWorkers)
	for i := range workers {
		workers[i], err = newWorkerFrom(ctx, rt, compiled)
		if err != nil {
			rt.Close(ctx)
			return nil, fmt.Errorf("worker %d: %w", i, err)
		}
	}
	return &Engine{workers: workers}, nil
}

func (e *Engine) GenerateGridParallel(s, t int) (*voxel.VoxelGrid, error) {
	size := s * chunkSize
	half := size / 2

	tasks := make([]chunk, 0, s*s)
	for cz := -half; cz < half; cz += chunkSize {
		for cx := -half; cx < half; cx += chunkSize {
			tasks = append(tasks, chunk{
				x0: cx, y0: -half, z0: cz,
				x1: cx + chunkSize - 1, y1: half - 1, z1: cz + chunkSize - 1,
			})
		}
	}

	results := make(chan result, len(tasks))

	// Распределяем задачи по воркерам
	workerTasks := make([][]chunk, len(e.workers))
	for i, task := range tasks {
		w := i % len(e.workers)
		workerTasks[w] = append(workerTasks[w], task)
	}

	for i, worker := range e.workers {
		go func(w *Worker, chunks []chunk) {
			for _, c := range chunks {
				grid, err := w.GenerateRegion(c.x0, c.y0, c.z0, c.x1, c.y1, c.z1, t)
				results <- result{x: c.x0, z: c.z0, grid: grid, err: err}
			}
		}(worker, workerTasks[i])
	}

	final := make(voxel.Grid, size)
	for y := range final {
		final[y] = make([][]voxel.Voxel, size)
		for x := range final[y] {
			final[y][x] = make([]voxel.Voxel, size)
		}
	}

	for range tasks {
		res := <-results
		if res.err != nil {
			return nil, res.err
		}
		for y := range size {
			for x := range chunkSize {
				for z := range chunkSize {
					final[y][half+res.x+x][half+res.z+z] = res.grid[y][x][z]
				}
			}
		}
	}

	grid := voxel.NewVoxelGrid(size)
	grid.Set(final)
	return grid, nil
}

func (e *Engine) Close() {
	for _, w := range e.workers {
		w.Close()
	}
}
