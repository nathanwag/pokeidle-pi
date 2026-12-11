---
name: PokeIdle Server
description: As 4 contas do pokeidle.io no servidor de casa, com a cara do PokeIdle Deck.
colors:
  roxo: "#7c5cff"
  roxo-escuro: "#3a306e"
  roxo-escuro-hover: "#4a3d8c"
  ok: "#2ecc71"
  warn: "#f1c40f"
  bad: "#e74c3c"
  bad-hover: "#c0392b"
  voto: "#ff9800"
  fundo: "#111117"
  barra: "#191921"
  menu: "#1f1f2a"
  pill: "#24242f"
  hover: "#2c2c3a"
  borda: "#30303e"
  campo: "#14141b"
  ponto-apagado: "#50505f"
  texto: "#e4e4ee"
  texto-caixa: "#b8b8c8"
  mudo: "#8a8a9e"
typography:
  title:
    fontFamily: "Segoe UI, Inter, Noto Sans, sans-serif"
    fontSize: "14px"
    fontWeight: 600
    fontFeature: "tnum"
  body:
    fontFamily: "Segoe UI, Inter, Noto Sans, sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.45
    fontFeature: "tnum"
  label:
    fontFamily: "Segoe UI, Inter, Noto Sans, sans-serif"
    fontSize: "12px"
    fontWeight: 400
    fontFeature: "tnum"
  mono:
    fontFamily: "Consolas, DejaVu Sans Mono, monospace"
    fontSize: "11.5px"
rounded:
  sm: "5px"
  md: "6px"
  lg: "8px"
  janela: "10px"
  pill: "999px"
spacing:
  xs: "6px"
  sm: "8px"
  md: "10px"
  lg: "12px"
  xl: "14px"
components:
  faixa:
    backgroundColor: "{colors.barra}"
    textColor: "{colors.texto}"
    height: "36px"
    padding: "0 10px"
  cabecalho-conta:
    backgroundColor: "{colors.barra}"
    textColor: "{colors.texto}"
    typography: "{typography.label}"
    height: "26px"
    padding: "0 6px 0 10px"
  botao-icone:
    backgroundColor: "transparent"
    textColor: "{colors.mudo}"
    rounded: "{rounded.md}"
    width: "24px"
    height: "22px"
  botao-icone-hover:
    backgroundColor: "{colors.hover}"
    textColor: "{colors.texto}"
  botao:
    backgroundColor: "transparent"
    textColor: "{colors.texto}"
    rounded: "{rounded.md}"
    height: "26px"
    padding: "0 10px"
  botao-hover:
    backgroundColor: "{colors.hover}"
  botao-iniciar:
    backgroundColor: "{colors.roxo-escuro}"
    textColor: "{colors.texto}"
    rounded: "{rounded.lg}"
    height: "40px"
    padding: "0 18px"
  botao-iniciar-hover:
    backgroundColor: "{colors.roxo-escuro-hover}"
  botao-perigo:
    backgroundColor: "{colors.bad}"
    textColor: "#ffffff"
    rounded: "{rounded.md}"
    height: "28px"
    padding: "0 14px"
  botao-perigo-hover:
    backgroundColor: "{colors.bad-hover}"
  segmento-selecionado:
    backgroundColor: "{colors.roxo-escuro}"
    textColor: "{colors.texto}"
  janela:
    backgroundColor: "{colors.fundo}"
    textColor: "{colors.texto}"
    rounded: "{rounded.janela}"
    width: "720px"
  card:
    backgroundColor: "{colors.barra}"
    rounded: "{rounded.lg}"
    padding: "12px"
  campo:
    backgroundColor: "{colors.campo}"
    textColor: "{colors.texto}"
    rounded: "{rounded.md}"
    height: "28px"
    padding: "0 8px"
  pill:
    backgroundColor: "{colors.pill}"
    textColor: "{colors.mudo}"
    rounded: "{rounded.pill}"
    padding: "2px 9px"
  menu:
    backgroundColor: "{colors.menu}"
    textColor: "{colors.texto}"
    rounded: "{rounded.lg}"
    padding: "6px"
---

# Design System: PokeIdle Server

## Overview

**Creative North Star: "A sala de controle do Deck"**

A tela do servidor é o PokeIdle Deck transplantado: quatro janelas do jogo encaixadas em quadros, uma faixa fina de comandos em cima e, em cada quadro, um cabeçalho de 26 px com o estado e os botões da conta. Não tem identidade própria: a cor, o tamanho e o comportamento vêm do Deck (`Theme.cs` dele), e o trabalho deste projeto é manter essa cara fiel enquanto o jogo, que é o conteúdo, ocupa quase toda a área.

É uma interface de operação, densa e escura, vista por VNC num monitor qualquer: texto pequeno com números tabulares, bordas de 1 px em vez de sombra, cor só para dizer estado (verde caçando, amarelo carregando, vermelho em espera) e o roxo para o que está selecionado ou ligado. As janelas por cima do jogo (recompra, PvP, confirmações) são as únicas superfícies com sombra.

**Key Characteristics:**
- Fundo quase preto azulado em camadas tonais (`fundo` → `barra` → `hover`), separadas por bordas de 1 px.
- Ícones de traço 2 px em botões transparentes; a cor do ícone carrega o estado.
- Tudo em 12–14 px, com `tnum`, para caber em quatro quadros sem roubar espaço do jogo.
- Fiel ao Deck: o que o Deck faz, o servidor faz igual.

## Colors

Uma rampa escura azul-violeta para as superfícies, um roxo para seleção e as três cores de semáforo do Deck para estado.

### Primary
- **Roxo do Deck** (`roxo`): o que está ligado ou escolhido: interruptor ligado, ⚡ ULTRA da conta, ✓ do menu, foco dos campos, borda do ⏻ Iniciar.
- **Roxo profundo** (`roxo-escuro`): fundo do segmento selecionado (Grade/Colunas, Ampliar N) e do botão ⏻ Iniciar; `roxo-escuro-hover` no hover deste.

### Secondary
- **Verde caçando** (`ok`): ponto da conta no jogo, 🛒 e ⚔ ligados e conectados, pill de sucesso.
- **Amarelo carregando** (`warn`): ponto carregando ou no login, recurso ligado mas sem conexão, ⚡ ULTRA geral ligado (com borda `#5a4a10`).
- **Vermelho espera** (`bad`): conta em espera, erro, botão de confirmação perigosa (`bad-hover` no hover).
- **Laranja do voto** (`voto`): só o 🗳 quando o voto no IdleHub libera.

### Neutral
- **Fundo** (`fundo`): página do deck, quadros vazios e janelas modais.
- **Barra** (`barra`): faixa de cima, cabeçalho das contas e cards dentro das janelas.
- **Menu** (`menu`) e **pill** (`pill`): menu do botão direito do ⚔ e pill neutra.
- **Hover** (`hover`): hover de botões e trilho do interruptor desligado.
- **Borda** (`borda`): toda borda de 1 px e os separadores.
- **Campo** (`campo`): fundo de `select`, campos numéricos e do ▸ Registro.
- **Texto** (`texto`), **texto da caixa** (`texto-caixa`, corpo das confirmações) e **mudo** (`mudo`, ícones em repouso, rótulos e tempos).
- **Ponto apagado** (`ponto-apagado`): ponto da conta desligada no fundo do deck.

### Named Rules
**A Regra do Semáforo.** Verde, amarelo e vermelho só dizem estado da conta ou de um recurso dela; nunca decoram.

**A Regra do Theme.cs.** As cores são as do Deck. Cor nova só se o Deck tiver ganhado a mesma.

## Typography

**Body Font:** Segoe UI (com Inter, instalada no servidor pelo `fonts-inter`, e Noto Sans)
**Label/Mono Font:** Consolas / DejaVu Sans Mono, só no ▸ Registro da recompra

**Character:** a fonte do sistema do Deck no Windows, que no servidor cai na Inter; neutra, pequena e com números tabulares para ouro e contagens alinharem.

### Hierarchy
- **Title** (600, 14px): título das janelas e o rótulo do ⏻ Iniciar.
- **Body** (400, 13px, 1.45 em textos corridos): faixa de cima, conteúdo das janelas, campos.
- **Label** (400, 12px): cabeçalho das contas (nome em 600), tempos, avisos, rodapés; 11.5px nas pills e nos títulos de seção do menu.
- **Mono** (11.5px): o ▸ Registro.

### Named Rules
**A Regra do tnum.** Toda superfície liga `font-feature-settings: "tnum" 1`: ouro e quantidades mudam a cada minuto e não podem dançar.

## Layout

O fundo do deck ocupa a tela inteira do servidor, do tamanho exato da janela do visualizador. Uma faixa fixa de 36 px no topo; abaixo, os 4 quadros em grade 2×2, em 4 colunas ou um ampliado na área toda. Cada conta ligada é uma janela do Chromium sem moldura posicionada sobre o quadro dela; o cabeçalho de 26 px dentro do jogo é o mesmo do quadro vazio, e o jogo se escala pela altura que sobra, sem barra de rolagem.

O espaçamento é miúdo e regular: 6–14 px (`spacing`), gaps de 8 px entre itens da faixa e do cabeçalho, 12 px entre cards, 14 px de margem nas janelas. A janela de recompra tem 720 px em duas colunas de cards; a caixa de confirmação, 420 px.

## Elevation & Depth

Plano por padrão: profundidade vem das camadas tonais (`fundo` < `barra` < `menu` < `hover`) e das bordas de 1 px `borda`. Sombra só no que flutua sobre o jogo.

### Shadow Vocabulary
- **Menu** (`box-shadow: 0 8px 24px rgba(0,0,0,.5)`): o menu do botão direito do ⚔.
- **Janela** (`box-shadow: 0 12px 40px rgba(0,0,0,.6)`): recompra, PvP e confirmações, sobre um véu `rgba(0,0,0,.55)`.

### Named Rules
**A Regra da Borda Antes da Sombra.** Separação entre superfícies é borda de 1 px; sombra é só para o que abre por cima do jogo.

## Shapes

Cantos suaves e pequenos: 6 px em botões e campos, 8 px em cards, menus e no ⏻ Iniciar, 10 px nas janelas, 5 px nos itens de menu e pílula total (999 px) em pills e interruptores. Pontos de estado são círculos de 8 px. A marca da faixa é um losango roxo de 9 px (quadrado girado 45°, canto de 2 px). Ícones em SVG de traço 2 px, 14–18 px.

## Components

### Buttons
- **Ícone do cabeçalho** (24×22 px, canto 6 px, transparente, ícone `mudo`): hover em `hover` com ícone `texto`. A cor do ícone diz o estado: `ok` ligado, `warn` ligado sem conexão, `roxo` ULTRA, `voto` voto liberado.
- **Botão da faixa** (26 px, borda 1 px, canto 6 px): ⚡ ULTRA geral, amarelo quando ligado.
- **Segmentos** (Grade/Colunas, Ampliar 1–4): grupo com borda única e divisórias internas; selecionado em `roxo-escuro`.
- **⏻ Iniciar** (40 px, canto 8 px, `roxo-escuro` com borda `roxo`, 600 14px): o único botão grande, no centro do quadro vazio.
- **Fechar / Perigo** (28 px, canto 6 px): contorno neutro; a versão perigo é vermelha sólida com texto branco.

### Chips
- **Pill** (canto total, 11.5px): estado ao lado do título da janela; neutra em `pill`, ou fundo da cor de estado a 15% com o texto na cor cheia.

### Cards / Containers
- **Janela** (720 px, canto 10 px, `fundo`, borda 1 px, sombra de janela): topo com título e pill, corpo em grade de cards, rodapé com borda de cima `pill`.
- **Card** (canto 8 px, `barra`, borda 1 px, padding 12 px, gap 10 px).
- **Quadro** (borda 1 px `#1c1c25`, `fundo`): cabeçalho de 26 px e o corpo com o estado em texto `mudo` e o ⏻ Iniciar.

### Inputs / Fields
- **Campo e select** (28 px, canto 6 px, `campo`, borda 1 px): foco troca a borda para `roxo`; números alinhados à direita.
- **Interruptor** (30×17 px, canto total): trilho `hover` e botão `mudo`; ligado, trilho `roxo` e botão branco, transição de 0,15 s.

### Navigation
- **Faixa de cima** (36 px, `barra`, borda de baixo): marca, separador de 1×20 px, segmentos, ULTRA e, à direita, a informação em `mudo` (vermelha em erro).
- **Cabeçalho da conta** (26 px): ponto de estado, nome em 600, tempo e aviso em `mudo` com reticências, e os ícones ⏻ ⟳ 🛒 ⚔ 🗳 ⚡ à direita. Duplo clique amplia a conta.

## Do's and Don'ts

### Do:
- **Do** copiar do Deck (cor, medida, texto da janela) antes de inventar; a origem está em `extensao/deck/ORIGEM`.
- **Do** usar a mesma lista de cores no `deck.html` (variáveis CSS) e no `deck-ui.js` (valores literais no shadow DOM); mudar uma é mudar as duas.
- **Do** manter o cabeçalho em 26 px: o jogo calcula a escala pela altura sem ele.
- **Do** dizer estado pela cor do ponto ou do ícone, com o texto no `title` ou no aviso.

### Don't:
- **Don't** mudar quadros, cores ou a janela de recompra para longe do Deck (decisão do usuário).
- **Don't** pôr as lives (Twitch/Kick) do Deck nos quadros (decisão do usuário).
- **Don't** usar sombra em superfície que não flutua sobre o jogo.
- **Don't** usar verde, amarelo, vermelho ou laranja como enfeite.

## Decisões

- **2026-12-02** — A tela do servidor segue o PokeIdle Deck (PokeIdle Multi): quadros encaixados com fundo maximizado e ⏻ Iniciar no quadro vazio, faixa de cima em vez da barra de contas, cabeçalho de 26 px dentro do jogo, cores do `Theme.cs`, janela de recompra e caixas de confirmação no estilo do Deck. A experiência deve continuar igual à do Deck.
- **2026-12-02** — Fonte Inter instalada no servidor (`fonts-inter`) no lugar da Segoe UI do Windows; o jogo se escala pela altura sem o cabeçalho, sem barra de rolagem.
- **2026-12-02** — Imagem do visualizador na qualidade máxima e 30 quadros/s com ele aberto; 15 (os do Deck) sem ninguém olhando.
- **2026-12-04** — Lives (Twitch/Kick) do Deck ficam de fora (data em que a decisão foi registrada no `AGENTS.md`).
- **2026-12-11** — O projeto se chama PokeIdle Server e não cita o modelo do servidor em lugar nenhum: decisão do usuário ao tornar o repositório público.
