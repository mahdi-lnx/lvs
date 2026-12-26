# lvs

A lightweight and configurable CLI dev server with dependency-aware live reloading, written in Go and TypeScript.

`lvs` monitors filesystem changes and broadcasts batches of changed file paths to connected browser clients using 
Server-Sent Events (SSE).

Rather than unconditionally reloading the page whenever a file changes, each client independently determines which 
changes affect its current document and performs a full-page reload, selectively refreshes affected stylesheets, 
or takes no action.

It is designed for local web development without requiring a frontend framework, bundler, or project-specific config.

> [!NOTE]
> This project is under active development.
> Core functionality is implemented; however, automated test
> coverage is still being expanded.
> Support for Markdown previews with live reloading is planned
> for a future release.

## Features

- **Dependency-aware live reloading** — reloads pages only when relevant dependencies change.
- **JavaScript dependency detection** — detects directly referenced scripts and indirectly loaded JavaScript modules on a best-effort basis.
- **Nested CSS dependency detection** — recursively inspects CSS `@import` rules within external stylesheets and inline style elements.
- **Selective stylesheet refreshing** — refreshes affected external stylesheets without reloading the page, preserving its current state.
- **Static file serving** — serves files from a configurable root directory with automatic live-reload script injection.
- **Recursive filesystem watching** — monitors existing and newly created subdirectories with configurable glob-based ignore patterns.
- **Debounced event batching** — batches and deduplicates filesystem changes to minimize unnecessary reloads.
- **Multi-client support** — broadcasts file-change notifications to connected browser clients using SSE.
- **Standalone executable** — requires no Node.js or npm dependencies at runtime.

## Installation

Requires Go 1.27.4 or later

```sh
go install github.com/mahdi-lnx/lvs@latest
```

Ensure that your Go binary installation directory (`$HOME/go/bin` by default) is included in your `PATH`.

> [!NOTE]
> Additional installation methods are planned for future releases.

## Usage

Serve and recursively watch the current working directory using the default configuration:

```sh
lvs
```

The server is accessible at `http://localhost:5173` by default.

Serve and recursively watch a specific directory:

```sh
lvs --watch ./website
```

Run the server on a different port:

```sh
lvs --port 3000
```

Allow the operating system to assign an available port:

```sh
lvs --port 0
```

The actual listening address and port are reported in the startup log.

Listen on all network interfaces:

```sh
lvs --hostname 0.0.0.0 
```

> [!IMPORTANT]
> Binding the server to a network-accessible interface may expose files within the serving directory to other devices.
> `lvs` is intended for local development and is not designed to be used as a production web server.

Disable recursive filesystem watching:

```sh
lvs --recursive=false
```

Serve a directory with a 300-millisecond reload delay and verbose logging:

```sh
lvs --watch ./website --reload-delay 300ms --verbose
```

Specify custom ignore patterns:

```sh
lvs --ignore '.git, node_modules, *.swp, *~'
```

Disable all default ignore patterns:

```sh
lvs --ignore ""
```

To view all available command-line options:

```sh
lvs --help
```

## Command-line options

| Option | Default | Description |
| --- | --- | --- |
| `--hostname` | `localhost` | Hostname or IP address on which the server listens |
| `--port` | `5173` | TCP port(0-65535). Specify `0` to automatically assign an available port |
| `--watch` | `.` | Root directory to serve and watch for filesystem changes |
| `--recursive` | `true` | Recursively watch non-ignored subdirectories |
| `--reload-delay` | `170ms` | Duration to wait after the last matching filesystem event before dispatching the event batch |
| `--ignore` | See below | Glob patterns to exclude files and directories from filesystem monitoring |
| `--verbose` | `false` | Enable debug-level logging |
| `--help` | — | Display available command-line options |

Duration values supplied to `--reload-delay` must be non-negative and follow Go's 
duration syntax, such as `170ms`, `500ms`, or `1s`.

If `--watch` specifies an existing file, its parent directory is used as the serving and watching root.

Positional arguments are not supported.

### A note on `--reload-delay`

A single file modification may generate multiple filesystem events, depending on the operating system and 
the editor used to modify the file.

`lvs` batches these events and retains only the latest event for each unique file path.

Each matching event resets the debounce timer, and the accumulated batch is dispatched 
once the specified duration has elapsed without further matching events.

This reduces unnecessary reloads without discarding changes to distinct files.

Note that continuous filesystem activity may delay batch dispatch until a sufficiently long quiet period occurs.

### Ignore patterns

By default, `lvs` excludes files and directories matching the following patterns from filesystem monitoring:

```text
.git
node_modules
.env
.env.*
build
dist
.next
*.swp
*~
```

Ignore patterns must be relative and conform to the glob syntax supported by 
Go's [`filepath.Match`](https://pkg.go.dev/path/filepath@go1.27.5#Match).

Patterns without path separators are matched against file or directory names at any depth within the watched root directory.

For example:

| Pattern | Matches | Does not match |
| --- | --- | --- |
| `node_modules` | `node_modules`, `src/node_modules` | `node_modules_backup` |
| `*.css` | `main.css`, `assets/main.css` | `main.css.bak` |
| `*.swp` | `file.swp`, `src/file.swp` | `file.swp.txt` |
| `.git` | `.git`, `src/.git` | `.git.txt` |

Patterns containing path separators are matched against paths relative to the watched root directory.

For example, on Unix-like systems:

| Pattern | Matches | Does not match |
| --- | --- | --- |
| `assets/*.css` | `assets/main.css` | `assets/theme/main.css` |
| `src/generated` | `src/generated` | `lib/src/generated` |
| `public/temp` | `public/temp` | `src/public/temp` |
| `./.git` | `.git` | `src/.git` |
| `node_modules/` | `node_modules` | `src/node_modules` |
| `./node_modules/` | `node_modules` | `src/node_modules` |

A trailing path separator does not restrict a pattern to directories, but it does cause the 
pattern to be matched against root-relative paths.

Ignoring a directory prevents it and its descendants from being watched.

Ignore patterns do not need to match existing files or directories. Absolute patterns and malformed glob patterns are rejected.

> [!IMPORTANT]
> Ignore patterns only control filesystem monitoring. They do not restrict HTTP access to files within the serving directory.

### Multi-value flags

The `--ignore` option accepts comma-separated values, repeated occurrences, or a combination of both. 
The first occurrence replaces the default values, while subsequent occurrences append to the accumulated values.

For example, the following two commands are equivalent:

```sh
lvs --ignore '.git, node_modules, *.swp'
lvs --ignore .git --ignore node_modules --ignore '*.swp'
```

An empty value clears all accumulated ignore patterns, including the defaults:

```sh
lvs --ignore ""
```

Values specified after an empty occurrence are accumulated normally.

Whitespace surrounding individual values is ignored. Empty values within comma-separated lists are rejected.

Wildcard patterns should be quoted to prevent shell expansion. 

## Live reloading

### Reload behavior

Each connected browser client independently determines the appropriate reload action based on 
how the changed files relate to its current document.

| Changed file | Behavior |
| --- | --- |
| Current HTML document | Full-page reload |
| Direct JavaScript dependency | Full-page reload |
| Detected indirect JavaScript dependency | Full-page reload |
| Directly referenced external stylesheet | Refresh the affected stylesheet |
| CSS dependency imported by an external stylesheet | Refresh all affected root stylesheets |
| CSS dependency imported by an inline `<style>` element | Full-page reload |
| Unrelated or unsupported file | No action |

Full-page reloads take precedence over stylesheet refreshes. If any change within a batch requires a full-page reload, 
no individual stylesheet refreshes are performed.

### JavaScript dependencies

JavaScript dependencies are detected through script elements in the current document and resource timing entries 
recorded by the browser's [`Performance API`](https://developer.mozilla.org/en-US/docs/Web/API/Performance).

This allows `lvs` to detect directly referenced scripts/modules as well as many indirectly loaded JavaScript modules.

Both `.js` and `.mjs` files are supported.

Note that JavaScript dependency detection is best-effort, as browsers do not expose a complete JavaScript 
dependency graph and resource timing entries may be unavailable.

### CSS dependencies

CSS dependencies are detected through stylesheet `<link>` elements, inline `<style>` elements, and the CSSOM.

CSS `@import` rules are recursively inspected to detect nested dependencies. 
For example, consider the following dependency hierarchy:

```text
index.html
└── main.css
    ├── layout.css
    └── theme.css
        └── colors.css
```

A change to `colors.css` causes `main.css` to be refreshed without reloading the entire document.

If multiple root stylesheets that are directly referenced by the document depend on the changed file, 
all affected root stylesheets are refreshed. Each is refreshed at most once per batch, 
even if multiple of its dependencies have changed.

Stylesheets are refreshed by updating their link urls with a cache-busting query parameter.

Changes to CSS dependencies imported through inline `<style>` elements trigger a full-page reload instead.

Directly referenced stylesheets can be detected even if they have not loaded successfully. 

Stylesheet rules that cannot be inspected due to browser security restrictions are skipped.

### Communication protocol

`lvs` uses Server-Sent Events (SSE) to notify connected browser clients of filesystem changes.

Clients establish a connection to the following endpoint:

```http
GET /_lvs/sse
```

Each notification contains a JSON object representing a batch of changed files:

```json
{
    "files": [
        "/index.html",
        "/css/style.css",
        "/js/main.js"
    ]
}
```

The protocol defines the following properties:

- File paths are escaped, root-relative url paths without query parameters or fragments.
- Each file path appears at most once per batch.
- The order of file paths within a batch is unspecified.
- Filesystem operation types are not included in the notification.
- Notifications are delivered on a best-effort basis.

Notifications missed during a connection interruption or a broadcast delivery timeout are not replayed. 
A more robust notification delivery mechanism may be planned for a future release.

## Browser client

The browser client is written in TypeScript, compiled into JavaScript, and embedded into the Go executable using `go:embed`.

The generated JavaScript is included in the repository, so the TypeScript compiler is only required 
when modifying and rebuilding the browser client.

To regenerate the JavaScript after modifying the TypeScript source, run:

```sh
go generate ./internal/client/
```

## Testing

The existing tests cover:

- Root directory resolution.
- Filesystem-to-URL path conversion.
- Ignore pattern matching and validation.
- Multi-value flag parsing.
- Function debouncing.

Automated test coverage for the remaining components is planned.

## Roadmap

Planned improvements include:

- Markdown previews with live reloading.
- Expanded automated test coverage.
- More robust notification delivery.
- Additional installation methods.

## Acknowledgments

Filesystem monitoring is implemented using [fsnotify](https://github.com/fsnotify/fsnotify).

## License
This project is licensed under the GNU General Public License v3.0 (GPL-3.0). See the [LICENSE](LICENSE) file for details.
