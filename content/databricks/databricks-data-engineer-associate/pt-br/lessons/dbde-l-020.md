---
id: dbde-l-020
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-4
lang: pt-br
title: Coordene trabalhos dependentes com sinais de tempo e de dados
summary: Escolha entre orquestração baseada em horário e inicializações orientadas por dados quando as etapas do pipeline dependem da disponibilidade
  dos dados de origem.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/triggers
  title: Automate jobs with schedules and triggers (Databricks)
  checked: '2026-12-13'
  expect:
  - On the update of source tables
  - On a time-based schedule
- url: https://docs.databricks.com/aws/en/jobs/trigger-table-update
  title: Trigger jobs when source tables are updated (Databricks)
  checked: '2026-12-13'
  expect:
  - when all tables being monitored by the trigger are updated
  - when new data is ready
- url: https://docs.databricks.com/aws/en/jobs/file-arrival-triggers
  title: Trigger jobs when new files arrive (Databricks)
  checked: '2026-12-13'
  expect:
  - useful when a scheduled job's efficiency is compromised by irregular new data arrivals
  - Wait after last change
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
Uma equipe de análise de saúde tem três fontes de dados de entrada para um painel diário de qualidade: registros de atendimentos, atribuições de profissionais e status das unidades. Cada fonte tem seu próprio cronograma de entrega, e o painel já foi atualizado algumas vezes após a chegada de apenas duas fontes. A pessoa responsável pelas operações precisa de uma estratégia de dependências que equilibre atualidade e um retrato coerente dos dados para os relatórios.
:::

## O que você precisa saber

### Coordenação baseada em horário

Um cronograma baseado em horário é útil quando a empresa define um prazo no relógio ou quando não é possível observar a disponibilidade da fonte por meio de um evento compatível. Ele pode iniciar uma reconciliação em um horário conhecido, dar suporte ao fechamento diário ou realizar uma verificação regular de dados atrasados. Seu ponto fraco é que a passagem do tempo não comprova que o trabalho upstream foi concluído com sucesso. Se os processos dos profissionais geralmente terminam às 04:00, mas às vezes atrasam, um cronograma às 04:05 pode começar usando tabelas desatualizadas. A tarefa downstream deve inspecionar os metadados de atualidade ou conclusão e decidir se deve prosseguir, aguardar ou emitir um alerta.

Os cronogramas também são úteis quando um trabalho precisa ser executado mesmo que nenhum dado tenha mudado. Por exemplo, uma auditoria diária de completude pode precisar registrar que não houve novos registros. Um acionador orientado por dados não necessariamente criaria esse evento diário de auditoria. Portanto, a decisão depende do requisito: o consumidor precisa que o trabalho seja executado em um horário regular, independentemente de mudanças, ou somente quando uma fonte tiver mudado? Em muitas operações, uma verificação agendada é uma alternativa prática, mas deve ser projetada intencionalmente e ser observável.

### Coordenação orientada por dados

Acionadores de atualização de tabelas podem iniciar um trabalho quando as tabelas monitoradas são alteradas. Eles reduzem a dependência de estimativas sobre quando os produtores terminam e podem evitar que uma tarefa downstream consulte repetidamente os dados em um cronograma curto. Se um trabalho exigir várias tabelas, uma condição para todas as tabelas pode expressar que cada tabela monitorada deve ser atualizada antes da execução downstream. Uma condição para qualquer tabela inicia o trabalho quando qualquer entrada muda. A primeira opção é adequada para lotes coordenados nos quais todas as fontes devem ser atualizadas; a segunda é apropriada para atualizações independentes, nas quais cada mudança pode ser consumida separadamente.

Nenhuma das condições garante, por si só, a consistência no nível do negócio. Uma fonte pode ser atualizada com dados parciais, ou uma tabela pode não mudar mesmo que seus dados ainda sejam válidos para o ciclo de relatórios atual. Por outro lado, um acionador para qualquer tabela pode ser executado várias vezes durante um lote. Considere usar uma tabela de controle com um identificador de lote, um sinalizador de conclusão e versões das fontes quando o fluxo de trabalho precisar de um único retrato coerente. Assim, o trabalho pode validar se as entradas esperadas pertencem ao mesmo ciclo antes de publicar a saída.

Acionadores de chegada de arquivos são adequados quando a dependência é a entrega de um arquivo, e não a gravação em uma tabela. Use-os para um caminho no qual um processo upstream coloca arquivos no armazenamento em nuvem por meio de um local externo ou volume do Unity Catalog. Se o produtor gravar um conjunto de objetos, o comportamento de aguardar após a última alteração pode ajudar a agrupar uma sequência de chegadas, mas não equivale a um marcador formal de confirmação. Um manifesto ou registro de conclusão é um sinal mais robusto quando os produtores podem fornecê-lo. O consumidor deve verificá-lo antes de carregar os dados.

### Orquestração direta e acionadores independentes

Quando um trabalho do Lakeflow é responsável por uma sequência de tarefas, as dependências entre tarefas no grafo do trabalho podem expressar diretamente a ordem. Se um trabalho upstream separado precisar terminar antes que outro trabalho comece, um acionador de conclusão de trabalho pode representar essa relação quando houver suporte. Isso evita inferir a conclusão com base em um horário ou efeito colateral. Para orquestração entre sistemas, um orquestrador externo pode ser o responsável adequado. Evite duplicar a mesma dependência em vários lugares sem uma autoridade clara, pois os operadores terão de identificar qual sistema iniciou uma execução.

Vários acionadores podem ser úteis para diferentes formas de iniciar o trabalho, como uma atualização de tabela e uma execução de recuperação agendada. Cada acionador deve ter uma finalidade nomeada e monitoramento independente. Tenha atenção à simultaneidade: se um trabalho já estiver em execução, um novo acionador poderá entrar na fila, aguardar ou ser ignorado, dependendo das configurações do trabalho. Uma condição de acionador não garante que uma nova execução simultânea começará imediatamente. Projete o fluxo de trabalho para localizar todos os lotes prontos após iniciar, e não apenas o evento específico que o despertou.

| Requisito | Melhor ponto de partida | Validação ainda necessária |
|---|---|---|
| Atualizar às 06:00 mesmo sem mudanças | Acionador agendado | Confirmar que as entradas estão completas ou informar o atraso |
| Executar após a mudança de uma tabela de origem | Atualização de tabela com condição para qualquer tabela | Decidir se execuções repetidas são aceitáveis |
| Aguardar várias tabelas em um ciclo coordenado | Atualização de tabela com condição para todas as tabelas ou lógica de prontidão | Verificar se as tabelas representam um único lote |
| Consumir arquivos de entregas irregulares | Acionador de chegada de arquivos | Validar um manifesto ou marcador de conclusão |
| Impor uma dependência direta de um trabalho upstream | Dependência entre tarefas do trabalho ou acionador de conclusão | Tratar falhas upstream e a política de novas tentativas |

## Como funciona na prática

Para o painel, suponha que os três pipelines upstream gravem dados em `care.silver.encounters`, `care.silver.providers` e `care.silver.facilities`. Se cada pipeline gravar uma vez por lote diário, configure um acionador de atualização de tabela nas três tabelas com uma condição para todas elas. Isso alinha a seleção de eventos à frequência esperada. Em seguida, faça o trabalho downstream ler uma tabela de controle de lotes e exigir o mesmo `batch_id` para as três entradas. Se um pipeline falhar, o trabalho não deve publicar resultados parciais; deve emitir um alerta e manter disponível a saída certificada anterior do painel.

Se a tabela de unidades mudar de forma independente para correções urgentes de status, uma regra simples para todas as tabelas poderá atrasar uma atualização operacional até que outra fonte diária mude. Nesse caso, separe o fluxo de trabalho do status urgente do painel diário ou use um acionador para qualquer tabela, com lógica de tarefa que identifique qual fonte mudou e qual saída pode ser atualizada com segurança. Essa é uma decisão sobre a semântica do consumidor, e não apenas uma configuração de acionador. Um painel usado nas operações de segurança atuais pode priorizar a atualidade, enquanto uma extração de conformidade mensal pode exigir um retrato alinhado e imutável.

Para um nível de serviço matinal fixo, mantenha uma reconciliação agendada para as 06:00 somente se a equipe precisar de um registro de execução mesmo quando os dados não mudarem ou se isso for um mecanismo explícito de recuperação. A tarefa pode comparar o marcador de posição do lote atual com a data esperada e, então, publicar, adiar ou emitir um alerta. Registre a ação selecionada junto com as versões das tabelas de entrada. Esse registro ajuda a explicar por que um relatório permaneceu no retrato de ontem sem depender da lembrança de um operador sobre qual acionador foi disparado.

Antes de habilitar qualquer um dos acionadores, abra as configurações de **Schedules & Triggers** do trabalho e verifique os nomes dos objetos monitorados, a condição do acionador, o intervalo mínimo e o valor de espera após a alteração. Confira a simultaneidade do trabalho e o comportamento da fila nas configurações avançadas. Em um workspace controlado, simule uma fonte atrasada e confirme que a saída não é publicada prematuramente. Revise o histórico de execuções após a simulação e registre nos logs operacionais o marcador de posição da fonte, a decisão e a versão da saída da execução.

:::predict Três fluxos de origem têm agendas de atualização separadas. O fluxo mais lento perdeu o prazo, enquanto os outros dois terminaram. O que o orquestrador deve informar?
Informe o fluxo ausente, a data do relatório e o último estado confirmado. Mantenha o relatório dependente suspenso e avise o responsável. Quando o fluxo atrasado chegar, confira as versões das três entradas.
:::

:::warning Armadilhas comuns
- Presumir que uma inicialização agendada implica a conclusão do trabalho upstream. Valide o marcador de posição da fonte ou o estado de conclusão no trabalho.
- Usar o comportamento para todas as tabelas quando uma entrada monitorada é atualizada em outra frequência. Reavalie se o produto de dados precisa de fluxos de trabalho separados.
- Usar o comportamento para qualquer tabela em um relatório que exija um retrato do mesmo ciclo. Valide identificadores de lote compartilhados ou use lógica de prontidão.
- Tratar uma tabela sem alterações como dados ausentes. Determine se a ausência de mudanças é válida para essa entrada antes de exigir um evento de atualização.
- Adicionar um cronograma de backup sem idempotência. Garanta que ambos os caminhos de acionamento possam processar o mesmo lote com segurança.
- Ignorar a simultaneidade do trabalho. Um evento pronto pode chegar enquanto uma execução está ativa, portanto, confirme o comportamento da fila e da recuperação.
:::

:::exam-lens Foco no exame
- Diferencie prazos previsíveis definidos pelo relógio da prontidão baseada em eventos.
- Escolha entre o comportamento para qualquer tabela e para todas as tabelas monitoradas conforme as dependências das fontes.
- Reconheça quando eventos de arquivos, eventos de tabelas ou a conclusão de um trabalho representam a dependência.
- Leve em conta a simultaneidade e os eventos repetidos no projeto.
- Adicione validação no nível da tarefa quando apenas o horário do evento não puder estabelecer a consistência dos dados.
:::

## Resumo

- Um cronograma acompanha o tempo, enquanto um acionador de dados acompanha uma mudança ou chegada.
- As condições para todas as tabelas e para qualquer tabela codificam contratos de dependência diferentes.
- Um acionador não certifica que as entradas pertencem a um único lote de negócio.
- Marcadores de conclusão e marcadores de posição podem fornecer evidências mais robustas de prontidão.
- Dependências diretas entre tarefas ou trabalhos são preferíveis quando expressam a relação upstream real.
