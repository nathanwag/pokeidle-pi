# PokeIdle Server

O [PokeIdle Deck](https://github.com/artbruno35/PokeIdleMulti) no servidor de casa: as 4 contas do pokeidle.io caçando 24 h no ULTRA, com recompra, fila de PvP e voto, enquanto o PC fica desligado. Cada conta é um Chromium com perfil próprio, num quadro da tela virtual (TigerVNC) que você abre do PC pelo atalho **PokeIdle Server** quando quiser.

## Como funciona

- **Tela virtual** (`pokeidle-tela`): um monitor de 1920×1080 que só existe na memória do servidor, com o openbox (`pokeidle-janelas`, janelas sem moldura). Não tem porta de rede: o VNC é um socket Unix (`/run/pokeidle/vnc.sock`), alcançado só pelo túnel SSH.
- **Fundo do deck** (`pokeidle-deck`, a janela de `http://127.0.0.1:3010/deck.html`, maximizada, sem moldura e sempre atrás), como o PokeIdle Multi: uma faixa em cima com o layout **Grade**/**Colunas**/**Ampliar 1–4** (na ampliada as outras seguem caçando fora da vista) e **⚡ ULTRA** de todas as contas abertas, e os 4 quadros já encaixados. A conta ligada cobre o quadro dela com a janela do jogo; a desligada, fechada ou em espera mostra o motivo e o **⏻ Iniciar** (abre esperando você entrar, se o jogo pedir login). A tela do servidor segue o tamanho da janela do visualizador (redimensionamento remoto): o fundo informa o tamanho novo e os quadros se reorganizam.
- **Uma unit por conta** (`pokeidle@N`): abre `https://pokeidle.io/app` no perfil `~/data/pokeidle/perfil-N`, no quadro dela, com zoom de 80% e as extensões (o cabeçalho informa ao jogo a altura sem ele, e o jogo se escala para caber, sem barra de rolagem):
  - `deck`: o cabeçalho da conta (`deck-ui.js`: estado, há quanto tempo está aberta, ⏻ desligar, ⟳ recarregar, 🛒 a janela de recompra do Deck, ⚔ fila de PvP — botão direito: tela e velocidade das partidas —, 🗳 voto no IdleHub, que aparece laranja quando liberado e abre a página de voto numa janela com ✕, e ⚡ ULTRA), a recompra (`recompra.js`), a fila de PvP (`pvp.js`) e os limites de quadros e de sprites copiados do PokeIdle Deck: 15 fps e sprites a 660 ms sem ninguém olhando (os do Deck do PC); 30 fps e 330 ms enquanto o visualizador está conectado, para navegar no jogo. O painel percebe o visualizador pelo socket do VNC (`/proc/net/unix`) em até 3 s (MIT; commit em `extensao/deck/ORIGEM`). O Chromium só lê a extensão ao abrir: depois de um deploy, reinicie as contas abertas;
  - `hunt`: o /hunt for PokeIdle (v1.0.23), guardado em `extensao/hunt` (copiado do PokeIdle Deck antes de desinstalá-lo, em 02/12/2026). É de terceiros e não tem licença publicada: o repositório fica privado (ver `extensao/hunt/ORIGEM`).
- **Painel** (`pokeidle-painel`, `pokeidle serve` em 127.0.0.1:3010): a API do fundo do deck, a ponte com os cabeçalhos dentro do jogo (um binding do CDP por conta, sem rede) e o vigia, que a cada minuto lê a página de cada conta aberta (pela porta de depuração do Chromium, só em 127.0.0.1) e:
  - "Conta aberta em outro lugar" → põe a conta **em espera** e fecha o navegador (não disputa a sessão com o PC);
  - tela de login em duas leituras seguidas → **em espera** ("o jogo pediu login");
  - manda `recompra-N.json` ao `recompra.js` e `pvp-N.json` ao `pvp.js` quando a página carrega ou quando o arquivo muda;
  - jogo preso na abertura (nem jogo, nem login): recarrega em ~1 min e depois espera 2, 3… até 5 min entre as tentativas, como o Deck;
  - religa o ULTRA pelo interruptor do próprio jogo se a conta entrou sem ele (uma vez por carregamento: se você sair do ULTRA para trocar a hunt, ele não te puxa de volta);
  - devolve ao lugar do layout a janela que foi reaberta ou arrastada.
- **Meia-noite** (`pokeidle-ensure.timer`): abre as contas habilitadas que estão fechadas, menos as pausadas e as em espera. Rodar duas vezes dá no mesmo; conta aberta não é tocada.

Conta "habilitada" é a que tem a unit habilitada (`sudo systemctl enable pokeidle@N`): ela também sobe sozinha quando o servidor liga.

## Do PC

- **Abrir a tela:** atalho **PokeIdle Server** na área de trabalho (precisa do servidor acessível por SSH; o túnel roda num console invisível, sem janela de terminal). O visualizador abre maximizado, com a qualidade de imagem fixa no máximo (só pesa com a tela aberta), e a tela do servidor fica do tamanho exato dele, sem barras de rolagem; F8 abre o menu (tela cheia, etc.). Fechar a janela fecha só o túnel; o jogo continua no servidor.
- **PC novo:** `ssh` até o servidor funcionando (skill `homelab`, "PC novo"), clone deste repositório e `powershell -ExecutionPolicy Bypass -File windows\instalar-atalho.ps1`. O script baixa o TigerVNC Viewer 1.16.2 se faltar (só aceita o arquivo com o SHA-256 e a assinatura conferidos) e cria o atalho. Para o deploy, o Go no PC (`C:\Program Files\Go`).

## Comandos (no servidor: `ssh servidor`, depois `pokeidle …`)

O executável é `~/apps/pokeidle/pokeidle` e usa `DATA_DIR=~/data/pokeidle`. Para encurtar: `alias pokeidle='DATA_DIR=~/data/pokeidle ~/apps/pokeidle/pokeidle'`.

| Quero… | Comando |
|---|---|
| Ver como estão as contas | `pokeidle status` (ou a tela do deck) |
| Rodar JS na página de uma conta (diagnóstico) | `pokeidle eval N 'js'` |
| Jogar uma conta no PC | `pokeidle pause N` (fecha o navegador dela no servidor) |
| Devolver a conta para o servidor / tirar da espera | `pokeidle resume N` |
| Entrar numa conta pela tela remota | `pokeidle login N` e entrar na janela dela |
| Habilitar uma conta nova | `sudo systemctl enable pokeidle@N` e `pokeidle login N` |
| Desligar uma conta de vez | `sudo systemctl disable --now pokeidle@N` |
| Desligar o acionamento da meia-noite | `sudo systemctl disable --now pokeidle-ensure.timer` |
| Testar o acionamento da meia-noite agora | `sudo systemctl start pokeidle-ensure` e `journalctl -u pokeidle-ensure -n 20` |
| Logs | `journalctl -u pokeidle-painel -n 50` / `journalctl -u pokeidle@N -n 50` |
| Parar tudo | `sudo systemctl stop pokeidle-tela` (leva junto as contas) |

## Recompra

O jeito normal é o 🛒 no cabeçalho da conta: a janela do Deck (estoque, ouro, limites, liga/desliga e o ▸ Registro), que vale na hora, sem salvar. Ela grava `~/data/pokeidle/recompra-N.json`, no formato do `Restock` do `deck.json` do Deck; editar o arquivo à mão também vale (o vigia manda a nova em até 1 minuto). Sem o arquivo, a conta não compra nada. O registro das compras também aparece no `pokeidle status`.

```json
{
  "on": true,
  "balls":   { "on": true, "id": 4, "buy": 50, "below": 20 },
  "revives": { "on": true, "id": 0, "buy": 5,  "below": 2 },
  "potions": { "on": true, "id": 0, "buy": 20, "below": 10 },
  "potionFirst": true,
  "goldFloor": 10000
}
```

`buy` é o lote comprado quando o estoque fica abaixo de `below`; nunca deixa o ouro abaixo de `goldFloor`. Bolas: 1 Poke, 2 Great, 3 Super, 4 Ultra. Poção `id` 0 é a de melhor custo-benefício. Regras completas no README do Deck, seção "Recompra".

## Cuidados

- **Uma conta em um lugar só.** Antes de abrir no PC (Deck ou navegador) uma conta que roda no servidor, `pokeidle pause N`; senão o servidor entra em espera sozinha e não reabre até `pokeidle resume N`.
- **Termos do jogo (seção 5):** automação é permitida; no máximo 4 contas por pessoa e 4 conectadas ao mesmo tempo por rede (o servidor e o PC estão na mesma). VPN, VPS e proxy são proibidos: o servidor sai pela internet de casa e não usa VPN nem proxy; mantenha assim.
- O perfil `~/data/pokeidle/perfil-N` guarda o login da conta: não copie nem compartilhe.

## Desenvolvimento

Go, sem CGO, compilado no PC. `go test ./...` testa a CLI de ponta a ponta com o systemd e o navegador falsos (`internal/cli/*_test.go`). `sh scripts/deploy.sh` testa, compila para arm64, envia e roda `deploy/install.sh` no servidor (idempotente). `scripts/measure.sh` mede temperatura, potência interna (PMIC) e RAM.
