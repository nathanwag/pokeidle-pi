# Arquitetura em detalhe

O que o README não cobre: como funciona por dentro, comandos e consumo.

- **Tela:** Xvnc `:1` sem porta TCP (`-rfbunixpath /run/pokeidle/vnc.sock`, modo 0600); o openbox deixa o jogo e o fundo sem moldura, e o fundo maximizado e sempre atrás (regras no `deploy/install.sh`).
- **Contas:** `deploy/chromium-conta` abre `https://pokeidle.io/app` no perfil `~/data/pokeidle/perfil-N`, com a porta de depuração em 127.0.0.1.
- **Extensão `deck`:** o cabeçalho (`deck-ui.js`) avisa ao jogo a altura sem ele, e o jogo se escala para caber sem barra de rolagem. Os botões falam com o painel por um binding do CDP, sem rede. `recompra.js`, `pvp.js` e `limites.js` vêm do Deck (commit em `extensao/deck/ORIGEM`).
- **Painel:** `pokeidle serve` lê o visualizador em `/proc/net/unix` a cada 3 s para o ritmo. O estado das units vem de um `systemctl show` só para as 4 contas e vale 2 s (ligar ou desligar descarta na hora).
- **Estado** em `~/data/pokeidle`: um JSON por conta (pausa, espera, o que já foi enviado; o vigia grava só o que a passada dele mudou, para não desfazer um ⏻ dado no meio), a última leitura de cada página, `recompra-N.json`, `pvp-N.json`, o layout e o tamanho da tela.
- **Units:** vêm com `@USUARIO@`, `@HOME@` e `@UID@`, que o `install.sh` preenche com quem roda a instalação.

## Consumo

Medido em 02/12/2026 no servidor de casa com `scripts/measure.sh` (potência pelos sensores internos; na tomada, uns 15–25% a mais):

| | Sem o jogo | 4 contas, tela fechada | 4 contas, tela aberta |
|---|---|---|---|
| Potência interna | 2,49 W | 2,60 W | 2,87 W |
| Temperatura média | 56,0 °C | 57,2 °C | 57,4 °C |
| RAM usada | 401 MiB | 2,2 GiB | 2,3 GiB |
| Throttling | não | não | não |

Abaixo de 15 quadros por segundo não economiza nada: no ULTRA quase não há desenho, e o gasto vem do navegador conversando com o servidor.

## Vigia e meia-noite

A cada minuto o vigia lê a página de cada conta aberta e:

- **"Conta aberta em outro lugar"** → põe a conta em espera e fecha o navegador, para não brigar com a outra sessão;
- **tela de login** em duas leituras seguidas → em espera, sem tentar de novo em laço;
- **jogo preso na abertura** → recarrega, esperando cada vez mais entre as tentativas (até 5 min), como o Deck;
- **conta que entrou sem ULTRA** → liga uma vez por carregamento (se você sair do ULTRA, pelo jogo ou pelo ⚡, para trocar a hunt, ele não te puxa de volta até a página recarregar);
- **recompra e PvP** → manda a configuração quando a página carrega ou quando ela muda;
- **janela fora do lugar** → devolve ao quadro dela.

À **meia-noite**, abre as contas ligadas que fecharam; contas em espera ou desligadas ficam como estão. Quando o servidor liga, as contas ligadas sobem sozinhas; as desligadas e as em espera continuam fechadas (antes de abrir, a unit pergunta ao `pokeidle pode-abrir N`).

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

## Diagrama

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
## Recompra

![Janela de recompra](recompra.png)

A mesma janela do Deck, no 🛒 de cada conta, e vale na hora, sem salvar. Quando um item fica abaixo de "quando tiver menos de", compra o lote de "Comprar" uma vez e só volta a comprar quando cair de novo; sem ouro para o lote, espera juntar. Se o ouro não der para tudo: poções, depois revives, depois a pokébola. O **▸ Registro** mostra cada compra. As regras completas estão no README do Deck, seção "Recompra".

A configuração fica em `~/data/pokeidle/recompra-N.json` no servidor, no formato do `Restock` do `deck.json`. Sem o arquivo, a conta não compra nada.

