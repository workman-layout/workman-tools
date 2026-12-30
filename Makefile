# Build the tools, run the tests, and render images into out/ and docs/.
KEYIMAGE := bin/keyimage
KEYTESTER := bin/keytester
# The corpus files (see `make corpora`), comma separated.
CORPORA := keytester/corpora/don-quixote.txt,keytester/corpora/huckleberry-finn.txt,keytester/corpora/moby-dick.txt,keytester/corpora/sherlock-holmes.txt,keytester/corpora/the-republic.txt,keytester/corpora/tom-sawyer.txt,keytester/corpora/war-of-the-worlds.txt

.PHONY: wasm all build test vet fmt images docs analyze start corpora generate clean

all: test images docs

build:
	@mkdir -p bin
	go build -o $(KEYIMAGE) ./keyimage/cmd
	go build -o $(KEYTESTER) ./keytester/cmd

test:
	go test ./...

vet:
	go vet ./...

# Format all Go files.
fmt:
	gofmt -w .

# Every layout on every keyboard, the example overlays, and the debug views.
images: build
	@mkdir -p out/keyimage
	$(KEYIMAGE) -keyboard ansi -layout colemak -o out/keyimage/ansi-colemak.svg
	$(KEYIMAGE) -keyboard ansi -layout dvorak -o out/keyimage/ansi-dvorak.svg
	$(KEYIMAGE) -keyboard ansi -layout norman -o out/keyimage/ansi-norman.svg
	$(KEYIMAGE) -keyboard ansi -layout qwerty -o out/keyimage/ansi-qwerty.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -o out/keyimage/ansi-workman.svg
	$(KEYIMAGE) -keyboard ansi -layout workman-p -o out/keyimage/ansi-workman-p.svg
	$(KEYIMAGE) -keyboard iso -layout colemak -o out/keyimage/iso-colemak.svg
	$(KEYIMAGE) -keyboard iso -layout dvorak -o out/keyimage/iso-dvorak.svg
	$(KEYIMAGE) -keyboard iso -layout norman -o out/keyimage/iso-norman.svg
	$(KEYIMAGE) -keyboard iso -layout qwerty -o out/keyimage/iso-qwerty.svg
	$(KEYIMAGE) -keyboard iso -layout workman -o out/keyimage/iso-workman.svg
	$(KEYIMAGE) -keyboard iso -layout workman-p -o out/keyimage/iso-workman-p.svg
	$(KEYIMAGE) -keyboard applet -layout colemak -o out/keyimage/applet-colemak.svg
	$(KEYIMAGE) -keyboard applet -layout dvorak -o out/keyimage/applet-dvorak.svg
	$(KEYIMAGE) -keyboard applet -layout norman -o out/keyimage/applet-norman.svg
	$(KEYIMAGE) -keyboard applet -layout qwerty -o out/keyimage/applet-qwerty.svg
	$(KEYIMAGE) -keyboard applet -layout workman -o out/keyimage/applet-workman.svg
	$(KEYIMAGE) -keyboard applet -layout workman-p -o out/keyimage/applet-workman-p.svg
	$(KEYIMAGE) -keyboard ortho -layout colemak -o out/keyimage/ortho-colemak.svg
	$(KEYIMAGE) -keyboard ortho -layout dvorak -o out/keyimage/ortho-dvorak.svg
	$(KEYIMAGE) -keyboard ortho -layout norman -o out/keyimage/ortho-norman.svg
	$(KEYIMAGE) -keyboard ortho -layout qwerty -o out/keyimage/ortho-qwerty.svg
	$(KEYIMAGE) -keyboard ortho -layout workman -o out/keyimage/ortho-workman.svg
	$(KEYIMAGE) -keyboard ortho -layout workman-p -o out/keyimage/ortho-workman-p.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -overlay keyimage/examples/rainbow.yaml -o out/keyimage/workman-rainbow.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -overlay keyimage/examples/heatmap.yaml -o out/keyimage/workman-heatmap.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -overlay keyimage/examples/heatfill.yaml -o out/keyimage/workman-heatfill.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -debug -o out/keyimage/ansi-workman-debug.svg
	$(KEYIMAGE) -keyboard iso -layout workman -debug -o out/keyimage/iso-workman-debug.svg
	$(KEYIMAGE) -keyboard applet -layout workman -debug -settings compat -o out/keyimage/applet-workman-debug.svg

# The images used in README.md.
docs: build
	@mkdir -p docs
	$(KEYIMAGE) -keyboard ansi -layout workman -o docs/workman.svg
	$(KEYIMAGE) -keyboard ortho -layout workman -o docs/workman-ortho.svg

# One keyboard per layout in out/keytester/, shaded by how often each key is used in the corpora.
# Each layout is scaled to its own busiest key. Needs `make corpora`.
analyze: build
	@mkdir -p out
	$(KEYTESTER) analyze -layout qwerty,dvorak,colemak,norman,workman -text $(CORPORA) -format heatfill > out/keytester.yaml
	$(KEYIMAGE) -keyboard ansi -overlay out/keytester.yaml -outdir out/keytester
	rm out/keytester.yaml

# Start the key tester web page at http://127.0.0.1:8080/ (override with HOST and PORT).
HOST ?= 127.0.0.1
PORT ?= 8080
start: wasm
	@echo "serving http://$(HOST):$(PORT)/ (Ctrl-C to stop)"
	python3 -m http.server $(PORT) --bind $(HOST) -d dist

# Download the public-domain books from Project Gutenberg into keytester/corpora/ (existing files kept).
corpora:
	keytester/scripts/fetch-corpora.sh

# Regenerate code (the Finger stringer, pinned in internal/keymodel/fingers/fingers.go).
# Needs the Go toolchain and network access the first time, to fetch golang.org/x/tools.
generate:
	go generate ./...

clean:
	rm -rf bin out

# The key tester as a static site in dist/: the keyboards are drawn ahead of time (site.json),
# and the metrics are compiled to WebAssembly.
wasm:
	@mkdir -p dist
	cp -R keytesterweb/static/. dist/
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/
	go run ./keytesterweb/cmd/gensite > dist/site.json
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o dist/keytester.wasm ./keytesterweb/cmd/wasm
