---
id: ghs-l-4.1
exam: github-advanced-security
lang: pt-br
title: "Escolhendo entre CodeQL nativo e verificação de código SARIF de terceiros"
summary: "Compare a análise semântica do GitHub CodeQL com analisadores estáticos de terceiros e projete pipelines interoperáveis de ingestão de SARIF 2.1.0 dentro dos limites do GitHub Code Security."
---

:::brief Auditoria de consolidação de múltiplos scanners
Uma equipe de engenharia de plataforma de uma fintech executa três ferramentas de segurança distintas em seu monorepo de microsserviços: CodeQL para serviços Java e TypeScript, Trivy para configurações incorretas de contêineres e Terraform, e Semgrep para barreiras internas de API personalizadas. Os desenvolvedores ignoram descobertas enterradas em logs externos de CI, e os revisores de segurança não têm um local único para acompanhar regressões em pull requests. Consolidar todas as três saídas no GitHub Code Security por meio de SARIF oferece aos revisores um feed unificado de alertas, preservando os pontos fortes de cada analisador.
:::

## Análise nativa do CodeQL e scanners de terceiros

O GitHub Code Security oferece suporte a dois modelos complementares para verificação estática de código (code scanning): análise nativa com **CodeQL** e ingestão de resultados de **ferramentas de análise estática de terceiros** por meio do Static Analysis Results Interchange Format (**SARIF**). A escolha entre eles depende do tipo de artefato, da cobertura de linguagens, da profundidade da análise e do orçamento operacional.

O CodeQL trata o código-fonte como dados. Em vez de analisar texto bruto com expressões regulares, o CodeQL extrai um **banco de dados** relacional intermediário contendo a árvore de sintaxe abstrata (AST), o grafo de fluxo de controle, a hierarquia de tipos e as relações de fluxo de dados (dataflow) do programa. Consultas escritas na linguagem declarativa **QL** percorrem esse banco de dados para rastrear entradas não confiáveis desde uma **origem (source)** (como um parâmetro de requisição HTTP) através de fronteiras de funções até um **destino perigoso (sink)** (como uma chamada de execução SQL ou invocação de shell). Essa abordagem semântica detecta injeções entre múltiplos arquivos, desserializações entre funções e falhas de travessia de caminho que linters baseados em padrões deixam passar, mantendo baixos os falsos positivos porque sanitizadores ao longo do caminho suprimem alertas inválidos.

Ferramentas de terceiros preenchem lacunas fora do escopo de linguagem ou domínio do CodeQL. Scanners de Infraestrutura como Código (IaC), como Checkov ou tfsec, avaliam manifestos Terraform, Bicep e Kubernetes. Scanners de imagem de contêiner, como o Trivy, verificam pacotes de sistema operacional e diretivas de Dockerfile. Motores de regras leves, como o Semgrep, aplicam convenções de codificação específicas da organização em segundos, sem compilar binários. Você pode executar essas ferramentas dentro do GitHub Actions ou em executores (runners) de CI externos e enviar a saída SARIF diretamente para a guia **Security** do repositório junto aos alertas do CodeQL.

| Capacidade | CodeQL nativo | Scanner SARIF de terceiros |
|---|---|---|
| **Modelo de análise** | Banco de dados relacional semântico e fluxo de dados interprocedural | Varia conforme o fabricante (padrões AST, regex, grafo IaC, camadas de contêiner) |
| **Alvos suportados** | C/C++, C#, Go, Java, Kotlin, JavaScript, TypeScript, Python, Ruby, Swift, GitHub Actions | IaC (Terraform, Kubernetes), contêineres, linguagens sem suporte nativo (PHP, Scala, Elixir) |
| **Suporte a Autofix** | Copilot Autofix e Agentic Autofix suportados em alertas CodeQL | Não gerado pelo GitHub Autofix (depende de metadados de correção de terceiros, se houver) |
| **Caminho de configuração** | Default setup (sem workflow) ou Advanced setup (`github/codeql-action`) | Workflow do Actions ou CI externo chamando `upload-sarif` ou REST API |
| **Integração na interface de alertas** | Caminhos completos de fluxo de dados, anotações em PR, Security Overview | Anotações em PR, Security Overview, rastreamento do ciclo de vida do alerta |

:::exam-lens Escolhendo o analisador certo no GH-500
Os cenários do exame costumam associar uma tecnologia de destino a um requisito de análise. Se uma equipe precisa de rastreamento de contaminação (taint tracking) interprocedural em um serviço compilado em Java ou C#, escolha **CodeQL**. Se uma equipe precisa verificar planos Terraform, Dockerfiles ou uma linguagem sem suporte nativo como PHP mantendo todos os alertas na guia Security do GitHub, escolha uma **ferramenta de terceiros que exporte SARIF 2.1.0**.
:::

## Como funciona a interoperabilidade do SARIF 2.1.0

SARIF (Static Analysis Results Interchange Format) é um esquema JSON padrão da OASIS projetado para trocar descobertas de análise estática entre ferramentas e plataformas. O GitHub Code Security ingere arquivos **SARIF versão 2.1.0**. Quando um workflow envia um documento SARIF, o GitHub analisa cada execução (`run`), registra as regras, mapeia localizações de arquivos para commits do repositório e diffs de pull request, e exibe alertas com comentários inline no pull request.

Um arquivo SARIF válido para verificação de código no GitHub concentra-se no array `runs`. Cada objeto de execução contém duas seções críticas:

1. **`tool.driver`**: Identifica o nome do scanner, a versão semântica e o array `rules`. Cada regra define um `id`, `shortDescription`, `fullDescription`, `help` e `properties` como `security-severity` (uma pontuação numérica de `0.0` a `10.0` usada para calcular rótulos de severidade Critical, High, Medium ou Low) e `tags` (incluindo identificadores CWE como `external/cwe/cwe-089`).
2. **`results`**: Lista descobertas individuais referenciando um `ruleId`, `level` opcional (`error`, `warning`, `note`), `message`, `locations` (`uri` do arquivo relativo à raiz do repositório e números de linha/coluna em `region`), `codeFlows` opcionais para etapas de fluxo de dados e `partialFingerprints` para rastreamento de identidade do alerta.

```json
{
  "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
  "version": "2.1.0",
  "runs": [
    {
      "tool": {
        "driver": {
          "name": "InternalPolicyScanner",
          "semanticVersion": "2.4.0",
          "rules": [
            {
              "id": "IAC-014",
              "shortDescription": { "text": "Public S3 bucket ACL configured" },
              "help": { "text": "Set bucket ACL to private and block public access." },
              "properties": {
                "tags": ["security", "external/cwe/cwe-284"],
                "security-severity": "8.2"
              }
            }
          ]
        }
      },
      "results": [
        {
          "ruleId": "IAC-014",
          "level": "error",
          "message": { "text": "Bucket analytics-raw grants public read access." },
          "locations": [
            {
              "physicalLocation": {
                "artifactLocation": { "uri": "infra/storage.tf", "uriBaseId": "%SRCROOT%" },
                "region": { "startLine": 18, "startColumn": 3 }
              }
            }
          ],
          "partialFingerprints": {
            "primaryLocationLineHash": "9e4a1c7f20b3d112:1"
          }
        }
      ]
    }
  ]
}
```

Dois campos regem a estabilidade dos alertas entre commits: **`partialFingerprints`** e **`automationDetails.id`** (ou o parâmetro `category` em `github/codeql-action/upload-sarif`). Sem uma impressão digital estável, o GitHub tenta calcular hashes baseados em linha, o que pode gerar alertas duplicados ou órfãos quando linhas não relacionadas se deslocam em um arquivo. Fornecer um mapa determinístico em `partialFingerprints` garante que, se um desenvolvedor mover uma função vulnerável 20 linhas para baixo, o GitHub atualize o alerta aberto existente em vez de fechá-lo e abrir um novo alerta.

Da mesma forma, definir um **`category`** distinto (mapeado para `run.automationDetails.id`) evita que o envio de uma ferramenta sobrescreva alertas produzidos por outro scanner ou outro componente no mesmo commit. Quando dois envios compartilham o mesmo SHA de commit, ref e category, o GitHub trata o envio posterior como substituto daquela categoria e marca os alertas ausentes como `fixed`. Se o seu monorepo executa tanto Trivy quanto Checkov em `main`, atribua categorias separadas como `trivy-container` e `checkov-terraform` para que nenhum envio apague as descobertas do outro.

:::warning Colisões de categoria apagam alertas
Se um repositório executa múltiplos envios SARIF no mesmo branch sem valores distintos de `category` (ou `automationDetails.id`), cada novo envio sobrescreve a análise anterior da categoria padrão. Alertas da primeira ferramenta passam repentinamente a aparecer como `fixed`, mesmo que as falhas subjacentes continuem presentes no repositório.
:::

## Limites aplicados ao envio de SARIF e comportamento de truncamento

O GitHub impõe limites rígidos de tamanho e volume na ingestão de SARIF para manter as verificações de pull request responsivas e evitar esgotamento de armazenamento. Entender quais limites disparam rejeição imediata do envio versus truncamento silencioso é fundamental ao integrar scanners ruidosos de terceiros.

| Propriedade SARIF | Limite rígido ou flexível | Comportamento ao exceder |
|---|---|---|
| **Tamanho do arquivo compactado com gzip** | Máximo de 10 MB | Envio rejeitado com erro Payload Too Large |
| **Execuções (runs) por arquivo SARIF** | Máximo de 20 runs | Envio rejeitado |
| **Regras por execução** | Máximo de 25.000 regras | Envio rejeitado |
| **Resultados por execução** | 25.000 permitidos; 5.000 principais armazenados | Truncado aos 5.000 principais resultados priorizados por severidade |
| **Localizações por resultado** | 1.000 permitidas; 100 principais armazenadas | Truncado às 100 principais localizações |
| **Localizações de fluxo de thread por resultado** | 10.000 permitidas; 1.000 principais armazenadas | Truncado às 1.000 principais localizações de fluxo de thread |

Observe a distinção entre **10 MB compactado com gzip** e **5.000 resultados armazenados**. Um arquivo JSON SARIF bruto de 45 MB frequentemente é compactado para menos de 5 MB com `gzip` e passa pelo limite de transporte, enquanto um envio sem compactação via scripts personalizados falha imediatamente. Por outro lado, se uma primeira varredura em uma base de código legada gerar 8.400 descobertas em uma única execução, o GitHub aceita o envio (até 25.000 resultados) e armazena apenas os **5.000 principais** ordenados por severidade, emitindo um aviso na execução do workflow e no status da análise.

:::predict Preveja antes de verificar: seu workflow do Checkov envia um arquivo SARIF compactado com gzip de 4,2 MB contendo 7.200 resultados em uma única execução, e nenhum resultado possui a propriedade `security-severity`. O envio falha, tem sucesso completo ou tem sucesso com truncamento?
O envio **tem sucesso com truncamento**. Como 4,2 MB compactados com gzip está abaixo do limite rígido de 10 MB e 7.200 resultados está abaixo do limite rígido de 25.000 por execução, o GitHub aceita o payload, mantém os **5.000** principais resultados e descarta os 2.200 restantes. Adicionar propriedades `security-severity` às regras garante que descobertas críticas sobrevivam ao truncamento, ou dividir varreduras por diretório e categoria mantém cada execução abaixo de 5.000 resultados.
:::

## Enviando SARIF de terceiros pelo GitHub Actions

No GitHub Actions, ferramentas de terceiros gravam um arquivo `.sarif` durante uma etapa de compilação e o entregam para `github/codeql-action/upload-sarif@v3`. O job requer a permissão `security-events: write` (além de `contents: read` para fazer checkout do código e `actions: read` em repositórios privados ao referenciar artefatos de workflow).

```yaml
name: Third-party IaC scan
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  terraform-scan:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Run Trivy config scan
        uses: aquasecurity/trivy-action@0.28.0
        with:
          scan-type: config
          scan-ref: infra/
          format: sarif
          output: trivy-iac.sarif
        continue-on-error: true

      - name: Upload SARIF results
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: trivy-iac.sarif
          category: trivy-iac
```

Definir `continue-on-error: true` na etapa do scanner evita que um código de saída diferente de zero aborte o job antes que `upload-sarif` publique as descobertas na guia Security. A aplicação de bloqueios é então controlada centralmente por meio de **conjuntos de regras de proteção de verificação de código (code scanning protection rulesets)** do GitHub, em vez de códigos de saída pontuais em arquivos YAML individuais.

Retornando à auditoria do monorepo da fintech, a equipe de plataforma mantém o **CodeQL** para análise semântica de fluxo de dados em Java e TypeScript, exporta **Trivy** (`category: trivy-iac`) e **Semgrep** (`category: semgrep-guardrails`) em SARIF 2.1.0 com `partialFingerprints` determinísticos e aplica um mapeamento de `security-severity` nas regras personalizadas para que todos os alertas sejam exibidos de forma consistente na guia Security do repositório e no Security Overview.
