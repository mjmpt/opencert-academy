---
id: ghs-l-2.2
exam: github-advanced-security
lang: pt-br
title: "Prevenindo exposição de segredos com push protection e verificações de validade"
summary: "Bloqueie credenciais hardcoded antes que cheguem aos repositórios remotos usando push protection, entenda o que dispara bloqueios na CLI e em edições na web, e priorize vazamentos ativos com verificações de validade de parceiros."
---

:::brief Rejeição de push à tarde na branch de release
Às 15:10, um engenheiro de backend executa `git push origin feature/webhook-sync` e o GitHub rejeita o push com `GH013: Repository rule violations found` e uma URL apontando para um segredo detectado em `config/webhooks.json`. O engenheiro cogita clicar no link de bypass para entregar mais rápido, enquanto a liderança de segurança nota dois alertas antigos de segredos no mesmo repositório marcados como `active` versus `inactive`. Entender exatamente quando o push protection bloqueia, quando bypasses criam alertas e o que as verificações de validade comprovam mantém a credencial fora do histórico do Git.
:::

## Como o push protection barra vazamentos antes que cheguem ao remoto

O **Push protection** desloca a detecção de segredos de alertas pós-merge para prevenção pre-receive. Quando habilitado em um repositório (ou habilitado no nível do usuário para pushes em repositórios públicos), o GitHub inspeciona cada objeto de push recebido antes de atualizar referências de branch ou tag. Se um commit contém um segredo suportado, o GitHub aborta o push e exibe:

- O **tipo de segredo** (como um personal access token do GitHub, chave de acesso AWS ou chave Stripe).
- O **SHA do commit**, **caminho do arquivo** e **número da linha** exatos dentro do payload do push.
- Instruções de remediação explicando como remover o segredo e fazer amend ou rebase do commit, além de uma **URL única de bypass** (governada pelas regras de bypass do repositório ou delegated bypass).

O push protection avalia commits em três pontos de entrada:

1. **Pushes via Git CLI / IDE** por HTTPS ou SSH (`git push`).
2. **Edições na interface web do GitHub**, criações de arquivo e uploads de arquivo.
3. **Commits via API** e pushes de ferramentas automatizadas, salvo quando o ator possui uma isenção explícita de delegated bypass.

Como os commits rejeitados nunca atualizam referências remotas, nenhum alerta de secret scanning é gerado quando o desenvolvedor remove o token localmente e refaz o push. Remover um token de um único commit ou fazer amend do `HEAD` antes do push elimina completamente a sobrecarga de rotação de chaves.

## Quais padrões o push protection consegue bloquear

Nem todo padrão de segredo executa no push protection por padrão. Como bloquear um push interrompe imediatamente o trabalho do desenvolvedor, o GitHub restringe o push protection a padrões com alta precisão e baixa taxa de falsos positivos, ou padrões incluídos explicitamente no bloqueio:

| Controle | Momento | Tipos de segredos avaliados | Ação quando um segredo corresponde |
|---|---|---|---|
| **Push protection (padrões de parceiros)** | Pre-receive (antes da conclusão do push) | Tokens de parceiros suportados no programa de parceiros do GitHub | Bloqueia o push; usuário precisa remover o segredo ou solicitar/executar bypass |
| **Push protection (padrões genéricos)** | Pre-receive (quando varredura genérica e push protection estão habilitados) | Segredos estruturados não provedores (chaves privadas, strings de conexão de BD) | Bloqueia o push quando habilitado na configuração do repositório/organização |
| **Push protection (padrões personalizados)** | Pre-receive (somente se habilitado explicitamente por padrão personalizado) | Padrões regex de organização/repositório/empresa | Apenas gera alerta por padrão; bloqueia o push após o autor promover o padrão para push protection |
| **Secret scanning histórico** | Assíncrono (pós-push / revarredura) | Todos os padrões de parceiros, genéricos, de IA e personalizados habilitados | Gera alerta aberto na aba Security; não reverte o push |
| **Verificações de validade (Validity checks)** | Verificação sob demanda ou automática de parceiro | Tokens de parceiros suportados (ex.: GitHub, AWS, Azure, Slack, Google) | Consulta a API do parceiro para relatar status `active`, `inactive` ou `unknown` |

:::exam-lens O que acontece com commits fora do HEAD em um push com vários commits
Suponha que um desenvolvedor faça commit de uma chave secreta Stripe no commit `A`, perceba o erro, apague a chave no commit `B` e então execute `git push` enviando `A` e `B` juntos. O push protection analisa **todos os commits do push**, não apenas a árvore final em `B`. O GitHub bloqueia o push inteiro porque o commit `A` entraria no histórico do Git do repositório. O desenvolvedor deve fazer squash ou rebase interativo (`git rebase -i`) para remover o segredo do commit `A` antes de fazer o push.
:::

## Entendendo verificações de validade para triagem mais rápida

Quando o secret scanning histórico revela dezenas de alertas, as equipes têm dificuldade para distinguir credenciais ativas de produção daquelas rotacionadas há três anos. As **Validity checks** (verificações de validade) resolvem esse problema de priorização verificando se uma credencial de parceiro detectada ainda está ativa junto ao endpoint de validação do provedor emissor, sem que desenvolvedores testem credenciais manualmente em scripts de produção.

O GitHub reporta três estados de validade nos alertas de segredos suportados:

- **`active`**: O provedor confirmou que a credencial está válida e utilizável no momento. Trate alertas `active` como incidentes P0/P1 imediatos que exigem revogação da chave e inspeção de logs de acesso.
- **`inactive`**: O provedor confirmou que a credencial foi revogada, expirou ou foi desativada. Embora você ainda documente e feche o alerta (tipicamente como `revoked` após confirmar que nenhuma chave substituta compartilha o mesmo padrão), chaves inativas não representam risco ativo de exploração.
- **`unknown`**: O GitHub não conseguiu verificar a validade, seja porque o parceiro ainda não participa das verificações de validade, o padrão é genérico ou personalizado sem endpoint de validação, ou ocorreu um erro transitório no provedor.

Administradores podem habilitar **verificações automáticas de validade** no nível de repositório ou organização (para que o GitHub verifique tokens suportados automaticamente na detecção) e também clicar em **Check validity** (ou chamar a REST API) para uma nova verificação sob demanda após rotacionar um segredo no provedor de nuvem.

:::warning Confiar em `unknown` como seguro ou fazer bypass casual do push protection
Um status de validade `unknown` nunca significa que um segredo é inofensivo; tokens internos personalizados e senhas genéricas de banco sempre mostram `unknown` porque o GitHub não possui endpoint externo para verificá-los. Da mesma forma, se um desenvolvedor fizer bypass do push protection usando **"It's used in tests"** ou **"I'll fix it later"**, o GitHub permite a passagem do push **e cria imediatamente um alerta** (ou registra o evento de bypass no Security Overview e no audit log) para que as equipes de segurança mantenham visibilidade.
:::

## Corrigindo um push bloqueado de forma limpa e verificando validade via CLI

Quando o push protection bloqueia um push local, nunca use um bypass apenas para economizar dois minutos. Em vez disso, remova a credencial do(s) commit(s) afetado(s), mova o valor para uma variável de ambiente ou segredo do GitHub Actions e refaça o push. A sequência no terminal abaixo mostra um bloqueio real `GH013`, limpeza de histórico no commit ainda não enviado e consulta de validade de alertas via `gh api`:

```text
remote: error: GH013: Repository rule violations found for refs/heads/feature/webhook-sync.
remote: Review all findings at https://github.com/octo-fintech/billing/security/secret-scanning/unblock-secret/...
remote:
remote:       [GitHub Personal Access Token]
remote:        locations:
remote:          - commit: 9f4c21a8e7b1d302...
remote:            path: config/webhooks.json:14
```

Para remediar localmente antes que o segredo chegue ao GitHub:

```bash
# 1. Remove the secret from config/webhooks.json (use env var reference instead)
# 2. If the secret was in the latest unpushed commit, amend it; if earlier, rebase interactively
git add config/webhooks.json
git commit --amend --no-edit
git push origin feature/webhook-sync

# 3. After enabling validity checks, list all open alerts that are confirmed active
gh api "repos/octo-fintech/billing/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, type: .secret_type_display_name, validity: .validity, created: .created_at}'

# 4. Trigger an on-demand validity check via API after rotating a specific alert's token
gh api --method POST repos/octo-fintech/billing/secret-scanning/alerts/18/check-validity
```

Observe que `git commit --amend` funciona apenas quando o segredo está no commit mais recente ainda não enviado. Se o segredo apareceu dois commits atrás em uma série não enviada de três commits, `git rebase -i origin/main` permite editar (`edit`) aquele commit específico, remover o segredo e reaplicar os commits restantes de forma limpa.

:::predict Preveja antes de conferir: o push protection bloqueia um push contendo um segredo em `tests/mock_auth.py`. O desenvolvedor clica na URL de bypass e escolhe **It's used in tests**. O GitHub cria um alerta de secret scanning ou suprime o alerta?
O GitHub **cria um alerta de secret scanning** (fechado/resolvido ou rastreado conforme o motivo de bypass e as configurações do repositório) e registra o bypass no **audit log** e nas métricas de bypass do Security Overview. Escolher **"I'll fix it later"** abre imediatamente um alerta de secret scanning **aberto** (`open`) para que revisores de segurança acompanhem a remediação. Somente remover o segredo antes do push evita registrar um segredo no histórico do Git.
:::

## Concluindo o incidente do push da tarde

De volta à `feature/webhook-sync`, o engenheiro de backend **não** deve clicar no link de bypass para um token real de webhook:

- **Faça amend ou rebase localmente**: Remova o token de `config/webhooks.json`, substitua por uma variável de ambiente em tempo de execução, faça amend do commit `9f4c21a8e7b1d302` e envie por push de forma limpa. Nenhuma credencial entra no GitHub, portanto nenhuma rotação é necessária.
- **Faça triagem dos dois alertas existentes por validade**: Execute uma verificação de validade sob demanda ou automática nos alertas antigos do repositório. Revogue imediatamente a credencial `active` no provedor, confirme que o alerta `inactive` já foi desativado e resolva ambos os alertas com os motivos de fechamento adequados.
