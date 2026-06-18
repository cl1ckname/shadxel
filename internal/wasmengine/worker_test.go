package wasmengine_test

import (
	"os"
	"testing"

	"shadxel/internal/wasmengine"
)

// go test запускается из директории пакета, wasm/ находится на два уровня выше
const wasmPath = "../../wasm/compiled/sphere.wasm"

func loadWASM(tb testing.TB) []byte {
	tb.Helper()
	b, err := os.ReadFile(wasmPath)
	if err != nil {
		tb.Fatalf("readfile %s: %v", wasmPath, err)
	}
	return b
}

func BenchmarkWASM(b *testing.B) {
	w, err := wasmengine.NewWorker(loadWASM(b))
	if err != nil {
		b.Fatalf("new worker: %v", err)
	}
	defer w.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := w.GenerateRegion(0, 0, 0, 32, 32, 32, 0)
		if err != nil {
			b.Fatalf("generate: %v", err)
		}
	}
}
