---
id: ace-l-3.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.2]
lang: pt-br
title: "Gerenciando bancos de dados: backups, réplicas, failover e operações do BigQuery"
summary: "Opere Cloud SQL, Spanner, Firestore e BigQuery: backups, recuperação em um ponto no tempo, réplicas, manutenção, exportação e controles de custo."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/backup-recovery/backups
    title: "Cloud SQL backups overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["backup"]
  - url: https://cloud.google.com/sql/docs/mysql/replication
    title: "Cloud SQL replication (Google Cloud)"
    checked: 2026-11-23
    expect: ["read replica"]
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Um desenvolvedor de aplicação executou um `UPDATE` ruim sem a cláusula `WHERE` no banco de dados de pedidos às 14:05. Você precisa restaurar os dados como estavam às 14:04 sem perder o restante do dia. Mais tarde, na mesma semana, as consultas pesadas da equipe de relatórios deixam a aplicação lenta, uma falha de zona é simulada e a fatura do BigQuery sobe. Você usa backups, réplicas, testes de failover e controles de consulta.
:::

## Backups, réplicas e operação do BigQuery

### Backup e recuperação no Cloud SQL

O Cloud SQL tem dois mecanismos de proteção:

| Mecanismo | O que oferece | Observações |
|---|---|---|
| **Backups automáticos** | Um backup diário em uma janela que você escolhe, mantido por um número de dias | Restaura na mesma instância ou em uma nova |
| **Backups sob demanda** | Um backup em um momento que você escolhe | Mantido até você excluí-lo |
| **Recuperação em um ponto no tempo (PITR)** | Restauração para qualquer segundo dentro da janela de retenção | Exige o log binário ou os logs de escrita antecipada ativados e backups automáticos |

Uma restauração cria os dados sobre a instância existente (o que os sobrescreve) ou em uma **nova instância**. Para uma atualização acidental, restaure com PITR **em uma nova instância** (um clone), e depois copie de volta as linhas danificadas, o que evita perder as gravações boas feitas depois. Backups não são o mesmo que exportações: uma **exportação** grava SQL ou CSV no Cloud Storage e é portável, mas é uma cópia de um único momento e não tem PITR.

### Alta disponibilidade, réplicas e failover

A **alta disponibilidade** (HA) coloca um standby em outra zona da mesma região, com replicação síncrona. Se o primário falhar, o Cloud SQL faz **failover** automaticamente, e o IP de conexão continua o mesmo. Ela protege contra falhas de zona e manutenções, não contra consultas ruins. As **réplicas de leitura** copiam os dados de forma assíncrona e podem ficar em outra região, e você pode promover uma delas em um desastre regional, o que é uma **promoção** manual. As réplicas atendem leituras e relatórios, aliviando o primário.

### Manutenção

O Cloud SQL aplica as atualizações em uma **janela de manutenção** que você escolhe, com um período de negação opcional para proteger datas de muito movimento. A manutenção causa um reinício curto, a menos que a HA reduza o impacto. Planeje as janelas fora dos horários de pico.

### Operações do Spanner, do Firestore e do Bigtable

O **Spanner** oferece backups, recuperação em um ponto no tempo por meio de leituras desatualizadas (stale reads) e a adição ou remoção de capacidade de computação online. O **Firestore** oferece backups agendados e PITR com uma janela de retenção, além de exportações para o Cloud Storage. O **Bigtable** oferece backups por tabela e replicação entre clusters, o que dá alta disponibilidade por meio do roteamento multicluster.

### Operações do BigQuery

O BigQuery tem o **time travel** (consultar uma tabela como estava em um horário dentro dos últimos sete dias por padrão, ajustável) e um período de proteção depois disso, para recuperação conduzida pelo Google. Para controlar o custo, use as colunas de **partição** e de **clusterização**, selecione apenas as colunas necessárias, use `LIMIT` com cuidado (ele não reduz os bytes varridos em tabelas sem clusterização), defina o **máximo de bytes cobrados** por consulta, use **execuções de teste (dry runs)** para estimar e escolha entre preço sob demanda ou por capacidade (slots). Os conjuntos de dados têm controles de acesso e configurações de **expiração de tabela** para remover dados antigos automaticamente.

## Proteger estado e controlar custos

Recupere os dados de pedidos. Clone a instância para um ponto logo antes do erro:

```bash
gcloud sql instances clone orders-db orders-db-recovered \
  --point-in-time='2026-11-20T14:04:00.000Z'
```

Verifique os dados no clone, copie de volta as linhas danificadas com SQL, ou exporte a tabela e importe-a:

```bash
gcloud sql export sql orders-db-recovered gs://retail-db-exports/orders-1404.sql.gz \
  --database=orders --offload
```

Configure backups diários, PITR e HA de uma só vez na instância original:

```bash
gcloud sql instances patch orders-db \
  --backup-start-time=02:00 --retained-backups-count=14 \
  --enable-point-in-time-recovery --retained-transaction-log-days=7 \
  --availability-type=REGIONAL \
  --maintenance-window-day=SUN --maintenance-window-hour=3
```

Adicione uma réplica de leitura em outra região para relatórios e recuperação de desastres, e teste o failover:

```bash
gcloud sql instances create orders-db-replica --master-instance-name=orders-db --region=europe-west1
gcloud sql instances failover orders-db
```

O comando `failover` torna o standby o primário, simulando uma falha de zona. Faça isso em uma janela de manutenção, depois de confirmar que as aplicações se reconectam sem erros.

Para o BigQuery, estime o custo antes de executar, limite-o e recupere uma tabela:

```bash
bq query --use_legacy_sql=false --dry_run \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq query --use_legacy_sql=false --maximum_bytes_billed=50000000000 \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq cp ecom-data-dev-4823:clickstream.events@-3600000 ecom-data-dev-4823:clickstream.events_restored
bq update --time_partitioning_expiration 7776000 ecom-data-dev-4823:clickstream.events
```

O decorador `@-3600000` lê a tabela como estava uma hora atrás (em milissegundos), uma restauração por time travel. O último comando remove automaticamente as partições com mais de 90 dias.

### Comparando opções de recuperação

| Problema | Solução |
|---|---|
| Atualização ruim em um horário conhecido | PITR em um clone e depois copiar as linhas de volta |
| Falha de zona | Failover automático da HA |
| Falha de região | Promover uma réplica entre regiões |
| Tabela do BigQuery excluída | Time travel ou snapshot de tabela |
| Necessidade de uma cópia portável | Exportar para o Cloud Storage |

### Escolhendo os objetivos de recuperação

Todo plano de recuperação parte de dois números. O **ponto objetivo de recuperação (RPO)** é quantos dados você pode se dar ao luxo de perder, e o **tempo objetivo de recuperação (RTO)** é por quanto tempo você pode ficar fora do ar. Um backup noturno sozinho implica um RPO de perto de 24 horas. O PITR reduz isso para segundos ou minutos. O failover da HA dá um RTO de um ou dois minutos dentro de uma região. Promover uma réplica entre regiões dá um RTO de minutos a horas e um RPO igual ao atraso de replicação, que você pode acompanhar no Monitoring como atraso da réplica. Escreva os objetivos no runbook e teste-os pelo menos uma vez por ano.

A segurança faz parte das operações. Restrinja com IAM quem pode excluir backups e instâncias, ative a **proteção contra exclusão** na instância de produção para que uma exclusão acidental falhe, e use chaves de criptografia gerenciadas pelo cliente se a política exigir. Os logs de auditoria registram ações administrativas como `cloudsql.instances.delete` e `cloudsql.instances.restoreBackup`. Crie alertas sobre elas em produção, e você verá uma ação perigosa em minutos, em vez de descobri-la por uma reclamação de usuário.

## Pontos de atenção operacionais

- **Restaurar sobre a produção.** Você perde as boas gravações feitas depois do erro. Clone primeiro.
- **Não ter PITR.** Um backup diário deixa até um dia de dados perdidos.
- **Usar uma réplica como HA.** As réplicas não fazem failover automaticamente.
- **Rodar relatórios no primário.** Consultas pesadas deixam a aplicação lenta, então envie-as para uma réplica.
- **Consultas do BigQuery sem limite.** Adicione filtros de partição e um máximo de bytes cobrados.
- **Testar o failover pela primeira vez durante um incidente.** Pratique em uma janela de manutenção.

:::warning O preço on-demand do BigQuery é cobrado pelos bytes verificados
Executar `SELECT *` em uma tabela ampla de escala petabyte verifica todas as colunas e pode gerar cobranças inesperadas imediatamente. Use tabelas **particionadas** por data ou timestamp e **clusterizadas**, selecione apenas as colunas necessárias e confira a estimativa de bytes no validador de consultas (ou use `--dry_run`) antes de executar consultas ad hoc.
:::

:::predict Uma instância de produção do **Cloud SQL** está em uma zona de `us-central1` e precisa de failover automático se essa zona falhar. Qual alteração de configuração fornece alta disponibilidade regional?
Ative o **Cloud SQL High Availability (HA)** para manter uma **instância standby** síncrona em uma segunda zona da mesma região. **Read replicas** descarregam tráfego de leitura de forma assíncrona e não substituem o failover automático de HA.
:::

:::exam-lens O que o exame testa
- Escolha backups, PITR, HA ou réplicas para uma falha descrita.
- Restaure para um ponto no tempo sem sobrescrever dados bons.
- Defina janelas de manutenção e saiba o que provoca reinício.
- Controle o custo do BigQuery com partições, execuções de teste e limites de bytes.
- Conheça o time travel e a expiração de tabelas.
:::
