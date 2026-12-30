---
id: ghs-l-4.2
exam: github-advanced-security
lang: pt-br
title: "Habilitando Code Security com GitHub Actions e CI externo"
summary: "Escolha entre default setup, workflows avançados do GitHub Actions e envios de SARIF via CI externo, e configure as permissões de token necessárias para o Code Security."
---

:::brief Padronizando a verificação de código em parques de CI heterogêneos
Um grupo de engenharia de varejo gerencia 180 repositórios no GitHub Enterprise Cloud. Cerca de 140 microsserviços são compilados diretamente no GitHub Actions, 25 serviços legados em C# exigem etapas de compilação personalizadas no GitHub Actions e 15 serviços de pagamento regulamentados ainda compilam dentro de um cluster Jenkins isolado que não pode migrar para executores (runners) do Actions neste trimestre. A equipe de segurança precisa de cobertura CodeQL nos três grupos sem impor um único pipeline de compilação rígido.
:::

## Default setup vs. advanced setup vs. CI externo

O GitHub Code Security oferece três caminhos de implantação para análise CodeQL: **default setup** (configuração padrão), **advanced setup** (configuração avançada) por meio de um arquivo de workflow versionado e **CI externo** usando a CodeQL CLI autônoma. A escolha do modelo adequado depende dos requisitos de linguagem do repositório, da complexidade da compilação e da possibilidade de o GitHub Actions hospedar o build.

O **Default setup** é a opção mais rápida sem arquivo de workflow. Em **Settings > Code security** do repositório (ou em massa no nível da organização), o GitHub detecta automaticamente as linguagens suportadas no repositório, seleciona uma suíte de consultas (`default` ou `security-extended`), habilita modelos de ameaça (threat models) se desejado e executa a análise CodeQL no GitHub Actions sem adicionar um arquivo `.github/workflows/*.yml`. Para linguagens compiladas, o default setup usa `build-mode: none` onde suportado (C/C++, C#, Java, Rust) para não exigir scripts de build personalizados. O GitHub atualiza automaticamente o motor CodeQL subjacente e se adapta quando novas linguagens surgem na base de código.

O **Advanced setup** gera e faz commit de `.github/workflows/codeql.yml` no repositório. Use o advanced setup sempre que precisar de comandos de build personalizados, configurações em matriz com modos de build mistos, pacotes de consultas `.ql` personalizados, filtros `paths-ignore`, rótulos de runner específicos (como `runs-on: [self-hosted, linux]`) ou envios SARIF de terceiros. Não é possível executar simultaneamente o default setup e um workflow avançado do CodeQL Actions no mesmo repositório; habilitar o advanced setup desabilita o default setup para CodeQL.

O **CI externo** usa a **CodeQL CLI** autônoma (baixada como pacote de release ou pré-instalada em agentes Jenkins, Azure Pipelines, CircleCI ou GitLab CI) para criar o banco de dados localmente, executar a análise e enviar o arquivo SARIF resultante para o GitHub via HTTPS. Esse caminho preserva cadeias de ferramentas on-premises existentes, runners de hardware especializado e espelhos de artefatos isolados da rede (air-gapped), enquanto ainda centraliza os alertas no GitHub.

| Opção de implantação | Arquivo de workflow no repo | Personalização de build | Localização do runner | Caso de uso típico |
|---|---|---|---|---|
| **Default setup** | Nenhum (gerenciado pelo GitHub) | Apenas suíte de consultas (`default` / `security-extended`) e alternância de linguagens | Hospedados no GitHub ou runners configurados da org | Implantações rápidas em repositórios padrão |
| **Advanced setup** | Sim (`.github/workflows/codeql.yml`) | Controle total em YAML, etapas de build personalizadas, pacotes próprios, SARIF de terceiros | GitHub Actions (`ubuntu-latest`, self-hosted) | Builds complexos, consultas personalizadas, categorias de monorepo |
| **CI externo** | Gerenciado no Jenkins / Azure DevOps / etc. | Controle total de pipeline nativo de CI via CLI `codeql` | Agentes de CI externos | Parques de build regulamentados ou legados fora do GitHub Actions |

:::exam-lens Gatilhos de decisão entre default e advanced setup
No GH-500, procure três sinais que descartam o **default setup**: sinalizadores de compilação personalizados ou autenticação em registro privado de artefatos durante o build, consultas CodeQL personalizadas ou arquivos `.github/codeql/codeql-config.yml`, e agendamentos ou exclusões de caminho fora do padrão. Qualquer um desses requisitos exige **advanced setup** (ou CI externo com a CodeQL CLI).
:::

## Anatomia de um workflow avançado de CodeQL no Actions

Um workflow avançado de CodeQL executa três estágios principais dentro de um job: checkout do repositório e inicialização da ferramenta, extração ou compilação do código-fonte e análise do banco de dados com envio de SARIF.

```yaml
name: "CodeQL"

on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "30 2 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ubuntu-latest
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: javascript-typescript
            build-mode: none

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

Preste muita atenção ao bloco **`permissions`** no nível do workflow ou do job. Quando um repositório restringe o `GITHUB_TOKEN` padrão a permissões somente leitura (uma linha de base padrão de endurecimento de segurança), os jobs CodeQL falham no envio a menos que você conceda explicitamente:

- **`security-events: write`**: Necessária para enviar resultados de análise SARIF ao repositório de alertas do Code Security.
- **`contents: read`**: Necessária para que `actions/checkout` leia arquivos-fonte em repositórios privados ou internos.
- **`actions: read`**: Necessária em repositórios privados para que `github/codeql-action/init` verifique o estado do workflow e recupere detalhes de configuração.

:::warning Permissões de token com privilégio mínimo em pull requests de forks
Pull requests originados de **forks** públicos executam com um `GITHUB_TOKEN` somente leitura e não podem gravar em `security-events` no repositório upstream. O GitHub trata a análise de PRs vindos de forks com segurança sem conceder tokens de escrita a branches de PR não confiáveis; evite usar `pull_request_target` com checkouts não confiáveis para contornar essa fronteira, pois isso expõe segredos do repositório e tokens de escrita a código arbitrário de forks.
:::

Agora pratique o reparo de um arquivo de workflow CodeQL incompleto na bancada do navegador.

```oca-lab
{
  "id": "ghs-l-4-2-workflow-yaml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/workflows/codeql.yml",
  "title": "Corrigir permissões e ações do CodeQL em codeql.yml",
  "prompt": "Atualize o workflow para que o job analyze conceda security-events: write, inicialize o CodeQL com github/codeql-action/init@v3 para python e conclua a análise com github/codeql-action/analyze@v3.",
  "trademark": "Simulação no navegador baseada na documentação do GitHub. GitHub, CodeQL e GitHub Advanced Security são marcas registradas da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "starter": "name: CodeQL\non:\n  push:\n    branches: [main]\njobs:\n  analyze:\n    runs-on: ubuntu-latest\n    permissions:\n      contents: read\n      security-events: TODO\n    steps:\n      - uses: actions/checkout@v4\n      - name: Initialize CodeQL\n        uses: TODO_INIT\n        with:\n          languages: python\n      - name: Perform CodeQL Analysis\n        uses: TODO_ANALYZE\n",
  "hint": "Substitua TODO por write, TODO_INIT por github/codeql-action/init@v3 e TODO_ANALYZE por github/codeql-action/analyze@v3.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua todos os marcadores TODO por permissões e referências de actions válidas."
    }
  ],
  "tests": [
    {
      "name": "Concede permissão security-events: write",
      "mustMatch": "^\\s+security-events:\\s*write\\s*$",
      "okMsg": "O token do job pode enviar resultados SARIF para o GitHub Code Security.",
      "failMsg": "Defina security-events: write em permissions."
    },
    {
      "name": "Inicializa o CodeQL com init@v3",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/init@v3\\s*$",
      "okMsg": "Etapa de inicialização do CodeQL configurada.",
      "failMsg": "Defina uses: github/codeql-action/init@v3 na etapa Initialize CodeQL."
    },
    {
      "name": "Analisa o banco de dados com analyze@v3",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/analyze@v3\\s*$",
      "okMsg": "Etapa de análise CodeQL e envio de SARIF configurada.",
      "failMsg": "Defina uses: github/codeql-action/analyze@v3 na etapa Perform CodeQL Analysis."
    }
  ]
}
```

## Integrando sistemas de CI externos com a CodeQL CLI

Quando os builds são executados dentro do Jenkins, Azure Pipelines ou um servidor de build on-premises, você substitui o wrapper do GitHub Actions pela **CodeQL CLI** (`codeql`). A CLI espelha exatamente as três fases do workflow do Actions:

1. **Criar o banco de dados (`codeql database create`)**: Para linguagens interpretadas (`python`, `javascript-typescript`, `ruby`), nenhum comando de build é necessário. Para linguagens compiladas, passe `--command` envolvendo seu script de build nativo para que o CodeQL rastreie as invocações do compilador.
2. **Analisar o banco de dados (`codeql database analyze`)**: Execute a suíte de consultas alvo (como `codeql/java-queries:codeql-suites/java-security-extended.qls`) e gere `--format=sarif-latest`.
3. **Enviar SARIF (`codeql github upload-results`)**: Autentique-se com um token de instalação de GitHub App ou token de acesso pessoal com escopo `security_events` (ou permissão de escrita `code-scanning` em um token granular) e informe exatamente os metadados `--commit`, `--ref` e `--repository`.

```bash
# 1. Create a CodeQL database while running the external Maven build
codeql database create codeql-db-java \
  --language=java-kotlin \
  --source-root=. \
  --command="mvn clean package -DskipTests"

# 2. Analyze the database and write a SARIF 2.1.0 file
codeql database analyze codeql-db-java \
  codeql/java-queries:codeql-suites/java-security-extended.qls \
  --format=sarif-latest \
  --output=java-results.sarif

# 3. Upload results to GitHub Code Security
codeql github upload-results \
  --repository=retail-org/payments-core \
  --ref="refs/heads/main" \
  --commit="$(git rev-parse HEAD)" \
  --sarif=java-results.sarif \
  --github-auth-stdin < /run/secrets/ghas-token
```

Passar `--github-auth-stdin` mantém credenciais fora das linhas de comando do processo e dos logs de console do Jenkins. Observe também que o valor `--ref` deve corresponder ao formato exato de ref Git esperado pelo GitHub (`refs/heads/<branch>` para pushes em branches ou `refs/pull/<pr_number>/merge` para validação de pull requests) para que os alertas sejam mapeados com precisão nos diffs de pull request.

:::predict Preveja antes de verificar: seu pipeline do Jenkins compila um branch de pull request localmente e executa `codeql github upload-results` com `--ref=refs/heads/feature/checkout` em vez de `refs/pull/412/merge`, enquanto o PR tem como alvo `main`. Onde os alertas aparecem?
Os alertas são registrados no branch `feature/checkout`, e não como **verificações de pull request (pull request checks)** no PR #412. Para preencher anotações de pull request e acionar verificações de status de PR a partir de um sistema de CI externo, envie os resultados para `refs/pull/<number>/merge` (ou a ref do head do PR configurada para a análise do pull request) correspondendo ao SHA do commit avaliado pelo GitHub.
:::

Retornando ao grupo de engenharia de varejo, a equipe habilita o **default setup** nos 140 microsserviços padrão em minutos, faz commit de arquivos `.github/workflows/codeql.yml` de **advanced setup** com `security-events: write` para os 25 serviços C# personalizados e configura o Jenkins nos 15 serviços de pagamento regulamentados para executar a **CodeQL CLI** e publicar SARIF por meio de `codeql github upload-results`.
