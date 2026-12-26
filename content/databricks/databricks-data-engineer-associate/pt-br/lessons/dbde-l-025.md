---
id: dbde-l-025
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-1
lang: pt-br
title: Compare durações de jobs com uma referência histórica útil
summary: Separe uma regressão de mudanças no volume de entrada, na fila e na inicialização.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/monitor
  title: Monitor Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - browse a history of runs for each job, and inspect the details of individual job runs
- url: https://docs.databricks.com/aws/en/admin/system-tables/jobs
  title: Jobs system table reference
  checked: '2026-12-13'
  expect:
  - job_task_run_timeline
  - full history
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
O pipeline noturno de pedidos de um varejista regional termina com atraso. O engenheiro de plantão observa o dobro do volume normal na origem e um atraso incomum na fila. O chamado de mudança pergunta se uma implantação causou uma regressão ou se as condições operacionais explicam a execução. A equipe precisa de uma comparação que possa ser reproduzida na próxima semana.
:::

## O que você precisa saber

### Crie um conjunto de comparação

Uma referência é um grupo de execuções comparáveis, não um melhor tempo lembrado. Uma execução rápida pode ter processado menos dados, usado outra revisão ou evitado um período de alta demanda. Compare o mesmo job e o mesmo grafo de tarefas, uma janela de origem equivalente, um volume de entrada semelhante e uma configuração de computação comparável. Separe incrementos agendados de recargas retroativas manuais, pois eles executam trabalhos diferentes. Registre o tamanho da amostra e o intervalo de tempo junto com qualquer mediana ou percentil. Um percentil estimado com poucas execuções é instável e deve ser identificado como tal.

A questão não é apenas se a execução de hoje está mais lenta. Determine se o job realizou trabalho equivalente em condições equivalentes. Registre a contagem de arquivos, bytes ou linhas, parâmetros, tipo de acionamento, revisão implantada e durações das tarefas. Quando esses valores forem diferentes, segmente a comparação ou explique a diferença. Uma estatística central, como a mediana, é menos sensível a uma execução rara e lenta do que o mínimo. Um percentil alto pode ajudar a definir um limite de alerta quando há observações suficientes, mas não explica a causa.

### Escolha a duração que responde à pergunta

A guia Runs do Lakeflow Jobs exibe execuções recentes e seus estados. A visualização em matriz apresenta os resultados das tarefas ao longo do histórico de execuções. A página de detalhes da execução tem as visualizações Graph, Timeline e List. Graph exibe as dependências e os detalhes das tarefas. Timeline ajuda a identificar a sobreposição de tarefas e onde o tempo foi acumulado. A duração total de uma execução pode aumentar porque uma tarefa ficou mais lenta, as dependências se tornaram mais sequenciais, uma execução aguardou na fila ou a inicialização da computação demorou mais. Siga as evidências do total do job até a tarefa e a fase que mudaram.

Para análises de longo prazo, as tabelas do sistema podem expor cronogramas de atividades de execuções e tarefas. Trabalhos com várias tarefas devem ser analisados no nível da tarefa. A Databricks documenta que algumas colunas de duração em `job_run_timeline` se aplicam somente a jobs de tarefa única criados com as APIs legadas do Jobs. Para execuções não legadas ou com várias tarefas, use `job_task_run_timeline`. O valor zero em um campo que não é preenchido para esse formato de job não significa que nenhum tempo tenha transcorrido. Consulte a referência atual da tabela e as permissões disponíveis antes de criar um relatório.

Os dados da linha do tempo podem conter vários períodos ativos por execução ou tarefa. Agregue esses períodos pelos identificadores antes de comparar. Tarefas paralelas se sobrepõem, portanto somar a duração de todas as tarefas não resulta no tempo total de relógio do job. Mantenha a duração de ponta a ponta do job e o esforço das tarefas como medidas separadas.

### Separe as fases de tempo decorrido

O tempo decorrido pode incluir espera na fila, configuração do cluster, execução de tarefas e limpeza. A discriminação disponível depende do tipo de job e da geração da API. Consulte a interface atual da execução e o esquema aplicável, em vez de presumir que todos os campos têm o mesmo significado. Um relatório que classifica todo o tempo decorrido como tempo de execução do Spark pode levar um engenheiro a otimizar o SQL quando o job ainda nem havia começado a executar.

Procure o padrão em várias execuções. Se todas as tarefas começarem com atraso, inspecione o agendamento, a fila e a capacidade do workspace. Se a configuração demorou mais, mas a execução das tarefas permaneceu estável, investigue a inicialização e a configuração da computação. Se a duração de execução de uma tarefa aumentou, inspecione a entrada dessa tarefa, os logs, o perfil da consulta e a revisão do código. Se uma tarefa subsequente demorar mais, verifique se o volume ou o formato da saída anterior mudou. Um diagnóstico deve identificar o componente observado antes de propor uma causa.

### Preserve uma conclusão defensável

Uma nota de incidente útil informa o que foi medido e como a comparação foi selecionada. Por exemplo: “A mediana da tarefa de transformação aumentou de 11 para 19 minutos em 12 execuções diárias comparáveis após a revisão abc123; o volume de entrada permaneceu dentro de 5%.” Essa afirmação pode ser verificada. “O Spark está lento” não pode. Guarde os IDs das execuções, a janela de origem, a consulta e a revisão para que outro operador possa reproduzir o resultado. Marque os limites entre implantações em vez de misturar silenciosamente o comportamento antigo com o novo.

## Como funciona na prática

O engenheiro abre Jobs & Pipelines, seleciona o job de pedidos e compara a execução atrasada na matriz Runs. A linha do tempo da execução mostra que a ingestão começou com atraso, enquanto as durações da transformação e da publicação estão próximas do intervalo habitual. A contagem de arquivos de entrada é 1,9 vez a mediana. Essas evidências sustentam uma explicação baseada na carga maior para parte do atraso, mas o intervalo na fila continua anormal e merece uma investigação separada.

Quando as tabelas do sistema estão disponíveis, uma consolidação por tarefa pode fornecer evidências comparáveis. Confirme o esquema e as permissões no workspace antes de colocar este exemplo em operação.

```sql
SELECT workspace_id, job_id, run_id, task_key,
       SUM(period_end_time - period_start_time) AS active_seconds
FROM system.lakeflow.job_task_run_timeline
WHERE period_start_time >= current_timestamp() - INTERVAL 14 DAYS
  AND job_id = 123456789
GROUP BY workspace_id, job_id, run_id, task_key
ORDER BY run_id DESC, task_key;
```

A equipe exporta as durações das tarefas com os parâmetros das execuções e as contagens de entradas. Calcula a mediana e o p90 para as execuções incrementais diárias, exibindo o número de observações e o intervalo de tempo. Não combina esses dados com recargas retroativas manuais. Quando o volume na origem volta ao normal, a execução seguinte termina perto da referência. Assim, o registro do incidente distingue o efeito do volume do atraso na fila, medido de forma independente.

| Observação | Próxima evidência | Ainda não presuma |
|---|---|---|
| O total aumenta, os tempos das tarefas permanecem estáveis | Fila, configuração, acionamento, dependências | Regressão no Spark |
| Uma tarefa aumenta com volume estável | Perfil da consulta, logs, revisão, métricas de estágio | O job inteiro precisa de workers maiores |
| A tarefa e o volume de entrada aumentam juntos | Linhas, arquivos, bytes, janela de origem | O código ficou menos eficiente |
| Uma execução é um valor atípico lento | Mais observações comparáveis | A referência deve ser redefinida |

A referência também deve preservar o contexto operacional, como um indicador de recarga retroativa, o watermark da origem e qualquer janela de manutenção. Esses rótulos ajudam a evitar que um relatório compare um dia normal com um evento de recuperação. Se a equipe tiver poucas execuções comparáveis, mostre a lista bruta de execuções e descreva a limitação, em vez de apresentar um limite com aparência de precisão.

:::predict A duração total de um job subiu de 18 para 41 minutos em um dia em que as linhas de entrada quase dobraram. A duração das tarefas ficou perto da mediana de 14 dias, enquanto o atraso na fila aumentou de 1 para 17 minutos. A equipe deve redefinir a linha de base ou diagnosticar uma regressão do Spark?
Nenhuma dessas conclusões decorre apenas da duração total. Separe o atraso na fila do tempo ativo das tarefas e compare execuções com volume de entrada e contexto de acionamento semelhantes. As evidências apontam para maior volume e espera na fila; a duração estável das tarefas não demonstra uma regressão do Spark. Registre o número de execuções comparáveis e a janela da origem.
:::

:::warning Erros comuns
- Comparar uma recarga retroativa com uma execução incremental diária. Segmente-as por tipo de trabalho.
- Selecionar a execução anterior mais rápida. Use uma distribuição e informe o tamanho da amostra.
- Somar as durações de tarefas paralelas para estimar o tempo total de relógio. Use a duração do job para medir o tempo de ponta a ponta.
- Tratar um campo de duração inaplicável com valor zero como evidência de que nenhum trabalho foi realizado. Verifique o formato do job e o esquema.
- Chamar todo o tempo decorrido de tempo de execução. Inspecione as fases de fila e configuração.
- Ignorar o tamanho da entrada. Mantenha o volume da carga de trabalho e a janela de origem em cada comparação.
:::

:::exam-lens Foco do exame
- Compare a duração da execução atual com uma referência de execuções semelhantes.
- Distinga a duração total de relógio do job da atividade no nível da tarefa em uma execução com várias tarefas.
- Reconheça a fila, a configuração, a execução e a limpeza como possíveis fatores separados.
- Selecione dados da linha do tempo das tarefas para análises históricas com várias tarefas, quando disponíveis.
- Fundamente a identificação de uma regressão com detalhes da entrada, da revisão, da configuração e da amostra.
:::

## Resumo

- Uma referência útil é um conjunto documentado de execuções comparáveis.
- As durações do job e das tarefas respondem a perguntas operacionais diferentes.
- A análise de várias tarefas deve usar linhas do tempo no nível da tarefa.
- A espera na fila e a inicialização podem estender o tempo decorrido sem reduzir a velocidade de execução do Spark.
- Registre o tamanho da amostra, o período, o volume de entrada e a revisão.
- Use o componente que mudou para escolher a próxima ferramenta de diagnóstico.
