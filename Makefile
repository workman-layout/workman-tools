# Render every layout on every keyboard, plus example overlays, into out/ for inspection.
KEYIMAGE := bin/keyimage
FLAGS ?=  # extra keyimage flags, e.g. FLAGS="-symbols text"

.PHONY: all images build clean docs
all: images docs

images: build
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout colemak -o out/ansi-colemak.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout dvorak -o out/ansi-dvorak.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout qwerty -o out/ansi-qwerty.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout workman -o out/ansi-workman.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout workman-p -o out/ansi-workman-p.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ortho -layout colemak -o out/ortho-colemak.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ortho -layout dvorak -o out/ortho-dvorak.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ortho -layout qwerty -o out/ortho-qwerty.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ortho -layout workman -o out/ortho-workman.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ortho -layout workman-p -o out/ortho-workman-p.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout workman -overlay keyimage/examples/rainbow.yaml -o out/workman-rainbow.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout workman -overlay keyimage/examples/heatmap.yaml -o out/workman-heatmap.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout workman -overlay keyimage/examples/heatfill.yaml -o out/workman-heatfill.svg

docs: build
	@mkdir -p docs
	$(KEYIMAGE) $(FLAGS) -keyboard ansi -layout workman -o docs/workman.svg
	$(KEYIMAGE) $(FLAGS) -keyboard ortho -layout workman -o docs/workman-ortho.svg

build:
	@mkdir -p bin out
	go build -o $(KEYIMAGE) ./keyimage/cmd

clean:
	rm -rf bin out
