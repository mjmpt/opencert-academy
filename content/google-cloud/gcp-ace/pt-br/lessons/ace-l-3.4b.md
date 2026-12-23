---
id: ace-l-3.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: pt-br
title: "Cloud Logging: buckets de logs, sinks, logs de auditoria e consultas"
summary: "Encontre e roteie logs: consulte com a linguagem de consulta do Logging, roteie com sinks e entenda os tipos de logs de auditoria, a retenção e as exclusões."
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/routing/overview
    title: "Routing and storage overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["sink"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["admin activity"]
  - url: https://cloud.google.com/logging/docs/analyze/query-and-view
    title: "Query and view logs (Google Cloud)"
    checked: 2026-11-23
    expect: ["log"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
A segurança pergunta quem excluiu um bucket na última terça-feira e quer que todos os logs de auditoria sejam mantidos por um ano fora dos projetos de produção. A equipe de plataforma quer que os logs de aplicação sejam enviados ao BigQuery para análise, e as finanças percebem que os logs de depuração de um serviço custam mais do que o próprio serviço. Você usa o Logging para encontrar a resposta e para rotear e reduzir os dados.
:::

## Buckets, sinks, audit logs e consultas

### Como os logs fluem

As aplicações e os serviços do Google gravam **entradas de log** no Cloud Logging. Cada projeto, pasta e organização tem um **Log Router**. O roteador avalia os **sinks**, cada um com um filtro e um destino, e armazena as entradas. Todo projeto tem dois **buckets de logs** padrão: `_Required` (logs de auditoria de atividade administrativa e de eventos do sistema, mantidos por 400 dias, que não podem ser alterados nem desativados) e `_Default` (todo o restante, mantido por 30 dias por padrão, configurável). Um sink `_Default` envia os logs não obrigatórios para `_Default`, e você pode editá-lo ou desativá-lo.

### Logs de auditoria

Os **Cloud Audit Logs** registram quem fez o quê, onde e quando:

| Tipo | Registra | Padrão |
|---|---|---|
| Admin Activity | Alterações de configuração e de metadados (criar, excluir, mudanças de IAM) | Sempre ativo, sem custo |
| Data Access | Leituras de configuração e leituras ou gravações de dados do usuário | Desativado para a maioria dos serviços (os do BigQuery estão ativos), cobrado |
| System Event | Alterações iniciadas pelo Google, como a migração ao vivo | Sempre ativo |
| Policy Denied | Requisições negadas por uma política de segurança, como os VPC Service Controls | Ativo |

A resposta para "quem excluiu o bucket" é uma entrada de Admin Activity com `protoPayload.methodName="storage.buckets.delete"`, com o e-mail do principal em `protoPayload.authenticationInfo.principalEmail`.

### Sinks e destinos

Um sink exporta as entradas correspondentes para um destino, como:

| Destino | Uso |
|---|---|
| Bucket de logs (em outro projeto) | Retenção central, consultas do Log Analytics |
| Conjunto de dados do BigQuery | Análise e junções em SQL |
| Bucket do Cloud Storage | Arquivo de longo prazo de baixo custo |
| Tópico do Pub/Sub | Envio em streaming para SIEMs ou outras ferramentas |
| `_Default` ou bucket personalizado de outro projeto | Projeto central de logs |

Os sinks têm uma **identidade de gravação** (uma conta de serviço), que precisa receber permissão para gravar no destino. Um **sink agregado** na pasta ou na organização, com `--include-children`, exporta os logs de todos os projetos abaixo dele, e é assim que você cria um arquivo central de auditoria.

### Retenção, exclusões e custo

A **retenção** é definida por bucket. Aumentar a retenção custa mais. Os **filtros de exclusão** descartam as entradas antes do armazenamento, e são úteis para logs de depuração barulhentos. Eles reduzem o custo, mas os logs excluídos não podem ser recuperados, então exclua com cuidado. Os logs roteados para sinks ainda são avaliados antes da exclusão no sink do bucket de destino, dependendo da configuração.

### Consultas e Log Analytics

O **Logs Explorer** usa a **linguagem de consulta do Logging**: campos com operadores, por exemplo `resource.type="gce_instance" AND severity>=ERROR AND timestamp>="2026-11-18T00:00:00Z"`. O **Log Analytics** atualiza um bucket para que você possa executar SQL sobre os logs, e vinculá-lo ao BigQuery. O IAM controla quem pode ver quais logs: `roles/logging.viewer`, `roles/logging.privateLogViewer` (para os logs Data Access) e `roles/logging.admin`. As **visualizações de logs** restringem o acesso a parte de um bucket.

## Rotear e filtrar fluxos de logs

Descubra quem excluiu o bucket:

```bash
gcloud logging read \
  'protoPayload.methodName="storage.buckets.delete" AND timestamp>="2026-11-17T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=5 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

Crie um arquivo central e agregado de auditoria no Cloud Storage por um ano, cobrindo a organização inteira:

```bash
gcloud storage buckets create gs://retail-audit-archive --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-audit-archive --retention-period=1y

gcloud logging sinks create org-audit-sink storage.googleapis.com/retail-audit-archive \
  --organization=ORG_ID --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com"'
```

O comando mostra a identidade de gravação do sink. Conceda a ela o papel de criador de objetos no bucket:

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-audit-archive \
  --member="serviceAccount:WRITER_IDENTITY" --role="roles/storage.objectCreator"
```

Envie os logs de aplicação de um projeto ao BigQuery:

```bash
bq mk --dataset ecom-data-dev-4823:app_logs
gcloud logging sinks create app-to-bq bigquery.googleapis.com/projects/ecom-data-dev-4823/datasets/app_logs \
  --project=ecom-web-prod-4821 --use-partitioned-tables \
  --log-filter='resource.type="cloud_run_revision" AND severity>=INFO'
```

Reduza o custo excluindo os logs DEBUG de um serviço barulhento no sink padrão, e aumente a retenção apenas onde for necessário:

```bash
gcloud logging sinks update _Default --project=ecom-web-prod-4821 \
  --add-exclusion=name=drop-debug,filter='resource.type="cloud_run_revision" AND resource.labels.service_name="catalog" AND severity<=DEBUG'
gcloud logging buckets update _Default --location=global --retention-days=60 --project=ecom-web-prod-4821
```

Ative os logs de auditoria Data Access para o Cloud Storage editando a configuração de auditoria do IAM do projeto, o que adiciona os tipos de log `DATA_READ` e `DATA_WRITE` para o serviço. Aplique com:

```bash
gcloud projects get-iam-policy ecom-web-prod-4821 --format=json > policy.json
# add an auditConfigs entry for storage.googleapis.com with DATA_READ and DATA_WRITE, then:
gcloud projects set-iam-policy ecom-web-prod-4821 policy.json
```

Use os recursos `google_logging_project_sink` ou `google_logging_organization_sink` do Terraform para manter isso em código.

### Escolhendo um destino

| Necessidade | Destino |
|---|---|
| Pesquisar no console, de 30 a 400 dias | Bucket de logs |
| Cruzar com dados de negócio, SQL | BigQuery ou Log Analytics |
| Arquivo de longo prazo mais barato, arquivo de conformidade | Cloud Storage com retenção |
| Enviar para um SIEM externo | Pub/Sub |

### Operando a configuração de logs

Trate o logging como um serviço que você opera. Coloque o sink central de auditoria no Terraform, e mantenha o bucket de destino em um projeto de logging dedicado que só a equipe de segurança administre. Teste se os logs chegam: depois de criar um sink, execute uma ação que corresponda ao filtro e confirme que um objeto ou uma linha aparece em poucos minutos. Crie um alerta sobre a métrica de logging `logging.googleapis.com/exports/error_count`, que conta as exportações com falha, para que um sink quebrado seja detectado, e não descoberto durante uma auditoria.

Entenda os fatores de custo. A ingestão é cobrada por volume nos buckets de logs, com uma franquia mensal gratuita, e o armazenamento além da retenção padrão é cobrado. O roteamento para o Cloud Storage ou para o BigQuery tem um custo de armazenamento próprio. As economias mais comuns são excluir logs de depuração, reduzir a retenção em ambientes que não são de produção, evitar rotas duplicadas (a mesma entrada enviada para dois buckets pagos) e escolher o Cloud Storage para arquivos de longo prazo. Se uma regra de conformidade exigir logs imutáveis, envie-os para um bucket com uma política de retenção bloqueada, como na lição 3.2.

Por fim, proteja a privacidade. Os logs podem conter dados pessoais, tokens e senhas escritos por código descuidado. O Sensitive Data Protection pode inspecionar e desidentificar os logs, e as visualizações de logs limitam quem pode ler campos sensíveis. Os desenvolvedores nunca devem registrar o corpo completo das requisições de fluxos de pagamento ou de saúde.

## Pontos de atenção operacionais

- **Esquecer a permissão da identidade de gravação.** O sink existe, mas nada chega.
- **Esperar logs Data Access por padrão.** Eles estão desativados para a maioria dos serviços e são cobrados.
- **Excluir logs que você pode precisar para auditoria.** As exclusões são definitivas.
- **Sinks apenas no nível do projeto.** Os sinks agregados cobrem os novos projetos automaticamente.
- **Presumir que `_Required` pode ser encurtado.** Ele é fixo em 400 dias.
- **Conceder `logging.admin` a todos.** Use os papéis de visualizador e as visualizações de logs.

:::warning As categorias de Cloud Audit Logs têm retenção e custos diferentes
Os logs de auditoria de **Admin Activity** estão sempre ativados e não têm custo adicional. Eles registram quem criou, excluiu ou modificou IAM e recursos. Os logs de auditoria de **Data Access** vêm desativados por padrão, exceto no BigQuery, pois o registro de leituras em alto volume pode gerar custos de ingestão significativos. Ative os logs de Data Access seletivamente para buckets ou secrets sensíveis.
:::

:::predict A equipe de segurança precisa exportar todas as alterações de IAM em produção e os logs de atividade administrativa para um projeto de arquivo imutável, separado e pertencente à equipe de segurança, pelo período de cinco anos. Como encaminhar esses logs automaticamente?
Crie um **log sink** com um filtro de inclusão que corresponda aos logs de auditoria desejados e defina como destino um **bucket do Cloud Storage** com Retention Lock ou um **dataset do BigQuery** no projeto central de segurança. Conceda à identidade de gravação do sink as permissões necessárias no destino.
:::

:::exam-lens O que o exame testa
- Descubra quem fez o quê com os logs de auditoria Admin Activity.
- Crie um sink com o filtro e o destino certos, e conceda permissão à sua identidade de gravação.
- Conheça os buckets padrão, a retenção e quais logs de auditoria vêm ativados por padrão.
- Reduza o custo com exclusões e retenção menor.
- Escolha um destino de logs de acordo com a finalidade.
:::
