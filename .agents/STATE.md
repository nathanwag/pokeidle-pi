# Estado

Tornar o repositório público (decidido em 2026-12-11, no mesmo repositório, mantendo os commits).

Feito: `/hunt` fora do git e de todo o histórico (`git filter-repo`), rede de casa trocada no histórico e no código (`POKEIDLE_HOST`), e-mail dos commits trocado pelo noreply do GitHub. Backup do histórico antigo em `../pokeidle-server-antes-da-limpeza-2026-12-11.bundle` (contém o `/hunt`: não publique; apague depois do passo 3).

Falta, com o ok do usuário:
1. `git push --force origin main` (o GitHub ainda tem o histórico antigo).
2. Pedir ao GitHub Support (support.github.com, "Removing sensitive data") que apague as views em cache e rode o GC: os commits antigos continuam abrindo pelo hash até lá. Informar o repositório e os commits de `.git/filter-repo/first-changed-commits`.
3. Com a confirmação do suporte, `gh repo edit --visibility public --accept-visibility-change-consequences`.
