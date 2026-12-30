---
id: ghs-l-5.2
exam: github-advanced-security
lang: pt-br
title: "Priorizando alertas com conjuntos de regras de severidade, campanhas de segurança e descarte automático"
summary: "Aplique conjuntos de regras de verificação de código baseados em severidade em pull requests, lance campanhas de segurança delimitadas dentro dos limites do GitHub e gerencie triagem em massa e descartes automatizados."
---

:::brief Domando um backlog de segurança de 2.400 alertas
Após habilitar CodeQL e Dependabot em 90 repositórios, uma equipe de segurança corporativa enfrenta 2.400 alertas abertos, incluindo 380 descobertas críticas ou altas e centenas de avisos de baixo impacto dentro de suítes de testes. Bloquear todo pull request por causa do passivo existente paralisa entregas de funcionalidades, mas deixar os alertas sem dono faz vulnerabilidades antigas permanecerem abertas indefinidamente. Combinar conjuntos de regras (rulesets) de severidade em PRs para código novo com campanhas de segurança delimitadas e regras automatizadas de descarte separa a prevenção futura da redução estruturada de backlog.
:::

## Aplicando conjuntos de regras de severidade e remediação

Novas vulnerabilidades devem ser bloqueadas antes do merge, enquanto o passivo legado é tratado de forma sistemática. Os **conjuntos de regras de proteção de verificação de código (code scanning protection rulesets)** do GitHub (configurados em **Settings > Rules > Rulesets** do repositório ou da organização, ou na configuração de verificação de código) permitem definir portas exatas de severidade em branches de destino como `main` e `release/*`.

Em vez de reprovar builds em cada nota informativa de lint, um conjunto de regras de verificação de código separa os limites entre duas classes de alertas:

- **Limite de alertas de segurança**: Escolha `Critical`, `High or higher`, `Medium or higher`, `All` ou `None`. A maioria das equipes de produção bloqueia pull requests em **High or higher** (ou **Critical** durante a implantação inicial) para que injeção de SQL, injeção de comando e travessia de caminho não sejam integradas sem revisão.
- **Alertas padrão (qualidade de código / erros)**: Escolha `Errors`, `Errors and warnings`, `All` ou `None` para descobertas não relacionadas à segurança em SARIF ou `security-and-quality`. Definir alertas padrão como `None` ou `Errors` evita que avisos de estilo travem correções urgentes em produção.

Lembre-se de uma regra operacional fundamental: **as verificações de code scanning em pull requests bloqueiam apenas alertas introduzidos ou modificados pelo pull request**, e não alertas legados sem relação que permanecem em outra parte do branch padrão. Para eliminar alertas legados em bases de código existentes, Security Managers utilizam **campanhas de segurança (security campaigns)**.

## Executando campanhas de segurança em escala

As **campanhas de segurança (security campaigns)** permitem que proprietários de organização e Security Managers agrupem alertas abertos relacionados em múltiplos repositórios em uma iniciativa de remediação com prazo definido, atribuam responsáveis claros e ajudem desenvolvedores a corrigir lotes rapidamente com o **Copilot Autofix**.

O GitHub aplica dois limites operacionais rígidos às campanhas de segurança:

| Parâmetro da campanha | Limite aplicado | Implicação operacional |
|---|---|---|
| **Máximo de alertas por campanha** | **1.000 alertas** | Restrinja filtros por CWE, ID de regra, severidade, equipe ou `autofix:supported` quando o backlog ultrapassar 1.000 |
| **Máximo de campanhas ativas** | **10 campanhas ativas** por organização | Feche ou exclua campanhas concluídas antes de iniciar novas ondas |

Toda campanha de segurança exige:

1. **Escopo e seleção**: Filtre a partir do **Security Overview** (por exemplo, `severity:critical,high` ou `cwe:89`, ou modelos integrados de campanha como *SQL Injection* ou *High-confidence Autofixable alerts*) abrangendo até 1.000 alertas entre os repositórios selecionados.
2. **Gerentes da campanha e data limite**: Atribua um ou mais gerentes de campanha como pontos de contato e defina uma data de entrega alvo para que os gerentes de engenharia planejem a capacidade do sprint.
3. **Execução pelos desenvolvedores**: As equipes dos repositórios veem um banner dedicado da campanha na guia **Security** e podem gerar pull requests do Autofix para múltiplos alertas de uma só vez (ou atribuir alertas ao **Agentic Autofix** quando habilitado) em vez de corrigir um arquivo por sprint.
4. **Acompanhamento de progresso**: O Security Overview exibe o percentual de conclusão (`Fixed`, `Dismissed`, `In progress`, `Open`) entre repositórios sem exigir exportações manuais em planilhas.

:::exam-lens Campanhas de segurança vs. conjuntos de regras em PR
No GH-500, distinga **prevenir novos alertas** de **reduzir a dívida de alertas existentes**. **Code scanning protection rulesets** aplicam limites de severidade em pull requests recebidos. **Security campaigns** agrupam até **1.000** alertas abertos existentes (com até **10** campanhas ativas) entre repositórios com prazos, contatos gerenciais e fluxos Autofix para remediar o backlog histórico.
:::

## Triagem em massa, descarte automático e exceções documentadas

Feeds de alertas de alto volume acumulam ruído previsível vindo de diretórios de teste, dependências exclusivas de desenvolvimento ou padrões arquiteturais aceitos. Tratar esse volume com consistência evita a fadiga de alertas preservando a trilha de auditoria.

Para **Supply Chain Security (Dependabot)**, o GitHub oferece **regras de triagem automática de alertas do Dependabot (auto-triage rules)** (incluindo regras predefinidas do GitHub e regras personalizadas da organização). As regras de triagem automática descartam automaticamente alertas de baixo risco que atendem a critérios explícitos, como vulnerabilidades que afetam **apenas dependências de desenvolvimento** (`scope: development`) ou avisos baixos/médios que cumprem condições estritas, podendo restringir PRs automáticos de atualização de segurança do Dependabot aos alvos de alta prioridade.

Para **Code Security (CodeQL e SARIF)**, a triagem em massa opera na guia **Security** ou por meio da **Code Scanning REST API** (`PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}`). Sempre aplique dois padrões de documentação ao descartar alertas em massa:

1. **Use o `dismissed_reason` exato**: Escolha `used in tests`, `won't fix` ou `false positive` com precisão, em vez de marcar todo descarte como `false positive`.
2. **Exija um `dismissed_comment` significativo**: Registre o ID do ticket, o controle compensatório ou a nota de verificação (por exemplo, `"Verified mock fixture only under tests/fixtures; excluded from prod bundle per SEC-412"`). Scripts automatizados e Security Managers devem auditar descartes em massa regularmente no Security Overview e no log de auditoria da organização.

:::warning Nunca descarte automaticamente alertas críticos ou altos de produção às cegas
Escrever um script cron que descarte automaticamente todos os alertas com mais de 90 dias ou todos os alertas de um nível de severidade destrói a visibilidade de risco e viola controles de auditoria de conformidade. Automatize o descarte apenas para categorias bem delimitadas e verificadas como não exploráveis (como regras para dependências exclusivas de desenvolvimento ou fixtures de teste fora de produção verificadas) com comentários explícitos.
:::

Pratique a triagem de alertas e a documentação de um descarte elegível em massa usando `gh api` no terminal guiado abaixo.

```oca-lab
{
  "id": "ghs-l-5-2-gh-api-triage",
  "type": "terminal",
  "guidedCLI": true,
  "hostTitle": "secops@audit-ws: ~ (gh CLI)",
  "envBadge": "GitHub CLI",
  "promptText": "secops@audit-ws:~$",
  "inputLabel": "Entrada de comando GitHub CLI",
  "placeholder": "Digite o comando gh api para esta etapa...",
  "welcome": "GitHub CLI v2.65 autenticado na org 'acme-fintech'.\nRepositório alvo: acme-fintech/checkout-api\nConclua as três tarefas de triagem de alerta em ordem.",
  "title": "Triar e descartar um alerta de fixture de teste com gh api",
  "prompt": "Use gh api para listar alertas críticos abertos de code scanning, inspecionar as instâncias do alerta #42 e descartar o alerta #42 como 'used in tests' com um motivo documentado.",
  "trademark": "Simulação no navegador baseada na documentação do GitHub. GitHub e GitHub Advanced Security são marcas registradas da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "tasks": [
    {
      "id": "list-critical",
      "prompt": "Listar alertas críticos abertos de code scanning em acme-fintech/checkout-api",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts?state=open&severity=critical",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts\\?state=open&severity=critical$"
      ],
      "output": "[{\"number\":42,\"rule\":{\"id\":\"js/sql-injection\",\"security_severity_level\":\"critical\"},\"most_recent_instance\":{\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19}}}]",
      "diagnostics": [
        {
          "match": "state=open",
          "why": "Inclua os parâmetros de consulta state=open e severity=critical em /repos/acme-fintech/checkout-api/code-scanning/alerts."
        }
      ]
    },
    {
      "id": "get-instances",
      "prompt": "Listar todas as instâncias de branch do alerta de code scanning #42",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances$"
      ],
      "output": "[{\"ref\":\"refs/heads/main\",\"state\":\"open\",\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19,\"end_line\":19}}]",
      "diagnostics": [
        {
          "match": "alerts/42",
          "why": "Consulte o sub-recurso /instances no alerta 42 para verificar cada ref e caminho afetado."
        }
      ]
    },
    {
      "id": "dismiss-alert",
      "prompt": "Descartar o alerta #42 via PATCH com state=dismissed, dismissed_reason='used in tests' e um dismissed_comment",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api -X PATCH /repos/acme-fintech/checkout-api/code-scanning/alerts/42 -f state=dismissed -f dismissed_reason='used in tests' -f dismissed_comment='Mock fixture only, excluded from build'",
      "accept": [
        "^gh\\s+api\\s+(-X|--method)\\s+PATCH\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42\\b.*state=dismissed.*dismissed_reason=[\"']?used in tests[\"']?.*dismissed_comment="
      ],
      "output": "{\"number\":42,\"state\":\"dismissed\",\"dismissed_reason\":\"used in tests\",\"dismissed_comment\":\"Mock fixture only, excluded from build\"}",
      "diagnostics": [
        {
          "match": "PATCH",
          "why": "Inclua -f state=dismissed, -f dismissed_reason='used in tests' e -f dismissed_comment='...'."
        }
      ]
    }
  ]
}
```

## Projetando fluxos de triagem sustentáveis e faixas de SLA

Grandes backlogs de alertas raramente diminuem apenas com sprints isolados de limpeza. Equipes de operações de segurança combinam **conjuntos de regras de proteção (protection rulesets)** (impedindo novas regressões em pull requests) com **SLAs de remediação em camadas** vinculados à explorabilidade e à exposição. Uma cadência operacional prática agrupa os alertas em três filas:

1. **Contenção imediata (24 a 72 horas)**: Segredos válidos expostos em produção detectados pelo Secret Protection, alertas Critical do Dependabot em serviços expostos à internet com pontuações EPSS altas e descobertas Critical do CodeQL em endpoints acessíveis externamente.
2. **Fila de campanhas agendadas (7 a 30 dias)**: Padrões de code scanning de alta severidade repetidos em múltiplos serviços, agrupados em **campanhas de segurança (security campaigns)** direcionadas dentro do limite de 1.000 alertas por campanha, para que cada equipe proprietária receba um prazo claro, orientação de remediação e sugestões de pull requests do Copilot Autofix.
3. **Higiene orientada por políticas (trimestral)**: Alertas de manutenibilidade de baixo risco, dependências verificadas exclusivas de desenvolvimento cobertas por regras de triagem automática do Dependabot e fixtures de teste documentadas encerradas com valores estruturados de `dismissed_reason` (`used in tests`, `false positive` ou `won't fix`) mais um comentário de auditoria referenciando o ticket de controle.

Revise as taxas de descarte no Security Overview todo mês. Um pico acentuado de fechamentos como `won't fix` ou `false positive` em uma equipe geralmente indica uma suíte de consultas ruidosa que precisa de ajuste ou falta de orientação aos desenvolvedores, e não redução real de risco.

:::predict Preveja antes de verificar: sua equipe de segurança seleciona 1.450 alertas XSS abertos de severidade High em 60 repositórios no Security Overview e clica em **Create security campaign**. O GitHub criará uma única campanha com todos os 1.450 alertas?
**Não.** Uma única campanha de segurança comporta no máximo **1.000 alertas**. Você deve restringir o filtro (por exemplo, dividir por equipe da organização, grupo de repositórios ou `autofix:supported`) em duas campanhas separadas, mantendo-se dentro do limite da organização de **10 campanhas ativas**.
:::

Retornando ao backlog corporativo de 2.400 alertas, a equipe de segurança habilita um conjunto de regras de proteção de code scanning bloqueando novos alertas de segurança **High or higher** em `main`, configura regras de triagem automática do Dependabot para alertas verificados exclusivos de desenvolvimento, documenta exclusões de fixtures de teste via `used in tests` e lança **campanhas de segurança** delimitadas (abaixo de 1.000 alertas cada) combinadas com Copilot Autofix para eliminar as 380 descobertas críticas e altas.
