# GoX Demo — Go-First Fullstack Web Framework

> **Modern component DX powered by native Go — 1 single binary, zero Node.js, zero REST boilerplate.**

GoX lets you write your backend logic, reactive UI state, HTML views, CSS (`@style` or Flutter-inspired `gox/styles`), and pinpoint browser JS (`@js[T](...)`) inside `.gox` components compiled to pure Go by **Vex**.

---

## Measured Prototype Benchmarks

| Metric                                        | Measured Result  |
| :-------------------------------------------- | :--------------- |
| **Single production binary (`gox build`)**    | **~6.5 MB**      |
| **Live memory usage (`VmRSS` after SSR)**     | **~11.6 MB**     |
| **Vex transpilation (`.gox` → `.go`)**        | **~3 ms**        |
| **Incremental Go rebuild (`gox dev`)**        | **~66 – 500 ms** |
| **Node.js / `node_modules` / REST endpoints** | **0**            |

---

## Prerequisites

- **Go 1.24+** installed on your machine (`go version`) — required by `gox dev` / `gox build` to compile your app into native code.
- **Zero Node.js** needed (neither in dev nor in prod).

---

## Option 1 — Quick Try (30 seconds with Precompiled Binary)

Download the standalone `gox` binary for your OS from the **Releases** page (it embeds the entire GoX runtime SDK — no extra repo or internet required):

### Linux / macOS

```bash
# Example for Linux amd64 (use darwin-arm64 on Apple Silicon, darwin-amd64 on Intel Mac)
chmod +x gox-linux-amd64
sudo mv gox-linux-amd64 /usr/local/bin/gox
```

### Windows (PowerShell)

```powershell
# Place gox-windows-amd64.exe in a folder on your PATH and rename it to gox.exe
Move-Item .\gox-windows-amd64.exe C:\Tools\gox.exe
```

### Run the Daymark Todo Demo

```bash
gox dev [--port PORT]
```

Open **http://localhost:3000** in your browser and try:

1. Add and edit tasks in the task dialog, including a note, list, priority, and due date.
2. Mark tasks complete and filter between all, to-do, and completed tasks.
3. Search task titles and notes, or delete a task with confirmation.
4. Reload the page to confirm tasks persist in `todo-tasks.json` (or set `GOX_TODO_DATA` to choose another file).
5. Toggle the color theme; it runs in the browser with no server round-trip.

### Build a Single Production Binary

```bash
gox build
./dist/gox-flow    # Linux/macOS (or .\dist\gox-flow.exe on Windows)
```

---

## Option 2 — Full IDE Dev Environment (VS Code + `gopls` + Icons)

To get the exact same IDE experience shown in the demo video (Go/HTML/CSS/JS syntax highlighting, live `gopls` autocomplete/hover/`Ctrl+Click`, Vex error diagnostics `E001`–`E032`, and custom `.gox` file icons):

1. **Install the official Go extension for VS Code** (required by `gox_ext.vsix` for Go syntax highlighting `source.go` and Go tooling):
   ```bash
   code --install-extension golang.go
   ```
2. **Install `gopls`** (official Go language server) and ensure it is on your `PATH` (or `$GOPATH/bin`):
   ```bash
   go install golang.org/x/tools/gopls@latest
   ```
3. **Install the GoX VS Code extension** (`gox_ext.vsix` from Releases):
   ```bash
   code --install-extension gox_ext.vsix --force
   ```
4. **Reload VS Code** (`Ctrl+Shift+P` → `Developer: Reload Window`).
5. _(Optional)_ To show the custom `.gox` & `_mod.gox` icons in the Explorer, run `Ctrl+Shift+P` → `Preferences: File Icon Theme` → **GoX File Icons**.

---

### The 3 `@` Bridges + `gox/styles`

- **`@go(...)`** — Embed any native Go control flow (`for`, `if`, `switch`) directly inside HTML, compiled by Go itself.
- **`@js(...)` / `@js[T](...)`** — Escape hatch to browser APIs with explicit `$var` Go → JS injection (no silent data leaks).
- **`@style(...)`** — Inline CSS right inside a `.gox` file, or import `gox/styles` for typed Go `styles.Style{...}` values with responsive breakpoints and interaction states.

### Responsive by Design (`gox/styles`) — Zero JS Overhead

GoX compiles typed Go `styles.Style` breakpoints, interactive states, and container queries straight into deduplicated native CSS rules (`<style id="gox-dynamic-styles">`):

```go
grid := styles.AutoGrid("260px", styles.Px(16)).Merge(styles.Style{
    Padding: styles.Px(12),
    Md:      &styles.Style{Padding: styles.Px(24)}, // @media (min-width: 768px)
    Lg:      &styles.Style{Padding: styles.Px(32)}, // @media (min-width: 1024px)
    Hover:   &styles.Style{Shadow: "0 10px 25px rgba(0,0,0,0.08)"},
    Dark:    &styles.Style{Bg: styles.Colors.Gray900, Color: styles.Colors.White},
    Container: map[string]*styles.Style{
        "480px": {FlexDirection: "row"}, // @container (min-width: 480px)
    },
})

heroTitle := styles.Style{
    FontSize: styles.Fluid("1.5rem", "3vw", "2.75rem"), // clamp(...)
}
sidebarLayout := styles.Stack(styles.Px(16)) // column on mobile, row from md
```

- **Breakpoints**: `Sm` (`640px`), `Md` (`768px`), `Lg` (`1024px`), `Xl` (`1280px`)
- **States & Theme**: `Hover`, `Focus`, `Active`, `Dark` (`body.dark`)
- **Intrinsic Helpers**: `AutoGrid`, `Stack`, `Row`, `Col`, `Fluid`, `ContainerBox` + `Container` map for CSS `@container` queries
