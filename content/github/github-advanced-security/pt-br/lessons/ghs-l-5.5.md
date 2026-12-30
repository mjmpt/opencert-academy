---
id: ghs-l-5.5
exam: github-advanced-security
lang: pt-br
title: "Deslocando à esquerda com segurança preventiva nas camadas de push, PR e dependências"
summary: "Combine o Push Protection do Secret Protection, verificações de CodeQL e Dependency Review em pull requests e automação contínua do Dependabot em um SDLC em camadas focado em prevenção."
---

:::brief Quebrando o ciclo de remediação pós-merge
Uma equipe de e-commerce ágil dependia anteriormente de varreduras semanais pós-merge e planilhas mensais de auditoria manual. Toda segunda-feira, engenheiros gastavam horas rotacionando chaves de nuvem vazadas do histórico Git, revertendo pull requests que incluíam pacotes npm com licença GPL ou vulneráveis e corrigindo injeções de SQL já implantadas em homologação. Redesenhar seu SDLC em torno de verificações preventivas em camadas barra segredos no `git push` e captura código e dependências vulneráveis dentro do pull request antes do merge.
:::

## Prevenção em primeiro lugar vs. detectar e remediar depois

Programas de segurança tradicionais verificam `main` depois que o código recebe merge e abrem tickets no Jira dias ou semanas depois. Até lá, credenciais vazadas já residem no histórico Git e em forks compartilhados, dependências vulneráveis entraram em builds de homologação e os desenvolvedores já passaram para outras funcionalidades.

A **segurança deslocada à esquerda (shift-left / prevention-first)** move a detecção para o mais próximo possível da autoria do código em três pontos de controle:

1. **Momento do push (`git push` / commit no editor web)**: Bloqueia credenciais codificadas antes mesmo que entrem no histórico Git remoto.
2. **Momento do pull request (pré-merge)**: Avalia vulnerabilidades no diff de código, CVEs introduzidos em dependências e conformidade de licenças antes de o código chegar aos branches protegidos.
3. **Monitoramento contínuo do branch base**: Captura CVEs recém-divulgados e novas detecções de consultas CodeQL em código existente e abre pull requests automatizados de remediação.

| Ponto de controle do SDLC | Recurso preventivo do GitHub | O que ele barra antes de chegar a `main` | Velocidade de remediação pelo desenvolvedor |
|---|---|---|---|
| **Push / commit** | **Push Protection** do Secret Protection (e padrões personalizados) | Tokens de API, chaves de nuvem, chaves privadas, segredos internos personalizados | Remoção local imediata e `git commit --amend` antes que o histórico remoto armazene o segredo |
| **Pull request (código)** | **Code Security (CodeQL)** + **Copilot Autofix** + conjunto de regras de severidade | Falhas recém-introduzidas de injeção, XSS, autenticação e caminho | Minutos via anotação inline no PR e sugestão de um clique do Autofix |
| **Pull request (dependências)** | **Dependency Review** (`dependency-review-action`) | Pacotes vulneráveis recém-adicionados e licenças de código aberto proibidas | Minutos trocando a versão do pacote no PR antes do merge |
| **Branch padrão (pós-merge)** | **Dependabot security updates** + CodeQL agendado + **Security campaigns** | CVEs de dia zero divulgados após o merge e regras CodeQL recém-adicionadas | PRs automatizados do Dependabot e lotes do Autofix em campanhas |

## Camada 1: Prevenindo vazamentos de segredos no momento do push

Quando um segredo cai em um commit Git em um branch remoto compartilhado, excluí-lo em um commit posterior não o revoga; qualquer pessoa que tenha feito fetch do histórico ainda possui a credencial, forçando rotação completa de credenciais e reescrita de histórico.

O **Push Protection** (parte do GitHub Secret Protection) inspeciona commits de forma síncrona durante `git push`, edições na interface web e gravações de arquivos via API contra padrões de parceiros do GitHub e **padrões personalizados configurados** (quando habilitados para push protection). Quando ocorre uma correspondência:

- O GitHub rejeita o push antes que o commit alcance o branch remoto.
- A saída do terminal identifica exatamente o arquivo, o número da linha e o tipo de segredo (por exemplo, `Amazon AWS Access Key ID` ou um token interno de assinatura personalizado), junto com uma URL de uso único caso um fluxo de contorno seja permitido.
- Se o **contorno delegado (delegated bypass)** estiver ativo, os desenvolvedores não conseguem auto-aprovar exceções; um Security Manager analisa a justificativa antes de permitir um push (por exemplo, uma string intencional de fixture de teste unitário).

:::exam-lens Por que o Push Protection supera a verificação de segredos pós-merge
A verificação de segredos pós-merge detecta credenciais vazadas **depois** que o commit já está armazenado no histórico remoto, exigindo revogação e rotação imediata da chave. O **Push Protection** impede que o segredo entre no repositório remoto em primeiro lugar, eliminando rotações caras de resposta a incidentes para commits acidentais de desenvolvedores.
:::

## Camada 2: Portas pré-merge do CodeQL e Dependency Review

Na fronteira do pull request, duas verificações complementares inspecionam **apenas o delta líquido de segurança** introduzido pelo PR sem prender desenvolvedores a passivos legados sem relação:

1. **Verificações do Code Security no pull request**: Executar CodeQL (e ferramentas SARIF de terceiros) em `pull_request` analisa o commit de merge do PR e compara as descobertas contra o branch base. Combinado com um **conjunto de regras de proteção de verificação de código** (`High or higher` para alertas de segurança), qualquer falha recém-introduzida bloqueia o merge e apresenta o **Copilot Autofix** inline para que o autor a resolva no mesmo PR.
2. **Dependency Review e `actions/dependency-review-action`**: Inspeciona alterações em manifestos e lockfiles (`package-lock.json`, `pom.xml`, `go.mod`, `requirements.txt`, `Cargo.lock`) no diff do pull request. Cada PR exibe um diff detalhado de **Dependency Review** na guia **Files changed** destacando pacotes adicionados, atualizados ou removidos e quaisquer CVEs conhecidos do **GitHub Advisory Database**.

Impor o Dependency Review como uma porta rígida pré-merge exige adicionar o workflow **`actions/dependency-review-action`** e marcar sua verificação como obrigatória nos conjuntos de regras do repositório:

```yaml
name: "Dependency Review"

on:
  pull_request:
    branches: ["main"]

permissions:
  contents: read

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Repository
        uses: actions/checkout@v4

      - name: Dependency Review
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
          comment-summary-in-pr: always
```

Esse workflow rejeita pull requests que introduzem qualquer versão de dependência com vulnerabilidade `high` ou `critical` (`fail-on-severity: high`) ou qualquer pacote com licença copyleft restrita (`deny-licenses`), enquanto publica um comentário claro de resumo diretamente no PR. Observe que você também pode usar `allow-licenses` em vez de `deny-licenses` (mutuamente exclusivos) quando a política jurídica exigir uma lista explícita de permissão como `MIT, Apache-2.0, BSD-3-Clause`.

:::warning Verificações de status obrigatórias exigem gatilhos consistentes
Se você marcar `dependency-review` ou `CodeQL` como uma **verificação de status obrigatória (required status check)** em um conjunto de regras de repositório ou regra de proteção de branch, garanta que o workflow seja acionado em `pull_request` direcionado a `main` sem pular PRs sem edição de manifestos via `on.pull_request.paths`. A `dependency-review-action` conclui em segundos em PRs sem edições de manifesto, mantendo as verificações de merge satisfeitas com limpeza.
:::

## Camada 3: Resiliência contínua pós-merge

Portas preventivas de push e PR barram segredos e vulnerabilidades **conhecidos** no momento da entrada, mas códigos que passaram sem falhas em janeiro podem se tornar vulneráveis em março quando um novo CVE é publicado no GitHub Advisory Database ou uma nova consulta CodeQL é lançada.

Fechar essa janela pós-merge completa o ciclo shift-left:

- **Alertas e atualizações de segurança do Dependabot**: Cruza continuamente o grafo de dependências com registros GHSA recém-revisados e abre automaticamente PRs direcionados atualizando pacotes vulneráveis para versões corrigidas.
- **Atualizações de versão do Dependabot com `groups`**: Mantém dependências atualizadas proativamente por meio de agendamentos em `.github/dependabot.yml` e agrupa atualizações minor/patch em PRs em lote para que atualizações de segurança sejam aplicadas suavemente sem quebrar APIs principais.
- **Execuções agendadas do CodeQL**: Gatilhos `schedule` semanais ou noturnos reavaliam `main` contra pacotes de consultas CodeQL atualizados, expondo padrões recém-detectáveis em **Security campaigns**, onde o Agentic ou Copilot Autofix acelera a remediação.

Ao projetar `.github/dependabot.yml` para resiliência na Camada 3, agrupe dependências relacionadas em PRs únicos em lote (por exemplo, agrupando atualizações minor e patch de `@aws-sdk/*` semanalmente) e configure `open-pull-requests-limit` com critério para que as equipes de engenharia revisem menos PRs de dependências bem testados em vez de dezenas de alertas fragmentados. Combinada com Push Protection na Camada 1 e verificações de PR na Camada 2, a automação contínua no branch base impede que a dívida técnica se acumule silenciosamente.

:::predict Preveja antes de verificar: um engenheiro adiciona uma nova dependência `"evil-utils": "1.0.2"` (com CVE `Critical` conhecido e licença `AGPL-3.0`) a `package.json` e `package-lock.json` em um PR direcionado a `main`. O Push Protection do Secret Protection passa e o CodeQL encontra zero problemas nos arquivos `.js` da aplicação. Qual controle shift-left barra esse PR antes do merge?
**Dependency Review (`actions/dependency-review-action`)** combinado com uma verificação de status obrigatória no conjunto de regras do repositório. O Push Protection verifica apenas segredos, e o CodeQL analisa o código-fonte em vez de metadados de licença ou avisos de pacotes de terceiros. O Dependency Review inspeciona o diff do manifesto e reprova o PR tanto em `fail-on-severity` quanto em `deny-licenses`.
:::

Retornando à equipe de engenharia de e-commerce, ativar o **Push Protection** em todos os repositórios, combinar **conjuntos de regras de PR do CodeQL** com **Copilot Autofix**, impor `actions/dependency-review-action` para CVEs High+ e licenças restritas e manter **atualizações de segurança do Dependabot** ativas em `main` elimina rotações de credenciais pós-merge e captura alterações arriscadas antes do término da revisão.
