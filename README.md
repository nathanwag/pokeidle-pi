# PokeIdle Server

Até 4 contas do [pokeidle.io](https://pokeidle.io) caçando 24 h num computador pequeno ligado em casa (aqui, o servidor de casa), com a cara e as funções do [PokeIdle Deck](https://github.com/artbruno35/PokeIdleMulti): recompra, fila de PvP, voto e ULTRA. O PC pode ficar desligado; quando quiser ver ou mexer, um atalho abre a tela das contas, e fechar não interrompe nada.

![As 4 contas no deck, caçando no ULTRA](docs/deck.png)

## O que faz

- **Caça sem o PC:** cada conta é um Chromium com perfil próprio no servidor, num dos 4 quadros da tela, no ULTRA do jogo.
- **Recompra do Deck:** repõe pokébolas, revives e poções no Market do NPC quando ficam abaixo do limite, sem deixar o ouro passar do mínimo.
- **Fila de PvP e voto no IdleHub**, com os mesmos scripts do Deck.
- **Se cuida sozinho:** conta derrubada ("aberta em outro lugar") ou deslogada fica parada em vez de brigar pela sessão; jogo que não abre é recarregado; à meia-noite, as contas ligadas que fecharam abrem de novo.
- **Leve:** numa servidor, as 4 contas usam uns 2 GB de RAM e quase nada de energia a mais com a tela fechada.

## Requisitos

- **Servidor:** Linux arm64 com systemd, apt e snap, acessível do PC por `ssh` e com sudo sem senha para o usuário. Testado com 8 GB de RAM com Ubuntu 24.04.
- **PC:** [Go](https://go.dev/dl/) para compilar e um shell POSIX para o deploy (no Windows, o Git Bash). O atalho que abre a tela é para Windows; em outro sistema, qualquer visualizador VNC serve pelo mesmo túnel SSH.
- **/hunt for PokeIdle** (Chrome Web Store, id `mhnplloljgchpfpcpbhmcokmnefodjnh`): não vem no repositório, porque não tem licença publicada. Instale no Chrome do PC e copie a pasta da versão instalada (`...\User Data\Default\Extensions\<id>\<versão>`) para `extensao/hunt/`. O `.gitignore` deixa ela fora do git e o deploy não roda sem ela.

## Instalação

Defina no PC a variável `POKEIDLE_HOST` com o host SSH do servidor (no Windows: `setx POKEIDLE_HOST meu-servidor` e abra um terminal novo). O deploy e o atalho usam ela.

**Servidor** (do PC: testa, compila, envia e instala TigerVNC, openbox, Chromium e os serviços; pode rodar de novo a qualquer hora):

```bash
git clone https://github.com/nathanwag/pokeidle-server.git
cd pokeidle-server
sh scripts/deploy.sh
```

**Atalho no Windows** (baixa o TigerVNC Viewer, confere o hash e cria o atalho **PokeIdle Server** no Menu Iniciar):

```powershell
powershell -ExecutionPolicy Bypass -File windows\instalar-atalho.ps1
```

Abra o atalho, clique em **Iniciar** no quadro de cada conta e entre com e-mail e senha na janela dela. O login fica salvo no perfil da conta no servidor.

## No dia a dia

**Abrir a tela:** o atalho abre o visualizador maximizado, e a tela do servidor fica do tamanho exato dele (F8 → tela cheia também serve). Com ele aberto, o jogo roda a 30 quadros por segundo; ao fechar, volta a 15. Fechar a janela não para a caça.

**Faixa de cima:**

| | |
|---|---|
| **Grade** / **Colunas** | Os 4 quadros em 2×2 ou lado a lado |
| **Ampliar 1–4** | Uma conta na tela inteira; as outras seguem caçando (duplo clique no cabeçalho da conta faz o mesmo) |
| **⚡ ULTRA** | Liga ou desliga o ULTRA em todas as contas abertas |

**Cabeçalho de cada conta:**

| | |
|---|---|
| ● | Verde caçando, amarelo carregando ou no login, vermelho em espera |
| ⏻ | Desliga a conta: o navegador fecha e o quadro fica com **Iniciar** |
| ⟳ | Recarrega a página |
| 🛒 | Janela de recompra (verde quando ligada) |
| ⚔ | Fila de PvP; botão direito escolhe a tela e a velocidade das partidas |
| 🗳 | Voto no IdleHub: fica laranja quando libera e abre a página de voto |
| ⚡ | ULTRA desta conta |

**Jogar uma conta no PC:** desligue no ⏻ antes. A mesma conta aberta em dois lugares derruba uma delas: a do servidor entra em espera e só reabre quando você clicar em **Iniciar**.

## Recompra

![Janela de recompra](docs/recompra.png)

A mesma janela do Deck, no 🛒 de cada conta, e vale na hora, sem salvar. Quando um item fica abaixo de "quando tiver menos de", compra o lote de "Comprar" uma vez e só volta a comprar quando cair de novo; sem ouro para o lote, espera juntar. Se o ouro não der para tudo: poções, depois revives, depois a pokébola. O **▸ Registro** mostra cada compra. As regras completas estão no README do Deck, seção "Recompra".

A configuração fica em `~/data/pokeidle/recompra-N.json` no servidor, no formato do `Restock` do `deck.json`. Sem o arquivo, a conta não compra nada.

## Sozinho no servidor

A cada minuto o vigia lê a página de cada conta aberta e:

- **"Conta aberta em outro lugar"** → põe a conta em espera e fecha o navegador, para não brigar com a outra sessão;
- **tela de login** em duas leituras seguidas → em espera, sem tentar de novo em laço;
- **jogo preso na abertura** → recarrega, esperando cada vez mais entre as tentativas (até 5 min), como o Deck;
- **conta que entrou sem ULTRA** → liga uma vez por carregamento (se você sair do ULTRA para trocar a hunt, ele não te puxa de volta);
- **recompra e PvP** → manda a configuração quando a página carrega ou quando ela muda;
- **janela fora do lugar** → devolve ao quadro dela.

À **meia-noite**, abre as contas ligadas que fecharam; contas em espera ou desligadas ficam como estão. Quando o servidor liga, as contas ligadas sobem sozinhas.

## Comandos

No servidor, com `alias pokeidle='DATA_DIR=~/data/pokeidle ~/apps/pokeidle/pokeidle'`:

| Comando | O que faz |
|---|---|
| `pokeidle status` | Estado de cada conta, ouro e o registro da recompra |
| `pokeidle pause N` / `resume N` | Desliga a conta N / tira da pausa ou da espera e abre |
| `pokeidle login N` | Abre a conta N esperando você entrar pela tela |
| `pokeidle ensure` | O que a meia-noite faz, na hora |
| `pokeidle watch --once` | Uma passada do vigia, na hora |
| `pokeidle ritmo` | 30 quadros/s com o visualizador conectado, 15 sem ele |
| `pokeidle eval N 'js'` | Roda JavaScript na página da conta N (diagnóstico) |
| `sudo systemctl stop pokeidle-tela` | Para tudo (as contas vão junto) |
| `journalctl -u pokeidle-painel -n 50` | Log do vigia e do painel |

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

- **Tela:** o Xvnc não abre porta de rede; o VNC é um socket Unix alcançado só pelo túnel SSH. O openbox deixa o jogo e o fundo sem moldura.
- **Contas:** `deploy/chromium-conta` abre o jogo no perfil `~/data/pokeidle/perfil-N`, em português, com zoom de 80% e as flags que mantêm o jogo no ritmo com a janela tapada.
- **Extensão `deck`:** o cabeçalho de cada conta e, copiados do Deck, a recompra, a fila de PvP e os limites de quadros e sprites.
- **Painel:** `pokeidle serve` junta a API do fundo, os botões dos cabeçalhos, o vigia de 1 minuto e o ritmo pelo visualizador.

Depois de um deploy que muda a extensão, reinicie as contas abertas (`sudo systemctl restart pokeidle@N`): o Chromium só lê a extensão ao abrir.

## Cuidados

- **Termos do jogo (seção 5):** automação é permitida; no máximo 4 contas por pessoa e 4 conectadas ao mesmo tempo por rede (conta também o PC, se estiver na mesma rede). VPN, VPS e proxy são proibidos: o servidor tem que sair pela internet de casa.
- O perfil `~/data/pokeidle/perfil-N` guarda o login da conta: não copie nem compartilhe.
- **Recompra gasta ouro de verdade:** comece com lotes pequenos e acompanhe o ▸ Registro.

## Desenvolvimento

Go sem CGO, compilado para `linux/arm64`. `go test ./...` testa a CLI (`internal/cli`) de ponta a ponta com systemd e navegador falsos. Os adaptadores reais ficam em `internal/sistema` (systemd, CDP e o socket do VNC), e todo o JavaScript que mexe no jogo, em `internal/sistema/jogo.go`; a página do fundo, em `internal/ui`.

## Créditos

- [PokeIdle Deck](https://github.com/artbruno35/PokeIdleMulti), de Artur Bruno (MIT): a recompra, a fila de PvP, os limites de quadros, a consulta do voto e o visual que este projeto copia (`extensao/deck/LICENSE-PokeIdleDeck`).
- /hunt for PokeIdle (Chrome Web Store), de terceiros: não incluído, cada um instala o seu.
- [TigerVNC](https://tigervnc.org), [openbox](http://openbox.org), Chromium e a fonte [Inter](https://rsms.me/inter/).

PokeIdle Server é um projeto pessoal, sem vínculo com o pokeidle.io.
