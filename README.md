# workman-tools

Tools for working with the Workman keyboard layout.

## Packages

### keyimage

Renders keyboard layout images as SVG.

- Keyboards: `ansi`, `iso`, `applet`[^applet], `ortho`
- Layouts: `colemak`, `dvorak`, `norman`, `qwerty`, `workman`, `workman-p`
- Overlays (YAML, repeatable): `fill` (color keys), `heatmap` (contour bands), and `heatfill` (fill keys by gradient value). See `keyimage/examples/`.

[^applet]: The old compare applet's keyboard. The `compat` settings of keytester use it to reproduce the applet's numbers, so results can be compared with the old ones.

![Workman layout](docs/workman.svg)

Run:

```sh
go run ./keyimage/cmd -list
go run ./keyimage/cmd -keyboard ansi -layout workman -o out/workman.svg
go run ./keyimage/cmd -keyboard ansi -layout workman -overlay keyimage/examples/heatmap.yaml -o out/heatmap.svg
```

Flags: `-keyboard`, `-layout` (required), `-overlay`, `-font`, `-o` (default: stdout), `-outdir`, `-list`.

An overlay file can hold several YAML documents separated by `---`. With `-outdir DIR`, keyimage draws each document on its own into `DIR/<name>.svg`, using the document's `name` field. A document's optional `layout` field picks its layout (otherwise `-layout` is used).

Run `make` to render every layout and example overlay into `out/keyimage/`, and regenerate `docs/`.

Run `make docs` to regenerate the README image in `docs/`.

### keytester

Compares keyboard layouts by calculating typing metrics from input text.

```sh
make corpora   # download the sample books into keytester/corpora/
go run ./keytester/cmd analyze -layout workman -text keytester/corpora/don-quixote.txt
go run ./keytester/cmd analyze -layout workman,dvorak,colemak,qwerty -text keytester/corpora/don-quixote.txt
```

- `analyze` takes one or more layouts (`-layout A,B,...`, or `-layout all` for every built-in layout except `workman-p`) and prints a table with the layouts side by side. `-text FILE[,FILE...]` takes the texts, and `-settings default|compat` picks the model.
- `-format heatfill` writes keyimage overlays that shade each key by how often it is used: one YAML document per layout, separated by `---`. Pipe it to `keyimage -overlay FILE -outdir DIR` to draw them all.
- `make analyze` renders one key usage keyboard per layout into `out/keytester/`.

### keytesterweb

`keytesterweb` is a web UI frontend for `keytester` which calculates live typing metrics.

```sh
make start  # build the site and serve it
```

## Development

```sh
make test      # go test ./...
make vet       # go vet ./...
make fmt       # gofmt -w .
make generate  # regenerate the Finger stringer
```
