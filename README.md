# doer-wtfutil-module

[![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![wtfutil](https://img.shields.io/badge/wtfutil-module-blue)](https://github.com/wtfutil/wtf)

A lightweight, idiomatic Go module for [wtfutil](https://github.com/wtfutil/wtf) that integrates with an unauthenticated [Doer](https://github.com/octopus-harness/doer) instance to surface real-time **done** vs. **not done** todo metrics and per-list progress directly in your terminal dashboard.

## Widget Preview

```text
┌─ Doer ───────────────────────────────────────┐
│ Total: 12 done / 5 not done (17 total)       │
│                                              │
│ Work: 8/10 done                              │
│ Personal: 4/7 done                           │
└──────────────────────────────────────────────┘
```

## Key Features

- **Aggregated & Per-List Metrics**: Displays global completion counts alongside a per-list breakdown formatted with `tview` color tags.
- **Zero-Dependency Core**: Built purely on the Go standard library (`net/http`, `context`, `encoding/json`, `strings`).
- **Context-Aware & Resilient**: Supports `context.Context` cancellation/timeouts and renders clean, non-crashing error states inside the widget.
- **Automated `wtfutil` Integration**: Includes an `install.sh` script that wires the module into `$WTFUTIL_DIR/modules/doer/`, registers it in `widget_maker.go`, and rebuilds `wtf`.

## Architecture Overview

| File | Responsibility |
| :--- | :--- |
| `client.go` | HTTP client for fetching and aggregating Doer todo lists and items. |
| `widget.go` | `Widget` lifecycle, `tview`-formatted `RenderSummary`, and `RenderError` rendering. |
| `settings.go` | Environment-driven configuration (`DOER_REMOTE_URL`) and widget defaults. |
| `client_test.go` | Unit tests using `net/http/httptest` to verify API parsing, aggregation, and error handling. |
| `install.sh` | Idempotent installer that copies the module into `wtfutil`, registers it, and runs `go install .`. |

## Quick Start & Configuration

### 1. Set the Doer Endpoint

Export `DOER_REMOTE_URL` in your shell environment:

```bash
export DOER_REMOTE_URL="http://localhost:3000"
```

### 2. Install into `wtfutil`

Run the included install script (defaults to `/Users/leonid/src/wtfutil`; override with `WTFUTIL_DIR`):

```bash
./install.sh
```

### 3. Configure `wtfutil`

Add the `doer` module to your `wtfutil` `config.yml`:

```yaml
wtf:
  mods:
    doer:
      enabled: true
      position:
        top: 0
        left: 0
        height: 2
        width: 2
      refreshInterval: 300
```

## Testing

Run the unit test suite:

```bash
go test -v ./...
```
