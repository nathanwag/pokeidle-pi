#!/bin/sh
# Roda no servidor (pelo scripts/deploy.sh). Idempotente: pacotes, linger, units e pastas. Não habilita contas:
# isso é `sudo systemctl enable pokeidle@N` (ver README).
set -eu
app=$HOME/apps/pokeidle

faltam=""
for p in tigervnc-standalone-server openbox; do
  dpkg -s "$p" >/dev/null 2>&1 || faltam="$faltam $p"
done
if [ -n "$faltam" ]; then
  sudo apt-get update -qq
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends $faltam
fi
snap list chromium >/dev/null 2>&1 || sudo snap install chromium

# Sem linger, /run/user/1000 some quando ninguém está logado por SSH, e o Chromium (snap) precisa dele.
[ "$(loginctl show-user usuario -p Linger --value 2>/dev/null)" = yes ] || sudo loginctl enable-linger usuario

# Sem barra de tarefas, janela minimizada some: o openbox fica sem o botão de minimizar (I do titleLayout).
mkdir -p "$HOME/.config/openbox"
[ -f "$HOME/.config/openbox/rc.xml" ] || cp /etc/xdg/openbox/rc.xml "$HOME/.config/openbox/rc.xml"
sed -i 's#<titleLayout>NLIMC</titleLayout>#<titleLayout>NLMC</titleLayout>#' "$HOME/.config/openbox/rc.xml"
DISPLAY=:1 openbox --reconfigure 2>/dev/null || true

mkdir -p "$HOME/data/pokeidle"
chmod +x "$app/chromium-conta" "$app/pokeidle"

for u in pokeidle-tela.service pokeidle-janelas.service pokeidle@.service pokeidle-vigia.service \
         pokeidle-ensure.service pokeidle-ensure.timer; do
  sudo install -m 644 "$app/deploy/$u" "/etc/systemd/system/$u"
done
sudo systemctl daemon-reload
sudo systemctl enable --now pokeidle-tela.service pokeidle-janelas.service pokeidle-vigia.service pokeidle-ensure.timer
sudo systemctl restart pokeidle-vigia.service
