#!/usr/bin/env bash
# Oneshot-Recon – Copyright (C) 2025 Fitzy <zamawipan@gmail.com>
# Lisensi: GNU GPLv3 – lihat file LICENSE

#!/usr/bin/env bash

set -euo pipefail

# ---------- Colors ----------
log()  { echo -e "\033[1;36m[+] $*\033[0m"; }
warn() { echo -e "\033[1;33m[!] $*\033[0m"; }
err()  { echo -e "\033[1;31m[-] $*\033[0m"; }

# ---------- Detect OS / ARCH ----------
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$(uname -m)" in
  x86_64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  armv7l)  ARCH="arm" ;;
  *) err "Unsupported arch"; exit 1 ;;
esac

case "$OS" in
  linux|darwin) ;;
  *) err "Unsupported OS: $OS"; exit 1 ;;
esac

log "OS=$OS, ARCH=$ARCH"

# ---------- Ensure Go & jq ----------
DEPS=(git curl build-essential golang-go jq)

if command -v apt-get &>/dev/null; then
    log "Updating APT & installing base packages ..."
    sudo apt-get update -qq && sudo apt-get upgrade -y
    sudo apt-get install -y "${DEPS[@]}"

elif command -v yum &>/dev/null; then
    log "Updating YUM & installing base packages ..."
    sudo yum update -y
    sudo yum groupinstall -y "Development Tools"
    sudo yum install -y git curl golang jq

elif command -v dnf &>/dev/null; then
    log "Updating DNF & installing base packages ..."
    sudo dnf update -y
    sudo dnf groupinstall -y "Development Tools"
    sudo dnf install -y git curl golang jq

elif command -v brew &>/dev/null; then
    log "Updating Homebrew & installing base packages ..."
    brew update
    brew install git curl go jq

else
    err "Package manager not recognized; please install git, curl, build-essential, golang-go and jq manually"
    exit 1
fi

# ---------- Directories ----------
INSTALL_DIR="${HOME}/recon-tools"
BIN_DIR="${INSTALL_DIR}/bin"

# ---------- Tools to install ----------
declare -A TOOLS=(
  [subfinder]="github.com/projectdiscovery/subfinder/v2/cmd/subfinder@latest"
  [httpx]="github.com/projectdiscovery/httpx/cmd/httpx@latest"
  [nuclei]="github.com/projectdiscovery/nuclei/v3/cmd/nuclei@latest"
  [dalfox]="github.com/hahwul/dalfox/v2@latest"
  [katana]="github.com/projectdiscovery/katana/cmd/katana@latest"
)

# ---------- Install ----------
for tool in "${!TOOLS[@]}"; do
  if [[ -x "${BIN_DIR}/${tool}" ]]; then
    warn "${tool} already exists – skipping"
    continue
  fi

  log "Installing ${tool} ..."
  GOBIN="${BIN_DIR}" go install "${TOOLS[$tool]}"
done

export PATH="${BIN_DIR}:$PATH"

# ----------------- Scanning For Directory Templates Nuclei------------------
TEMPLATES_DIR="${HOME}/nuclei-templates"
if [[ ! -d "$TEMPLATES_DIR" ]]; then
    log "Template missing, deleting cache & re-cloning ..."
    rm -rf ~/.local/share/nuclei-templates-cache
    git clone --depth 1 https://github.com/projectdiscovery/nuclei-templates.git "$TEMPLATES_DIR"
fi

# ---------- Download / update nuclei-templates ----------
log "Updating nuclei-templates via 'nuclei -ut' ..."
export PATH="${BIN_DIR}:$PATH"
nuclei -ut -timeout 120  

# ---------- PATH helper ----------
SHELL_NAME="$(basename "$SHELL")"
case "$SHELL_NAME" in
  bash) RC="${HOME}/.bashrc" ;;
  zsh)  RC="${HOME}/.zshrc" ;;
  *)    RC="${HOME}/.profile" ;;
esac

PATHEXP="export PATH=${BIN_DIR}:\$PATH"
grep -qxF "$PATHEXP" "$RC" 2>/dev/null || echo "$PATHEXP" >> "$RC"

log "Done!  Run:  source ${RC}"