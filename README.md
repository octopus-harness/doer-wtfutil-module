# doer-wtfutil-module

A Go module for [wtfutil](https://github.com/wtfutil/wtf) that connects to an unauthenticated [Doer](https://github.com/octopus-harness/doer) instance and displays total **done** vs. **not done** todo counts across all lists, along with a per-list breakdown.

## Configuration

Set `DOER_REMOTE_URL` in your environment:

```bash
export DOER_REMOTE_URL="http://localhost:3000"
```

Example `wtfutil` `config.yml` entry:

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

## Integration into `wtfutil`

1. Import `github.com/octopus-harness/doer-wtfutil-module` (or copy the package into `modules/doer/`).
2. In your `wtfutil` widget wrapper, embed `view.TextWidget` and call `widget.Content(context.Background())` inside `Refresh()` to update the view via `Redraw`.
3. Register the module in `app/widget_maker.go`.

## Testing

```bash
go test -v ./...
```
