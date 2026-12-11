# Arquitetura em detalhe

O que o README resume, para quem mexe no código.

- **Tela:** Xvnc `:1` sem porta TCP (`-rfbunixpath /run/pokeidle/vnc.sock`, modo 0600); o openbox deixa o jogo e o fundo sem moldura, e o fundo maximizado e sempre atrás (regras no `deploy/install.sh`).
- **Contas:** `deploy/chromium-conta` abre `https://pokeidle.io/app` no perfil `~/data/pokeidle/perfil-N`, com a porta de depuração em 127.0.0.1.
- **Extensão `deck`:** o cabeçalho (`deck-ui.js`) avisa ao jogo a altura sem ele, e o jogo se escala para caber sem barra de rolagem. Os botões falam com o painel por um binding do CDP, sem rede. `recompra.js`, `pvp.js` e `limites.js` vêm do Deck (commit em `extensao/deck/ORIGEM`).
- **Painel:** `pokeidle serve` lê o visualizador em `/proc/net/unix` a cada 3 s para o ritmo. O estado das units vem de um `systemctl show` só para as 4 contas e vale 2 s (ligar ou desligar descarta na hora).
- **Estado** em `~/data/pokeidle`: um JSON por conta (pausa, espera, o que já foi enviado; o vigia grava só o que a passada dele mudou, para não desfazer um ⏻ dado no meio), a última leitura de cada página, `recompra-N.json`, `pvp-N.json`, o layout e o tamanho da tela.
- **Units:** vêm com `@USUARIO@`, `@HOME@` e `@UID@`, que o `install.sh` preenche com quem roda a instalação.

## Consumo

Medido em 02/12/2026 numa servidor com `scripts/measure.sh` (potência pelos sensores do PMIC; na tomada, uns 15–25% a mais):

| | Sem o jogo | 4 contas, tela fechada | 4 contas, tela aberta |
|---|---|---|---|
| Potência interna | 2,49 W | 2,60 W | 2,87 W |
| Temperatura média | 56,0 °C | 57,2 °C | 57,4 °C |
| RAM usada | 401 MiB | 2,2 GiB | 2,3 GiB |
| Throttling | não | não | não |

Abaixo de 15 quadros por segundo não economiza nada: no ULTRA quase não há desenho, e o gasto vem do navegador conversando com o servidor.
