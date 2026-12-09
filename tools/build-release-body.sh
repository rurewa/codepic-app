#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:?usage: build-release-body.sh <tag>}"
NOTES_DIR="docs/release-notes/${VERSION}"

if [[ ! -d "$NOTES_DIR" ]]; then
  echo "error: release notes not found for ${VERSION} in ${NOTES_DIR}" >&2
  exit 1
fi

OUT="release-body.md"
: > "$OUT"

# Языковая навигация
cat >> "$OUT" <<'EOF'
[English](#english) | [Русский](#russian) | [中文](#chinese)

---

EOF

append_lang() {
  local lang_file="$1"
  local anchor="$2"
  local heading="$3"

  if [[ ! -s "$NOTES_DIR/$lang_file" ]]; then
    echo "warning: $NOTES_DIR/$lang_file is empty or missing, skipping" >&2
    return
  fi

  printf '<a id="%s"></a>\n\n# %s\n\n' "$anchor" "$heading" >> "$OUT"
  cat "$NOTES_DIR/$lang_file" >> "$OUT"
  printf '\n\n---\n\n' >> "$OUT"
}

append_lang en.md english "English"
append_lang ru.md russian "Русский"
append_lang zh.md chinese "中文"

# Убираем последний разделитель
sed -i -e :a -e '/^\n*$/{$d;N;ba' -e '}' "$OUT" 2>/dev/null || true

echo "✓ wrote $OUT"
wc -l "$OUT"