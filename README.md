# JSON Comparer

A lightweight web tool for diffing two JSON documents side-by-side. Paste two blobs, click **Compare**, and get a structured breakdown of every difference grouped by category.

## Intent

JSON Comparer exists to make JSON diffing fast and readable without relying on external services or heavyweight tooling. It is a single self-contained binary: start it, open a browser, done.

## Architecture

```
comparer/
├── main.go            # HTTP server + /compare endpoint
├── compare/
│   ├── compare.go     # Recursive diff engine
│   └── compare_test.go
└── static/            # Embedded frontend (served from binary)
    ├── index.html
    ├── style.css
    └── app.js
```

The application has two layers:

**Backend** — a Go HTTP server with a single `POST /compare` endpoint. It accepts `{"a":"<json>","b":"<json>"}`, runs the diff engine, and returns a JSON array of `DiffEntry` objects. The `static/` directory is embedded into the binary at compile time via `//go:embed`, so there are no external files to distribute.

**Frontend** — vanilla HTML/CSS/JS. The two-column textarea layout sends the inputs to `/compare` and renders the diff grouped by category in a fixed order: missing keys, type mismatches, value mismatches, then array mismatches.

**Diff engine** (`compare` package) — a recursive walker that handles three value shapes:
- **Objects** — walks the union of all keys and recurses.
- **Arrays** — walks both arrays index-by-index up to the longer length.
- **Scalars** — checks type equality (via `reflect.TypeOf`) then value equality (via `reflect.DeepEqual`).

Paths are reported in dot-notation (`user.address.city`) with bracket notation for array indices (`tags[2]`).

### Diff categories

| Kind | Meaning |
|---|---|
| `missing_in_b` | Key present in A but absent in B |
| `missing_in_a` | Key present in B but absent in A |
| `type_mismatch` | Same path, different Go types |
| `value_mismatch` | Same path and type, different value |
| `array_mismatch` | Array elements differ at a given index |

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go (stdlib only, no third-party dependencies) |
| HTTP server | `net/http` (standard library) |
| Asset embedding | `embed.FS` (standard library) |
| Frontend | Vanilla HTML5 / CSS3 / ES2020 (no frameworks) |

## Usage

```bash
# Build
go build -o comparer .

# Run (default port 5060)
./comparer

# Custom port
./comparer -port 8080
```

Open `http://localhost:5060` in a browser, paste JSON into each panel, and click **Compare**.

The **Pretty Print** button on each panel formats the raw input before comparing, which helps catch stray whitespace or formatting differences.

## API

```
POST /compare
Content-Type: application/json

{"a": "<json string>", "b": "<json string>"}
```

Response: `200 OK` with a JSON array of diff entries, or `400 Bad Request` with `{"error":"..."}` if either input is invalid JSON.

```json
[
  {
    "path": "user.name",
    "kind": "value_mismatch",
    "valueA": "Alice",
    "valueB": "Bob"
  }
]
```

An empty array (`[]`) means the two documents are identical.
