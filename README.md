# PokeIdle Server

Até 4 contas do [pokeidle.io](https://pokeidle.io) caçando 24 h num servidor de casa, com a cara e as funções do [PokeIdle Deck](https://github.com/artbruno35/PokeIdleMulti): recompra, fila de PvP, voto e ULTRA. O PC pode ficar desligado; um atalho abre a tela das contas quando você quiser ver.

![As 4 contas no deck, caçando no ULTRA](docs/deck.png)

- Cada conta é um Chromium com perfil próprio, num dos 4 quadros da tela, no ULTRA.
- Recompra de pokébolas, revives e poções, com a mesma janela do Deck (🛒 no cabeçalho da conta).
- Se cuida sozinho: conta aberta em outro lugar ou deslogada fica em espera, jogo travado é recarregado e, à meia-noite, as contas que fecharam abrem de novo.

## Requisitos

- **Servidor:** Linux arm64 com systemd, apt e snap, acessível do PC por `ssh` e com sudo sem senha. Testado com Ubuntu 24.04 e 8 GB de RAM.
- **PC:** [Go](https://go.dev/dl/), um shell POSIX (no Windows, o Git Bash) e `ssh`/`scp` entrando no servidor sem senha (por chave).
- **/hunt for PokeIdle** ([Chrome Web Store](https://chromewebstore.google.com/detail/mhnplloljgchpfpcpbhmcokmnefodjnh)): não vem no repositório, porque não tem licença publicada. Instale no Chrome e copie a pasta da versão instalada (`...\User Data\Default\Extensions\<id>\<versão>`) para `extensao/hunt/`.

## Instalação

```bash
export POKEIDLE_HOST=meu-servidor   # host SSH do servidor (no Windows: setx POKEIDLE_HOST meu-servidor)
git clone https://github.com/nathanwag/pokeidle-server.git
cd pokeidle-server
sh scripts/deploy.sh                # testa, compila e instala tudo no servidor
```

No Windows, `powershell -ExecutionPolicy Bypass -File windows\instalar-atalho.ps1` cria o atalho **PokeIdle Server** no Menu Iniciar, que abre a tela por um túnel SSH. Em outro sistema, qualquer visualizador VNC serve pelo mesmo túnel.

Abra a tela, clique em **Iniciar** no quadro de cada conta e faça login. O login fica salvo no servidor.

## Cuidados

- **Termos do jogo:** no máximo 4 contas conectadas ao mesmo tempo por rede (conta também o PC) e nada de VPN, VPS ou proxy.
- Antes de jogar uma conta no PC, desligue ela no ⏻: a mesma conta aberta em dois lugares derruba uma delas.
- A recompra gasta ouro de verdade: comece com lotes pequenos.

Detalhes de funcionamento, comandos e consumo em [`docs/arquitetura.md`](docs/arquitetura.md).

## Créditos

- [PokeIdle Deck](https://github.com/artbruno35/PokeIdleMulti), de Artur Bruno (MIT): recompra, PvP, voto e o visual (`extensao/deck/LICENSE-PokeIdleDeck`).
- [TigerVNC](https://tigervnc.org), [openbox](http://openbox.org), Chromium e a fonte [Inter](https://rsms.me/inter/).

Projeto pessoal, sem vínculo com o pokeidle.io.
