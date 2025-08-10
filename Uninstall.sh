#!/usr/bin/env bash
# Oneshot-Recon – Copyright (C) 2025 Fitzy <zamawipan@gmail.com>
# Lisensi: GNU GPLv3 – lihat file LICENSE

# Uninstall.sh

#!/usr/bin/env bash
# Usage: ./Uninstall.sh

set -euo pipefail

# ---------- Colors ----------
log()  { echo -e "\033[1;36m[+] $*\033[0m"; }
warn() { echo -e "\033[1;33m[!] $*\033[0m"; }
err()  { echo -e "\033[1;31m[-] $*\033[0m"; }

# ---------- Variables ----------
INSTALL_DIR="${HOME}/recon-tools"
BIN_DIR="${INSTALL_DIR}/bin"
TOOLS=("subfinder" "httpx" "nuclei" "dalfox" "katana")

# ---------- Remove binaries ----------
for tool in "${TOOLS[@]}"; do
  if [[ -x "${BIN_DIR}/${tool}" ]]; then
    log "Removing ${tool} ..."
    rm -f "${BIN_DIR}/${tool}"
  else
    warn "${tool} not found in ${BIN_DIR} – skipping"
  fi
done

# ---------- Remove directory ----------
if [[ -d "$INSTALL_DIR" ]]; then
  log "Removing directory: $INSTALL_DIR"
  rm -rf "$INSTALL_DIR"
else
  warn "$INSTALL_DIR does not exist – skipping"
fi

# ---------- Remove PATH export ----------
SHELL_NAME="$(basename "$SHELL")"
case "$SHELL_NAME" in
  bash) RC="${HOME}/.bashrc" ;;
  zsh)  RC="${HOME}/.zshrc" ;;
  *)    RC="${HOME}/.profile" ;;
esac

PATHEXP="export PATH=${BIN_DIR}:\$PATH"
if grep -qxF "$PATHEXP" "$RC"; then
  log "Removing PATH export from $RC"
  sed -i "\|$PATHEXP|d" "$RC"
else
  warn "PATH export not found in $RC – skipping"
fi

# ---------- Optional: Remove nuclei templates ----------
NUCLEI_TEMPLATES_DIR="${HOME}/.local/share/nuclei-templates"
if [[ -d "$NUCLEI_TEMPLATES_DIR" ]]; then
  read -rp "Remove nuclei-templates directory? ($NUCLEI_TEMPLATES_DIR) [y/N]: " confirm
  if [[ "$confirm" =~ ^[Yy]$ ]]; then
    log "Removing nuclei-templates ..."
    rm -rf "$NUCLEI_TEMPLATES_DIR"
  fi
fi

log "✅ Uninstall complete. Please restart your shell or run: source $RC"