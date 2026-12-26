---
id: dbde-l-017
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-1
lang: pt-br
title: Coordenar novas tentativas, ramificações e loops no Lakeflow Jobs
summary: Lide com falhas transitórias e encaminhe o trabalho de acordo com os valores das tarefas, sem confundir novas tentativas com o fluxo
  de controle do negócio.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/control-flow
  title: Control the flow of tasks within Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - Retries specify how many times a particular task should be re-run
  - Run if conditional tasks
- url: https://docs.databricks.com/gcp/en/jobs/tasks/if-else
  title: Add branching logic to a job with the If/else task
  checked: '2026-12-13'
  expect:
  - Use the If/else condition task to add boolean conditional logic to task graphs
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
Um distribuidor de alimentos recebe arquivos de vários depósitos todas as manhãs. Um tempo limite temporário da API do armazém às vezes interrompe a ingestão, enquanto uma tarefa de validação determina se o lote diário está completo o suficiente para ser publicado. A equipe de operações quer que erros transitórios gerem novas tentativas, que lotes inválidos sejam encaminhados a um processo de quarentena e que cada depósito seja processado com a mesma lógica de transformação.
:::

## O que você precisa saber

### Novas tentativas tratam falhas transitórias de tarefas

Uma política de novas tentativas controla quantas vezes uma tarefa pode ser executada novamente após um erro. Ela é útil quando uma falha pode desaparecer sem alterar o código ou a entrada, como em uma interrupção transitória de serviço. Tentar novamente não substitui o diagnóstico de erros determinísticos. Uma instrução SQL malformada geralmente falhará novamente, e as tentativas repetidas consomem tempo e recursos computacionais sem melhorar o resultado.

Na maioria das configurações de jobs, as novas tentativas de tarefas não são habilitadas por padrão. Configure a política deliberadamente nas tarefas em que a recuperação é apropriada. Quando um tempo limite e novas tentativas estão configurados, o tempo limite se aplica a cada nova tentativa. Isso significa que o tempo total decorrido pode exceder um intervalo de tempo limite. Inclua as novas tentativas no orçamento operacional e nas notificações, especialmente quando a publicação subsequente tiver um prazo de entrega.

A segurança das novas tentativas depende do comportamento da tarefa. Se uma tarefa acrescentar registros antes de falhar, outra tentativa poderá duplicar essas linhas. Quando houver possibilidade de execução repetida, use gravações idempotentes, como uma substituição controlada ou uma mesclagem baseada em identificadores estáveis. O Lakeflow Jobs não torna idempotente qualquer código de tarefa automaticamente. Para uma tarefa com efeitos colaterais externos, determine se o sistema de destino aceita uma chave de idempotência ou uma etapa segura de reconciliação.

### Ramifique com base em um valor, não apenas em um estado de falha

Uma tarefa If/else avalia uma condição com base em um valor de tarefa, um parâmetro do job ou um valor dinâmico. A condição encaminha a execução por uma dependência verdadeira ou falsa. Use isso quando uma tarefa for concluída com sucesso, mas o resultado determinar a próxima ação apropriada. Por exemplo, um notebook de validação pode publicar um valor `valid_row_count`, e uma ramificação pode decidir se o lote deve ser promovido ou enviado para revisão.

Uma condição If/else é diferente de uma dependência Run if. Uma tarefa de condição compara um valor usando operadores compatíveis, como igualdade ou maior que. Já as dependências Run if selecionam a execução subsequente com base nos resultados das tarefas anteriores, como todas bem-sucedidas ou pelo menos uma com falha. Escolha com base no que determina a decisão: um valor de dados ou parâmetro, ou o estado de conclusão da tarefa.

A tarefa anterior deve produzir o valor no formato esperado pela condição. Os valores de tarefas são representados no ambiente do job como strings, inclusive valores booleanos serializados como `true` ou `false`. Uma incompatibilidade de tipo ou formatação pode impedir a avaliação de uma condição. Quando uma ramificação se comportar de forma inesperada, examine os detalhes da avaliação da expressão na interface de execução. Uma tarefa anterior que fornece um valor, mas está desabilitada, pode fazer a tarefa If/else falhar.

### Use For each para repetir um trabalho parametrizado

Uma tarefa For each executa uma tarefa aninhada para uma série de valores de entrada. Isso é útil quando depósitos, partições ou identificadores de locatários independentes compartilham a mesma transformação. A tarefa externa define a coleção; a tarefa aninhada recebe um parâmetro diferente em cada iteração. Isso evita copiar configurações de tarefas quase idênticas e facilita a aplicação consistente de correções.

O uso de loops não elimina a necessidade de considerar a simultaneidade, as saídas compartilhadas e as falhas. Se as iterações gravarem no mesmo destino sem isolamento, a execução paralela poderá causar conflitos ou duplicar saídas. Garanta que cada iteração tenha limites claros de entrada e saída, ou serialize o trabalho quando a ordem for importante. A entrada do loop deve estar disponível para o job, e uma tarefa anterior que a forneça não pode estar desabilitada.

## Como funciona na prática

O fluxo de trabalho do distribuidor tem uma tarefa `discover_depots` que retorna uma coleção de códigos de depósitos. Uma tarefa For each invoca um notebook parametrizado para cada código. O notebook lê a partição do depósito e grava um resultado idempotente baseado no ID do registro de origem. Uma tarefa de qualidade separada define um valor de tarefa chamado `batch_valid`. A ramificação encaminha os dados válidos para publicação e os inválidos para quarentena.

No editor de Jobs, configure novas tentativas na tarefa de ingestão com um número pequeno e limitado de tentativas, de acordo com o padrão de falhas transitórias da API. Deixe as novas tentativas desativadas na ramificação de validação determinística, a menos que executá-la novamente seja seguro e útil. Configure a tarefa If/else para ler o valor da tarefa de validação e testar o valor de string esperado. Adicione uma tarefa subsequente à ramificação verdadeira e outra à falsa. Verifique visualmente as dependências antes de salvar.

Um formato ilustrativo do fluxo de trabalho é:

```text
discover_depots
  -> for_each_depot
       -> ingest_depot (retry policy)
  -> validate_batch (sets batch_valid)
       -> if_else_batch_valid
            true  -> publish_daily
            false -> quarantine_and_alert
```

O grafo real de tarefas deve expressar todas as dependências necessárias. Se a validação precisar dos resultados de ingestão de todos os depósitos, torne essa dependência explícita para que ela não comece após apenas uma iteração ou tarefa não relacionada. Antes da implantação, confirme como os tipos de tarefa selecionados e o aninhamento de For each são representados na versão do workspace. O diagrama descreve a intenção, não uma definição de job em JSON ou YAML.

Para responder a incidentes, examine os detalhes da execução e identifique se a falha é transitória, determinística ou causada por uma entrada inválida. Uma nova tentativa pode recuperar uma falha de tempo limite. Ela não deve ser usada para ocultar uma falha de validação. Quando uma ramificação encaminhar um lote para quarentena, retenha metadados de execução suficientes para correlacionar o lote rejeitado com sua entrada e a notificação subsequente. Não tente publicar novamente sem avaliar o caso se a tarefa de publicação puder gerar relatórios externos duplicados.

| Mecanismo | Entrada da decisão | Objetivo principal | Exemplo |
|---|---|---|---|
| Política de novas tentativas | Erro da tarefa | Recuperar-se de uma falha transitória da tarefa | Tentar novamente uma leitura de API interrompida |
| Tarefa If/else | Valor booleano ou comparado | Selecionar um fluxo de negócio | Publicar somente quando a validação for verdadeira |
| Dependência Run if | Resultado da tarefa anterior | Executar limpeza ou tratamento de falhas | Notificar quando qualquer tarefa anterior falhar |
| Tarefa For each | Coleção de parâmetros | Repetir uma tarefa aninhada | Processar cada código de depósito |

:::predict Um depósito falha depois que outras filiais já gravaram seus resultados. O operador pode repetir todo o loop com segurança?
Primeiro inspecione o limite da gravação e as chaves dos depósitos concluídos. Tente novamente apenas a unidade com falha quando as dependências permitirem, ou use gravações repetíveis que reconheçam unidades concluídas. Reconcilie todos os depósitos necessários antes da publicação.
:::

:::warning Erros comuns
- Tentar novamente toda falha sem classificá-la. Restrinja as novas tentativas às falhas que provavelmente desaparecerão e gere alertas para falhas persistentes.
- Presumir que as configurações de novas tentativas estão habilitadas por padrão. Examine e configure explicitamente a política da tarefa.
- Ignorar efeitos colaterais duplicados. Projete as gravações para que sejam seguras quando uma tarefa for iniciada novamente desde o começo.
- Usar uma tarefa If/else para verificar se uma tarefa foi bem-sucedida. Use uma dependência Run if quando a decisão se basear nos resultados das tarefas.
- Comparar um valor de tarefa usando a representação errada. Verifique o valor e a avaliação da expressão nos detalhes da execução.
- Executar em loop entradas que gravam simultaneamente em um destino compartilhado. Particione as saídas ou controle deliberadamente a simultaneidade e a ordem.
:::

:::exam-lens Foco do exame
- Decida quando novas tentativas limitadas ajudam com erros transitórios e reconheça que elas não tornam uma tarefa idempotente.
- Diferencie condições If/else baseadas em valores de dependências Run if baseadas em resultados.
- Use valores de tarefas ou parâmetros do job para direcionar uma ramificação.
- Aplique For each para repetir um trabalho com parâmetros diferentes em uma tarefa aninhada.
- Rastreie as dependências para que as tarefas de validação e recuperação sejam executadas após o trabalho de que precisam.
:::

## Resumo

- Novas tentativas repetem tarefas com falha de acordo com uma política explícita.
- O código da tarefa deve lidar com segurança com execuções repetidas.
- If/else escolhe um fluxo usando um valor, enquanto Run if usa resultados de tarefas anteriores.
- For each aplica uma tarefa aninhada a vários valores de parâmetro.
- Examine o grafo de tarefas e os detalhes da avaliação da execução durante a revisão de alterações e a solução de problemas.
