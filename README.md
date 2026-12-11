# PokeIdle Server

As 4 contas do [pokeidle.io](https://pokeidle.io) caçando 24 h num servidor de casa, com a cara e as funções do [PokeIdle Deck](https://github.com/artbruno35/PokeIdleMulti): recompra, fila de PvP, voto e ULTRA. O PC pode ficar desligado; quando quiser ver ou mexer, um atalho abre a tela do servidor, e fechar não interrompe nada.

![As 4 contas no deck do servidor, caçando no ULTRA](docs/deck.png)

## O que faz

- **Caça sem o PC:** cada conta é um Chromium com perfil próprio no servidor, num dos 4 quadros da tela, no ULTRA do jogo.
- **Recompra do Deck:** repõe pokébolas, revives e poções no Market do NPC quando ficam abaixo do limite, sem deixar o ouro passar do mínimo.
- **Fila de PvP e voto no IdleHub**, com os mesmos scripts do Deck.
- **Se cuida sozinho:** conta derrubada ("aberta em outro lugar") ou deslogada fica parada em vez de brigar pela sessão; jogo que não abre é recarregado; à meia-noite, as contas ligadas que fecharam abrem de novo.
- **Leve:** com a tela fechada, as 4 contas somam cerca de +0,1 W no servidor.

## Primeira vez

Precisa de um servidor Linux arm64 acessível do PC por `ssh`, com sudo sem senha para o usuário, e do [Go](https://go.dev/dl/) no PC. Defina no PC a variável `POKEIDLE_HOST` com o host SSH do servidor (`setx POKEIDLE_HOST meu-servidor` e abra um terminal novo): o deploy e o atalho usam ela.

O **/hunt for PokeIdle** (Chrome Web Store, id `mhnplloljgchpfpcpbhmcokmnefodjnh`) não vem no repositório, porque não tem licença publicada. Instale no Chrome do PC e copie a pasta da versão instalada (`...\User Data\Default\Extensions\<id>\<versão>`) para `extensao/hunt/`; o `.gitignore` deixa ela fora do git e o deploy não roda sem ela.

**No servidor** (pelo Git Bash no PC: instala TigerVNC, openbox, Chromium e as units; pode rodar de novo a qualquer hora):

```bash
git clone https://github.com/nathanwag/pokeidle-server.git
cd pokeidle-server
sh scripts/deploy.sh
```

**No PC** (baixa o TigerVNC Viewer conferido e cria o atalho **PokeIdle Server** no Menu Iniciar, achado pela pesquisa do Windows):

```powershell
powershell -ExecutionPolicy Bypass -File windows\instalar-atalho.ps1
```

Abra o atalho, clique em **Iniciar** no quadro de cada conta e entre com e-mail e senha na janela dela. O login fica salvo no perfil da conta no servidor.

## No dia a dia

**Abrir a tela:** o atalho **PokeIdle Server** abre o visualizador maximizado, e a tela do servidor fica do tamanho exato dele, em qualquer monitor (F8 → tela cheia também serve). Enquanto ele está aberto, o jogo roda a 30 quadros por segundo e a imagem vai na qualidade máxima; ao fechar, volta a 15 em até 3 segundos. Fechar a janela não para a caça.

**Faixa de cima:**

| | |
|---|---|
| **Grade** / **Colunas** | Os 4 quadros em 2×2 ou lado a lado |
| **Ampliar 1–4** | Uma conta na tela inteira; as outras seguem caçando fora da vista (duplo clique no cabeçalho da conta faz o mesmo) |
| **⚡ ULTRA** | Liga ou desliga o ULTRA em todas as contas abertas |

**Cabeçalho de cada conta:**

| | |
|---|---|
| ● | Verde caçando, amarelo carregando ou no login, vermelho em espera |
| ⏻ | Desliga a conta: o navegador fecha e o quadro fica com **Iniciar** |
| ⟳ | Recarrega a página |
| 🛒 | Janela de recompra (verde quando ligada) |
| ⚔ | Fila de PvP; botão direito escolhe a tela e a velocidade das partidas |
| 🗳 | Voto no IdleHub: aparece laranja quando libera e abre a página de voto |
| ⚡ | ULTRA desta conta |

**Jogar uma conta no PC:** desligue no ⏻ antes. A mesma conta aberta em dois lugares derruba uma delas: a do servidor entra em espera e não reabre sozinha até você clicar em **Iniciar**.

## Recompra

![Janela de recompra](docs/recompra.png)

A mesma janela do Deck, no 🛒 de cada conta, e vale na hora, sem salvar. Quando um item fica abaixo de "quando tiver menos de", compra o lote de "Comprar" uma vez e só volta a comprar quando cair de novo; sem ouro para o lote, espera juntar. Se o ouro não der para tudo: poções, depois revives, depois a pokébola. O **▸ Registro** mostra cada compra. As regras completas estão no README do Deck, seção "Recompra".

A configuração fica em `~/data/pokeidle/recompra-N.json` no servidor, no formato do `Restock` do `deck.json`; editar o arquivo à mão também vale. Sem o arquivo, a conta não compra nada.

## Sozinho no servidor

A cada minuto o vigia lê a página de cada conta aberta e:

- **"Conta aberta em outro lugar"** → põe a conta em espera e fecha o navegador, para não brigar com a sessão do PC;
- **tela de login** em duas leituras seguidas → em espera ("o jogo pediu login"), sem tentar de novo em laço;
- **jogo preso na abertura** → recarrega em ~1 min e depois espera 2, 3… até 5 min entre as tentativas, como o Deck;
- **conta que entrou sem ULTRA** → liga pelo interruptor do próprio jogo, uma vez por carregamento (se você sair do ULTRA para trocar a hunt, ele não te puxa de volta);
- **recompra e PvP** → manda a configuração quando a página carrega ou quando ela muda;
- **janela fora do lugar** → devolve ao quadro dela.

À **meia-noite** (`pokeidle-ensure.timer`), abre as contas ligadas que fecharam. Contas em espera ou desligadas ficam como estão, conta aberta não é tocada, e rodar duas vezes dá no mesmo. Quando o servidor liga, as contas ligadas sobem sozinhas.

## Consumo

Medido em 02/12/2026 com `scripts/measure.sh` (potência pelos sensores internos do PMIC; na tomada, uns 15–25% a mais):

| | Sem o jogo | 4 contas, tela fechada | 4 contas, tela aberta |
|---|---|---|---|
| Potência interna | 2,49 W | 2,60 W | 2,87 W |
| Temperatura média | 56,0 °C | 57,2 °C | 57,4 °C |
| RAM usada | 401 MiB | 2,2 GiB | 2,3 GiB |
| Throttling | não | não | não |

Com a tela fechada, as contas somam uns R$ 0,08 por mês ligadas 24 h, a R$ 1,00/kWh. Abaixo de 15 quadros por segundo não economiza nada: no ULTRA quase não há desenho, e o gasto vem do navegador conversando com o servidor.

## Comandos

No servidor (`ssh $POKEIDLE_HOST`), com `alias pokeidle='DATA_DIR=~/data/pokeidle ~/apps/pokeidle/pokeidle'`:

| Comando | O que faz |
|---|---|
| `pokeidle status` | Estado de cada conta, ouro e o registro da recompra |
| `pokeidle pause N` / `resume N` | Desliga a conta N / tira da pausa ou da espera e abre |
| `pokeidle login N` | Abre a conta N esperando você entrar pela tela |
| `pokeidle ensure` | O que a meia-noite faz, na hora |
| `pokeidle watch --once` | Uma passada do vigia, na hora (o painel já faz a cada minuto) |
| `pokeidle ritmo` | 30 quadros/s com o visualizador conectado, 15 sem ele |
| `pokeidle eval N 'js'` | Roda JavaScript na página da conta N (diagnóstico) |
| `sudo systemctl disable --now pokeidle-ensure.timer` | Desliga o acionamento da meia-noite |
| `sudo systemctl stop pokeidle-tela` | Para tudo (as contas vão junto) |
| `journalctl -u pokeidle-painel -n 50` | Log do vigia e do painel |

No PC: `sh scripts/deploy.sh` (testa, compila, envia e instala no servidor) e `go test ./...`.

## Como funciona

```mermaid
flowchart LR
  PC["PC · atalho PokeIdle Server<br/>TigerVNC Viewer"] -- "túnel SSH" --> VNC["Xvnc :1<br/>socket /run/pokeidle/vnc.sock"]
  subgraph Servidor
    VNC --- Deck["pokeidle-deck<br/>fundo com faixa e quadros"]
    VNC --- Contas["pokeidle@1…4<br/>Chromium + extensões deck e hunt"]
    Painel["pokeidle-painel<br/>pokeidle serve · 127.0.0.1:3010"] -- "API" --> Deck
    Painel -- "CDP: vigia e botões do cabeçalho" --> Contas
    Timer["pokeidle-ensure.timer<br/>meia-noite"] --> Contas
  end
  Contas -- "internet de casa" --> Jogo["pokeidle.io"]
```

- **Tela:** o Xvnc não abre porta de rede; o VNC é um socket Unix do usuário dos serviços, alcançado só pelo túnel SSH. O openbox deixa o jogo e o fundo sem moldura, e o fundo maximizado e sempre atrás.
- **Contas:** `deploy/chromium-conta` abre `https://pokeidle.io/app` no perfil `~/data/pokeidle/perfil-N`, em português, com zoom de 80%, as flags que mantêm o jogo no ritmo com a janela tapada e a porta de depuração em 127.0.0.1.
- **Extensão `deck`:** o cabeçalho (`deck-ui.js`) e, copiados do Deck, a recompra (`recompra.js`), a fila de PvP (`pvp.js`) e os limites de quadros e sprites (`limites.js`). O cabeçalho avisa ao jogo a altura sem ele, e o jogo se escala para caber sem barra de rolagem. Os botões falam com o painel por um binding do CDP, sem rede.
- **Painel:** `pokeidle serve` junta a API do fundo do deck, a ponte com os cabeçalhos, o vigia de 1 minuto e o ritmo pelo visualizador (lido em `/proc/net/unix` a cada 3 s). O estado das units vem de um `systemctl show` só para as 4 contas e vale 2 s (ligar ou desligar descarta na hora).
- **Estado:** em `~/data/pokeidle`: um JSON por conta (pausa, espera, o que já foi enviado; o vigia grava só o que a passada dele mudou, para não desfazer um ⏻ dado no meio), a última leitura de cada página, `recompra-N.json`, `pvp-N.json`, o layout e o tamanho da tela.

O Chromium só lê a extensão ao abrir: depois de um deploy, reinicie as contas abertas (`sudo systemctl restart pokeidle@N`); a caça continua no servidor enquanto isso.

## Cuidados

- **Termos do jogo (seção 5):** automação é permitida; no máximo 4 contas por pessoa e 4 conectadas ao mesmo tempo por rede (o servidor e o PC estão na mesma). VPN, VPS e proxy são proibidos: o servidor sai pela internet de casa, sem VPN nem proxy no caminho. Mantenha assim.
- O perfil `~/data/pokeidle/perfil-N` guarda o login da conta: não copie nem compartilhe.
- **Recompra gasta ouro de verdade:** comece com lotes pequenos e acompanhe o ▸ Registro.

## Desenvolvimento

Go 1.27, sem CGO, compilado no PC para `linux/arm64`. A CLI (`internal/cli`) é testada de ponta a ponta com o systemd e o navegador falsos (`go test ./...`): acionamento repetido, espera por sessão tomada ou login, pausa, recompra, PvP, ULTRA, recarga, layout e ritmo. Os adaptadores reais ficam em `internal/sistema` (systemd, CDP e o socket do VNC); todo o JavaScript que mexe no jogo fica em `internal/sistema/jogo.go`, e a CLI só pede operações (ler, ULTRA, ritmo, recompra, PvP); a página do fundo do deck, em `internal/ui`.

## Créditos

- [PokeIdle Deck](https://github.com/artbruno35/PokeIdleMulti), de Artur Bruno (MIT): a recompra, a fila de PvP, os limites de quadros, a consulta do voto e o visual que este projeto copia (`extensao/deck/LICENSE-PokeIdleDeck`, commit de origem em `extensao/deck/ORIGEM`).
- /hunt for PokeIdle 1.0.23 (Chrome Web Store): extensão de terceiros sem licença publicada; cada um instala a sua em `extensao/hunt`, fora do git.
- [TigerVNC](https://tigervnc.org), [openbox](http://openbox.org), Chromium e a fonte [Inter](https://rsms.me/inter/).

PokeIdle Server é um projeto pessoal, sem vínculo com o pokeidle.io.
