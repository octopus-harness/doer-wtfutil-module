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

Run the included install script (defaults to `/Users/leonid/src/wtfutil`, override with `WTFUTIL_DIR`):

```bash
./install.sh
```

This copies the module into `$WTFUTIL_DIR/modules/doer/`, registers `doer` in `$WTFUTIL_DIR/app/widget_maker.go`, and runs `go install .` to update `wtf`.

## Testing

```bash
go test -v ./...
```
