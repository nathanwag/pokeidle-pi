#!/bin/sh
# Roda no servidor (pelo scripts/deploy.sh). Idempotente: pacotes, linger, units e pastas. Não habilita contas:
# isso é o ⏻ da barra ou `sudo systemctl enable pokeidle@N` (ver README).
set -eu
app=$HOME/apps/pokeidle

faltam=""
for p in tigervnc-standalone-server openbox fonts-inter; do
  dpkg -s "$p" >/dev/null 2>&1 || faltam="$faltam $p"
done
if [ -n "$faltam" ]; then
  sudo apt-get update -qq
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends $faltam
fi
snap list chromium >/dev/null 2>&1 || sudo snap install chromium

# Sem linger, /run/user/1000 some quando ninguém está logado por SSH, e o Chromium (snap) precisa dele.
[ "$(loginctl show-user usuario -p Linger --value 2>/dev/null)" = yes ] || sudo loginctl enable-linger usuario

# Janelas sem moldura, como os painéis do Deck: a barra e a grade cabem certinho na tela, e sem botão de minimizar
# (sem barra de tarefas, janela minimizada some).
rc=$HOME/.config/openbox/rc.xml
mkdir -p "$HOME/.config/openbox"
[ -f "$rc" ] || cp /etc/xdg/openbox/rc.xml "$rc"
sed -i 's#<titleLayout>NLIMC</titleLayout>#<titleLayout>NLMC</titleLayout>#' "$rc"
# Só o jogo e a barra (a classe das janelas --app do Chromium); popups, como a página de voto, ficam com moldura e ✕.
sed -i '/pokeidle: sem moldura/d' "$rc"
sed -i 's#</applications>#  <!-- pokeidle: sem moldura --><application name="pokeidle.io__app"><decor>no</decor></application><application name="127.0.0.1__barra.html"><decor>no</decor></application>\n</applications>#' "$rc"
DISPLAY=:1 openbox --reconfigure 2>/dev/null || true

mkdir -p "$HOME/data/pokeidle"
chmod +x "$app/chromium-conta" "$app/pokeidle"

# O vigia virou parte do pokeidle-painel (pokeidle serve).
if [ -f /etc/systemd/system/pokeidle-vigia.service ]; then
  sudo systemctl disable --now pokeidle-vigia.service || true
  sudo rm -f /etc/systemd/system/pokeidle-vigia.service
fi

for u in pokeidle-tela.service pokeidle-janelas.service pokeidle@.service pokeidle-painel.service \
         pokeidle-barra.service pokeidle-ensure.service pokeidle-ensure.timer; do
  sudo install -m 644 "$app/deploy/$u" "/etc/systemd/system/$u"
done
sudo systemctl daemon-reload
sudo systemctl enable --now pokeidle-tela.service pokeidle-janelas.service pokeidle-painel.service \
  pokeidle-barra.service pokeidle-ensure.timer
sudo systemctl restart pokeidle-painel.service pokeidle-barra.service
