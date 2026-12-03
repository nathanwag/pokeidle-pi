#!/bin/sh
# Compila para o servidor (arm64, sem CGO), envia o executável, as extensões e as units, e roda deploy/install.sh lá.
# Uso: sh scripts/deploy.sh
set -eu
cd "$(dirname "$0")/.."
export PATH="/c/Program Files/Go/bin:$PATH"
go test ./...
mkdir -p bin/arm64
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags=-s -o bin/arm64/pokeidle ./cmd/pokeidle

ssh servidor "mkdir -p ~/apps/pokeidle/deploy ~/apps/pokeidle/extensoes"
scp -q bin/arm64/pokeidle server:~/apps/pokeidle/pokeidle.new
scp -q deploy/* servidor:~/apps/pokeidle/deploy/
scp -q deploy/chromium-conta servidor:~/apps/pokeidle/chromium-conta
scp -q -r extensao/deck servidor:~/apps/pokeidle/extensoes/
# O /hunt (extensão da Chrome Web Store, fora deste repositório) fica junto do atalho do PC, copiado do PokeIdle Deck
# antes de ele ser desinstalado. Sem a pasta, o servidor segue com a cópia que já tem.
hunt="$LOCALAPPDATA/Programs/PokeIdleServer/extensoes/hunt"
if [ -f "$hunt/manifest.json" ]; then
  ssh servidor "rm -rf ~/apps/pokeidle/extensoes/hunt"
  scp -q -r "$hunt" servidor:~/apps/pokeidle/extensoes/hunt
fi
ssh servidor "mv ~/apps/pokeidle/pokeidle.new ~/apps/pokeidle/pokeidle && sh ~/apps/pokeidle/deploy/install.sh && echo \"pokeidle no servidor: tela \$(systemctl is-active pokeidle-tela), painel \$(systemctl is-active pokeidle-painel)\""
# O Chromium só lê a extensão ao abrir: as contas abertas pegam o cabeçalho novo no próximo ⟳ do navegador
# (sudo systemctl restart pokeidle@N) ou à meia-noite, se tiverem fechado.
echo "Extensão nova: reinicie as contas abertas para pegar (sudo systemctl restart pokeidle@N)."
