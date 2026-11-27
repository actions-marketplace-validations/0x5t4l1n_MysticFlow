# MysticFlow

![Moonlit mountain valley with a moving waterfall and a wooden skiff](assets/mysticflow.svg)

MysticFlow is a Go generator for a self-contained animated SVG wallpaper. Water spills over the cliff, foam curls around the foreground rocks, and a wooden skiff rows toward the distant valley. The browser plays the animation using native SVG SMIL.

[View the wallpaper](assets/mysticflow.svg) · [View the still image](assets/mysticflow-static.svg)

## Use it in your GitHub profile

Paste this snippet into your profile README to use the artwork directly from this repository.

```html
<p align="center">
  <img src="https://raw.githubusercontent.com/0x5t4l1n/MysticFlow/main/assets/mysticflow.svg"
       width="100%" alt="Moonlit valley with a flowing waterfall and a wooden skiff">
</p>
```

To keep your own copy, place the SVG in your profile repository and use `./assets/mysticflow.svg` as the image source.

Use the filename `mysticflow-static.svg` in either path for the still version. SVG viewers and image proxies can suppress SMIL or embedded image data. The animated and still SVGs were tested through HTML image elements in Chromium and Firefox. GitHub's live profile rendering has not been verified. The static fallback also uses embedded image data. If a renderer blocks that data, generate a static vector SVG with `--mode vector --animation-intensity 0`.

## Use MysticFlow in a GitHub Actions workflow

The MysticFlow Action generates animated and static SVGs in the calling repository.

```yaml
name: Generate profile wallpaper
on:
  workflow_dispatch:
  schedule:
    - cron: "24 3 * * *"

permissions:
  contents: write

jobs:
  wallpaper:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: 0x5t4l1n/MysticFlow@v1
        with:
          seed: "42"
          creatures: "20"
          fireflies: "50"
          theme: moonlight
          commit: "true"
```

The action writes `assets/mysticflow.svg` and `assets/mysticflow-static.svg` by default. Set `commit: "false"` to leave generated files in the workflow workspace without creating a commit. Inputs also support custom dimensions, theme, seed, mode, and output paths.

## Generate the artwork

Go 1.23 or later is required. The generator uses the standard library and reads both bundled references from the executable.

```sh
git clone https://github.com/0x5t4l1n/MysticFlow.git
cd MysticFlow
go run .

# Render a pure-vector 4K version or an ultrawide hybrid version
go run . --mode vector --width 3840 --height 2160 --output /tmp/mysticflow-4k.svg
go run . --width 3440 --height 1440 --theme emerald --output /tmp/mysticflow-ultrawide.svg
```

| Option | Default | Effect |
| --- | --- | --- |
| `--width`, `--height` | `1920`, `1080` | Output dimensions. Ratios above 1.9 stretch the composition to keep the moon and foreground in frame. Other ratios use a centered crop. |
| `--seed` | `42` | Controls procedural positions, sizes, and animation phases. |
| `--creatures` | `20` | Base number of magical bugs. |
| `--creature-density` | `1` | Multiplies the base bug count, rounded to a whole number. |
| `--fireflies` | `50` | Sets the number of fireflies. |
| `--animation-intensity` | `1` | Multiplies animation speed. Use `0` for a static render. |
| `--theme` | `moonlight` | Use `emerald` for greener shadows and cyan fireflies. |
| `--mode` | `hybrid` | Use `vector` for resolution-independent artwork without embedded raster data. |
| `--reference-image` | Bundled valley | Local JPEG or PNG for hybrid mode. The image is mapped to the reference composition. For water and fog to line up, use a landscape with the same feature positions. |
| `--profile-picture` | Bundled avatar | Local JPEG or PNG sampled for creature highlight colors. |
| `--output` | `assets/mysticflow.svg` | Generated SVG path. |
| `--static-output` | `assets/mysticflow-static.svg` with the default output | Optional still SVG path when using a custom output. |
| `--validate` | | Checks XML structure, SVG identifiers and references, and rejects executable elements and external image links. |

`make check` runs formatting checks, vet, and tests. `make generate` writes and validates both default assets. The generation workflow commits updated artwork when the files change. Run it manually from Actions, or set the repository variable `MYSTICFLOW_DAILY` to `true` to enable the scheduled job. The schedule regenerates the configured seed, so identical output produces no commit.

## Artwork sources and license

The Go generator is MIT-licensed. The bundled valley is derived from the supplied artwork. The bundled profile reference is a resized copy of the supplied [GitHub avatar](https://avatars.githubusercontent.com/u/161853795?v=4).

The rowboat and oar, medieval hamlet, and woodland creatures are generated illustrations prepared as compact transparent sprites in `internal/artwork/sprites/`.

See the [MIT license](LICENSE) for the generator’s license terms.
