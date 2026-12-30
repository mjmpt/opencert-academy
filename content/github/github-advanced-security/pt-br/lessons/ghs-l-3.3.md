---
id: ghs-l-3.3
exam: github-advanced-security
lang: pt-br
title: "Dependency Review, verificações pré-merge e validação de conformidade de licenças"
summary: "Inspecione diffs de manifestos e lockfiles em pull requests com o Dependency Review e imponha portões de severidade, pacote, escopo e licença SPDX usando actions/dependency-review-action."
---

:::brief Escalonamento jurídico e de AppSec após o merge de um pull request
Um engenheiro de frontend adicionou um único pacote npm de renderização de PDF em um pull request, e o diff do lockfile atingiu 1.400 linhas. Nenhum revisor percorreu `package-lock.json` linha por linha, então o pull request entrou por merge na `main`. Dois dias depois, o Dependabot gerou dois alertas de alta severidade em subpacotes transitivos, e a equipe jurídica descobriu que uma dependência aninhada trazia uma licença **AGPL-3.0** incompatível com a política de distribuição SaaS proprietária da empresa.
:::

## Deslocando a visibilidade da cadeia de suprimentos para pull requests

Os Dependabot alerts protegem a `main` **depois** que uma alteração de manifesto já foi aplicada, forçando as equipes a hotfixes pós-merge ou retrabalho jurídico. O **Dependency review** (gratuito em repositórios públicos no GitHub.com e incluído no **GitHub Code Security** para repositórios privados e internos de organizações) move a inspeção da cadeia de suprimentos diretamente para o fluxo de revisão de pull requests.

Sempre que um pull request modifica um manifesto ou lockfile suportado, o GitHub calcula um **dependency diff** estruturado entre a branch base e a branch head e exibe um painel **Dependency review** dentro da aba **Files changed** do pull request. Os revisores veem:

- **Pacotes adicionados, removidos e atualizados** tanto em dependências **diretas** quanto **indiretas (transitivas)** dentro de lockfiles.
- **Vulnerabilidades conhecidas** mapeadas a partir do GitHub Advisory Database com selos de severidade.
- **Metadados de licença** (identificadores SPDX como `MIT`, `Apache-2.0`, `BSD-3-Clause`, `GPL-3.0` ou `UNKNOWN`).
- **Sinais de maturidade do pacote**: Data/idade de lançamento (ajudando revisores a identificar pacotes recém-criados ou suspeitos de typosquatting) e número de projetos dependentes que utilizam aquela versão.

Diffs visuais ajudam revisores humanos, mas pessoas ainda deixam avisos passarem sob pressão de prazo. Combinar o Dependency Review com imposição automatizada em CI transforma metadados de advisories em um portão obrigatório de merge.

| Recurso | Dependency review (diff rico na UI do PR) | `actions/dependency-review-action` | Dependabot alerts pós-merge |
|---|---|---|---|
| **Momento de execução** | Visão interativa na aba `Files changed` do PR | Verificação automatizada do GitHub Actions em `pull_request` | Monitoramento contínuo na branch padrão |
| **Bloqueia merge automaticamente** | Não (UI informativa para revisores) | Sim (quando combinada com branch protection / verificação obrigatória em ruleset) | Não (alerta após o merge) |
| **Verifica severidade de vulnerabilidades** | Exibe todos os advisories conhecidos | Limite configurável (`fail-on-severity`) | Reporta todos os advisories correspondentes |
| **Impõe regras de licença SPDX** | Exibe licenças detectadas | Impõe `deny-licenses` ou `allow-licenses` | Não verifica licenças |
| **Avalia deltas transitivos de lockfile** | Sim | Sim (mais snapshots da Dependency Submission API para builds compilados) | Sim |

:::exam-lens Pré-requisitos do Dependency Review e regras de política de licenças
Na GH-500, confirme dois pré-requisitos arquiteturais antes de recomendar o Dependency Review:
1. O **Dependency graph** precisa estar habilitado no repositório (e o **GitHub Code Security** licenciado para repositórios privados/internos).
2. Em `actions/dependency-review-action`, **`allow-licenses` e `deny-licenses` são mutuamente exclusivos**: você não pode especificar ambos os inputs na mesma etapa. Escolha uma lista de permissão (`allow-licenses`) para produtos regulados rígidos que autorizam apenas `MIT`, `Apache-2.0` ou `BSD-3-Clause`, ou uma lista de negação (`deny-licenses`) quando apenas licenças copyleft específicas como `GPL-3.0` e `AGPL-3.0` são proibidas.
:::

## Automatizando a imposição com `actions/dependency-review-action`

Para transformar o dependency review em uma verificação de status obrigatória, adicione um workflow do GitHub Actions disparado em `pull_request` e exija essa verificação dentro de um **ruleset** do repositório ou regra de proteção de branch. Observe o bloco `permissions` e os principais inputs de configuração:

```yaml
name: Dependency Review Gate
on:
  pull_request:
    branches: [ main, "release/*" ]

permissions:
  contents: read
  pull-requests: write

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Enforce vulnerability, license, and package policies
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          fail-on-scopes: runtime
          deny-licenses: GPL-3.0, AGPL-3.0, LGPL-3.0
          deny-packages: pkg:npm/event-stream, pkg:npm/ua-parser-js@0.7.29
          warn-only: false
          comment-summary-in-pr: on-failure
```

Entender como cada input se comporta evita suposições erradas durante a implantação:

- **`fail-on-severity`**: Falha a verificação se qualquer dependência adicionada ou atualizada introduzir uma vulnerabilidade igual ou superior ao limite escolhido (`low`, `moderate`, `high` ou `critical`).
- **`fail-on-scopes`**: Controla se as verificações falham apenas em dependências `runtime` ou também em dependências `development` (por padrão avalia `runtime`). Se um lockfile não possuir metadados de escopo, os pacotes costumam ser tratados de forma conservadora como `runtime`.
- **`deny-licenses` vs `allow-licenses`**: Verifica strings de licença SPDX detectadas. Use **`allow-licenses`** quando o Jurídico exigir aprovação explícita de licenças desconhecidas ou customizadas (pacotes `UNKNOWN` falham em uma verificação `allow-licenses`, salvo se liberados via `allow-dependencies-licenses`).
- **`deny-packages` e `deny-groups`**: Bloqueiam pacotes comprometidos conhecidos ou namespaces específicos de npm/Maven por Package URL (`purl`) mesmo antes de um CVE ser atribuído.
- **`comment-summary-in-pr`**: Publica uma tabela Markdown concisa diretamente no PR (`always`, `on-failure` ou `never`), exigindo permissão `pull-requests: write` no token do workflow. Para PRs vindos de forks em repositórios públicos onde `pull-requests: write` é restrito em forks não confiáveis, defina `comment-summary-in-pr: never` ou proteja explicitamente as etapas de comentário.
- **`warn-only: true`**: Útil na primeira semana de adoção para coletar violações de política e publicar comentários no PR sem bloquear merges enquanto as equipes limpam metadados de licença `UNKNOWN` ruidosos ou documentam exceções existentes em `allow-dependencies-licenses`.
- **`external-dependency-submission-wait-timeout`**: Ao combinar `actions/dependency-review-action` com um job de build ou workflow separado que envia snapshots Maven/Gradle via Dependency Submission API, configure a action para aguardar o snapshot de dependências do commit head antes de comparar com a branch base.

## Lidando com builds compilados via Dependency Review API e Submission API

Em projetos Java (Maven/Gradle), C/C++ ou Rust que não versionam lockfiles resolvidos (ou quando flags condicionais de build mudam as dependências), diffs estáticos de manifesto em um pull request não enxergam pacotes transitivos. O GitHub suporta combinar duas APIs no CI:

1. No workflow do PR, compile o projeto e envie o snapshot de dependências resolvidas do commit head para a **Dependency Submission API** (usando uma action de ecossistema como `gradle/actions/dependency-submission` ou `advanced-security/maven-dependency-submission-action`).
2. Compare esse snapshot enviado com o dependency graph da branch base usando a **Dependency Review REST API** (`GET /repos/{owner}/{repo}/dependency-graph/compare/{basehead}`) ou `actions/dependency-review-action` configurada para aguardar e ler snapshots enviados.

:::warning Limitações de token em PRs de fork com `actions/dependency-review-action`
Quando um colaborador abre um pull request a partir de um **fork** externo em um repositório público, o GitHub fornece por segurança um `GITHUB_TOKEN` somente leitura para workflows `pull_request`. Definir `comment-summary-in-pr: on-failure` ou `always` falhará ao tentar publicar o comentário no PR com erro de permissão 403 salvo se protegido ou desabilitado para PRs de fork, embora a verificação de comparação de dependências em si funcione com `contents: read`.
:::

## Testando a Dependency Review REST API com a CLI

Engenheiros de plataforma podem testar comparações de dependências entre branches diretamente do terminal usando `gh api` antes de impor um portão de workflow:

```bash
# Compare dependencies between main and a feature branch using the Dependency Review API
gh api "repos/octo-web/storefront/dependency-graph/compare/main...feature/pdf-export" \
  --jq '.[] | {
    change: .change_type,
    pkg: .package_url,
    license: .license,
    vulns: ([.vulnerabilities[]?.severity] | join(","))
  }'
```

Inspecionar `.change_type` (`added`, `removed`), `.license` e `.vulnerabilities` confirma exatamente o que `actions/dependency-review-action` enxerga no delta do pull request.

:::predict Preveja antes de conferir: um desenvolvedor abre um PR atualizando `express` de `4.17.1` (que tinha uma vulnerabilidade moderada conhecida) para `4.19.2` (corrigida), enquanto `package-lock.json` ainda contém uma vulnerabilidade `high` intocada existente em um pacote não relacionado `lodash` já presente na `main`. Seu workflow executa `actions/dependency-review-action@v4` com `fail-on-severity: high`. O PR vai falhar?
Não. O motor de comparação do Dependency Review avalia apenas dependências **alteradas** introduzidas no diff do PR (`4.19.2` de `express`). Como `lodash` já estava presente exatamente nessa versão na `main` e não foi adicionado nem atualizado neste PR, a verificação do Dependency Review passa.
:::

## Prevenindo futuras surpresas de licença e dependências transitivas

Voltando ao escalonamento jurídico e de AppSec pós-merge:

- **Habilite o Dependency Review e adicione `actions/dependency-review-action@v4`** em todo workflow de repositório em `pull_request`, definindo `fail-on-severity: high` e `deny-licenses: GPL-3.0, AGPL-3.0` (ou uma política explícita `allow-licenses` aprovada pelo Jurídico).
- **Exija a verificação de status do job `dependency-review`** em um repository ruleset da organização direcionado a `main` e `release/*` para que nenhum diff gigante de lockfile possa entrar por merge sem verificação automatizada de vulnerabilidades transitivas e licenças.
