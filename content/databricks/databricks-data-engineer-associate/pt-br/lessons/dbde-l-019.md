---
id: dbde-l-019
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-jobs-3
lang: pt-br
title: Selecione um gatilho do Lakeflow Jobs para o contrato de dados
summary: Associe os gatilhos agendados, de chegada de arquivos e de atualização de tabelas à forma como um produto de dados fica pronto.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/jobs/triggers
  title: Automate jobs with schedules and triggers (Databricks)
  checked: '2026-12-13'
  expect:
  - On a time-based schedule
  - On the update of source tables
- url: https://docs.databricks.com/aws/en/jobs/trigger-table-update
  title: Trigger jobs when source tables are updated (Databricks)
  checked: '2026-12-13'
  expect:
  - when source tables are updated
  - All tables are updated
- url: https://docs.databricks.com/aws/en/jobs/file-arrival-triggers
  title: Trigger jobs when new files arrive (Databricks)
  checked: '2026-12-13'
  expect:
  - when new files arrive
  - best effort to check for new files every minute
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
Um varejista regional recebe exportações de estoque das lojas em horários irregulares. Atualmente, a equipe de análise inicia uma atualização a cada dez minutos, muitas vezes antes que a última loja tenha enviado seu arquivo. O proprietário dos dados quer que um job comece em resposta a um sinal significativo de prontidão, mantendo uma alternativa previsível para o relatório da manhã.
:::

## O que você precisa saber

### Um gatilho expressa prontidão

O Lakeflow Jobs pode iniciar o trabalho com base em um relógio, em um local de armazenamento monitorado ou em atualizações de uma ou mais tabelas do Unity Catalog. Escolha o gatilho com base no evento que torna a entrada utilizável. Um agendamento é adequado quando o contrato de negócio é baseado em horário, como um processo de fechamento diário ou um relatório que precisa ser verificado às 06:00, mesmo que nenhuma linha nova tenha chegado. Um gatilho orientado por dados é melhor quando as chegadas são irregulares e iniciar uma execução vazia desperdiça recursos computacionais ou gera ruído operacional confuso.

O gatilho inicia uma execução do job. Ele não comprova que todos os produtores upstream cumpriram seus contratos, que os registros passaram pelas verificações de qualidade ou que um consumidor downstream leu o resultado. As tarefas ainda precisam de validação e tratamento de falhas. Um job iniciado após um evento pode encontrar um arquivo malformado, um lote parcial, uma origem indisponível ou uma entrega duplicada. Trate o gatilho como um sinal para iniciar o trabalho e use a lógica da tarefa para verificar a integridade e processar a entrada com segurança.

### Gatilhos agendados, de chegada de arquivos e de atualização de tabelas

Um gatilho agendado segue um padrão de horário. Use-o para janelas de tempo, reconciliação periódica ou um nível de serviço definido em termos de horário. Ele também pode ser útil como uma alternativa intencional quando um evento de dados não é garantido. Considere o que acontece se uma execução anterior ainda estiver ativa: as configurações de simultaneidade e fila do job influenciam se uma nova execução aguarda ou é ignorada. Não confunda o agendamento com o processamento exatamente uma vez. Torne a tarefa idempotente ou rastreie os lotes processados para que uma nova tentativa não duplique os efeitos de negócio.

Um gatilho de chegada de arquivos monitora um local externo ou caminho de volume do Unity Catalog. Ele se encaixa em um contrato de entrega no qual um produtor grava arquivos em um caminho governado conhecido. O Databricks verifica a chegada da melhor forma possível, normalmente a cada minuto, sujeito ao comportamento do armazenamento em nuvem. Isso não é uma garantia de notificação em tempo real. Se um produtor gravar vários arquivos como um único lote lógico, configure uma espera após a última alteração para que o job não concorra com o produtor. Mantenha o caminho monitorado restrito o suficiente para que arquivos sem relação com o processo não iniciem o job e garanta que a identidade do job possa acessar o local governado.

Um gatilho de atualização de tabela monitora tabelas compatíveis do Unity Catalog e pode reagir a alterações como inserções, mesclagens e exclusões. Muitas vezes, é a opção mais clara quando um job consome uma tabela mantida por outro pipeline. Ao monitorar várias tabelas, especifique se a atualização de qualquer tabela é suficiente ou se todas as tabelas monitoradas precisam ser atualizadas antes de uma execução. Essa distinção representa um contrato de dados: qualquer tabela significa que entradas independentes podem ser processadas à medida que chegam, enquanto todas significa que o consumidor espera um conjunto coordenado. Um gatilho não infere que um conjunto de tabelas pertence ao mesmo lote de negócio.

### Controles de tempo e comportamento das execuções

Os controles do gatilho podem moderar a frequência com que um job é iniciado. Um intervalo mínimo entre gatilhos estabelece um tempo mínimo entre execuções, enquanto uma espera após a última alteração pode permitir que um fluxo de gravações termine. Esses controles trocam atualização dos dados por menos execuções mais completas. Eles não substituem um limite de transação nem um marcador de conclusão do produtor. Se vários arquivos chegarem enquanto uma execução estiver ativa, revise o comportamento de simultaneidade e enfileiramento do job e garanta que a próxima execução possa encontrar todas as entradas ainda não processadas, em vez de presumir que um evento equivale a um arquivo.

Nos gatilhos de atualização de tabela, uma tabela pode ser alterada por diferentes gravadores e em horários distintos. Monitorar várias tabelas com uma condição para todas pode atrasar o processamento indefinidamente se uma delas ficar sem alterações. Monitorar com uma condição para qualquer tabela pode iniciar o processamento cedo enquanto outra entrada necessária ainda está desatualizada. Use uma tabela de prontidão, um marcador de conclusão ou uma condição SQL explícita quando o processo de negócio precisar de uma definição mais rigorosa de pronto. Documente o atraso esperado, a política para dados atrasados e se é possível reprocessar um período.

| Gatilho | Sinal de início | Útil quando | Questão operacional |
|---|---|---|---|
| Agendado | Um padrão de horário configurado | Uma janela fixa de relatório ou reconciliação é importante | E se os dados upstream atrasarem? |
| Chegada de arquivos | Arquivos aparecem em um caminho governado monitorado | Os produtores entregam arquivos de forma irregular | Como identificar um lote completo com vários arquivos? |
| Atualização de tabela | Uma tabela monitorada é alterada | Um job downstream deve acompanhar gravações na tabela | Qualquer entrada deve ser alterada ou todas as entradas precisam ser alteradas? |

## Como funciona na prática

Imagine que os feeds das lojas de um varejista cheguem em `/Volumes/retail/landing/inventory/`. Um job de validação deve ser executado quando uma entrega aparecer, aguardar brevemente para que um conjunto de arquivos termine de chegar e, em seguida, inspecionar um manifesto e registrar o ID do lote. No workspace, abra **Jobs & Pipelines**, selecione o job e adicione um gatilho **File arrival**. Defina o local de armazenamento como o caminho do volume governado, configure uma espera após a última alteração que reflita o comportamento de entrega do produtor, teste a conexão e salve. Na tarefa, rejeite a ausência de um manifesto e processe apenas os IDs de lote que não constem no registro de conclusão. Isso torna seguras as ativações duplicadas.

Para uma atualização downstream de dados gold, imagine que `retail.silver.inventory` e `retail.silver.store_status` sejam atualizadas por pipelines separados. Adicione um gatilho **Table update** e liste as duas tabelas. Escolha **All tables are updated** somente se cada novo ciclo deva atualizar as duas entradas. Se o status das lojas mudar de forma independente ao longo do dia e isso, por si só, deva causar uma atualização, **Any table is updated** pode ser mais adequado. Em ambos os casos, verifique a atualização dos dados na tarefa antes de publicar um snapshot. Um evento registra que algo mudou, não que todos os valores estejam suficientemente atualizados para o relatório.

Uma reconciliação agendada para 05:30 pode permanecer como uma rede de segurança intencional, mas deve ser projetada para funcionar mesmo sem dados novos. Se houver suporte a vários gatilhos na configuração do job em uso, deixe explícita a alternativa e monitore qual gatilho causou cada execução. Evite um agendamento frequente como solução para uma prontidão indefinida da origem. Isso cria inícios repetidos sem trabalho e oculta o atraso real na chegada. Nas três abordagens, atribua uma entidade de serviço ou proprietário do job com apenas as permissões necessárias para ler os dados monitorados e gravar no destino.

:::predict A chegada de um arquivo inicia o job de inventário antes que o último depósito tenha enviado os dados. O que o acionador e o fluxo de trabalho devem fazer?
Use a chegada para iniciar uma verificação de prontidão. Reconcilie os identificadores dos depósitos com o manifesto antes de processar o lote completo. Notificações repetidas devem ser associadas à mesma janela de entrega.
:::

:::warning Armadilhas comuns
- Escolher um agendamento para chegadas muito irregulares e iniciar repetidamente tarefas vazias. Use um evento de chegada ou de tabela quando o evento da entrada for o verdadeiro sinal de prontidão.
- Presumir que o gatilho de chegada de arquivos é acionado no instante em que um objeto na nuvem é gravado. Considere seu comportamento de sondagem como eventual e projete o processo para lidar com um atraso razoável.
- Monitorar uma raiz de armazenamento ampla que inclua arquivos temporários ou sem relação com o processo. Restrinja o caminho ao contrato do produtor e valide o manifesto.
- Selecionar que todas as tabelas sejam atualizadas quando uma delas muda raramente. Primeiro, confirme a frequência de cada entrada monitorada.
- Selecionar que qualquer tabela seja atualizada quando o consumidor precisa de um par consistente. Use uma condição de prontidão coordenada ou valide as versões das entradas.
- Tratar um gatilho como proteção contra duplicatas. Registre os identificadores de lote ou versão processados e torne os efeitos das tarefas repetíveis.
:::

:::exam-lens Foco do exame
- Associe requisitos baseados em horário a um agendamento e entregas irregulares da origem a um gatilho de evento.
- Diferencie a chegada de arquivos a um local do Unity Catalog das atualizações em tabelas governadas.
- Interprete as condições para qualquer tabela e todas as tabelas conforme o contrato de dados.
- Reconheça que o atraso do gatilho e a simultaneidade do job afetam o horário de início observado.
- Separe o sinal do gatilho das verificações de qualidade e integridade feitas no nível da tarefa.
:::

## Resumo

- Agendamentos expressam um contrato de horário; gatilhos de arquivos e tabelas expressam eventos de dados.
- Gatilhos de chegada de arquivos monitoram um local governado e não garantem início instantâneo.
- Gatilhos de atualização de tabela podem monitorar uma ou mais tabelas compatíveis.
- As condições para qualquer tabela e todas as tabelas codificam suposições distintas de prontidão.
- Use validação nas tarefas e processamento idempotente para lidar com eventos incompletos ou repetidos.
