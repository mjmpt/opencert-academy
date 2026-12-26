---
id: dbde-l-026
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-2
lang: pt-br
title: Encontrar bloqueios e falhas nas execuções do Lakeflow Jobs
summary: Use o status do job, os grafos de tarefas, as linhas do tempo e o histórico de execuções para rastrear problemas de execução.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/monitor
  title: Monitor Lakeflow Jobs
  checked: '2026-12-13'
  expect:
  - browse a history of runs for each job, and inspect the details of individual job runs
- url: https://docs.databricks.com/aws/en/jobs/repair-job-failures
  title: Troubleshoot and repair job failures
  checked: '2026-12-13'
  expect:
  - failed task
  - matrix view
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
O job de fechamento dos dias úteis de uma equipe financeira informa “Concluído com falhas”, mas a extração do livro-razão está ausente. A execução contém várias tarefas de validação paralelas e uma tarefa final de publicação. Um alerta inclui apenas o nome do job, portanto a pessoa responsável precisa encontrar a tarefa com falha, determinar o que foi bloqueado e decidir se é seguro fazer uma correção.
:::

## O que você precisa saber

### Leia separadamente o resultado do job e o resultado das tarefas

A execução de um job é um resultado de orquestração sobre um grafo de tarefas. O Databricks determina o sucesso geral com base nas tarefas folha, que são as tarefas sem dependências posteriores. Portanto, um job pode exibir “Concluído com falhas” quando alguma tarefa intermediária falhou, mas todas as tarefas folha foram concluídas com sucesso. Uma tarefa com falha também pode fazer com que tarefas dependentes sejam ignoradas. O rótulo no nível do job é um resumo útil, mas não informa qual produto de dados foi produzido nem qual tarefa falhou.

Abra os detalhes da execução e inspecione o grafo ou a matriz. A visualização Graph mostra as dependências e permite selecionar uma tarefa para ver seu status, duração, origem, cluster, métricas e logs. A visualização Timeline mostra a ordem e a sobreposição das tarefas, o que ajuda a encontrar bloqueios e ramificações de longa duração. A visualização List permite filtrar e ordenar por status ou duração. Essas visualizações servem a diferentes investigações. Use o grafo para entender a estrutura de dependências, a linha do tempo para ver o fluxo decorrido e os detalhes da tarefa para consultar a saída de erro.

Os status são importantes. Uma tarefa posterior ignorada porque uma predecessora falhou não é o mesmo que uma tarefa executada que retornou um erro. Um job cancelado ou que excedeu o tempo limite também é diferente de uma tarefa com falha. Confira os detalhes de encerramento, o código de erro e os parâmetros da execução. Ao investigar uma falha parcial, comece pela primeira tarefa com falha na ordem das dependências e, em seguida, inspecione as tarefas posteriores e os resultados das tarefas folha. A ausência de uma saída posterior pode ser uma consequência, e não a falha original.

### Use o histórico de tarefas para encontrar padrões

Uma única tentativa com falha pode refletir uma indisponibilidade temporária da origem, um parâmetro inválido, uma alteração de permissões ou um defeito no código. O histórico de execuções da tarefa permite comparar tentativas bem-sucedidas e malsucedidas. Confira se a tarefa falhou repetidamente, se a mesma dependência anterior atrasou e se a falha começou após uma revisão. O histórico de execuções fornece contexto, mas não substitui a leitura do erro e a verificação dos dados afetados.

A interface Runs mantém o histórico recente por um período limitado. Portanto, exporte os registros ou logs quando a equipe precisar de um histórico operacional mais longo. Para análises de falhas de longo prazo, as tabelas do sistema podem ajudar a identificar tendências por job, tarefa e condição de encerramento. Verifique se a identidade usada nos relatórios tem as permissões necessárias e se os campos da tabela correspondem ao tipo de carga de trabalho. Nunca deduza a causa raiz apenas com base em um gráfico de taxa de falhas.

### Faça correções somente depois de entender os efeitos

O Lakeflow Jobs oferece fluxos de trabalho de reparo para execuções com falha. Antes de reparar, identifique quais tarefas serão executadas novamente, se as saídas anteriores são duráveis e se as gravações são idempotentes. Uma tarefa que acrescenta dados sem deduplicação pode criar linhas duplicadas se for repetida. Uma tarefa posterior de publicação pode ser executada novamente com segurança se sobrescrever uma partição ou usar um merge com segurança transacional, mas esse comportamento deve ser confirmado na implementação. Uma operação de reparo não substitui a validação da correção da saída.

Quando uma tarefa com falha depende de um sistema externo, verifique se a origem está disponível e se a entrada está estável. Se o problema subjacente for um parâmetro incorreto ou uma permissão revogada, um reparo com as mesmas configurações provavelmente falhará novamente. Corrija a causa pelo processo normal de alteração e, em seguida, repare ou execute novamente de acordo com a semântica de dados do job. Preserve o ID da execução original e o da tentativa reparada no registro do incidente.

### Entenda o que significa “bloqueado”

Uma tarefa pode aguardar porque uma dependência ainda não foi concluída, porque o recurso de computação não está pronto ou porque ela ainda não foi agendada. A linha do tempo e os detalhes da tarefa ajudam a distinguir essas condições. Um intervalo longo e vazio entre uma predecessora e uma tarefa pode indicar um atraso de dependência ou agendamento. Uma tarefa que começa rapidamente e depois é executada lentamente aponta para outra causa. Compare o horário de início, a duração, o estado e os detalhes do cluster da tarefa afetada com os de execuções anteriores bem-sucedidas. Não confunda um intervalo ocioso com um estágio lento do Spark.

## Como funciona na prática

A pessoa responsável abre Jobs & Pipelines, seleciona o job de fechamento financeiro e abre a execução com falha na aba Runs. Na visualização Graph, duas ramificações de validação foram concluídas, uma tarefa de reconciliação falhou e o nó final de publicação foi ignorado. O log da tarefa com falha mostra um erro de acesso à tabela de origem governada. O histórico de execuções da tarefa mostra que a execução do dia anterior usou o mesmo código e foi bem-sucedida, enquanto a execução de hoje usa uma identidade de execução alterada.

A pessoa responsável verifica a alteração de identidade no registro de auditoria aprovado e confirma que a entidade principal não tem o privilégio necessário para a tabela. A equipe restaura a identidade pretendida do job por meio de sua configuração revisada. Antes do reparo, confirma que a tarefa de reconciliação grava dados com um merge baseado no ID da transação de origem, portanto repeti-la não duplicará as linhas de destino. A equipe repara a parte com falha, inspeciona os resultados das tarefas e a contagem de saídas e, em seguida, confirma que a tarefa folha de publicação foi concluída com sucesso. A nota do incidente registra tanto a falha inicial quanto a execução reparada, sem substituir o diagnóstico original.

| Sinal | Interpretação a verificar | Próxima visualização útil |
|---|---|---|
| Tarefa com falha, tarefas posteriores ignoradas | Pode haver uma consequência da dependência | Grafo e logs da primeira tarefa com falha |
| “Concluído com falhas” | Algumas tarefas falharam, mas as tarefas folha foram concluídas com sucesso | Grafo e validação das saídas necessárias |
| Longa espera antes de a tarefa começar | Atraso de dependência, fila ou agendamento | Linha do tempo e detalhes de início da tarefa |
| A tarefa começa e depois demora muito | Problema de desempenho da carga de trabalho ou do recurso de computação | Detalhes da tarefa e Spark UI |
| Falha repetida após o reparo | A causa pode persistir ou as entradas podem estar instáveis | Detalhes do erro, parâmetros e histórico da tarefa |

Registre o acionador e os parâmetros da execução junto com o erro da tarefa. O mesmo código pode se comportar de maneira diferente quando a data de origem, a identidade ou um parâmetro de ramificação opcional muda.

:::predict Na execução de fechamento financeiro, dois ramos de validação tiveram sucesso, a reconciliação falhou com erro de acesso à tabela de origem e a publicação foi ignorada. A execução anterior usou o mesmo código, mas outra identidade de execução. O que o responsável deve verificar antes de reparar ou repetir o job?
Confira a alteração de identidade no registro de auditoria aprovado e inspecione as permissões dessa identidade na tabela de origem. Restaure a identidade prevista por meio da configuração revisada, confirme a semântica de gravação da reconciliação e se a repetição é segura. Preserve o ID da execução que falhou, repare apenas a parte afetada e confirme a tarefa de publicação e sua saída antes de informar a recuperação.
:::

```oca-lab
{
  "id": "dbde-026-failed-task-branch",
  "type": "branch",
  "title": "Repare a tarefa de fechamento financeiro que falhou",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "A reconciliação falhou com erro de acesso à tabela de origem; as validações passaram e a publicação foi ignorada. A identidade de execução mudou desde ontem. O que o responsável deve inspecionar primeiro?",
      "choices": [
        {
          "label": "Verifique a alteração de identidade no registro de auditoria e confira a permissão necessária dessa identidade na tabela.",
          "verdict": "best",
          "outcome": "O diagnóstico se concentra na operação que falhou e na identidade alterada",
          "explain": "O erro de acesso à origem e a mudança da identidade de execução sustentam uma hipótese específica. Confirme ambos com evidências aprovadas de auditoria e permissões.",
          "next": "repair"
        },
        {
          "label": "Aumente o tamanho do cluster e repita o job inteiro para limpar o estado de falha.",
          "verdict": "avoid",
          "outcome": "A negação de acesso continua sem explicação",
          "explain": "A primeira operação com falha apresentou um erro de autorização, não uma evidência de computação insuficiente. Redimensionar e repetir todas as tarefas pode aumentar o risco sem restaurar a permissão ausente."
        }
      ]
    },
    "repair": {
      "prompt": "A identidade prevista foi restaurada. A reconciliação usa uma mesclagem pela ID da transação de origem. Como a recuperação deve ser verificada?",
      "choices": [
        {
          "label": "Repare a parte que falhou, inspecione os resultados das tarefas e a contagem de saída, e confirme que a tarefa final de publicação terminou com sucesso.",
          "verdict": "best",
          "outcome": "A evidência de recuperação cobre o fluxo de dados reparado",
          "explain": "A chave de mesclagem só permite uma repetição segura depois que sua semântica é confirmada. Preserve o ID da execução original e verifique a publicação seguinte, em vez de inferir sucesso a partir do comando de reparo."
        },
        {
          "label": "Sobrescreva os detalhes originais do incidente com o status da nova execução bem-sucedida.",
          "verdict": "avoid",
          "outcome": "O registro da falha inicial e da recuperação se perde",
          "explain": "O registro do incidente deve preservar a execução que falhou e a tentativa de reparo para que os operadores possam revisar a causa e o resultado."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Tratar o status do job como prova de que todas as tarefas foram concluídas com sucesso. Inspecione os estados das tarefas e as saídas necessárias.
- Começar o diagnóstico pela última tarefa ignorada. Encontre a falha mais antiga na ordem das dependências.
- Reparar sem verificar a idempotência das gravações. Confirme primeiro o comportamento de duplicação e sobrescrita.
- Repetir uma execução com falha mantendo as mesmas permissões ou parâmetros. Corrija a condição subjacente.
- Confundir uma tarefa em espera com uma tarefa de execução lenta. Compare o horário de início e a duração da execução.
- Perder o contexto da execução original. Preserve os IDs de execução, logs, parâmetros e histórico de reparos.
:::

:::exam-lens Foco do exame
- Localize tarefas com falha e ignoradas no grafo do job e nos detalhes da execução.
- Explique que o resultado geral do job depende dos resultados das tarefas folha.
- Use o histórico de tarefas, logs, parâmetros e dependências para encontrar a primeira falha.
- Diferencie um bloqueio ou atraso na inicialização de uma tarefa com longo tempo de execução.
- Considere a semântica de gravação antes de reparar ou executar novamente um job.
:::

## Resumo

- O resultado no nível do job resume um grafo de tarefas, não o estado de cada tarefa.
- As visualizações Graph, Timeline e List revelam diferentes detalhes da execução.
- Comece pela primeira tarefa com falha e acompanhe as tarefas dependentes.
- Repare somente depois de corrigir a causa e verificar a segurança dos dados.
- Preserve a execução original e o contexto do reparo para fins de auditoria.
- Valide as saídas necessárias independentemente do rótulo do job.
