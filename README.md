# workman-tools

Tools for working with the Workman keyboard layout and related layouts.

## Packages

### keyimage

Renders keyboard layout images as SVG.

- Keyboards: `ansi`, `iso`, `applet` (the old compare applet's board), `ortho`
- Layouts: `colemak`, `dvorak`, `norman`, `qwerty`, `workman`, `workman-p`
- Overlays (YAML, repeatable): `fill` (color keys), `heatmap` (contour bands), and `heatfill` (fill keys by gradient value). See `keyimage/examples/`.

![Workman layout](docs/workman.svg)

![Workman layout (ortholinear)](docs/workman-ortho.svg)

Build and run:

```sh
make build
bin/keyimage -list
bin/keyimage -keyboard ansi -layout workman -o out/workman.svg
bin/keyimage -keyboard ansi -layout workman -overlay keyimage/examples/heatmap.yaml -o out/heatmap.svg
```

Flags: `-keyboard`, `-layout` (required), `-overlay`, `-font`, `-o` (default: stdout), `-outdir`, `-list`.

An overlay file can hold several YAML documents separated by `---`. With `-outdir DIR`, keyimage draws each document on its own into `DIR/<name>.svg`, using the document's `name` field. A document's optional `layout` field picks its layout (otherwise `-layout` is used).

Run `make` to run the tests, render every layout and example overlay into `out/keyimage/`, and regenerate `docs/`.

Run `make docs` to regenerate the README image in `docs/`.

### keytester

Compares keyboard layouts on typing metrics by simulating typing text from one or more files (for example books).

```sh
make corpora   # download the sample books into keytester/corpora/
make build
bin/keytester analyze -layout workman -text keytester/corpora/moby-dick.txt
bin/keytester analyze -layout workman,dvorak,colemak,qwerty -text keytester/corpora/moby-dick.txt
```

- `analyze` takes one or more layouts (`-layout A,B,...`, or `-layout all` for every built-in layout except `workman-p`) and prints a table with the layouts side by side. `-text FILE[,FILE...]` takes the texts, and `-settings default|compat` picks the model.
- `-format heatfill` writes keyimage overlays that shade each key by how often it is used: one YAML document per layout, separated by `---`. Pipe it to `keyimage -overlay FILE -outdir DIR` to draw them all.
- `make analyze` renders one key usage keyboard per layout into `out/keytester/`.

Notes on how the numbers are produced:

- [`keytester/docs/assumptions.md`](keytester/docs/assumptions.md): the typing model and its assumptions.
- [`keytester/docs/old-applet-bugs.md`](keytester/docs/old-applet-bugs.md): bugs in the old compare applet, and how the `compat` settings reproduce them.

## Package map

```
keyimage/              keyimage tool (cmd/, examples/)
  internal/labels      modifier symbols and the labels drawn on keys
  internal/overlay     overlay YAML (fill, heatmap, heatfill)
  internal/render      SVG output
keytester/             keytester tool (cmd/, docs/, scripts/)
  internal/layout      layouts as typed by the simulator
  internal/sim         text to keystrokes
  internal/metrics     distance, finger, and hand metrics
  internal/grades      metric grades
  internal/report      table output
internal/              shared by both tools
  keygeom              physical keyboards: key positions and sizes
  charmap              built-in layouts: the characters on each key
  keymodel             typing model: hit points, fingers, home keys, distances
```

## Development

```sh
make test      # go test ./...
make vet       # go vet ./...
make fmt       # gofmt -w .
make generate  # regenerate the Finger stringer
```

`make generate` needs the Go toolchain and network access the first time. It runs `golang.org/x/tools/cmd/stringer`, pinned in `internal/keymodel/fingers/fingers.go`.
