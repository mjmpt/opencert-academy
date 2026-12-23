---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: pt-br
title: "Bancos de dados com custo otimizado: modos de capacidade, opções serverless e compromissos"
summary: "Meça a utilização do banco e a latência do aplicativo antes de comparar capacidade On-Demand, pausa serverless, cache e compromissos de preço."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três bancos são pagos, mas só um fica ocupado de forma consistente
Uma empresa de software executa um banco RDS PostgreSQL de produção, uma tabela de sessões do DynamoDB e um cluster Aurora de desenvolvimento. A CPU de produção parece ociosa na média mensal, enquanto relatórios do financeiro geram picos no fechamento do mês. A tabela de sessões tem um pico em dias úteis e um longo período de pouco uso. Desenvolvedores usam o Aurora algumas horas por dia. O chamado exige reduzir o custo sem aumentar os timeouts dos clientes nem perder a capacidade de fazer o fechamento mensal.
:::

## Compare os fatores de custo de cada carga de trabalho

Observe computação, solicitações, armazenamento, I/O, movimentação de dados e backups retidos. Inclua o custo esperado de uma réplica extra ou de um cache antes de atribuir a ele a economia de um primary menor. Mantenha uma reserva para relatórios e failover sob carga ativa representativa. Por exemplo, um banco com CPU média de 20% ainda pode ter o tamanho correto se passar perto da saturação durante o intervalo crítico do relatório ou se o verdadeiro gargalo for pressão de memória. Use CloudWatch Database Insights e métricas do aplicativo para identificar o trabalho feito durante o pico. Compare uma consulta indexada ou a transferência do relatório antes de se comprometer com um primary maior.

| Comportamento da carga | Candidato | O que comparar |
|---|---|---|
| Carga transacional com uso de recursos previsível e sustentado | RDS ou Aurora provisionado com right-sizing e opções de preço elegíveis | CPU, waits, I/O de armazenamento e utilização depois do pico do relatório |
| Leituras e gravações incertas ou intermitentes em uma tabela DynamoDB | Capacidade On-Demand | Custo da mistura real de solicitações, pico anterior e throttling medido |
| Linha de base DynamoDB previsível com picos diários | Capacidade provisionada com Auto Scaling ou programação adequada | Unidades provisionadas e usadas, e capacidade nos primeiros minutos do pico |
| Cluster de desenvolvimento ocioso por horas | Pausa e retomada compatíveis do Aurora Serverless v2 | Capacidade real, intervalo ocioso e latência de reconexão |
| Leituras repetidas e tolerantes a dados desatualizados em um primary ocupado | Teste medido de cache | Custo adicional do cache, latência, hit rate e efeito de cold starts |

Alguns relatórios podem ser executados em uma réplica se o relatório e seu limite temporal tolerarem atualizações assíncronas. Outros podem ser transferidos para um caminho analítico separado, como um data warehouse ou uma exportação S3 curada. No ensaio de fechamento mensal, verifique os mesmos totais de relatório e o tempo de resposta do aplicativo. Uma réplica adiciona computação e possivelmente outras cobranças. Compare o gasto combinado com a configuração anterior. Para um cluster Aurora, compare as cobranças de I/O do Aurora Standard com o custo total de instâncias e armazenamento do Aurora I/O-Optimized para a mesma carga de trabalho.

## Dimensione a capacidade de sessões a partir do histórico de solicitações

O modo On-Demand do DynamoDB cobra unidades de solicitação de leitura e gravação. Use elegibilidade e preços atuais para a classe real da tabela, tamanhos de item e presença regional. O aplicativo pode consumir quantidades diferentes de unidades de solicitação na mesma taxa de eventos se os itens de sessão crescerem ou se um índice adicionar gravações. O modo provisionado cobra a capacidade de throughput configurada. O Auto Scaling pode seguir uma utilização-alvo, mas não conhece instantaneamente um burst que começa toda hora em dias úteis. Use o histórico de tráfego para projetar a janela de capacidade desejada e compare-a com throttling e latência reais. O modo On-Demand se ajusta ao tráfego, mas ainda tem comportamento de escala e limites do serviço.

Ative Time To Live (TTL) do DynamoDB para sessões que podem expirar. Armazene a expiração como Number do DynamoDB contendo segundos Unix epoch. Expiração e exclusão física são eventos separados. O aplicativo precisa aplicar a expiração da sessão durante a leitura, pois a exclusão por TTL pode ocorrer em alguns dias. Mantenha uma estimativa do armazenamento retido até a limpeza. Se a tabela replicar para outras Regiões, confira o suporte a TTL e as cobranças do modo de global table e das exclusões replicadas escolhidos.

## Inspecione a configuração de pausa do cluster de desenvolvimento

A AWS documenta [escala do Aurora para zero ACUs](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html) em configurações de engine compatíveis. Em clusters elegíveis, defina o mínimo como zero quando a carga aceitar o tempo de retomada. Uma capacidade mínima de 0,5 ACU mantém um valor mínimo diferente de zero. Algumas conexões ou configurações impedem a pausa automática. Entre elas, está um RDS Proxy associado que mantém conexões abertas. Confira as configurações reais do cluster e a atividade observada em vez de presumir que o uso de desenvolvimento significa que a computação será pausada.

A referência da [AWS CLI describe-db-clusters](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html) documenta esses valores em `ServerlessV2ScalingConfiguration`. Esta versão somente leitura pressupõe um cluster de treinamento já existente. Substitua o nome ilustrativo do cluster e a Região pelos valores do seu sandbox.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

Com um mínimo zero compatível e um intervalo ocioso configurado, teste quando a instância realmente pausa. Confira as métricas de capacidade do cluster e do Database Insights e registre o tempo entre a primeira conexão e uma consulta bem-sucedida depois da retomada. Mantenha no comparativo os custos de armazenamento, backups e outros itens contínuos. Se um probe reconectar a cada minuto, ele pode alterar o comportamento de um banco de desenvolvimento que, de outra forma, ficaria ocioso. Teste com o padrão de conexão equivalente ao de produção antes de decidir quanto a mudança economiza em computação ociosa.

## Revise os compromissos depois que a carga estabilizar

Reserved DB Instances oferecem um desconto de cobrança para uso RDS elegível e correspondente, conforme seus termos. A AWS também oferece Database Savings Plans para uso qualificado nos serviços de banco de dados listados e gerações atuais de instâncias. Compare a cobertura de tarifas do plano e o uso elegível com as mudanças planejadas pela organização. Um compromisso não elimina outras partes da fatura do banco. Valide a elegibilidade do uso atual e evite incluir armazenamento de objetos, snapshots ou transferência de dados na linha de base comprometida. Mantenha a previsão e as hipóteses junto do registro de aprovação.

Depois do piloto, revise o tempo de resposta da consulta de fechamento mensal, a latência do usuário final, o consumo do DynamoDB e a capacidade do ambiente de desenvolvimento. Compare custos para cargas e períodos de retenção equivalentes. Uma carga pode ficar mais barata em um item enquanto custa mais por transferir processamento a outro serviço. Inclua o cache, a transferência de dados, as varreduras analíticas e os snapshots retidos antes de marcar a economia. Confirme que o plano preserva a capacidade de recuperação a partir dos backups mantidos.

:::exam-lens Reduza o gasto identificando o recurso sem uso
Escolha o modo de capacidade do DynamoDB a partir da demanda de solicitações medida. Use escala e pausa do Aurora Serverless v2 onde a carga e o cluster forem compatíveis. Associe leituras baratas e réplicas ao padrão real de consultas. Trate o compromisso de preço como a última etapa, depois de verificar a capacidade necessária.
:::

## Inclua janelas de manutenção e cobranças de ensaios de recuperação

Antes de comparar o gasto do banco no próximo mês, identifique cada cluster de treinamento por carga de trabalho e registre os períodos de cobrança com replay, restauração de snapshot, migração de schema ou teste de réplica. Um cluster pode processar muito mais leituras durante a validação do que em uma noite normal. Combine essa atividade com o padrão de tráfego normal ao projetar o custo mensal. Mantenha uma segunda projeção com o crescimento esperado de usuários.

Para o cluster de desenvolvimento, meça o tempo entre a primeira tentativa de conexão após um período ocioso e uma consulta bem-sucedida. Defina um critério de aceitação separado para o tempo de resposta do aplicativo. A pausa pode reduzir o consumo de computação enquanto uma nova tentativa atrasa a primeira solicitação. Se o fluxo de trabalho dos desenvolvedores tolerar o atraso, mantenha a configuração nesse ambiente e verifique periodicamente se os períodos ociosos ainda ocorrem.
