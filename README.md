# GoVex Demo (Daymark) — Go-First Full-Stack UI

> **Modern component DX powered by native Go — 1 single binary, zero Node.js, zero REST boilerplate.**

Built with **[GoVex](https://github.com/newoxanamerym/GoVex)** (`.gox` — *Go XML / Go Markup eXtension*): write backend Go logic, reactive UI state, HTML views, typed responsive styles (`goxflow/core/styles`), and explicit browser JS (`@js[T](...)`) inside single-file `.gox` components compiled directly to native Go by **Vex**.

---

## Measured Prototype Benchmarks

| Metric | Measured Result |
| :--- | :--- |
| **Single production binary (`govex build`)** | **~6.5 MB** |
| **Live memory usage (`VmRSS` after SSR)** | **~11.6 MB** |
| **Vex transpilation (`.gox` -> `.go`)** | **~3 ms** |
| **Incremental Go rebuild (`govex dev`)** | **~66 – 500 ms** |
| **Node.js / `node_modules` / REST endpoints** | **0** |

---

## Prerequisites

- **Go 1.22+** installed on your machine (`go version`) — required by `govex dev` / `govex build` to compile your app into native code.
- **Zero Node.js** required (neither in development nor in production).

---

## Option 1 — Quick Try (Prebuilt Binary from GoVex Releases)

Download the precompiled standalone `govex` binary for your OS from **[GoVex Releases](https://github.com/newoxanamerym/GoVex/releases)** (it embeds the entire GoVex runtime SDK — no clone of the main GoVex repository required):

- `govex-linux-amd64`
- `govex-linux-arm64`
- `govex-darwin-amd64`
- `govex-darwin-arm64`
- `govex-windows-amd64.exe`

### Linux / macOS

```bash
# Example for Linux amd64 (use govex-darwin-arm64 on Apple Silicon, govex-darwin-amd64 on Intel Mac)
chmod +x govex-linux-amd64
sudo mv govex-linux-amd64 /usr/local/bin/govex
govex version
```

### Windows (PowerShell)

```powershell
# Place govex-windows-amd64.exe in a folder on your PATH and rename it to govex.exe
Move-Item .\govex-windows-amd64.exe C:\Tools\govex.exe
govex version
```

### Run the Daymark Demo

```bash
git clone https://github.com/newoxanamerym/GoXDemo.git
cd GoXDemo
govex dev
```

Pass `--port 4000` if port `3000` is already in use (`govex dev --port 4000`). Open **http://localhost:3000** in your browser and try:

1. Add and edit tasks in the modal dialog (note, list, priority, and due date).
2. Mark tasks complete and filter between all, to-do, and completed tasks.
3. Search task titles and notes, or delete a task with confirmation.
4. Reload the page to confirm tasks persist in `todo-tasks.json` (or set `GOX_TODO_DATA` to choose another file).
5. Toggle the color theme; it updates `body.dark` directly in the browser with zero server round-trip.
6. Resize your browser window to inspect the **Responsive by Design** CSS rules compiled purely from Go (`goxflow/core/styles`) with zero JavaScript overhead.

### Build a Single Production Binary

```bash
govex build
./dist/GoXDemo    # Linux/macOS (or .\dist\GoXDemo.exe on Windows)
```

---

## Option 2 — Full IDE Dev Environment (VS Code + `gopls` + Extension)

To get Go/HTML/CSS/JS syntax highlighting inside `.gox` files, `gopls` autocomplete, hover docs, go-to-definition (`Ctrl+Click`), Vex diagnostics (`E001`–`E032`), and custom `.gox` file icons:

1. **Install the official Go extension for VS Code** (required by `govex_ext.vsix` for Go grammar and tooling):
   ```bash
   code --install-extension golang.go
   ```
2. **Install `gopls`** (official Go language server) and ensure it is on your `PATH` (or `$GOPATH/bin`):
   ```bash
   go install golang.org/x/tools/gopls@latest
   ```
3. **Download `govex_ext.vsix`** from **[GoVex Releases](https://github.com/newoxanamerym/GoVex/releases)** and install it:
   ```bash
   code --install-extension govex_ext.vsix --force
   ```
4. **Reload VS Code** (`Ctrl+Shift+P` -> `Developer: Reload Window`).
5. _(Optional)_ Enable custom `.gox` and `_mod.gox` file icons via `Ctrl+Shift+P` -> `Preferences: File Icon Theme` -> **GoVex File Icons**.

---

## Language & Styling Highlights

### The Three `@` Boundaries

- **`@go(...)`** — Embed native Go control flow (`for`, `if`, `switch`) directly inside HTML, compiled by Go itself.
- **`@js(...)` / `@js[T](...)`** — Explicit escape hatch to browser APIs with mandatory `$var` Go-to-JS injection (preventing accidental server data leaks).
- **`@style(...)` / `from "css" use "..."`** — Scoped CSS blocks inside `.gox` files or external `.css` stylesheets resolved via `_mod.gox` aliases.

### Responsive by Design — Zero JS Overhead

The demo's `.gox` components import `goxflow/core/styles`, the local
package in [`core/styles`](core/styles/). That package defines the demo's
styles using the GoVex SDK at `github.com/newoxanamerym/GoVex/pkg/styles`.
The example below uses the SDK package as `styles`.

GoVex compiles typed Go `styles.Style` breakpoints, interactive states, and container queries straight into deduplicated native CSS rules (`<style id="gox-dynamic-styles">`):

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

---

## Documentation

Full framework documentation lives in the main repository: **[github.com/newoxanamerym/GoVex/tree/master/docs](https://github.com/newoxanamerym/GoVex/tree/master/docs)**.
