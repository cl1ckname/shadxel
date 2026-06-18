package wasmengine_test

import (
	"os"
	"testing"

	"shadxel/internal/wasmengine"
)

func newEngine(tb testing.TB, workers int) *wasmengine.Engine {
	tb.Helper()
	b, err := os.ReadFile("../../wasm/compiled/menger.wasm")
	if err != nil {
		tb.Fatalf("readfile: %v", err)
	}
	e, err := wasmengine.NewEngine(b, workers)
	if err != nil {
		tb.Fatalf("new engine: %v", err)
	}
	return e
}

func BenchmarkEngine_size5(b *testing.B) {
	e := newEngine(b, 8)
	defer e.Close()
	b.ResetTimer()
	for b.Loop() {
		if _, err := e.GenerateGridParallel(5, 0); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEngine_size10(b *testing.B) {
	e := newEngine(b, 8)
	defer e.Close()
	b.ResetTimer()
	for b.Loop() {
		if _, err := e.GenerateGridParallel(10, 0); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEngine_size15(b *testing.B) {
	e := newEngine(b, 8)
	defer e.Close()
	b.ResetTimer()
	for b.Loop() {
		if _, err := e.GenerateGridParallel(15, 0); err != nil {
			b.Fatal(err)
		}
	}
}
