<p align="center">
  <img src="assets/sln_viewer_logo.png" width="120" alt="SlnViewer logo">
</p>

<h1 align="center">SlnViewer</h1>

<p align="center"><strong>A focused desktop viewer for .NET solutions — without an IDE.</strong></p>

SlnViewer reads `.sln` and `.slnx` files and shows the solution structure at a glance:
solution folders, projects, relative paths and the files inside each project. It stays
out of the way, follows changes on disk, and remembers what you opened last.

## Features

- **Tabs** — Home is pinned first; every opened solution gets its own tab with its
  tree, selection and file pane. Open tabs are restored on the next launch.
- **Home screen** — recent solutions on the left, an index of solutions found on the
  machine on the right. Filter the index, reindex on demand.
- **Solution tree + file browser** — the tree on the left, the selected project's files
  and folders on the right, separated by a draggable splitter.
- **F# compile order** — when the `.fsproj` lists `<Compile>` items, the F# project keeps
  its folder tree but files follow that exact order, and each folder sits where its first
  file appears; files that are not part of the project follow after them.
- **Live updates** — the active solution file and its loaded project folders are
  watched; added, removed and renamed entries appear without a reload.
- **Settings that matter** — tree indent, font size, code editor and search folders.
- **About** — name, version, author, platform and a link to the repository.
- **Ayu Mirage theme** — the whole UI on one palette; Lucide icons for folders, files
  and actions.
- **Portable** — macOS, Windows and Linux; open, reveal, editor and maximize use each
  platform's own tools.
- **Small and native-feeling** — Go + Viva, GPU-rendered controls, no web view.

## Screenshots

![SlnViewer home screen](assets/home.png)

![SlnViewer solution tree and project files](assets/tree.png)

![SlnViewer with a C++ project selected](assets/files.png)

![SlnViewer showing F# compile order](assets/fsharp.png)

![SlnViewer settings](assets/settings.png)

## Run it

Requirements: Go 1.26+ and the Viva CLI. macOS builds need the Xcode Command Line
Tools; Windows and Linux build the same program with their own open, reveal, editor and
window behavior.

```sh
brew install vivaui/tap/viva
viva doctor

go run ./src                       # home screen
go run ./src path/to/solution.slnx # open a solution directly
viva dev .                        # hot reload while developing
```

Build and package:

```sh
viva build      # build/SlnViewer
viva package    # build/SlnViewer.app on macOS; a zip or tar.gz elsewhere

# Cross builds
go tool viva build --target windows --arch amd64
go tool viva build --target linux --arch amd64
```

GitHub Actions runs the tests on macOS, Windows and Linux and cross-builds the Windows
and Linux programs. A `v*` tag packages macOS (arm64 and amd64), Windows and Linux
archives and publishes them with the release.

## How it works

The solution is parsed into a tree with stable identities, so expansion and selection
survive reloads and tab switches. The file pane is lazy: a project's folder is read when
it is selected, and nested folders are read when expanded. F# projects keep the same
folder tree, but when the `.fsproj` lists `<Compile>` items they order their files by that
compile order and put each folder where its first file appears. The active tab's solution
and loaded file folders are polled in the background; results are handed to the UI thread
and merged, never replacing the whole tree.

Everything is stored under `~/Library/Application Support/SlnViewer/`:

```
settings.json   font, tree indent, editor path, search folders
session.json    open tabs, active tab, recent solutions
index.json      solutions found under the search folders
```

Defaults: search folder `~/work/repos`; code editor `/Applications/Focus.app` on macOS,
unset on Windows and Linux. Double-clicking a file opens it in the configured editor; if
the path is empty, SlnViewer shows a short "Code editor is not set in Settings" message
instead.

## Shortcuts

| Keys | Action |
| --- | --- |
| `Cmd+O` | open a solution in a new tab |
| `Cmd+W` | close the active solution tab |
| `Cmd+1…9` | switch to Home / a solution tab |
| `Cmd+R` | reload the solution |
| `Up` / `Down` | move through the tree |
| `Left` / `Right` | collapse / expand a folder |
| `Double-click` | open a file in the editor, or a solution from home |
| `Esc` | close settings or a dialog |

## Development

```sh
go test ./...   # parsers, indexer, settings, UI driver tests
viva vet        # page mistakes that compile
```

The application lives in `src/`: `main.go` (model, page, solution tree), `tabs.go` /
`tabbar.go` (open tabs and session state), `home.go` (home screen and settings), `files.go`
/ `filewatch.go` (project file pane), `parse_sln.go` / `parse_slnx.go` (formats),
`index.go` / `store.go` (index and persisted state), and `platform_*.go` (open, reveal,
editor and maximize per platform).

Built with [Viva](https://github.com/vivaui/viva). Icons from
[Lucide](https://lucide.dev) (ISC).
