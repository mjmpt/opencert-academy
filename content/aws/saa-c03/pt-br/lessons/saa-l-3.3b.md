---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: pt-br
title: "Desempenho de banco de dados: read replicas, cache, gerenciamento de conexões e migração"
summary: "Diagnostique pressão no banco com evidências de consulta e conexão, depois verifique o caminho de leitura e a virada da migração."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Buscas de tarifas travam no início da promoção de férias
Um site de viagens recebe dez vezes o tráfego normal no início de uma promoção. As solicitações de busca repetem a consulta das mesmas rotas. O aplicativo abre muitas conexões novas ao banco de dados. A equipe de pagamentos também observa que o resumo da reserva pode mostrar brevemente um estado anterior após uma compra bem-sucedida. Um banco de relatórios separado precisa migrar de Oracle para Aurora PostgreSQL. O chamado de mudança pede evidências para as mudanças de desempenho e para a migração.
:::

## Diagnostique consulta, caminho de leitura e pool de conexões separadamente

Use CloudWatch Database Insights em bancos compatíveis para inspecionar quando a carga aumentou e quais operações contribuíram. Compare a carga e as esperas do banco com a latência e as taxas de erro do aplicativo. Se uma instrução SQL representa uma parte desproporcional do trabalho do banco, examine seu plano de consulta e acesso aos dados. Se muitas buscas repetidas de tarifas causam a carga, teste um cache limitado para rotas que toleram dados desatualizados. Se as consultas leem muitas linhas distintas e toleram atraso de replicação, envie o trabalho apropriado a um reader. Se as conexões aumentam enquanto o banco executa pouco trabalho útil, meça aquisição e reutilização de conexões antes de dimensionar a computação.

| Sintoma | Mudança a testar | Evidência |
|---|---|---|
| Muitas leituras idênticas | Cache do aplicativo, como ElastiCache | Menor carga de leitura com resultados antigos aceitáveis |
| Muitas leituras distintas que toleram atraso | Read replica ou Aurora reader endpoint | Throughput de relatórios e atraso da réplica dentro dos requisitos |
| Uma nova sessão de banco a cada solicitação | RDS Proxy ou pool no aplicativo | Menos sessões de banco com o mesmo throughput do aplicativo |
| Resposta lenta após commit ao ler o resumo | Ler o resultado autoritativo do writer | Confirmação reflete a reserva armazenada |
| Necessidade de copiar mudanças durante migração de engine | DMS com conversão de schema e CDC compatíveis | Conciliação no destino e atraso medido antes da virada |

Uma read replica de instância RDS recebe atualizações de forma assíncrona. Ela pode descarregar trabalho de leitura e também ficar atrasada quando ocupada. Aurora reader endpoints distribuem conexões entre readers elegíveis. Confira o comportamento do pool do cliente para que algumas conexões duradouras não concentrem muitas consultas em um reader. Um reader endpoint não garante read-your-writes na confirmação da reserva. Leia a reserva confirmada do writer ou retorne valores autoritativos da transação original. Mantenha uma réplica para buscas e relatórios cujos requisitos de atualidade tolerem o atraso observado.

## Limite o efeito de resultados antigos em cache

Para tarifas que o negócio permite manter desatualizadas por 120 segundos, coloque em cache uma resposta com as entradas que determinam seu resultado. Uma entrada de cache de rota pode precisar diferenciar cabine, moeda e data de viagem. Quando a tarifa muda enquanto o resultado antigo está em cache, uma busca ainda pode retornar o valor anterior. Confirme a tarifa atual na compra e explique a mudança ao viajante antes de aceitar o pagamento. Meça a hit rate e o número de leituras na origem após um cold start. Quando todas as entradas quentes expiram ao mesmo tempo, a origem pode receber um pico de leitura.

DynamoDB Accelerator (DAX) usa cache em memória para acessos repetidos ao DynamoDB. Um cache hit em uma solicitação eventualmente consistente pode reduzir latência. DAX encaminha uma leitura fortemente consistente ao DynamoDB e não armazena a resposta em cache. Ele também pode armazenar respostas vazias. Se um leitor consulta um item ausente antes que ele seja gravado, teste quando uma solicitação posterior consegue ver o item novo. Associe o cache à consistência necessária e aos padrões de acesso frio e quente, depois meça a resposta de ponta a ponta.

Suponha que o site de reservas processe 1.000 buscas de rotas por minuto elegíveis a cache. Em um intervalo estável, oitocentas buscas reutilizam uma resposta de tarifa. Restam cerca de 200 consultas no store de dados subjacente antes de incluir recargas ou operações sem cache. No início da promoção, um cache frio pode enviar a maioria das buscas ao store até que as entradas sejam preenchidas. Aqueça rotas representativas em um teste e compare a carga enquanto elas expiram. Mantenha separada a verificação de confirmação da reserva, para que a equipe veja qual melhoria aparente vem das buscas em cache e qual afeta as reservas.

## Verifique o destino do RDS Proxy com o exemplo documentado da CLI

O [guia de solução de problemas do RDS Proxy](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html) usa `describe-db-proxy-targets` para verificar a conexão do proxy a um banco de dados. A adaptação somente leitura a seguir seleciona identidade, função e integridade do destino. Substitua o nome de um proxy existente no sandbox e sua Região.

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

Esta projeção simulada mostra que o writer registrado está disponível para o proxy. O estado de integridade, por si só, não prova que o cliente de reserva consegue se conectar ao proxy ou que o writer atende ao requisito de latência da consulta.

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxy mantém conexões reutilizáveis ao banco. Alguns comportamentos do aplicativo fixam uma sessão em uma conexão de banco. Meça as conexões de banco e a espera do aplicativo por conexão com o driver e padrão de consulta reais antes de depender do pool para absorver picos. Em um sandbox, compare uma conexão direta e o endpoint do proxy pretendido sob o mesmo burst. Depois execute um checkout de reserva representativo e confirme que ele continua funcionando quando o endpoint de banco muda após um failover aprovado.

Se o banco tiver 300 sessões e a comparação com proxy reduzir esse total para 100 enquanto o site conclui a mesma quantidade de reservas, confira a espera por conexão e os erros para confirmar que a melhora persiste durante todo o ensaio. Uma espera maior a montante pode deixar o banco aparentemente mais ocioso enquanto os clientes expiram. Ao concluir uma reserva depois de perder a conexão, use o identificador estável para verificar se a transação foi confirmada antes de repetir o checkout. Essa leitura determina como o aplicativo responde ao cliente e se é necessário um retry.

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "Acompanhe uma solicitação de reserva pelo proxy",
  "caption": "Investigação simulada baseada no guia de solução de problemas do AWS RDS Proxy.",
  "trademark": "Amazon RDS e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada à AWS.",
  "nodes": [
    {"id": "app", "label": "Aplicativo", "sub": "Conectar ao endpoint do proxy"},
    {"id": "pool", "label": "Pool de conexões", "sub": "Verificar espera e pinning"},
    {"id": "writer", "label": "Database writer", "sub": "Inspecionar TargetHealth"},
    {"id": "booking", "label": "Resultado da reserva", "sub": "Confirmar o pedido gravado"}
  ],
  "steps": [
    {"label": "Confira o endpoint do cliente", "note": "As configurações de conexão precisam usar o endpoint de proxy pretendido. Um destino válido ainda pode estar inacessível por este caminho do cliente.", "activeNodes": ["app"]},
    {"label": "Meça o pool sob carga", "note": "Compare a quantidade de conexões do banco e a espera do aplicativo por conexão. Mais sessões fixadas deixam menos conexões disponíveis para reutilização.", "activeNodes": ["pool"]},
    {"label": "Leia o estado do destino", "note": "Inspecione TargetHealth do writer. AVAILABLE significa que o proxy consegue se conectar ao destino.", "activeNodes": ["writer"]},
    {"label": "Verifique a transação", "note": "Use o identificador único da reserva para verificar que o aplicativo confirmou exatamente a compra esperada.", "activeNodes": ["booking"]}
  ]
}
```

## Valide a migração antes de parar a origem

Para migrar de Oracle para Aurora PostgreSQL, avalie a compatibilidade de schema e stored procedures antes de carregar dados. AWS DMS Schema Conversion pode ajudar a converter objetos compatíveis e relatar itens que exigem mudanças manuais. Um full load com change data capture (CDC) pode continuar aplicando mudanças da origem após a transferência inicial, em engines e configurações compatíveis. Meça a latência da origem e do destino. Mantenha o tráfego do aplicativo atual na origem até que o schema e os dados de destino passem nas verificações da virada.

Use [validação de dados AWS DMS](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html) quando aplicável e verifique totais do negócio e registros representativos de forma independente. Na virada, pause as gravações pelo procedimento acordado, confirme que as mudanças chegaram ao destino e teste um relatório com resultados conhecidos. Registre o atraso, os registros divergentes e a decisão de prosseguir. Se o teste falhar, siga o plano ensaiado de recuperação da origem e verifique como a equipe tratará gravações feitas no destino durante a janela de virada. A tarefa de replicação configurada ajuda a reduzir a indisponibilidade. A duração da virada ainda depende do trabalho de validar e reconectar o aplicativo.

Para esse banco de relatórios, compare a quantidade de passagens vendidas por data e moeda, além da soma das compras confirmadas. Inclua no conjunto de teste uma reserva que chegou atrasada e outra cancelada na origem. Confira os predicados equivalentes na consulta convertida e compare os resultados com o mesmo horário de corte da origem. Uma diferença na contagem pode revelar que o filtro de origem ou o comportamento de fuso horário mudou durante a conversão do schema, mesmo depois de a réplica estar atualizada.

:::exam-lens Escolha uma mudança que resolva o gargalo observado
Use evidências de consulta para ajustar o banco, cache para leituras repetidas, reader para carga de leitura apropriada e proxy para pressão de conexões. Na migração, diferencie tradução de schema, transferência de registros, aplicação de mudanças e validação do novo caminho de leitura ou gravação.
:::
