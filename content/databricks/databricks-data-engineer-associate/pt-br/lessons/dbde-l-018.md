---
id: dbde-l-018
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-2
lang: pt-br
title: Crie um grafo de tarefas com base nas dependências da carga de trabalho
summary: Selecione tipos comuns de tarefas do Lakeflow Jobs e conecte-os em um grafo acíclico direcionado legível.
origin: ai-draft
sources:
- url: https://docs.databricks.com/gcp/en/jobs
  title: Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - tasks in a job and their dependencies form a directed acyclic graph
- url: https://docs.databricks.com/gcp/en/jobs/configure-task
  title: Configure and edit tasks in Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - Types of tasks
  - The task graph appears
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
Uma concessionária regional precisa gerar um relatório matinal de interrupções com base em eventos de medidores, uma tabela de referência e uma agregação SQL. O analista colocou todo o trabalho em um único notebook, o que oculta qual etapa falhou e obriga tarefas sem relação entre si a serem executadas juntas. A equipe está dividindo o fluxo de trabalho em tipos de tarefas e dependências para que a preparação independente possa ser executada em paralelo, enquanto o relatório aguarda todas as entradas necessárias.
:::

## O que você precisa saber

### Um job coordena unidades de trabalho

Um Lakeflow Job coordena uma ou mais tarefas e sua execução. Uma tarefa representa uma unidade de trabalho, como um notebook, script Python, consulta SQL, pipeline ou outra operação compatível. Os jobs também podem expressar fluxo de controle e acionadores, mas o grafo de tarefas descreve qual trabalho deve preceder outro. Cada nó deve ter uma responsabilidade específica e um contrato claro de entrada e saída.

As tarefas e as arestas de dependência formam um grafo acíclico direcionado, ou DAG. Direcionado significa que uma aresta aponta do pré-requisito para o trabalho dependente. Acíclico significa que a cadeia de dependências não pode retornar a um nó anterior. Essa estrutura permite que o Databricks execute tarefas em paralelo quando nenhuma dependência exige uma ordem. Ela também torna visível durante a revisão do projeto uma aresta ausente por engano: se um relatório consome duas saídas, os dois produtores devem ser dependências upstream.

Evite adicionar uma aresta apenas para fazer o grafo parecer sequencial. Dependências desnecessárias impedem a execução simultânea de tarefas independentes e podem aumentar a duração total. Evite omitir uma dependência real para fazer o grafo parecer mais rápido. Uma tarefa pode começar antes de sua entrada existir, causando falhas intermitentes ou saída incompleta. Modele dependências de dados, não a responsabilidade organizacional nem uma posição arbitrária na tela.

### Selecione um tipo de tarefa que corresponda ao artefato

Tarefas de notebook executam um notebook do Databricks e podem receber parâmetros. Tarefas SQL executam cargas de trabalho SQL. Tarefas de script Python e Python wheel são adequadas para código empacotado ou armazenado como artefatos Python. Tarefas de pipeline executam um pipeline Lakeflow existente. Outros tipos de tarefa compatíveis incluem Run Job, para invocar outro job, JAR e Spark Submit, para aplicações JVM ou Spark, e If/else ou For each, para fluxo de controle. A disponibilidade e a configuração variam conforme o tipo de tarefa e os recursos do workspace.

Escolha o tipo de tarefa com base no artefato mantido e no comportamento em tempo de execução. Uma transformação SQL não deve precisar de um wrapper de notebook apenas para poder ser agendada, caso uma tarefa SQL atenda ao requisito. Uma tarefa de pipeline é a escolha natural quando a unidade de trabalho é um pipeline existente. Reutilize um job existente por meio de Run Job quando fluxos de trabalho mantidos separadamente precisarem ser compostos, mantendo a responsabilidade e o tratamento de falhas compreensíveis.

A seleção do tipo de tarefa, por si só, não define dependências, recursos de computação, credenciais nem a correção dos dados. Configure o caminho do código, os parâmetros, as configurações de computação ou serverless e as permissões da tarefa de acordo com o tipo. Verifique se as identidades de tempo de execução podem acessar os dados necessários e se as saídas são gravadas nos locais governados esperados.

### As dependências definem ordenação e convergência

Quando a tarefa B depende da tarefa A, B aguarda A de acordo com o comportamento de dependência configurado. Duas tarefas sem dependência entre si podem ser executadas simultaneamente. Uma tarefa downstream pode depender de várias tarefas upstream, criando um ponto de convergência. Isso é adequado para um relatório que exige tanto uma agregação de eventos quanto uma tabela de referência enriquecida. Em um padrão de ramificação, um pré-requisito alimenta tarefas independentes separadas.

A condição de dependência padrão geralmente é que as tarefas upstream sejam bem-sucedidas. Jobs também oferece opções Run if para resultados como conclusão de todas as tarefas ou falha de pelo menos uma. Use essas condições para limpeza ou notificações que devem ser executadas após uma falha. Mantenha a condição de sucesso para um consumidor que não possa produzir uma saída válida se um pré-requisito falhar. Examine as condições de dependência em vez de olhar apenas para as setas.

A visualização do grafo é um recurso operacional. Durante a revisão, acompanhe cada saída do produtor ao consumidor, verifique as arestas esperadas e confira se há alguma cadeia serial desnecessária. Uma tarefa folha bem-sucedida determina o status geral da execução de maneiras que podem diferir do status de uma tarefa intermediária. Portanto, não considere um nó verde como prova de que o job inteiro foi concluído com sucesso.

## Como funciona na prática

O relatório de interrupções precisa de duas entradas. Um pipeline atualiza uma tabela normalizada de eventos de medidores, e uma tarefa SQL atualiza uma tabela de referência de áreas de atendimento. Uma tarefa Python combina as duas em um conjunto de dados preparado após a conclusão de ambas. Uma tarefa SQL final calcula o resumo das interrupções. As duas tarefas iniciais podem ser executadas em paralelo porque nenhuma lê a saída da outra.

Em Jobs & Pipelines, crie o job e adicione a tarefa de pipeline e a tarefa SQL. Adicione a tarefa Python e selecione os dois produtores como dependências. Em seguida, adicione a tarefa SQL final com a tarefa Python como dependência. Configure os parâmetros e o ambiente de destino de cada tarefa. O grafo deve comunicar o fluxo real de dados:

```text
refresh_meter_pipeline ─┐
                        ├─> prepare_outage_data -> build_summary_sql
refresh_area_reference ┘
```

Antes de ativar uma programação, examine as configurações das tarefas e verifique se a tarefa de pipeline e a tarefa SQL apontam para os ativos pretendidos. Confira se a tarefa Python lê as tabelas resultantes, em vez de caminhos do workspace pessoal de um desenvolvedor. Execute um teste controlado com dados representativos. Confirme se o grafo aguarda ambas as tarefas upstream e examine os logs de cada nó separadamente.

Se a etapa Python falhar porque a tarefa de referência não foi concluída, primeiro confirme a aresta de dependência e a condição Run if. Se os dois pré-requisitos tiverem sido concluídos com sucesso, examine os logs e as suposições de entrada da própria tarefa Python. Isso é mais útil do que executar o job inteiro repetidamente sem identificar a unidade que falhou. Se for necessário fazer um reparo, avalie se o trabalho upstream bem-sucedido pode ser reutilizado com segurança e se a tarefa com falha grava uma saída parcial.

Para facilitar a manutenção, dê nomes às tarefas com base na ação e no domínio dos dados, como `refresh_area_reference`, em vez de rótulos genéricos como `task_2`. Mantenha o código no artefato apropriado e use parâmetros de tarefa para valores específicos do ambiente, quando houver suporte. Documente dependências excepcionais no registro de alterações, especialmente quando uma tarefa for ordenada devido a um efeito externo, e não a uma dependência de dados.

| Requisito de trabalho | Tipo de tarefa adequado | Padrão de dependência |
|---|---|---|
| Executar um notebook com parâmetros | Notebook | Depender de cada produtor de tabela ou arquivo que ele lê |
| Executar uma instrução SQL mantida | SQL | Convergir das transformações que fornecem suas entradas |
| Executar uma aplicação Python empacotada | Python wheel | Depender das tarefas de preparação necessárias |
| Atualizar um pipeline Lakeflow | Pipeline | Fazer com que os consumidores dependam da tarefa de pipeline |
| Executar trabalho repetido para cada item | For each com tarefa aninhada | Posicionar após a tarefa que fornece a coleção de entrada |
| Invocar um fluxo de trabalho gerenciado separadamente | Run Job | Depender dos pré-requisitos do fluxo de trabalho pai |

:::predict Um relatório matinal junta leituras de medidores com um fluxo de interrupções. As duas tarefas de origem são executadas independentemente. O que precisa ser verdadeiro antes de iniciar a junção?
Exija que as duas tarefas terminem para o mesmo período de relatório e verifique as entradas publicadas. Uma execução anterior bem-sucedida de uma tarefa não comprova que a entrada de hoje está pronta.
:::

```oca-lab
{
  "id": "dbde-018-review",
  "type": "branch",
  "title": "Crie uma dependência do relatório",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O fluxo de interrupções está pronto. A tarefa de medidores de hoje falhou. Como a junção deve prosseguir?",
      "choices": [
        {
          "label": "Use as leituras de ontem sem avisar.",
          "verdict": "avoid",
          "outcome": "O relatório mistura datas de referência.",
          "explain": "O dia anterior não comprova o estado dos medidores de hoje."
        },
        {
          "label": "Retenha a junção e avise o responsável pelos medidores.",
          "verdict": "best",
          "outcome": "O relatório incompleto não é publicado.",
          "explain": "As duas entradas são obrigatórias para o mesmo período.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A nova tentativa da tarefa de medidores funciona. Que evidência libera a junção?",
      "choices": [
        {
          "label": "Verifique as versões das entradas com data e os registros de execução bem-sucedida.",
          "verdict": "best",
          "outcome": "A junção pode usar um par consistente de entradas.",
          "explain": "Um período correspondente evita dependências desatualizadas."
        },
        {
          "label": "Inicie assim que passar o horário agendado.",
          "verdict": "avoid",
          "outcome": "As versões selecionadas continuam incertas.",
          "explain": "Apenas o sinal do relógio não comprova que as entradas estão prontas."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Tratar o layout do grafo como ordem de execução. Adicione arestas de dependência; a posição do nó, por si só, não estabelece um pré-requisito.
- Serializar tarefas independentes. Conecte apenas dependências reais para que o trabalho independente possa ser executado simultaneamente.
- Esquecer um produtor de entrada em um ponto de convergência. Adicione todos os pré-requisitos antes de iniciar o consumidor.
- Escolher um tipo de tarefa por hábito, em vez de considerar o artefato e o tempo de execução. Associe notebooks, SQL, scripts, pipelines e código empacotado aos tipos de tarefa compatíveis.
- Presumir que uma dependência sempre exige sucesso. Examine a condição Run if, especialmente para manipuladores de falhas.
- Tratar o sucesso de uma tarefa intermediária como sucesso do job. Examine a execução completa e suas tarefas folha.
:::

:::exam-lens Foco do exame
- Identificar tipos comuns de tarefas do Lakeflow Jobs e o trabalho que cada um executa.
- Interpretar um grafo de tarefas como um DAG de pré-requisitos e trabalho dependente.
- Determinar quais tarefas podem ser executadas em paralelo e onde é necessária uma convergência.
- Selecionar dependências que garantam a conclusão dos produtores de dados antes dos consumidores.
- Diferenciar arestas do grafo de condições de resultado como Run if.
:::

## Resumo

- Jobs coordenam tarefas; os tipos de tarefa devem corresponder ao artefato executado.
- Uma aresta de dependência representa uma ordenação necessária.
- Nós independentes podem ser executados simultaneamente quando não há uma aresta conectando-os.
- Os consumidores devem depender de todos os resultados upstream necessários.
- Examine as configurações dos nós e as condições de dependência, além da forma do grafo.
