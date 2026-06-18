.PHONY: build run devrun wasm win

build:
	go build -o bin/shadxel cmd/main.go
run: build
	./bin/shadxel

devrun:
	go run cmd/main.go menger -size=15 -cpu=16

wasm:
	mkdir -p wasm/compiled
	cd wasm && for f in *.ts; do \
		[ "$$f" = "runtime.ts" ] && continue; \
		[ "$${f%.d.ts}" != "$$f" ] && continue; \
		tmp=$$(mktemp --suffix=.ts); \
		cat runtime.ts "$$f" > "$$tmp"; \
		npx --package=assemblyscript --yes asc "$$tmp" --outFile "compiled/$${f%.ts}.wasm" --runtime stub --optimizeLevel 3; \
		rm "$$tmp"; \
	done

win:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc \
	go build -o build/shadxel.exe ./cmd/main.go
