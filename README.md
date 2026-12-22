# workman-tools

Tools for working with the Workman keyboard layout and related layouts.

## Packages

### keyimage

Renders keyboard layout images as SVG.

- Keyboards: `ansi`, `ortho`
- Layouts: `colemak`, `dvorak`, `qwerty`, `workman`, `workman-p`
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

Flags: `-keyboard`, `-layout` (required), `-overlay`, `-font`, `-o` (default: stdout), `-list`.

Run `make` to render every layout and example overlay into `out/`.

Run `make docs` to regenerate the README image in `docs/`.
