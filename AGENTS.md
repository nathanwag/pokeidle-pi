# PokeIdle Server: instruções para agentes

As 4 contas do pokeidle.io caçando 24 h no servidor de casa (acesso e valores na skill `homelab`), com a cara e as funções do PokeIdle Deck (recompra, PvP, voto, ULTRA). O `README.md` é a página pública (requisitos, instalação, cuidados); o detalhe de uso e funcionamento fica em `docs/arquitetura.md`. Leia a seção que toca o que vai mudar.

- `docs/arquitetura.md`: vigia, recompra, comandos no servidor, estado em disco, units e consumo medido.
- `DESIGN.md`: cores, medidas e componentes da tela (fundo do deck, cabeçalho, janelas) e as decisões visuais. Leia antes de mudar qualquer coisa visível.
- `.agents/STATE.md`: o que está em andamento ou pendente (skill `checkpoint`).

## Desenvolvimento

- Go sem CGO, compilado no PC para `linux/arm64`. `go test ./...` testa a CLI de ponta a ponta com systemd e navegador falsos, e roda no Node (pulado sem ele) o JavaScript que o adaptador manda à página; adaptadores reais em `internal/sistema` (o JS do jogo só em `jogo.go`), página do deck em `internal/ui`, extensão em `extensao/deck`.
- Deploy: `sh scripts/deploy.sh` (testa, compila, envia e instala no servidor), com o host SSH do servidor em `POKEIDLE_HOST` (o atalho do Windows também usa). Scripts e `deploy/` em LF.
- O Chromium só lê a extensão ao abrir: depois de mudar `extensao/`, reinicie as contas abertas (`sudo systemctl restart pokeidle@N`).

## Regras

- Uma conta não pode estar aberta em dois lugares: o jogo derruba uma delas. Antes de testar uma conta no PC, ela é desligada no servidor.
- Termos do jogo: no máximo 4 contas conectadas por rede; sem VPN, VPS nem proxy.
- O `/hunt` (`extensao/hunt`) é de terceiros sem licença: fica só na cópia local, fora do git (`.gitignore`). Nunca o adicione.
- Nada da rede de casa no repositório (host, usuário, VPN, IPs): o código lê de `POKEIDLE_HOST` e do usuário que instala; os valores ficam na skill `homelab`. Decidido em 2026-12-11, para o repositório poder ser público.
- A experiência deve continuar igual à do Deck (quadros, cores, janela de recompra); lives (Twitch/Kick) ficaram de fora por decisão do usuário. Detalhe em `DESIGN.md`.
- Recompra gasta ouro de verdade: mudança na lógica dela começa por teste.
- O PokeIdle Deck foi desinstalado do PC em 2026-12-02; para voltar, é download novo com conferência do hash.

## Arquitetura (decidido em 2026-12-10)

- O `cli.Navegador` fala em operações do jogo (ler, ULTRA, ritmo, recompra, PvP); JavaScript que mexe no jogo só em `internal/sistema/jogo.go`. O cabeçalho dentro do jogo pede só a ação e a ponte da conta resolve qual é (`cli.AtenderPagina`).
- Não unificar recompra e PvP num mecanismo genérico de configuração: depois do item acima sobram duas funções curtas com regras de reenvio diferentes de propósito, e o genérico seria mais raso que elas.
- Não quebrar a passada do vigia (`vigiar`) em decisão pura + efeitos enquanto ela não ganhar regras novas: os testes pela CLI já cobrem, e os bugs prováveis ficam nos efeitos.
