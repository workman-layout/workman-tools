# Render every layout on every keyboard, plus example overlays, into out/ for inspection.
KEYIMAGE := bin/keyimage

.PHONY: all build clean docs
all: build
	$(KEYIMAGE) -keyboard ansi -layout colemak -o out/ansi-colemak.svg
	$(KEYIMAGE) -keyboard ansi -layout dvorak -o out/ansi-dvorak.svg
	$(KEYIMAGE) -keyboard ansi -layout qwerty -o out/ansi-qwerty.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -o out/ansi-workman.svg
	$(KEYIMAGE) -keyboard ansi -layout workman-p -o out/ansi-workman-p.svg
	$(KEYIMAGE) -keyboard ortho -layout colemak -o out/ortho-colemak.svg
	$(KEYIMAGE) -keyboard ortho -layout dvorak -o out/ortho-dvorak.svg
	$(KEYIMAGE) -keyboard ortho -layout qwerty -o out/ortho-qwerty.svg
	$(KEYIMAGE) -keyboard ortho -layout workman -o out/ortho-workman.svg
	$(KEYIMAGE) -keyboard ortho -layout workman-p -o out/ortho-workman-p.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -overlay keyimage/examples/rainbow.yaml -o out/workman-rainbow.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -overlay keyimage/examples/heatmap.yaml -o out/workman-heatmap.svg
	$(KEYIMAGE) -keyboard ansi -layout workman -overlay keyimage/examples/heatfill.yaml -o out/workman-heatfill.svg

docs: build
	@mkdir -p docs
	$(KEYIMAGE) -keyboard ansi -layout workman -o docs/workman.svg

build:
	@mkdir -p bin out
	go build -o $(KEYIMAGE) ./keyimage/cmd

clean:
	rm -rf bin out
