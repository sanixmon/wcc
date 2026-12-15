# wcc — Waybar Control Center

**`wcc`** is a native Linux/Wayland GUI configuration editor for [Waybar](https://github.com/Alexays/Waybar), built in pure Go with [Gio (`gioui.org`)](https://gioui.org/).

It edits your real `~/.config/waybar/` files directly (`config.jsonc` / `config`, included files such as `modules.json`, `style.css`, and `@import`-ed palettes like `colors.css`) with comment preservation, live diffs, automatic backups, and safe Waybar reloads.

## Features

- **Strict Waybar Native Editor**: Reads and modifies your existing Waybar config files directly—no destructive templates or rewrites.
- **Comment-Preserving JSONC & Multi-file `include` Support**: Supports `//` & `/* */` comments, trailing commas, multi-bar arrays (`[{...}]`), and `include` files (edits write back to the exact file where each module is defined).
- **Bar Layout & Slot Manager**: Configure bar position, layer, dimensions, margins, spacing, and reorder/move modules across `modules-left`, `modules-center`, and `modules-right`.
- **Module Inspector & Builder**: Beginner-friendly forms with descriptions and format placeholders for built-in Waybar modules (`clock`, `niri/*`, `hyprland/*`, `sway/*`, `pulseaudio`, `wireplumber`, `network`, `bluetooth`, `cpu`, `memory`, `battery`, `backlight`, `mpris`, `tray`, `custom/*`, `group/*`) plus dynamic support for unknown/custom keys.
- **Visual Style & Color Editor (`style.css` + `colors.css`)**: Edit CSS properties (`color`, `background`, `font-*`, `padding`, `margin`, `border`, `border-radius`, `opacity`), pick `@define-color` tokens (e.g. `wallust`), adjust `alpha()` opacity, and edit palette tokens with live RGB sliders.
- **Mockup Preview Strip & Safe Apply**: Interactive Waybar preview strip, unified diff review modal before writing, automatic timestamped backups in `~/.local/state/wcc/backups/`, smart reload (`SIGUSR2` or full restart on geometry change), and 1-click **Quick Revert**.
- **Raw Code / Fallback Inspector**: Built-in monospace editor for JSONC/CSS files with live syntax validation.
- **Single-Instance Toggle**: Calling `wcc` from Waybar or a compositor keybind opens the window; invoking `wcc` again (or pressing `Esc`) closes it cleanly.

## Requirements

- Linux with Wayland (tested on Niri; compatible with Sway, Hyprland, and other Wayland compositors)
- Go 1.24+ (for building from source)
- System libraries required by Gio on Wayland (`wayland-client`, `wayland-cursor`, `xkbcommon`, `egl`/`glesv2` or `vulkan`)
- `waybar` installed in `PATH`

## Install

### One-liner (recommended, Linux x86_64)

```bash
curl -fsSL https://raw.githubusercontent.com/sanixmon/wcc/main/install.sh | bash
```

Optional environment variables:
- `WCC_VERSION=v0.1.0` — install a specific release tag
- `PREFIX=/usr/local` — customize install prefix (default: `~/.local`)

### Build from source

```bash
git clone https://github.com/sanixmon/wcc.git
cd wcc
make install
```

Both methods install:
- `~/.local/bin/wcc`
- `~/.local/share/applications/wcc.desktop`
- `~/.local/share/icons/hicolor/scalable/apps/wcc.svg`

## Usage

```bash
# Toggle Waybar Control Center (auto-detects $XDG_CONFIG_HOME/waybar)
wcc

# Open a specific Waybar config directory
wcc --config-dir /path/to/waybar

# Open without toggling an existing instance
wcc --no-toggle
```

### Example Niri Window Rule

Add to `~/.config/niri/config.kdl` if you want `wcc` to always open as a centered floating window:

```kdl
window-rule {
    match title="^Waybar Control Center$"
    open-floating true
    default-column-width { fixed 1120; }
    default-window-height { fixed 760; }
}
```

## Development

```bash
make vet
make test
make build
```

## License

MIT License — see [LICENSE](LICENSE).
