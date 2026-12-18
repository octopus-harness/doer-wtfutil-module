#!/usr/bin/env bash
set -euo pipefail

WTFUTIL_DIR="${WTFUTIL_DIR:-/Users/leonid/src/wtfutil}"
MODULE_DIR="$WTFUTIL_DIR/modules/doer"
WIDGET_MAKER="$WTFUTIL_DIR/app/widget_maker.go"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ ! -d "$WTFUTIL_DIR" ]]; then
  echo "Error: wtfutil directory not found at $WTFUTIL_DIR" >&2
  exit 1
fi

echo "Installing doer module into $MODULE_DIR..."
mkdir -p "$MODULE_DIR"
cp "$SCRIPT_DIR/client.go" "$MODULE_DIR/client.go"
cp "$SCRIPT_DIR/settings.go" "$MODULE_DIR/settings.go"
cp "$SCRIPT_DIR/widget.go" "$MODULE_DIR/widget.go"
cp "$SCRIPT_DIR/wtfutil/wtfutil_widget.go" "$MODULE_DIR/wtfutil_widget.go"

if ! grep -q '"github.com/wtfutil/wtf/modules/doer"' "$WIDGET_MAKER"; then
  echo "Registering doer import in $WIDGET_MAKER..."
  python3 - "$WIDGET_MAKER" <<'PY'
import sys

path = sys.argv[1]
with open(path, "r", encoding="utf-8") as f:
    src = f.read()

import_target = '\t"github.com/wtfutil/wtf/modules/clocks"\n'
import_insert = import_target + '\t"github.com/wtfutil/wtf/modules/doer"\n'
if import_target not in src:
    raise SystemExit("Could not find clocks import anchor in widget_maker.go")
src = src.replace(import_target, import_insert, 1)

case_target = '\tcase "clocks":\n\t\tsettings := clocks.NewSettingsFromYAML(moduleName, moduleConfig, config)\n\t\twidget = clocks.NewWidget(tviewApp, redrawChan, settings)\n'
case_insert = case_target + '\tcase "doer":\n\t\tsettings := doer.NewSettingsFromYAML(moduleName, moduleConfig, config)\n\t\twidget = doer.NewWtfWidget(tviewApp, redrawChan, settings)\n'
if case_target not in src:
    raise SystemExit("Could not find clocks case anchor in widget_maker.go")
src = src.replace(case_target, case_insert, 1)

with open(path, "w", encoding="utf-8") as f:
    f.write(src)
PY
else
  echo "doer already registered in $WIDGET_MAKER"
fi

echo "Building and installing wtf..."
(cd "$WTFUTIL_DIR" && go install .)
echo "Done! Installed wtf to $(command -v wtf)"
