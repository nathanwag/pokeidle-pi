#!/bin/sh
# Compila para o servidor (arm64, sem CGO), envia o executável, as extensões e as units, e roda deploy/install.sh lá.
# Uso: POKEIDLE_HOST=<host SSH do servidor> sh scripts/deploy.sh
set -eu
cd "$(dirname "$0")/.."
host=${POKEIDLE_HOST:?defina POKEIDLE_HOST com o host SSH do servidor (ver README)}
[ -f extensao/hunt/manifest.json ] || { echo "Falta o /hunt em extensao/hunt (ver README, Requisitos)." >&2; exit 1; }
export PATH="/c/Program Files/Go/bin:$PATH"
go test ./...
mkdir -p bin/arm64
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags=-s -o bin/arm64/pokeidle ./cmd/pokeidle

ssh "$host" "mkdir -p ~/apps/pokeidle/deploy ~/apps/pokeidle/extensoes"
scp -q bin/arm64/pokeidle "$host":~/apps/pokeidle/pokeidle.new
scp -q deploy/* "$host":~/apps/pokeidle/deploy/
scp -q deploy/chromium-conta "$host":~/apps/pokeidle/chromium-conta
ssh "$host" "rm -rf ~/apps/pokeidle/extensoes/deck ~/apps/pokeidle/extensoes/hunt"
# As duas extensões saem desta pasta: deck (do repositório, com os scripts do Deck) e hunt (o /hunt, cópia local fora do git).
scp -q -r extensao/deck extensao/hunt "$host":~/apps/pokeidle/extensoes/
ssh "$host" "mv ~/apps/pokeidle/pokeidle.new ~/apps/pokeidle/pokeidle && sh ~/apps/pokeidle/deploy/install.sh && echo \"pokeidle no servidor: tela \$(systemctl is-active pokeidle-tela), painel \$(systemctl is-active pokeidle-painel)\""
# O Chromium só lê a extensão ao abrir (o ⟳ do cabeçalho só recarrega a página): as contas abertas pegam a extensão
# nova reiniciando o navegador (sudo systemctl restart pokeidle@N) ou à meia-noite, se tiverem fechado.
echo "Extensão nova: reinicie as contas abertas para pegar (sudo systemctl restart pokeidle@N)."
