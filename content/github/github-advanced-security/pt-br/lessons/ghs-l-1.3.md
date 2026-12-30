---
id: ghs-l-1.3
exam: github-advanced-security
lang: pt-br
title: "Detectando, triando e respondendo a alertas de segurança no GitHub"
summary: "Navegue pelas abas de segurança dos repositórios e visões do Security Overview da organização, entenda como alertas de segredos, Dependabot e code scanning são disparados e resolvidos, e automatize a triagem com a GitHub CLI."
---

:::brief Triagem de operações de segurança na terça-feira de manhã
Seu engenheiro de plantão de AppSec abre o Slack e encontra três notificações separadas da atividade noturna: um advisory recém-divulgado disparou 42 Dependabot alerts em serviços Node internos, uma varredura do CodeQL em PR apontou uma falha de path traversal em uma rota de API e um webhook de parceiro reportou um token ativo em um repositório de suporte arquivado. Tratar todos os três alertas com o mesmo fluxo de descarte ou olhar apenas a aba de um repositório deixa passar localizações relacionadas e atrasa a contenção.
:::

## Como o GitHub detecta e agrupa alertas de segurança

O GitHub centraliza achados de todos os três motores de proteção na aba **Security** de cada repositório (também exibida como **Security and quality** em organizações com visões de qualidade de código habilitadas) e os agrega em organizações e empresas no **Security Overview**. Embora os alertas apareçam em um espaço de trabalho unificado, cada tipo de alerta difere na forma como detecta problemas, quais branches monitora e quando fecha automaticamente:

- **Alertas do Secret Protection (secret scanning)**: Varrem **todo o histórico do Git em todas as branches**, além de títulos, descrições e comentários de issues, títulos, descrições e comentários de pull requests, GitHub Discussions, wikis e gists secretos. Como um segredo em um commit antigo continua legível mesmo se um commit posterior apagar a linha, remover o segredo do HEAD **não** fecha automaticamente um alerta de secret scanning. Uma pessoa ou chamada de API deve resolver o alerta explicitamente (após revogar a credencial).
- **Dependabot alerts (cadeia de suprimentos)**: Monitoram o dependency graph da **branch padrão**. Alertas disparam sempre que um novo advisory entra no **GitHub Advisory Database** correspondendo a um pacote monitorado ou quando commits atualizam manifestos ou lockfiles na branch padrão. Fazer merge de uma correção que atualiza o pacote vulnerável para uma versão corrigida fecha o Dependabot alert automaticamente.
- **Alertas do Code Security (code scanning / CodeQL / SARIF)**: Avaliam código analisado pelo CodeQL ou ferramentas de terceiros que enviam arquivos SARIF. Quando um novo commit na branch analisada corrige o fluxo de dados sinalizado ou remove o código vulnerável e a próxima análise executa, o GitHub marca o alerta como `fixed` automaticamente.

| Atributo do alerta | Alerta do Secret Protection | Dependabot alert | Alerta do Code Security (CodeQL/SARIF) |
|---|---|---|---|
| **Cobertura de branches** | Todas as branches e histórico completo do Git, além de issues, PRs, wikis e discussões | Dependency graph da branch padrão | Branches analisadas e pull requests |
| **Fecha automaticamente após correção no código** | Não (a credencial permanece no histórico do Git; exige revogação e fechamento explícito) | Sim (quando a branch padrão atualiza além da versão vulnerável) | Sim (quando a reanálise na branch confirma que a falha sumiu) |
| **Tratamento de duplicados** | Agrupa ocorrências idênticas de segredos entre commits e arquivos como localizações do alerta | Agrupa por manifesto e pacote vulnerável | Gera fingerprint para achados idênticos entre commits e PRs |
| **Motivos válidos de descarte** | `revoked`, `false_positive`, `wont_fix`, `used_in_tests` | `fix_started`, `inaccurate`, `no_bandwidth`, `not_used`, `tolerable_risk` | `false positive`, `won't fix`, `used in tests` |

:::exam-lens Por que apagar um segredo do HEAD mantém o alerta aberto
Uma questão clássica da GH-500 pergunta por que o alerta de secret scanning de um desenvolvedor continua `open` depois que ele enviou um commit removendo a chave de API do arquivo de configuração. Diferente do CodeQL ou do Dependabot, o secret scanning inspeciona **todos os commits históricos em todas as branches**. Remover a chave em um novo commit mantém o commit anterior intacto, portanto o segredo continua exposto. A equipe deve primeiro **revogar e rotacionar** a credencial no provedor e só então fechar o alerta como `revoked`.
:::

## Navegando pelo Security Overview para triagem em toda a organização

Verificar abas Security individuais de cada repositório não escala além de poucos repositórios. O **Security Overview** agrega postura de alertas, cobertura de habilitação e tendências de remediação em todos os repositórios que você tem permissão para visualizar em uma organização ou empresa (com métricas refletindo branches padrão para visões de código e dependências e alertas de histórico completo para segredos).

As principais perspectivas do Security Overview incluem:

1. **Visões Overview e Risk**: Resumem alertas abertos de CodeQL, Dependabot e Secret Protection, destacando repositórios com maior concentração de vulnerabilidades críticas/altas ou segredos ativos. Você pode filtrar por visibilidade do repositório, equipe proprietária, custom properties ou severidade do alerta.
2. **Visão Coverage**: Identifica pontos cegos onde os recursos ainda não estão habilitados, mostrando quais repositórios não têm push protection, secret scanning, Dependabot alerts, Dependabot security updates ou CodeQL.
3. **Visões Detection, Remediation e Prevention**: Mostram tendências ao longo do tempo, incluindo quantos segredos o push protection bloqueou antes de chegarem aos repositórios, quantos alertas foram corrigidos versus descartados e o tempo médio para remediar.
4. **Visão Assessments**: Hospeda o **Secret risk assessment** gratuito para organizações que avaliam exposição de segredos antes de adquirir o GitHub Secret Protection.

:::warning Escopo de permissões no Security Overview
O Security Overview respeita as permissões em nível de repositório. Um desenvolvedor vê apenas métricas e alertas dos repositórios que pode acessar, enquanto **organization owners** e usuários com o papel **security manager** veem cobertura e resumos de alertas em toda a organização. Quando um engenheiro relata que o Security Overview exibe zero alertas para um serviço crítico, verifique o papel da equipe e suas permissões de acesso a alertas antes de supor que o scanner falhou.
:::

## Fluxo de resposta a alertas e higiene de descarte

Uma triagem consistente evita fadiga de alertas ao mesmo tempo em que cria um registro auditável para revisões de conformidade. Siga um ciclo de resposta em quatro etapas ao triar novos alertas:

1. **Verifique exposição e alcançabilidade**: Para alertas de segredos, confira o **status de validade** (`active`, `inactive` ou `unknown`) e inspecione todas as **localizações** anexadas ao alerta (SHAs de commit, caminhos de arquivo ou comentários de issue). Para Dependabot alerts, inspecione a severidade CVSS, a probabilidade de exploração **EPSS** e se a função vulnerável é alcançável na sua base de código. Para alertas do CodeQL, rastreie o caminho de fluxo de dados da origem ao destino na visão do alerta.
2. **Atribua responsabilidade e contenha o risco**: Atribua o alerta a um mantenedor do repositório ou agrupe alertas relacionados em uma **Security campaign** com data limite definida. Para segredos ativos, rotacione a credencial imediatamente no provedor de identidade ou nuvem antes de tentar qualquer limpeza no repositório.
3. **Corrija na origem**: Faça merge de um PR do Dependabot security update, aplique um patch do CodeQL ou Copilot Autofix, ou remova segredos hardcoded e reescreva o histórico do Git com `git filter-repo` se a política organizacional exigir a remoção do blob após a revogação.
4. **Documente fechamentos com precisão**: Nunca feche vulnerabilidades reais como `false_positive` apenas para zerar uma métrica de painel. O GitHub registra quem descartou cada alerta, o motivo escolhido, qualquer comentário opcional de descarte e o carimbo de data e hora no **audit log da organização**. Se uma organização habilita **alert dismissal requests** (para CodeQL ou Dependabot/Secret Protection), desenvolvedores podem propor um descarte que aguarda aprovação de um revisor de segurança antes do fechamento.

:::predict Preveja antes de conferir: um alerta para uma chave de acesso da AWS mostra 14 localizações em 3 branches. Se você rotacionar a chave no AWS IAM e fechar o único alerta como `revoked`, precisará fechar outros 13 alertas separados?
Não. O GitHub agrupa ocorrências idênticas de um segredo entre commits, branches e arquivos como **localizações** sob um único alerta de secret scanning. Rotacionar a credencial uma vez e fechar esse alerta resolve todas as 14 localizações rastreadas em conjunto, embora você ainda deva inspecionar essas localizações caso planeje limpar o histórico do Git entre branches.
:::

## Consultando e triando alertas com a GitHub CLI

Equipes de segurança extraem rotineiramente inventários de alertas entre repositórios para chamados ou relatórios diários de triagem usando `gh api`. Observe os endpoints REST e parâmetros de consulta distintos para cada motor de alertas:

```bash
# 1. List open secret scanning alerts with active validity in a repository
gh api "repos/octo-fintech/support-archive/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, secret_type: .secret_type, validity: .validity, created_at: .created_at}'

# 2. List all locations (commits, files, lines) for secret scanning alert #12
gh api repos/octo-fintech/support-archive/secret-scanning/alerts/12/locations \
  --jq '.[] | {type: .type, path: .details.path, commit: .details.commit_sha}'

# 3. List critical or high open Dependabot alerts across an organization
gh api "orgs/octo-fintech/dependabot/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.name, package: .security_vulnerability.package.name, severity: .security_vulnerability.severity, epss: .security_advisory.epss.percentage}'

# 4. List open CodeQL / code scanning alerts on the default branch
gh api "repos/octo-fintech/payments-api/code-scanning/alerts?state=open&ref=refs/heads/main" \
  --jq '.[] | {number: .number, rule: .rule.id, severity: .rule.security_severity_level, path: .most_recent_instance.location.path}'
```

Observe como cada comando atende a uma necessidade específica de triagem: filtrar alertas de segredos por `validity=active` expõe imediatamente credenciais vivas, buscar `/locations` revela todas as branches e commits que guardam o segredo, e consultar `orgs/{org}/dependabot/alerts` com `severity=critical,high` permite que um engenheiro de segurança inspecione todos os 42 serviços Node afetados em segundos.

## Encerrando a fila de triagem da terça-feira

Aplicar essa mecânica de alertas resolve todas as três notificações da madrugada de forma limpa:

- **Token ativo de parceiro no repositório de suporte arquivado**: Mesmo com o repositório arquivado, um segredo `active` continua válido até ser rotacionado. Revogue o token imediatamente no portal do parceiro, inspecione `/locations` para verificar se nenhum outro sistema depende dele e marque o alerta como `revoked` (desarquivando temporariamente apenas se permissões de escrita na API exigirem, e re-arquivando em seguida).
- **Alerta de path traversal do CodeQL no PR**: Como o CodeQL apontou a falha antes do merge, mantenha o PR bloqueado até que o desenvolvedor valide e canonicalize o caminho de arquivo; após corrigido e reanalisado, o alerta fecha automaticamente.
- **42 Dependabot alerts nos serviços Node**: Consulte `/orgs/{org}/dependabot/alerts` ordenando por severidade e EPSS, habilite Dependabot security updates nos repositórios afetados ou agrupe os alertas de maior EPSS em uma **Security campaign** para que os responsáveis pelos serviços remediarem dentro do SLA definido.
