#!/bin/sh
# Roda no servidor (pelo scripts/deploy.sh). Idempotente: pacotes, linger, units e pastas. Não habilita contas:
# isso é o ⏻ do quadro da conta ou `sudo systemctl enable pokeidle@N` (ver docs/arquitetura.md).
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

usuario=$(id -un)
# Sem linger, /run/user/<uid> some quando ninguém está logado por SSH, e o Chromium (snap) precisa dele.
[ "$(loginctl show-user "$usuario" -p Linger --value 2>/dev/null)" = yes ] || sudo loginctl enable-linger "$usuario"

# Janelas sem moldura, como os painéis do Deck: os quadros cabem certinho na tela, e sem botão de minimizar
# (sem barra de tarefas, janela minimizada some).
rc=$HOME/.config/openbox/rc.xml
mkdir -p "$HOME/.config/openbox"
[ -f "$rc" ] || cp /etc/xdg/openbox/rc.xml "$rc"
sed -i 's#<titleLayout>NLIMC</titleLayout>#<titleLayout>NLMC</titleLayout>#' "$rc"
# Só o jogo e o fundo do deck (a classe das janelas --app do Chromium); popups, como a página de voto, ficam com
# moldura e ✕. O fundo fica maximizado e sempre atrás: acompanha a tela quando o visualizador muda de tamanho.
sed -i '/pokeidle: sem moldura/d' "$rc"
sed -i 's#</applications>#  <!-- pokeidle: sem moldura --><application name="pokeidle.io__app"><decor>no</decor></application><application name="127.0.0.1__deck.html"><decor>no</decor><maximized>yes</maximized><layer>below</layer><skip_taskbar>yes</skip_taskbar></application>\n</applications>#' "$rc"
DISPLAY=:1 openbox --reconfigure 2>/dev/null || true

mkdir -p "$HOME/data/pokeidle"
chmod +x "$app/chromium-conta" "$app/pokeidle"

# O vigia virou parte do pokeidle-painel (pokeidle serve), e a barra virou o fundo do deck (pokeidle-deck).
for antiga in pokeidle-vigia pokeidle-barra; do
  if [ -f "/etc/systemd/system/$antiga.service" ]; then
    sudo systemctl disable --now "$antiga.service" || true
    sudo rm -f "/etc/systemd/system/$antiga.service"
  fi
done

for u in pokeidle-tela.service pokeidle-janelas.service pokeidle@.service pokeidle-painel.service \
         pokeidle-deck.service pokeidle-ensure.service pokeidle-ensure.timer; do
  # As units vêm com @USUARIO@, @HOME@ e @UID@: valem para quem roda a instalação.
  sed -e "s#@USUARIO@#$usuario#g" -e "s#@HOME@#$HOME#g" -e "s#@UID@#$(id -u)#g" "$app/deploy/$u" >"$app/deploy/$u.pronta"
  sudo install -m 644 "$app/deploy/$u.pronta" "/etc/systemd/system/$u"
  rm -f "$app/deploy/$u.pronta"
done
sudo systemctl daemon-reload
sudo systemctl enable --now pokeidle-tela.service pokeidle-janelas.service pokeidle-painel.service \
  pokeidle-deck.service pokeidle-ensure.timer
sudo systemctl restart pokeidle-painel.service pokeidle-deck.service
