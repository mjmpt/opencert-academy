---
id: ghs-l-4.2b
exam: github-advanced-security
lang: pt-br
title: "Configurando builds em matriz, frequência de varredura e linguagens compiladas"
summary: "Projete estratégias de matriz CodeQL multi-linguagem, equilibre cadências de push, pull request e varreduras agendadas, e escolha entre os modos de build none, autobuild e manual."
---

:::brief Atrasos de build em backend multi-linguagem
Uma empresa de logística mantém um monorepo contendo um motor de roteamento em Go, um analisador de telemetria em C++ com sinalizadores CMake personalizados, uma API de faturamento em Java e um portal web em TypeScript. Um workflow CodeQL sequencial em um único job levava 48 minutos por pull request, atingia timeout sempre que a heurística `autobuild` do C++ escolhia o preset errado e falhava ao analisar Go depois que um desenvolvedor mudou todas as linguagens para `build-mode: none`. Dividir o pipeline em uma matriz por linguagem com modos de build explícitos e gatilhos ajustados corrige tanto a cobertura quanto a velocidade.
:::

## Projetando estratégias de matriz de linguagens

No GitHub Actions, uma **matriz de estratégia (strategy matrix)** distribui a extração e a análise CodeQL entre runners paralelos, um por linguagem (ou por componente do monorepo). Como cada linguagem cria seu próprio banco de dados CodeQL de forma independente, paralelizar via `matrix` reduz a duração total do pull request da soma de todas as linguagens para a duração da linguagem individual mais lenta.

Duas configurações governam a confiabilidade da matriz:

- **`fail-fast: false`**: Sempre defina `fail-fast: false` em uma matriz CodeQL. Por padrão, o GitHub Actions cancela todos os jobs restantes da matriz assim que um job falha. Se um cabeçalho de build C++ quebrado fizer o ramo `c-cpp` da matriz falhar, `fail-fast: false` garante que as varreduras de segurança de Go, Java e TypeScript ainda sejam concluídas e relatem resultados no pull request.
- **`matrix.include` com `build-mode` por linguagem**: Em vez de uma lista plana `language: [c-cpp, go, java-kotlin, javascript-typescript]`, `matrix.include` permite parear cada linguagem com seu `build-mode` exato (`none`, `autobuild` ou `manual`) e etapas de compilação condicionais.

Você também pode separar **subprojetos de monorepo** dentro de uma matriz passando um valor exclusivo de `category` para `github/codeql-action/analyze@v3` (por exemplo, `category: "/language:${{ matrix.language }}/service:${{ matrix.service }}"`). Categorias distintas evitam que jobs paralelos para a mesma linguagem sobrescrevam os alertas uns dos outros no mesmo commit.

## Modos de build para linguagens compiladas: none, autobuild e manual

Linguagens interpretadas (`javascript-typescript`, `python`, `ruby`) sempre extraem diretamente dos arquivos-fonte sem compilação (`build-mode: none`). Linguagens compiladas (`c-cpp`, `csharp`, `go`, `java-kotlin`, `rust`, `swift`) dependem da observação do compilador ou de extratores somente de código-fonte, conforme o `build-mode` escolhido.

| Modo de build | Como o banco de dados é criado | Linguagens compiladas suportadas | Compromissos e adequação operacional |
|---|---|---|---|
| **`none`** | Extração somente do código-fonte sem invocar um compilador | `c-cpp`, `csharp`, `java-kotlin`, `rust` (além de linguagens interpretadas; **não** `go`, `swift` ou `kotlin`) | Configuração mais rápida; dispensa cadeias de ferramentas de build personalizadas, mas perde código gerado, expansões de macro do pré-processador e tipos externos não resolvidos |
| **`autobuild`** | O CodeQL detecta ferramentas de build padrão (`mvn`, `gradle`, `dotnet`, `go build`, `cmake`) e compila automaticamente | Todas as linguagens compiladas | Zero script personalizado quando o layout do projeto é padrão; falha em scripts de build personalizados, registros privados autenticados ou presets CMake multi-alvo |
| **`manual`** | Você executa os comandos exatos de compilação entre `init` e `analyze` | Todas as linguagens compiladas | Maior precisão de análise para builds complexos e código gerado; exige atualizar o YAML quando os sinalizadores de build mudam |

Conheça os limites exatos de linguagem para `build-mode: none`. Embora `none` funcione para Java, C#, C/C++ e Rust, **`go`, `swift` e `kotlin` não oferecem suporte a `build-mode: none`** em workflows CodeQL e exigem compilação `autobuild` ou `manual`. Em um repositório `java-kotlin` que mistura arquivos-fonte Java e Kotlin, selecionar `build-mode: none` deixa arquivos Kotlin sem análise ou incompletos, enquanto `autobuild` ou `manual` compila ambos.

:::exam-lens Escolhendo modos de build para código compilado
Quando uma questão do exame descreve um projeto C/C++ ou Java cuja etapa `autobuild` falha porque exige variáveis de ambiente de SDK proprietário, feeds privados NuGet/Maven ou sinalizadores CMake personalizados, a correção correta é mudar `build-mode` para **`manual`** e adicionar etapas explícitas de build entre `init` e `analyze`. Se um repositório usa Java ou C# padrão sem precisar inspecionar código gerado e busca manutenção zero de build, **`none`** é válido; para Go ou Swift, **`autobuild`** ou **`manual`** é obrigatório.
:::

Veja um workflow completo em matriz multi-linguagem que resolve os requisitos do monorepo de logística:

```yaml
name: "CodeQL Matrix"

on:
  push:
    branches: ["main", "release/*"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "15 3 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ${{ matrix.os }}
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: c-cpp
            build-mode: manual
            os: ubuntu-latest
          - language: go
            build-mode: autobuild
            os: ubuntu-latest
          - language: java-kotlin
            build-mode: none
            os: ubuntu-latest
          - language: javascript-typescript
            build-mode: none
            os: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Build C++ telemetry parser
        if: matrix.language == 'c-cpp'
        run: |
          sudo apt-get update && sudo apt-get install -y cmake ninja-build
          cmake -S telemetry -B build -G Ninja -DENABLE_TELEMETRY=ON
          cmake --build build

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

Observe como `if: matrix.language == 'c-cpp'` isola a etapa CMake personalizada para o runner C++, enquanto permite que `go` use o `autobuild` integrado do CodeQL (tratado automaticamente dentro de `analyze@v3` quando `build-mode: autobuild` é passado para `init@v3`) e permite que `java-kotlin` e `javascript-typescript` extraiam sem compilação.

:::warning Não combine autobuild com etapas manuais
Se você especificar `build-mode: autobuild` (ou omitir `build-mode` em modelos v2/v3 mais antigos que invocam `github/codeql-action/autobuild@v3`) E também adicionar comandos manuais de compilação no mesmo job, o CodeQL duplica trabalho ou falha quando o `autobuild` conflita com artefatos de build personalizados. Combine `build-mode: manual` estritamente com etapas de build explícitas e `build-mode: autobuild` sem etapas de build manuais.
:::

## Definindo frequência de varredura e gatilhos de eventos

A cadência de varredura do CodeQL equilibra a **velocidade de retorno ao desenvolvedor** contra o **consumo de minutos de runner** e a **cobertura de consultas recém-publicadas**. Workflows padrão combinam três gatilhos:

1. **`pull_request` (branches: `["main"]`)**: Verifica o commit de merge (`refs/pull/<n>/merge`) em cada pull request direcionado a branches protegidos. Isso captura vulnerabilidades recém-introduzidas antes do merge e habilita anotações inline no pull request e sugestões do Copilot Autofix.
2. **`push` (branches: `["main", "release/*"]`)**: Verifica commits integrados diretamente nos branches padrão e de release para que o estado de alertas de linha de base do repositório permaneça sincronizado e alertas fechados transicionem para `fixed`.
3. **`schedule` (`cron`)**: Executa periodicamente (normalmente uma vez por semana ou todas as noites em repositórios ativos) contra o branch padrão. Por que verificar código inalterado em um agendamento? Porque o GitHub entrega continuamente **consultas CodeQL novas e aprimoradas** nos pacotes da action. Uma varredura agendada reanalisa o código existente com consultas atualizadas, descobrindo padrões de vulnerabilidade recém-detectáveis mesmo quando nenhum código de aplicação mudou naquela semana.

| Gatilho | O que é verificado | Objetivo principal de segurança | Orientação de frequência |
|---|---|---|---|
| **`pull_request`** | Commit de merge contra o branch de destino | Bloquear novas vulnerabilidades antes do merge | Todo PR para branches protegidos; opcionalmente filtrar com `paths` / `paths-ignore` para docs |
| **`push`** | Branches padrão e de release | Manter o estado preciso da linha de base de alertas (`open` / `fixed`) | Todo push para `main` e branches de release |
| **`schedule`** | Branch padrão (`HEAD`) | Aplicar consultas CodeQL recém-lançadas ao código existente | Semanal (padrão) ou diária para repositórios de alta criticidade |

Tenha cuidado com `paths-ignore` ao usar `schedule`. Eventos `schedule` acionados por cron ignoram filtros `paths` e `paths-ignore` no nível do gatilho do workflow do GitHub Actions (diferente de `push` e `pull_request`), o que significa que execuções agendadas ainda rodam e verificam toda a base de código com consultas CodeQL atualizadas. Enquanto isso, adicionar `paths-ignore: ["**/*.md", "docs/**"]` a `push` e `pull_request` evita gastar minutos de runner quando redatores técnicos atualizam documentação, **exceto** se a proteção de branch ou os conjuntos de regras (rulesets) do repositório exigirem que a verificação de status do CodeQL passe em todo PR: pular o workflow via `paths-ignore` deixa uma verificação de status obrigatória em estado perpétuo `Expected` e impede o merge de PRs de documentação.

:::predict Preveja antes de verificar: sua regra de proteção de branch exige que a verificação `Analyze (javascript-typescript)` passe em todo pull request para `main`. Você adiciona `paths-ignore: ['docs/**']` em `on.pull_request` no `codeql.yml`, e um desenvolvedor abre um PR editando apenas `docs/architecture.md`. O PR pode receber merge?
**Não.** Quando `paths-ignore` impede o workflow de ser acionado no PR, a verificação de status obrigatória nunca é executada e fica permanentemente pendente (`Expected: Waiting for status to be reported`), bloqueando o merge. Em repositórios com verificações de status CodeQL obrigatórias, remova `paths-ignore` de `on.pull_request` ou use uma etapa leve de filtragem de caminhos dentro do job em vez de pular o gatilho do workflow por completo.
:::

Com `fail-fast: false`, pares de `build-mode` por linguagem (`manual` para C++, `autobuild` para Go, `none` para Java e TypeScript) e gatilhos equilibrados de `push`, `pull_request` e `schedule`, a equipe de logística reduz o tempo de varredura de pull request de 48 minutos para menos de 12 minutos enquanto analisa todas as quatro linguagens com confiabilidade.
