# PokeIdle Server: instruções para agentes

As 4 contas do pokeidle.io caçando 24 h no servidor de casa (skill `homelab`), com a cara e as funções do PokeIdle Deck (recompra, PvP, voto, ULTRA). O `README.md` é a documentação completa: uso, comandos no servidor, arquitetura e cuidados. Leia a seção que toca o que vai mudar.

- `DESIGN.md`: cores, medidas e componentes da tela (fundo do deck, cabeçalho, janelas) e as decisões visuais. Leia antes de mudar qualquer coisa visível.
- `.agents/STATE.md`: o que está em andamento ou pendente. Existe sempre, mesmo sem nada pendente (decisão do usuário, 2026-12-11).

## Desenvolvimento

- Go sem CGO, compilado no PC para `linux/arm64`. `go test ./...` testa a CLI de ponta a ponta com systemd e navegador falsos; adaptadores reais em `internal/sistema` (o JS do jogo só em `jogo.go`), página do deck em `internal/ui`, extensão em `extensao/deck`.
- Deploy: `sh scripts/deploy.sh` (testa, compila, envia e instala no servidor). Scripts e `deploy/` em LF.
- O Chromium só lê a extensão ao abrir: depois de mudar `extensao/`, reinicie as contas abertas (`sudo systemctl restart pokeidle@N`).

## Regras

- Uma conta não pode estar aberta em dois lugares: o jogo derruba uma delas. Antes de testar uma conta no PC, ela é desligada no servidor.
- Termos do jogo: no máximo 4 contas conectadas por rede; sem VPN, VPS nem proxy.
- O repositório é privado porque guarda o `/hunt` (`extensao/hunt`), extensão de terceiros sem licença: não publique.
- A experiência deve continuar igual à do Deck (quadros, cores, janela de recompra); lives (Twitch/Kick) ficaram de fora por decisão do usuário. Detalhe em `DESIGN.md`.
- Recompra gasta ouro de verdade: mudança na lógica dela começa por teste.
- O PokeIdle Deck foi desinstalado do PC em 2026-12-02; para voltar, é download novo com conferência do hash.

## Arquitetura (decidido em 2026-12-10)

- O `cli.Navegador` fala em operações do jogo (ler, ULTRA, ritmo, recompra, PvP); JavaScript que mexe no jogo só em `internal/sistema/jogo.go`. O cabeçalho dentro do jogo pede só a ação e a ponte da conta resolve qual é (`cli.AtenderPagina`).
- Não unificar recompra e PvP num mecanismo genérico de configuração: depois do item acima sobram duas funções curtas com regras de reenvio diferentes de propósito, e o genérico seria mais raso que elas.
- Não quebrar a passada do vigia (`vigiar`) em decisão pura + efeitos enquanto ela não ganhar regras novas: os testes pela CLI já cobrem, e os bugs prováveis ficam nos efeitos.
