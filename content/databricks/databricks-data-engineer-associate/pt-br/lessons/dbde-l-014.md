---
id: dbde-l-014
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-5
lang: pt-br
title: Ajuste o Spark com evidências medidas
summary: Ajuste o Spark com evidências medidas.
origin: ai-draft
sources:
- url: https://docs.databricks.com/gcp/en/optimizations/aqe
  title: Adaptive query execution
  checked: '2026-12-13'
  expect:
  - Most workloads don’t need to change the defaults
  - compare the current or final plan with the initial plan
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/performance-efficiency/best-practices
  title: Performance efficiency best practices
  checked: '2026-12-13'
  expect:
  - Use adaptive query execution
  - Dynamically coalesces partitions after shuffle exchange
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
Uma equipe de análise de assinaturas observa que a consolidação noturna de clientes leva 42 minutos. Uma alteração recente no código adicionou uma junção e tornou a execução mais lenta, mas pedem ao engenheiro que ajuste as configurações do Spark antes do prazo do relatório. A resposta útil é localizar o estágio mais caro, testar uma alteração justificável e comparar a mesma carga de trabalho sob condições controladas.
:::

## O que você precisa saber

### Diagnostique antes de alterar a configuração
Uma aplicação Spark é um grafo de transformações e ações. Transformações estreitas podem ser encadeadas em um estágio. Junções, agregações e reparticionamentos muitas vezes exigem um shuffle, no qual os dados são transferidos entre executores. A interface do Spark e o perfil da consulta mostram a duração dos estágios, os bytes de entrada e de shuffle, a quantidade de tarefas, os dados gravados em disco por falta de memória e a distribuição da duração das tarefas. Comece pelo estágio mais lento e compare a duração das tarefas. Algumas tarefas muito mais lentas sugerem distorção; muitas tarefas pequenas podem indicar sobrecarga excessiva de partições; um volume elevado de shuffle e dados gravados em disco pode indicar um grande conjunto de dados intermediário ou memória insuficiente para o plano escolhido.

Não deduza a causa apenas pelo tempo total de execução. A inicialização, o enfileiramento, a listagem de arquivos, as leituras da fonte e as gravações podem predominar. Compare a mesma definição de tarefa, intervalo de entrada, configuração de computação e concorrência. Mantenha uma linha de base com a duração da execução e as métricas dos estágios. Altere uma variável por vez, repita execuções suficientes para distinguir uma melhoria estável da variação normal e registre tanto o tempo de execução quanto o tempo de computação relevante para o custo. Uma otimização que reduz o tempo de um estágio, mas aumenta o tempo total, não é uma vitória.

### Execução adaptativa de consultas
A Execução adaptativa de consultas (AQE) pode revisar partes de um plano físico usando estatísticas de execução. A Databricks documenta alterações adaptativas de junção, coalescência de partições, tratamento de distorção e propagação de relações vazias. A AQE é habilitada por padrão na configuração documentada. Ela pode reduzir o excesso de partições de shuffle depois que o tamanho dos dados é conhecido e tratar alguns casos de distorção em junções com shuffle. Inspecione o plano final para verificar se a estratégia de junção mudou ou se ele contém um leitor de shuffle com partições coalescidas. A AQE não torna eficiente toda consulta ruim, e a documentação observa que ela não reordena junções durante a execução.

`spark.sql.shuffle.partitions` controla a quantidade padrão de partições para operações de shuffle. O padrão documentado é 200, e definir como `auto` habilita o shuffle com otimização automática para as cargas de trabalho compatíveis. Evite copiar um valor de outro cluster ou conjunto de dados. Uma quantidade alta pode criar muitas tarefas pequenas; uma quantidade baixa pode gerar tarefas grandes e paralelismo insuficiente. A AQE pode coalescer partições, portanto examine o plano final e o tamanho das tarefas antes de impor uma quantidade estática. O Structured Streaming tem restrições relacionadas a checkpoints para alterar essa configuração entre reinicializações; por isso, não aplique uma receita de ajuste em lote a um fluxo com estado sem consultar a documentação relevante.

### A estrutura da consulta é importante
Aplique filtros cedo quando puderem reduzir os dados lidos ou transferidos em shuffle. Projete apenas as colunas necessárias antes de junções amplas. Confirme que as chaves de junção têm tipos compatíveis e que a junção não multiplica as linhas por causa de chaves duplicadas no lado da dimensão. Uma dica de broadcast pode evitar o shuffle de uma relação pequena, quando apropriado, mas transmitir uma relação que não seja realmente pequena pode esgotar a memória dos executores. Estatísticas e contagens reais de linhas ajudam a distinguir uma estratégia de junção inadequada de uma fonte lenta.

O particionamento é uma escolha de layout de armazenamento e também de processamento. O excesso de partições de tabela cria arquivos pequenos e sobrecarga de metadados. As orientações de desempenho da Databricks recomendam cautela ao particionar tabelas menores e sugerem considerar o volume de dados esperado por partição. Não reparticione todo DataFrame por hábito. Reparticione quando isso melhorar uma operação posterior medida ou a distribuição da saída, lembrando que o próprio reparticionamento pode acionar um shuffle.

O cache é útil quando o mesmo DataFrame caro é reutilizado. Ele consome memória e pode remover dados úteis do cache; por isso, persista dados somente depois de identificar computação repetida e remova-os do cache ao terminar. Photon e o dimensionamento da computação podem ser relevantes, mas primeiro compare os planos e as métricas dos estágios para que um cluster maior não apenas mascare um defeito na consulta. Um cluster maior pode aumentar o paralelismo sem alterar o trabalho serial, a distorção ou a movimentação excessiva de dados.

## Como funciona na prática

Capture uma execução de linha de base para o mesmo intervalo de datas e registre a duração total, as linhas de entrada, os bytes de shuffle, os dados gravados em disco e o estágio mais lento. No caso de análise, o perfil da consulta mostra que um estágio de junção responde pela maior parte do tempo decorrido e que várias tarefas processam muito mais linhas do que a mediana. Essas evidências apontam para distorção ou estrutura da junção, em vez da necessidade de aumentar todas as configurações do Spark. Verifique as chaves duplicadas na dimensão unida, filtre as colunas desnecessárias e confirme que a condição de junção é seletiva.

```python
# Inspect the planned operations before executing the action.
rollup.explain("formatted")

# Record the configuration used for a controlled comparison.
print(spark.conf.get("spark.sql.shuffle.partitions"))
print(spark.conf.get("spark.databricks.optimizer.adaptive.enabled"))
```

Execute a mesma entrada com a configuração da linha de base e, em seguida, teste uma alteração, como `spark.sql.shuffle.partitions=auto`, quando houver suporte. Compare o plano físico final e as métricas dos estágios. A documentação da AQE descreve procurar um `CustomShuffleReader` com `Coalesced` para confirmar a coalescência de partições. Um plano final com uma junção sort merge que considera a distorção pode indicar que o tratamento adaptativo de distorção foi aplicado. Preserve o plano e os identificadores das execuções no registro da alteração para que outro engenheiro possa repetir a comparação.

| Sintoma nas métricas | Possível causa a investigar | Evidências a comparar |
|---|---|---|
| Poucas tarefas muito longas | Chaves distorcidas ou entrada desigual | Duração das tarefas e tamanhos das partições |
| Muitas tarefas curtas | Partições em excesso ou arquivos minúsculos | Quantidade de tarefas, bytes por tarefa, sobrecarga do agendador |
| Shuffle e dados gravados em disco elevados | Junção ampla ou agregação | Leitura e gravação de shuffle, dados gravados em disco, plano físico |
| O tempo de execução aumenta com a leitura da fonte | Entrada excessiva ou poda ineficaz | Arquivos de entrada, bytes lidos, posicionamento dos filtros |

Não desabilite a AQE como primeira medida. Os padrões documentados habilitam vários recursos adaptativos, e a Databricks informa que a maioria das cargas de trabalho não precisa de alterações de configuração. Se uma configuração estática for justificável, registre o motivo, o escopo em que será aplicada e o valor para reversão. Execute novamente após a alteração, com carga de cluster comparável. Confirme as contagens de linhas e os checksums, além da velocidade; uma consulta mais rápida com semântica de junção alterada é uma otimização malsucedida. Quando o tipo de computação, o Photon ou o escalonamento automático forem alterados, trate cada um como um experimento separado para que os resultados possam ser atribuídos à mudança correspondente.

:::predict Uma tarefa lê muito mais registros que as demais e termina bem depois delas. Dobrar o número de executores de todo o job seria o primeiro experimento?
Compare a frequência das chaves, os bytes de shuffle e o spill da partição lenta. Teste uma alteração direcionada na distribuição usando a mesma entrada e compare tanto a tarefa mais longa quanto o tempo total.
:::

:::warning Armadilhas comuns
- **Ajustar somente com base no tempo total de execução.** Inspecione as evidências dos estágios e das tarefas para localizar o gargalo.
- **Alterar várias variáveis ao mesmo tempo.** Mantenha os experimentos atribuíveis alterando uma configuração por vez.
- **Presumir que a AQE reordena junções.** Colete estatísticas úteis e inspecione o plano escolhido quando a ordem das junções for importante.
- **Impor uma quantidade de partições de shuffle antes de verificar a AQE.** Primeiro revise o plano final e os tamanhos reais das partições.
- **Transmitir uma relação grande demais.** Verifique o tamanho e o tipo de junção antes de aplicar uma dica.
- **Considerar uma execução mais rápida bem-sucedida sem verificar os resultados.** Compare as contagens de linhas e a correção junto com o desempenho.
:::

:::exam-lens Foco do exame
- Leia as métricas dos estágios para distinguir distorção, excesso de tarefas, pressão de shuffle e volume de entrada.
- Explique o que a AQE pode adaptar durante a execução e o que exige estatísticas ou alterações na consulta.
- Escolha uma abordagem de medição controlada para uma alteração na configuração do Spark.
- Reconheça a função das partições de shuffle e da coalescência adaptativa.
- Verifique novamente a correção da saída após otimizar o tempo de execução.
:::

## Resumo

- Estabeleça uma linha de base reproduzível antes de alterar a configuração do Spark.
- Use o plano da consulta e as métricas dos estágios para localizar o gargalo.
- Trate as partições de shuffle como uma configuração da carga de trabalho e inspecione o comportamento da execução adaptativa de consultas.
- Altere um fator por vez e compare execuções equivalentes.
- Verifique a correção dos resultados e o uso de recursos após o ajuste.
