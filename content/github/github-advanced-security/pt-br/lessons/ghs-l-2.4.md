---
id: ghs-l-2.4
exam: github-advanced-security
lang: pt-br
title: "Políticas de delegated bypass, destinatários de alertas e exclusões de caminho"
summary: "Configure políticas de delegated bypass baseadas em papéis para o push protection, direcione alertas para destinatários de segurança adicionais e suprima diretórios de teste ruidosos com .github/secret_scanning.yml."
---

:::brief Auditoria de conformidade e chamado de monorepo de CI ruidoso
Duas equipes procuram sua central de segurança de plataforma na mesma tarde. A área de conformidade exige que desenvolvedores comuns no repositório `core-banking` parem de fazer bypass do push protection sem aprovação de pares de segurança, enquanto um bot noturno de migração de dados não pode travar. Enquanto isso, a equipe de QA em um monorepo separado `e2e-suite` é inundada por alertas de segredos sempre que especificações de integração enviam mock tokens sintéticos em `fixtures/mock-keys/`. Ambas as equipes precisam de controles direcionados sem desabilitar o Secret Protection.
:::

## Governando o push protection com delegated bypass

Por padrão, o push protection permite que qualquer colaborador com acesso de escrita faça bypass de um bloqueio clicando na URL de desbloqueio e escolhendo um motivo. Em organizações reguladas, o auto-bypass cria uma lacuna de conformidade porque uma única pessoa consegue tanto introduzir um segredo quanto dispensar a trava.

O **Delegated bypass for push protection** (disponível em repositórios pertencentes a organizações no GitHub Team ou Enterprise com o GitHub Secret Protection habilitado) substitui exceções autônomas por um fluxo de aprovação:

- **Lista de bypass direto**: Define quem mantém autoridade para aprovar solicitações e fazer bypass de bloqueios diretamente. **Organization owners** e **security managers** sempre pertencem ao grupo de bypass, junto com quaisquer equipes, papéis padrão ou papéis personalizados adicionados à lista de bypass (assim como usuários atribuídos a um papel personalizado com `"Review and manage secret scanning bypass requests"`).
- **Ciclo de revisão para todos os demais**: Qualquer colaborador fora da lista de bypass que receber um bloqueio `GH013` pode enviar uma solicitação de bypass com justificativa (`false_positive`, `used_in_tests` ou `will_fix_later` mais observações). Revisores designados inspecionam a solicitação nas configurações de Security do repositório ou na fila de revisão de alertas e aprovam ou negam. Solicitações de bypass não resolvidas **expiram após 7 dias**, exigindo uma nova solicitação se o push ainda precisar de exceção.
- **Isenções para automação confiável**: Atores não humanos de alta frequência como bots de espelhamento de repositório, pipelines de migração ou contas de automação de release podem ser adicionados à **exemption list** para que seus commits pulem o push protection completamente em vez de bloquear execuções automatizadas.

| Modelo de controle de bypass | Quem pode fazer bypass imediatamente | Como colaboradores sem privilégio prosseguem | Melhor caso de uso |
|---|---|---|---|
| **Push protection padrão (sem delegação)** | Qualquer usuário com acesso `Write` | Clica no link de bypass e escolhe o motivo imediatamente | Fase inicial de adoção ao coletar métricas base de falsos positivos |
| **Delegated bypass (lista de bypass + revisão)** | Org owners, security managers, papéis/equipes listados | Envia solicitação de bypass; expira após 7 dias se não aprovada | Repositórios produtivos e regulados que exigem segregação de funções |
| **Isenções de delegated bypass** | Contas de bot ou serviço isentas pulam a avaliação | N/A (aplica-se apenas a atores não humanos/de automação nomeados) | Ferramentas automatizadas de migração ou contas de serviço verificadas |

:::exam-lens O delegated bypass também cobre edições na web
Lembre-se de que o delegated bypass não se aplica apenas ao `git push` em um terminal. Ele impõe exatamente o mesmo fluxo de revisão em arquivos **criados, editados ou enviados pela interface web do GitHub**. Fique atento também à janela de **expiração de 7 dias** em solicitações de bypass pendentes e à diferença entre a **lista de bypass** (pode aprovar/fazer bypass) e **isenções** (pula totalmente o push protection).
:::

## Roteando notificações para destinatários adicionais de alertas

Por padrão, o GitHub notifica administradores de repositório, organization owners e security managers quando o secret scanning gera um alerta. Em grandes organizações de engenharia, porém, um administrador de plataforma do repositório pode não saber qual equipe de microsserviço é dona de uma chave de parceiro rotacionada, ou uma caixa de e-mail dedicada do SOC pode precisar de notificações instantâneas sem deter privilégios completos de Repository Admin.

O Secret Protection permite configurar **destinatários adicionais de alertas (additional alert recipients)** por repositório (até cinco usuários ou equipes por repositório nas configurações do repositório em **Advanced Security** -> **Secret Protection**):

- Adicionar uma equipe ou usuário como destinatário de alertas concede notificação e visibilidade sobre alertas de segredos daquele repositório sem elevá-los a Repository Admin completo.
- Combine destinatários de alertas com um papel personalizado de repositório que conceda `View secret scanning alerts` quando a equipe destinatária precisar inspecionar localizações de alertas na interface sem modificar regras de branch ou webhooks do repositório.

:::warning Não confunda destinatários de alertas com aprovadores de bypass
Adicionar uma equipe em **additional alert recipients** garante que ela seja notificada quando um alerta abrir, mas **não** concede automaticamente permissão para aprovar **solicitações de delegated bypass**. A aprovação de bypass exige participação na **lista de bypass** (ou Organization Owner, Security Manager ou papel personalizado com `"Review and manage secret scanning bypass requests"`).
:::

## Excluindo pastas e arquivos com `.github/secret_scanning.yml`

Quando um repositório contém legitimamente chaves sintéticas, payloads simulados ou fixtures de fabricantes terceiros usados apenas em testes automatizados, triar alertas repetidos desperdiça horas de segurança. Em vez de desabilitar o Secret Protection no repositório inteiro, adicione um arquivo `.github/secret_scanning.yml` na **branch padrão**:

```yaml
# .github/secret_scanning.yml
paths-ignore:
  - "fixtures/mock-keys/**"
  - "docs/examples/*.md"
  - "tests/testdata/synthetic_*.json"
```

Entender como `.github/secret_scanning.yml` se comporta evita erros de configuração:

1. **Posição na branch padrão**: O GitHub lê `.github/secret_scanning.yml` a partir da **branch padrão** do repositório (como `main`), e não de branches de feature ainda não mescladas.
2. **Status de fechamento automático**: Qualquer segredo detectado dentro de um caminho ignorado é **fechado automaticamente como `ignored by configuration`** em vez de permanecer como alerta aberto.
3. **Supressão de webhooks**: Alertas fechados por `paths-ignore` **não** disparam eventos de webhook `secret_scanning_alert` ou `secret_scanning_alert_location`, evitando ruído em SIEM ou Slack integrados.
4. **Alinhamento com o push protection**: Diretórios excluídos via `secret_scanning.yml` também ficam excluídos das verificações do push protection depois de configurados na branch padrão, permitindo que engenheiros de QA enviem fixtures aprovados sem esbarrar em bloqueios `GH013`.
5. **Sem curingas amplos demais**: Nunca coloque padrões genéricos como `**/*.json` ou `src/**` em `paths-ignore`. Exclusões amplas demais escondem silenciosamente segredos reais de produção enviados junto a arquivos de configuração.

:::predict Preveja antes de conferir: um desenvolvedor cria um PR na branch `feature/qa-tests` que adiciona `.github/secret_scanning.yml` ignorando `tests/mocks/**` E adiciona uma chave AWS fictícia dentro de `tests/mocks/sample.env` no mesmo PR. O push protection vai ignorar a chave fictícia durante esse `git push`?
Não. O GitHub lê `.github/secret_scanning.yml` a partir da **branch padrão** (`main`) do repositório. Até que `.github/secret_scanning.yml` seja mesclado primeiro na branch padrão, o push protection na `feature/qa-tests` continua avaliando `tests/mocks/sample.env` e bloqueia o push. Faça merge de `.github/secret_scanning.yml` na branch padrão antes de enviar mock fixtures por push.
:::

## Verificando exclusões e status de bypass com a GitHub CLI

Administradores auditam a presença de `.github/secret_scanning.yml` nos repositórios e verificam se alertas fechados foram encerrados por configuração ou por descarte humano:

```bash
# Verify .github/secret_scanning.yml exists on the default branch of e2e-suite
gh api repos/octo-qa/e2e-suite/contents/.github/secret_scanning.yml \
  --jq '{name: .name, path: .path, sha: .sha}'

# Inspect resolved secret scanning alerts and group by resolution reason
gh api --paginate "repos/octo-qa/e2e-suite/secret-scanning/alerts?state=resolved" \
  --jq 'group_by(.resolution) | map({resolution: .[0].resolution, count: length})'

# Review audit log entries for push protection bypass events in an organization
gh api "orgs/octo-banking/audit-log?phrase=action:secret_scanning_push_protection" \
  --jq '.[] | {actor: .actor, action: .action, repo: .repo, reason: .bypass_reason, created_at: .created_at}'
```

Verificar o audit log da organização em busca de eventos `secret_scanning_push_protection` confirma quem aprovou bypasses, quais contas de serviço isentas pularam verificações e se alguma equipe está abusando de `will_fix_later`.

## Resolvendo ambas as solicitações da tarde

Ambas as equipes recebem governança restrita e auditável sem enfraquecer a higiene de segredos:

- **Regra de conformidade do `core-banking`**: Habilite o **Delegated bypass** no push protection, restrinja a lista de bypass a Security Managers e à equipe líder de AppSec, exija que todos os desenvolvedores de features enviem solicitações de bypass (expiração de 7 dias) e adicione apenas a conta verificada `nightly-migration-bot` à lista de **isenções**. Adicione a equipe de plantão de Core Banking como **destinatário adicional de alertas** para que notificações cheguem aos responsáveis imediatamente.
- **Fixtures ruidosos do `e2e-suite`**: Faça merge de `.github/secret_scanning.yml` na `main` primeiro com uma entrada `paths-ignore` bem delimitada para `"fixtures/mock-keys/**"`. Futuros mock fixtures nesse diretório fecharão silenciosamente como `ignored by configuration` sem disparar webhooks ou bloquear pushes de QA, enquanto o restante do repositório permanece protegido.
