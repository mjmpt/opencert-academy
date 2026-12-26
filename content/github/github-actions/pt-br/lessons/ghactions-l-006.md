---
id: ghactions-l-006
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-6
lang: pt-br
title: Estratégias de matriz para cobertura controlada
summary: Expanda deliberadamente as variantes de trabalho, ajuste as combinações com include e exclude e controle o comportamento de falhas e
  concorrência.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/run-job-variations
  title: Running variations of jobs in a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A matrix strategy lets you use variables in a single job definition
  - use jobs.<job_id>.strategy.matrix.include
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.strategy.fail-fast
  - jobs.<job_id>.strategy.max-parallel
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Uma equipe de produto para desktop oferece suporte a três sistemas operacionais e duas versões do compilador. Atualmente, o fluxo de trabalho duplica seis trabalhos quase idênticos. Um sétimo trabalho é adicionado copiando um bloco, mas o nome do artefato ainda diz Linux, então o pacote de lançamento sobrescreve silenciosamente a saída errada. A equipe quer uma única definição de trabalho que expresse as combinações compatíveis, exclua um par não compatível, adicione uma compilação de diagnóstico especial e limite o uso de executores durante uma semana de lançamento movimentada. Também precisa saber se uma falha deve interromper as outras variantes. Uma estratégia de matriz trata disso de forma compacta, mas somente quando a equipe entende como as combinações são construídas e o que os controles de falha realmente significam.
:::

## O que você precisa saber

### Produto cartesiano e identidade do trabalho

Uma estratégia de matriz cria várias execuções de um trabalho a partir de matrizes de valores. Com `os: [ubuntu-latest, windows-latest]` e `compiler: [clang, gcc, msvc]`, o GitHub cria o produto cartesiano: cada sistema operacional combinado com cada compilador, totalizando seis execuções. Os valores da matriz ficam disponíveis pelo contexto `matrix`, por exemplo, `${{ matrix.os }}`. Use-os para `runs-on`, entradas de configuração, rótulos e nomes de artefatos, para que cada trabalho gerado descreva sua própria variante.

Conte as combinações antes de adicionar mais eixos. Se houver quatro sistemas operacionais, três versões de linguagem e duas versões de banco de dados, o produto básico conterá 24 trabalhos. Cada eixo adicional multiplica o número de execuções. Uma matriz não é um loop que compartilha uma máquina entre iterações: cada combinação é uma execução de trabalho separada, com alocação de executor, etapas, registros e saídas próprios. Isso facilita os testes independentes, ao mesmo tempo que exige considerar capacidade e custos.

### Include amplia sem multiplicar às cegas

`include` é uma lista de objetos aplicados às combinações originais da matriz. Um objeto include pode adicionar metadados às combinações quando isso não sobrescreve valores de matriz existentes. Ele pode adicionar valores seletivamente às combinações que correspondam aos campos sem conflito. Se não for possível adicionar um objeto include a nenhuma combinação original sem substituir um valor existente, o GitHub o adicionará como uma nova combinação. As entradas include são processadas em ordem, e as entradas posteriores podem sobrescrever valores adicionados por entradas anteriores quando correspondem a uma combinação original.

Esse comportamento é importante para compilações especiais. Para adicionar uma propriedade `experimental: true` a todas as combinações, um objeto include que contenha somente essa nova propriedade pode ser aplicado amplamente. Para adicionar um valor extra de plataforma que entre em conflito com um valor de eixo existente, include pode criar uma configuração adicional em vez de substituir as combinações existentes. Revise a matriz expandida após as alterações, especialmente quando várias entradas include se sobrepuserem. Um fluxo de trabalho sintaticamente válido ainda pode produzir mais trabalhos do que o plano de lançamento prevê.

### Exclude remove combinações correspondentes

`exclude` lista combinações parciais ou completas da matriz a serem removidas do conjunto expandido. Uma combinação é excluída quando as chaves e os valores especificados correspondem. Isso é útil para combinações não compatíveis, como um par de sistema operacional e compilador que não consegue compilar o produto. Muitas vezes, é mais claro declarar primeiro os eixos de teste relevantes e depois remover combinações específicas do que codificar condições complexas de ignorar dentro de cada etapa.

Uma exclusão deve documentar um limite real de compatibilidade ou suporte. O uso excessivo de exclusões pode ocultar uma lacuna na cobertura pretendida. Verifique se uma exclusão remove somente um par ou vários quando omite um eixo. Revise a lista final de trabalhos na execução do fluxo de trabalho ou valide a lógica da matriz antes de confiar nela. Se o conjunto de variantes compatíveis mudar, atualize a exclusão junto com a decisão de suporte para que futuros responsáveis pela manutenção entendam por que aquela combinação está ausente.

### Política de falhas e limite de paralelismo

Por padrão, o comportamento fail-fast da matriz cancela trabalhos da matriz na fila ou em andamento quando um trabalho que não usa continue-on-error falha. Definir `fail-fast: false` permite que as combinações restantes terminem, o que é útil quando são necessários detalhes de falha de cada plataforma. Isso não faz um trabalho com falha ter sucesso nem altera o resultado da combinação que falhou. `continue-on-error` pode ser usado para designar um trabalho como experimental, de modo que a falha dele não acione a mesma resposta fail-fast, mas use esse status com cuidado: ele altera a forma como a falha do fluxo de trabalho é relatada.

`max-parallel` limita quantos trabalhos da matriz são executados ao mesmo tempo. Isso não reduz o número total de combinações. Se uma matriz se expandir para 12 trabalhos e `max-parallel` for 3, os 12 ainda poderão ser executados, com no máximo três trabalhos da matriz em execução simultânea. Use essa configuração para evitar esgotar um conjunto limitado de executores auto-hospedados ou reduzir a pressão sobre um serviço de teste compartilhado. Um limite baixo pode prolongar o fluxo de trabalho; defina-o com base na capacidade e nos prazos de lançamento.

### Compare os controles

| Configuração | Altera | Não altera |
|---|---|---|
| `include` | Adiciona propriedades a configurações compatíveis ou adiciona configurações | Substituir automaticamente um valor conflitante de eixo existente |
| `exclude` | Remove configurações correspondentes | Ignorar somente uma etapa do trabalho e preservar o trabalho da matriz |
| `fail-fast` | Cancela outros trabalhos da matriz após uma falha quando habilitado | Corrigir a configuração com falha ou fazer seu resultado passar |
| `max-parallel` | Limita os trabalhos da matriz executados simultaneamente | Reduzir o número total de combinações da matriz |

## Como funciona na prática

A equipe oferece suporte a Ubuntu com Clang e GCC, e a Windows com MSVC. Uma compilação de diagnóstico para macOS é útil, mas não publica um artefato. Ubuntu com MSVC não é compatível. A equipe quer informações completas sobre as falhas de todas as plataformas necessárias e no máximo três trabalhos simultâneos. A matriz expressa os eixos básicos, remove o par não compatível e, em seguida, adiciona uma configuração de diagnóstico. A etapa usa os valores da matriz para selecionar ferramentas e nomear artefatos.

```yaml
jobs:
  build:
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      max-parallel: 3
      matrix:
        os: [ubuntu-latest, windows-latest]
        compiler: [clang, gcc, msvc]
        exclude:
          - os: ubuntu-latest
            compiler: msvc
          - os: windows-latest
            compiler: clang
          - os: windows-latest
            compiler: gcc
        include:
          - os: macos-latest
            compiler: clang
            diagnostic: true
    steps:
      - uses: actions/checkout@v4
      - name: Build
        run: ./scripts/build.sh "${{ matrix.compiler }}"
      - name: Name output
        run: echo "artifact=${{ matrix.os }}-${{ matrix.compiler }}" >> "$GITHUB_OUTPUT"
```

Antes de mesclar, enumere as combinações pretendidas: duas compilações Linux necessárias, uma compilação Windows necessária e uma compilação de diagnóstico macOS. O objeto include tem um novo valor de sistema operacional que não pode ser mesclado a nenhum par original de sistema operacional e compilador sem sobrescrever `os`, então ele adiciona uma configuração distinta. As três exclusões deixam os pares necessários e removem os não compatíveis. O limite de paralelismo controla o agendamento, não a cobertura. Como fail-fast é false, uma falha de compilador não cancela as configurações restantes, o que fornece aos responsáveis pela manutenção um relatório completo das plataformas.

O comando de shell do exemplo demonstra o uso do valor de compilador selecionado, mas fluxos de trabalho de produção devem tratar valores não confiáveis com cuidado e manter a publicação de artefatos separada para variantes de diagnóstico. Em uma compilação real, condicione o envio do artefato a `matrix.diagnostic != true` ou inclua uma propriedade de matriz como `publish: false` para a linha de diagnóstico. Evite criar nomes de artefatos com dimensões incompletas: inclua todos os valores necessários para tornar os nomes únicos. Se dois trabalhos enviarem o mesmo nome de artefato, a coleta posterior poderá ficar ambígua ou falhar, conforme o comportamento da ação de envio.

Quando uma matriz tem inesperadamente trabalhos demais, primeiro calcule o produto básico e depois considere as adições de include e as remoções de exclude. Quando tem trabalhos de menos, verifique exclusões amplas e objetos include que deveriam substituir um conflito. Trate a lista expandida de trabalhos como um artefato operacional: um revisor deve conseguir prever qual plataforma e cadeia de ferramentas cada execução cobre. Para um conjunto caro de testes de integração, considere dividir uma matriz grande de compatibilidade de uma matriz menor para solicitações de pull, preservando uma execução completa agendada.

:::predict Evidência: a matriz base cruza Ubuntu e Windows com Clang, GCC e MSVC; três combinações sem suporte são excluídas, uma linha de diagnóstico do macOS é incluída, `fail-fast` é false e `max-parallel` é 3. Que cobertura e concorrência a equipe deve esperar?
Resposta: restam três combinações base compatíveis e o include conflitante do macOS acrescenta uma combinação de diagnóstico; as quatro são agendadas, no máximo três são executadas ao mesmo tempo e uma falha não cancela as demais.
:::

```oca-lab
{
  "id": "ghactions-l-006-matrix-review",
  "type": "branch",
  "title": "Preveja a expansão da matriz e o comportamento em caso de falha",
  "prompt": "Use a lista sintética de plataformas compatíveis e os requisitos de release informados.",
  "start": "expand",
  "nodes": {
    "expand": {
      "prompt": "Os eixos base cruzam Ubuntu e Windows com Clang, GCC e MSVC. As exclusões removem Ubuntu/MSVC e Windows/Clang, além de Windows/GCC. Um include acrescenta macOS/Clang com `diagnostic: true`. Quantas combinações permanecem?",
      "choices": [
        {
          "label": "Quatro: Ubuntu/Clang, Ubuntu/GCC, Windows/MSVC e a combinação adicional de diagnóstico macOS/Clang.",
          "verdict": "best",
          "outcome": "Os pares base compatíveis permanecem, e a inclusão de um sistema operacional conflitante acrescenta uma linha distinta.",
          "explain": "O include não pode ser mesclado a uma linha base sem substituir o valor original do sistema operacional.",
          "next": "failure"
        },
        {
          "label": "Três, porque `include` substitui um dos sistemas operacionais originais.",
          "verdict": "avoid",
          "outcome": "A configuração extra de diagnóstico é omitida da contagem.",
          "explain": "Um include conflitante pode acrescentar uma nova combinação à matriz em vez de substituir um valor de eixo."
        }
      ]
    },
    "failure": {
      "prompt": "O workflow define `fail-fast: false` e `max-parallel: 3`. Um job obrigatório de compilador falha enquanto as quatro combinações estão agendadas. O que os operadores devem esperar?",
      "choices": [
        {
          "label": "As outras combinações podem terminar; no máximo três jobs da matriz são executados simultaneamente e a combinação com falha continua marcada como falha.",
          "verdict": "best",
          "outcome": "A execução coleta um diagnóstico mais amplo sem ultrapassar o limite de concorrência.",
          "explain": "`max-parallel` limita os jobs simultâneos, enquanto `fail-fast: false` evita cancelar as outras variantes."
        },
        {
          "label": "A matriz para após três jobs porque `max-parallel` limita a quantidade total de jobs.",
          "verdict": "avoid",
          "outcome": "O limite de concorrência está sendo confundido com o limite de cobertura.",
          "explain": "Todas as combinações agendadas permanecem; o limite controla apenas quantas são executadas ao mesmo tempo."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Supor que os eixos da matriz são pareados por posição.** Várias matrizes formam todas as combinações possíveis.
- **Esperar que `include` substitua um valor conflitante de eixo.** Em vez disso, pode acrescentar uma nova configuração.
- **Usar exclusões amplas sem verificar as correspondências.** Enumere as combinações restantes.
- **Confundir fail-fast com sucesso nos testes.** Ele controla o cancelamento de outros trabalhos da matriz.
- **Tratar `max-parallel` como um limite de quantidade de trabalhos.** Ele limita a concorrência enquanto todas as combinações continuam agendadas.
- **Reutilizar nomes de artefatos entre variantes.** Inclua dimensões suficientes da matriz para tornar as saídas únicas.
:::

:::exam-lens Foco no exame
- Calcule o número de trabalhos produzidos por vários eixos de matriz.
- Preveja quando `include` modifica uma combinação original ou adiciona uma nova.
- Identifique quais configurações uma entrada `exclude` remove.
- Escolha o comportamento fail-fast de acordo com a necessidade de diagnósticos completos.
- Use `max-parallel` para adequar a capacidade dos executores sem reduzir a cobertura de testes.
:::

## Resumo

- Os eixos da matriz formam um produto cartesiano de configurações de trabalho.
- Include pode enriquecer combinações compatíveis ou adicionar novas quando há conflito entre valores.
- Exclude remove combinações que correspondem aos valores declarados.
- Fail-fast controla o cancelamento após falhas, enquanto max-parallel limita os trabalhos simultâneos.
- Valores distintos da matriz devem orientar a seleção de executores e os nomes exclusivos das saídas.
