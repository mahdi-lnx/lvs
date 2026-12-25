# lvs

A lightweight and configurable CLI dev server with dependency-aware live reloading, written in Go and TypeScript.

`lvs` monitors filesystem changes and notifies connected browser clients using Server-Sent Events (SSE). 
Rather than unconditionally reloading the browser whenever a file changes, it determines whether the changed 
files are dependencies of the current document and performs the appropriate reload.

It is intended for local web development without requiring a frontend framework, bundler, or project-specific configuration.

> [!NOTE]
> This project is under active development.
> Core functionality is implemented and functional, however automated test coverage is still being expanded.

## Features

- **Static file serving** — serves files from a configurable root directory and automatically injects a live-reload script into HTML documents.
- **Dependency-aware live reloading** — reloads the current document only when a relevant HTML, JavaScript, or CSS dependency changes.
- **Selective stylesheet refreshing** — reloads affected stylesheets without refreshing the entire document, preserving the current page's state.
- **Nested CSS dependency detection** — recursively traverses CSS imports and identifies all affected root stylesheet elements.
- **Debounced event batching** — accumulates filesystem events and deduplicates repeated changes to the same file before notifying clients.
- **Recursive filesystem watching** — monitors newly created and existing subdirectories with configurable ignore patterns.
- **Concurrent event broadcasting** — distributes file-change notifications to multiple connected browser clients using SSE.
- **Configuration validation** — rejects invalid command-line arguments and malformed ignore patterns.
- **Graceful shutdown** — coordinates the termination of the HTTP server, filesystem watcher, and active SSE connections.
- **Structured logging** — provides diagnostic information with optional debug-level logging.
- **Standalone executable** — embeds the compiled TypeScript client directly into the Go executable, requiring no Node.js or npm dependencies at runtime.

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

Make the server accessible to other devices on the local network:

```sh
lvs --hostname 0.0.0.0 --port 8080
```

> [!IMPORTANT]
> Binding the server to a network-accessible interface may expose files within the serving directory to other devices.
> LVS is intended for local development and is not designed to be used as a production web server.

Watch only the specified directory without recursively watching its subdirectories:

```sh
lvs --recursive=false
```

Serve a directory with a 300-millisecond reload delay and verbose logging:

```sh
lvs --watch ./website --reload-delay 300ms --verbose
```

Specify custom filesystem ignore patterns:

```sh
lvs --ignore '.git,node_modules,*.swp,*~'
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
| `--port` | `5173` | TCP port, between 0 and 65535 (inclusive). Zero allows the OS to assign an available port |
| `--watch` | `.` | Root directory to serve and watch for filesystem changes |
| `--recursive` | `true` | Recursively watch non-ignored subdirectories |
| `--reload-delay` | `170ms` | Duration to wait after the last matching filesystem event before dispatching an event batch |
| `--ignore` | See below | File and directory patterns to exclude from filesystem monitoring |
| `--verbose` | `false` | Enable debug-level logging |
| `--help` | — | Display available command-line options |

Duration values supplied to `--reload-delay` follow Go's duration syntax, such as `170ms`, `500ms`, or `1s`.

> [!IMPORTANT]
> Positional arguments are not supported.

### A note on `--reload-delay`

A single file modification may generate multiple filesystem events, depending on the operating system and the editor used to modify the file.

Instead of immediately broadcasting each event, `lvs` accumulates events into batches, retaining only the latest event for each unique file path.

Each matching filesystem event resets the debounce timer. Once the specified duration has elapsed without further matching events, 
the accumulated batch is dispatched to connected clients.

This reduces unnecessary reloads while ensuring that changes to distinct files are not discarded during the debounce window.

Note that continuous filesystem activity may postpone the dispatch of a batch until a sufficiently long quiet period occurs.

### Ignore patterns

By default, `lvs` excludes the following patterns from filesystem monitoring:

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

Ignore patterns must be relative and conform to the glob syntax supported by Go's [`filepath.Match`](https://pkg.go.dev/path/filepath@go1.27.5#Match).

Patterns without path separators are matched against file or directory base names at any directory depth.

For example:

```text
node_modules
*.css
*.swp
```

Patterns containing path separators are evaluated relative to the watcher's root directory.

For example, on Unix-like systems:

```text
assets/*.css
src/generated
public/temp
```

Ignoring a directory prevents the recursive watcher from registering that directory and its descendants.

Ignore patterns do not need to correspond to existing files or directories. Absolute patterns and malformed glob patterns are rejected.

> [!IMPORTANT]
> Ignore patterns only control filesystem monitoring. They do not restrict HTTP access to files within the serving directory.

### Multi-value flags

The `--ignore` option accepts comma-separated values or repeated occurrences. Explicit values replace the defaults, and subsequent occurrences accumulate values.

For example, the following two commands are equivalent:

```sh
lvs --ignore '.git,node_modules,*.swp'
lvs --ignore .git --ignore node_modules --ignore '*.swp'
```

An empty value clears all accumulated ignore patterns:

```sh
lvs --ignore ""
```

Any values specified after an empty occurrence establish a new collection of ignore patterns.

Wildcard patterns should be quoted to prevent the shell from expanding them before they are passed to `lvs`.

## Live reload behavior

`lvs` determines the appropriate reload action based on the relationship between a changed file and the current document.

| Change | Behavior |
| --- | --- |
| Current HTML document | Full page reload |
| Direct JavaScript dependency | Full page reload |
| Detected indirect JavaScript dependency | Full page reload |
| External stylesheet | Stylesheet refresh |
| Imported CSS dependency via css's @import rule | Refresh all affected root stylesheets |
| CSS dependency of an inline style element | Full page reload |
| Unrelated or unsupported file | No action |

Full page reloads take precedence over stylesheet refreshes. If a batch contains changes requiring a full page reload, no individual stylesheet refreshes are performed.

### JavaScript dependencies

JavaScript dependencies are detected through script elements in the current document and resource entries recorded by the browser's 
[`Performance API`](https://developer.mozilla.org/en-US/docs/Web/API/Performance).

This allows `lvs` to detect directly referenced scripts/modules as well as many indirectly loaded JavaScript modules.

Both `.js` and `.mjs` files are supported.

Note that JavaScript dependency detection is best-effort, as browsers do not expose a complete JavaScript dependency graph and resource timing entries may be unavailable.

### CSS dependencies

CSS dependencies are detected through stylesheet link elements, inline style elements, and the CSSOM.

Nested CSS imports are searched recursively. For example, consider the following dependency hierarchy:

```text
index.html
└── main.css
    ├── layout.css
    └── theme.css
        └── colors.css
```

A change to `colors.css` causes `main.css` to be refreshed without reloading the entire document.

If multiple root stylesheets depend on the changed file, all affected stylesheets are refreshed. 
Each affected stylesheet is refreshed at most once per batch, even if multiple of its dependencies have changed.

Stylesheets are refreshed by updating their link urls with a cache-busting query parameter.

Directly referenced stylesheets can be detected even if they have not loaded successfully. 
Stylesheet rules that cannot be inspected due to browser security restrictions are skipped.

## More about the live reload protocol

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
        "/js/app.js"
    ]
}
```

The protocol defines the following properties:

- File paths are escaped, root-relative url paths without query parameters or fragments.
- Each file path appears at most once within a batch.
- The order of file paths within a batch is unspecified.
- Filesystem operation types are not included in the notification.
- Notifications are delivered on a best-effort basis.

The server is responsible for monitoring, batching, and broadcasting filesystem changes. 
While, the client is responsible for determining which changed files affect the current document and performing the appropriate reload.

Notifications missed during a connection interruption or a broadcast delivery timeout are not replayed. This behavior may change in the future for a more robust solution.

## A note about the development of the client script

The browser client is written in TypeScript and compiled into JavaScript, which is embedded into the Go executable using `go:embed`.

The generated JavaScript is included in the repository, meaning the TypeScript compiler is not required when installing or building `lvs` without modifying the browser client.

## Testing

The existing tests pass and cover:

- Filesystem path resolution.
- Filesystem-to-URL path conversion.
- Ignore pattern matching and validation.
- Multi-value flag parsing.
- Function debouncing.

Automated test coverage for the other packages is planned.

## Acknowledgments

Filesystem monitoring is implemented using [fsnotify](https://github.com/fsnotify/fsnotify).

The browser client relies only on native browser APIs, including EventSource, the Performance API.

## License
This project is licensed under the GNU General Public License v3.0 (GPL-3.0). See the [LICENSE](LICENSE) file for details.
