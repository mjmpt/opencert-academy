---
id: dbde-l-027
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-3
lang: pt-br
title: Diagnosticar skew, shuffle e spill pelas métricas do estágio
summary: Leia as métricas de tarefas e estágios para distinguir skew, movimentação de dados, spill e baixo paralelismo.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/optimizations/spark-ui-guide/long-spark-stage
  title: Diagnosing a long job in Spark
  checked: '2026-12-13'
  expect:
  - Shuffle Read
  - number of tasks
- url: https://docs.databricks.com/aws/en/optimizations/spark-ui-guide/long-spark-stage-page
  title: Skew and spill
  checked: '2026-12-13'
  expect:
  - Summary Metrics
  - Peak Execution Memory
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
A duração de um job de análise de assinaturas dobrou após a migração de clientes. O estágio mais longo do Spark informa que um pequeno número de tarefas leva muito mais tempo que as demais, há uma leitura substancial de shuffle e spill em disco diferente de zero. A equipe de dados precisa distinguir skew de uma pressão ampla sobre os recursos antes de alterar o join ou aumentar o cluster.
:::

## O que você precisa saber

### Comece pelo estágio mais lento

A interface do Spark exibe jobs, estágios e o comportamento no nível das tarefas. Comece pela linha do tempo do job, identifique o job que domina o tempo de execução e abra seu estágio mais longo. Revise a entrada, a saída, a leitura de shuffle, a gravação de shuffle e a contagem de tarefas. Esses valores delimitam a investigação. Um estágio longo com uma tarefa tem pouco paralelismo. Shuffle alto aponta para movimentação de dados, como joins ou agregações. Uma entrada ou saída grande pode indicar pressão de I/O. A duração de um estágio, por si só, não identifica qual padrão se aplica.

A contagem de tarefas é importante porque o Spark distribui o trabalho do estágio entre elas. Se um estágio tiver apenas uma tarefa, os outros núcleos não poderão dividir o trabalho desse estágio. Se houver muitas tarefas, mas algumas levarem muito mais tempo, compare as métricas de duração das tarefas. Uma mediana ou um percentil 75 próximo do mínimo, junto com um máximo muito maior, sugere uma cauda desigual. Examine a distribuição e os tamanhos dos dados em vez de se basear no tempo de execução de uma única tarefa.

### Reconheça skew e spill

O skew ocorre quando um pequeno número de partições contém muito mais trabalho que as outras. Em Summary Metrics do estágio, compare a duração máxima das tarefas com o percentil 75. A documentação do Databricks diz que um máximo pelo menos 50% maior que o percentil 75 pode indicar skew. Isso é uma pista para investigação, não uma prova por si só. Algumas chaves dominantes, tamanhos desiguais de arquivos ou uma escolha de particionamento podem criar esse padrão. Quando aplicável, o Adaptive Query Execution pode dividir partições com skew em determinados shuffle joins, conforme seus limites de tamanho e o comportamento do join. Confirme o plano físico e os detalhes da consulta antes de alterar os limites. Fazer salting das chaves ou pré-agregar pode ser adequado quando a distribuição das chaves é conhecida.

O spill ocorre quando a memória de execução é insuficiente para trabalhos como shuffles, joins, ordenações ou agregações, então o Spark grava dados intermediários em disco. As métricas de spill e o pico de memória de execução ajudam a determinar se ele está ocorrendo. O spill pode deixar um estágio mais lento, mas não prova que simplesmente adicionar memória seja a melhor correção. A consulta pode processar linhas ou colunas desnecessárias, usar poucas partições de shuffle ou gerar grandes volumes de dados intermediários. Reduza a quantidade de dados quando possível e considere o particionamento automático de shuffle quando houver suporte.

### Interprete shuffle como movimentação de dados

O shuffle transfere dados entre executores para que as linhas possam ser reagrupadas em operações como joins e agregações. Uma medição alta de leitura ou gravação de shuffle indica movimentação substancial, mas não necessariamente um problema. Compare esses valores com os da execução anterior e com o tamanho da entrada. Um novo cliente pode alterar a distribuição das chaves ou o volume. Um join também pode gerar shuffle porque o particionamento exige que as chaves correspondentes sejam reunidas entre os workers. Examine o plano da consulta, o tipo de join e os limites entre estágios para entender por que essa troca ocorre.

Se o shuffle for excessivo, filtre os dados antes, projete apenas as colunas necessárias, agregue antes de fazer o join quando isso for semanticamente válido ou ajuste o dimensionamento das partições. O Databricks recomenda definir `spark.sql.shuffle.partitions=auto` para que o Spark possa escolher a contagem de partições com base no plano da consulta e no tamanho da entrada. Alterações de configuração devem ser avaliadas com medições repetíveis. Uma contagem menor de tarefas pode aumentar a pressão de memória por tarefa, enquanto muitas partições pequenas podem adicionar sobrecarga de agendamento.

### Teste uma hipótese por vez

Faça uma comparação controlada. Mantenha fixa a janela de origem e a revisão do código enquanto altera um único parâmetro relevante, ou compare as execuções antes e depois usando o mesmo snapshot de entrada. Registre a duração do estágio, a distribuição das tarefas, os bytes de shuffle, o spill e a correção da saída. Se o sinal for skew, teste a distribuição das chaves e o comportamento do AQE. Se o spill predominar, reduza os dados intermediários ou teste uma configuração adequada de memória por núcleo. Se o shuffle predominar de maneira uniforme entre as tarefas, examine o plano e a estratégia de particionamento. Preserve as verificações de correção, pois um atalho de desempenho que altera a semântica do join não é uma otimização.

Evite ajustar todo o cluster antes de localizar o gargalo. Mais workers podem ajudar uma carga amplamente paralela, mas talvez não corrijam uma única partição superdimensionada. Mais memória pode ajudar com spill, mas não com uma chave com skew que concentra o trabalho em uma única tarefa. Cada intervenção deve corresponder às métricas observadas e ser medida novamente.

## Como funciona na prática

A equipe abre a interface do Spark do cluster, seleciona Jobs e encontra o job mais longo. Seu estágio mais longo tem 480 tarefas. A maioria termina em cerca de 40 segundos, enquanto o máximo é 112 segundos. O percentil 75 é de 43 segundos, tornando a cauda significativamente maior. A leitura de shuffle é de 1,8 TB e o estágio informa spill. A equipe verifica a distribuição da chave do join e descobre que um pequeno número de contas empresariais migradas concentra uma parcela desproporcional dos eventos.

A equipe confirma que a operação é um shuffle join e examina o plano da consulta. Testa o comportamento atual do AQE com uma entrada representativa e reproduzível e, em seguida, compara as métricas do estágio e as contagens de linhas. Se as chaves pesadas continuarem causando problemas, a equipe avalia uma estratégia documentada de tratamento de skew, como salting, com uma agregação em duas etapas que preserve o resultado desejado. Também reduz as colunas não utilizadas antes do join. Evita aplicar um aumento geral do cluster porque as evidências indicam uma cauda longa concentrada em poucas partições.

| Padrão da métrica | Direção provável | Confirme com |
|---|---|---|
| Tarefa máxima muito acima do percentil 75 | Possível skew | Distribuição das chaves e tamanhos das partições |
| Spill diferente de zero com grande volume de trabalho intermediário | Pressão de memória durante a execução | Estatísticas de spill, pico de memória, plano da consulta |
| Shuffle alto em muitas tarefas | A troca de dados predomina | Plano de join ou agregação e bytes de shuffle |
| Uma tarefa em um estágio longo | Paralelismo limitado | Contagem de tarefas do estágio e particionamento upstream |
| Entrada grande com tarefas equilibradas | Vazão de leitura ou crescimento esperado do volume | Bytes de entrada, arquivos, filtragem e I/O |

:::predict A interface Spark mostra 480 tarefas no estágio mais longo: a maioria termina em cerca de 40 segundos, o máximo é 112 segundos, p75 é 43 segundos, a leitura de shuffle é 1.8 TB e há gravação temporária em disco (spill). Algumas contas empresariais migradas concentram a maior parte dos eventos. Que hipótese deve ser testada antes de aumentar todo o cluster?
Teste a assimetria das chaves na junção com shuffle. Inspecione a distribuição das chaves e o tamanho das partições, depois compare uma execução representativa com o comportamento atual de AQE e as verificações de correção. A cauda longa e a concentração de chaves indicam partições desiguais; aumentar todos os nós de trabalho pode não ajudar uma única partição enorme. Meça os estágios e a contagem de linhas antes de escolher uma correção documentada para a assimetria.
:::

:::warning Armadilhas comuns
- Tratar um estágio longo como evidência suficiente de skew. Compare a distribuição da duração das tarefas.
- Interpretar spill diferente de zero como uma instrução automática para adicionar workers. Examine a memória e os dados intermediários.
- Alterar as partições de shuffle sem uma execução medida antes e depois. Registre a contagem de tarefas, os bytes e a duração.
- Presumir que o AQE corrige todos os joins com skew. Verifique o tipo de join, o plano e os limites de skew.
- Ignorar mudanças na entrada. Compare linhas, arquivos e distribuição das chaves com a linha de base.
- Otimizar o tempo de execução sem validar as contagens de linhas e a semântica do join. Mantenha as verificações de correção no experimento.
:::

:::exam-lens Foco no exame
- Localize o job e o estágio mais longos na interface do Spark.
- Interprete a contagem de tarefas, os percentis de duração das tarefas, as métricas de entrada, saída e shuffle.
- Reconheça skew por uma cauda pequena de tarefas e spill pelas métricas de disco.
- Associe ações de diagnóstico a skew, pressão de memória, shuffle ou paralelismo limitado.
- Altere um fator e meça novamente o desempenho e a correção da saída.
:::

## Resumo

- A duração do estágio precisa do contexto das tarefas e de I/O para apontar uma causa.
- Uma tarefa máxima longa em relação ao percentil 75 pode indicar skew.
- Spill registra dados intermediários gravados em disco sob pressão de memória.
- As métricas de shuffle descrevem a movimentação de dados, geralmente para joins e agregações.
- Selecione uma intervenção que corresponda ao padrão medido.
- Repita a execução com dados comparáveis e verifique o resultado.
