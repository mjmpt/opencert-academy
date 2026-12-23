---
id: ace-l-3.4
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: pt-br
title: "Cloud Monitoring: métricas, painéis e o Ops Agent"
summary: "Colete métricas do Google Cloud e das VMs, use escopos de métricas, crie painéis e entenda o que o Ops Agent acrescenta."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/agent/ops-agent
    title: "Ops Agent overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ops agent"]
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
O líder de operações não consegue responder se a loja ficou lenta na sexta-feira. Os gráficos de CPU existem no console, mas ninguém vê o uso de memória ou de disco das VMs, as contagens de requisições da aplicação não existem e os painéis de cada equipe ficam em projetos diferentes. Você monta uma estrutura de monitoramento que mostra todos os projetos em um único lugar e coleta os dados que faltam.
:::

## Métricas do Cloud Monitoring e Ops Agent

### O que o Cloud Monitoring coleta

O **Cloud Monitoring** coleta **métricas** (séries temporais numéricas) dos serviços do Google Cloud automaticamente, sem configuração. O Compute Engine informa utilização de CPU, taxa de transferência de disco e bytes de rede. O Cloud Run informa a contagem de requisições e a latência. O Cloud SQL informa conexões e armazenamento. As métricas têm um **tipo** (como `compute.googleapis.com/instance/cpu/utilization`), rótulos e um recurso monitorado. Muitas métricas do sistema são gratuitas, enquanto métricas personalizadas e algumas métricas externas são cobradas por volume.

As métricas visíveis pelo hypervisor têm um limite: o Compute Engine não enxerga a **memória** nem o **espaço em disco** dentro do sistema operacional convidado. Para isso, você instala o **Ops Agent**.

### Ops Agent

O **Ops Agent** é o agente do Google para VMs do Compute Engine. Ele combina um agente de logs (baseado no Fluent Bit) e um agente de métricas (OpenTelemetry). Ele coleta métricas do sistema convidado, como memória, uso de disco e processos, além de logs do sistema e de aplicações de terceiros, como Nginx, MySQL e PostgreSQL, por meio de receptores configuráveis. Ele substitui os agentes antigos de Monitoring e Logging. A conta de serviço da VM precisa dos papéis Logs Writer e Monitoring Metric Writer.

### Escopos de métricas

Um **escopo de métricas** define quais projetos um projeto de monitoramento pode ver. Um **projeto de escopo** hospeda os painéis e as políticas de alerta, e outros projetos são adicionados como **projetos monitorados**. Isso oferece uma visão única de muitos projetos, enquanto os dados permanecem em cada projeto monitorado. Use um projeto dedicado como projeto de escopo para cada ambiente (por exemplo, `monitoring-prod`).

### Painéis e Metrics Explorer

Um **painel** reúne gráficos de métricas. O **Metrics Explorer** é a ferramenta ad hoc para criar um gráfico com filtros, agrupamento e agregação. As métricas podem ser consultadas com o construtor do console, com o **PromQL** ou com a antiga Monitoring Query Language. Você escolhe um **alinhador** (como os pontos dentro de um intervalo se combinam, por exemplo média ou taxa) e um **redutor** (como as séries se combinam, por exemplo soma por zona). O Google fornece painéis predefinidos para os serviços, e você pode exportar um painel como JSON para mantê-lo sob controle de versão.

### Métricas personalizadas e de aplicação

Você pode emitir métricas de aplicação pela API do Cloud Monitoring, pelo OpenTelemetry, ou expondo métricas do Prometheus que o **Managed Service for Prometheus** coleta. As **métricas baseadas em logs** contam as entradas de log que correspondem a um filtro, o que é útil quando um sinal existe apenas nos logs, como uma mensagem de erro específica.

### Verificações de disponibilidade (uptime checks)

Uma **verificação de disponibilidade** sonda uma URL pública, uma porta TCP ou um recurso da nuvem a partir de locais ao redor do mundo, em intervalos, e registra sucesso, latência e a data de expiração do certificado. As políticas de alerta podem disparar quando as verificações falham.

## Instrumentar VMs e criar painéis claros

Instale o Ops Agent em uma VM e confirme que ele está rodando:

```bash
curl -sSO https://dl.google.com/cloudagents/add-google-cloud-ops-agent-repo.sh
sudo bash add-google-cloud-ops-agent-repo.sh --also-install
sudo systemctl status "google-cloud-ops-agent*"
```

Para frotas, use a política que instala e mantém os agentes automaticamente nas VMs com um rótulo:

```bash
gcloud compute instances ops-agents policies create ops-agents-prod \
  --agent-rules="type=ops-agent,version=current-major,package-state=installed,enable-autoupgrade=true" \
  --os-types=short-name=debian,version=12 \
  --group-labels=env=prod \
  --zones=europe-west4-a,europe-west4-b
```

Colete logs e métricas de um servidor Nginx estendendo a configuração do agente em `/etc/google-cloud-ops-agent/config.yaml`:

```yaml
logging:
  receivers:
    nginx_access:
      type: nginx_access
  service:
    pipelines:
      nginx:
        receivers: [nginx_access]
metrics:
  receivers:
    nginx:
      type: nginx
      stub_status_url: http://localhost/status
  service:
    pipelines:
      nginx:
        receivers: [nginx]
```

Reinicie com `sudo systemctl restart google-cloud-ops-agent`. Adicione os projetos de produção ao projeto de escopo central pelo console (Monitoring, Settings, Metrics Scope) ou pela API. Depois crie um painel a partir de um arquivo JSON:

```bash
gcloud monitoring dashboards create --config-from-file=shop-dashboard.json
gcloud monitoring dashboards list --format="table(displayName,name)"
```

Leia uma métrica pela linha de comando com a API do Monitoring, usando `curl` para uma verificação rápida, ou com uma consulta PromQL no Metrics Explorer, como uma taxa de requisições agrupada por revisão:

```
sum by (revision_name) (rate(run_googleapis_com:request_count[5m]))
```

Crie uma métrica baseada em logs para pagamentos com falha, para que exista um número para os painéis e os alertas:

```bash
gcloud logging metrics create payment_failures \
  --description="Payment failures from checkout" \
  --log-filter='resource.type="cloud_run_revision" AND jsonPayload.event="payment_failed"'
```

### O que o agente acrescenta

| Pergunta | Precisa do Ops Agent? |
|---|---|
| Utilização de CPU de uma VM | Não, métrica do hypervisor |
| Memória usada dentro da VM | Sim |
| Espaço em disco usado | Sim |
| Taxa de requisições do Nginx | Sim, com um receptor |
| Contagem de requisições do Cloud Run | Não, já integrada |
| Contador de erros da aplicação | Métrica personalizada ou baseada em logs |

### Métricas, logs e alertas como um sistema

As três ferramentas respondem a perguntas diferentes. As métricas são números baratos ao longo do tempo, bons para gráficos e alertas. Os logs são eventos detalhados, bons para descobrir o porquê. Os traces conectam eventos entre serviços. Uma boa configuração de operações usa as métricas para detectar um problema, os logs para explicá-lo e os traces para localizá-lo. Quando o alerta de latência do checkout dispara, o painel mostra qual revisão e qual região estão lentas, os logs mostram o texto do erro, e um trace mostra que a etapa lenta é uma chamada ao banco de dados.

A retenção também é diferente. As métricas são mantidas por 24 meses em várias resoluções, com resolução mais fina para os dados recentes. Se você precisar manter o histórico de desempenho por anos ou cruzar métricas com dados de negócio, exporte-as ou use o Managed Service for Prometheus com armazenamento de longo prazo, e envie os agregados principais para o BigQuery. Mantenha os painéis em código, com arquivos JSON em um repositório, e aplique-os com `gcloud monitoring dashboards create`, para que um projeto reconstruído a partir do Terraform receba de volta os seus gráficos.

```oca-walkthrough
{
  "id": "ace-l-3-4-monitoring-ops",
  "mode": "flow",
  "platform": "Google Cloud Observability",
  "title": "Pipeline de telemetria com Ops Agent para painéis e alertas",
  "caption": "Coleta de métricas de SO e logs de aplicação das VMs para Cloud Monitoring e Cloud Logging.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "nodes": [
    {
      "id": "vm",
      "label": "VM Compute Engine",
      "sub": "Ops Agent instalado"
    },
    {
      "id": "mon",
      "label": "Cloud Monitoring",
      "sub": "Memória, disco e métricas"
    },
    {
      "id": "log",
      "label": "Cloud Logging",
      "sub": "Logs de sistema e app"
    },
    {
      "id": "alert",
      "label": "Política de alerta",
      "sub": "Slack / PagerDuty / Email"
    }
  ],
  "steps": [
    {
      "label": "1. Ops Agent",
      "note": "Métricas do hipervisor não mostram memória nem disco; instale o Ops Agent para telemetria do SO.",
      "activeNodes": [
        "vm"
      ]
    },
    {
      "label": "2. Ingestão de métricas",
      "note": "O Cloud Monitoring armazena séries temporais para painéis entre projetos monitorados.",
      "activeNodes": [
        "mon"
      ]
    },
    {
      "label": "3. Ingestão de logs",
      "note": "O Cloud Logging coleta logs estruturados e os envia para buckets, BigQuery, Pub/Sub ou Cloud Storage.",
      "activeNodes": [
        "log"
      ]
    },
    {
      "label": "4. Alertas de incidente",
      "note": "Políticas avaliam limites ou métricas de log e notificam o canal de plantão.",
      "activeNodes": [
        "alert"
      ]
    }
  ]
}
```

## Pontos de atenção operacionais

- **Esperar gráficos de memória sem o agente.** Eles não existem até que o agente seja instalado.
- **Agente sem permissão.** A conta de serviço da VM precisa de papéis de gravação, ou os dados não chegam.
- **Painéis no projeto de cada equipe.** Use um projeto de escopo central.
- **Alertar apenas sobre médias.** Elas escondem a cauda de latência. Use percentis.
- **Métricas personalizadas com rótulos sem limite.** IDs de usuário como rótulos fazem o custo explodir.
- **Esquecer os limites de retenção das métricas.** A análise de longo prazo pode exigir exportação para o BigQuery.

:::warning As métricas padrão do hypervisor não incluem uso de memória e disco da VM
O Google Cloud Monitoring coleta automaticamente estatísticas de CPU e rede do hypervisor, mas **não** consegue acessar o sistema operacional convidado para medir uso de RAM, swap ou espaço livre no sistema de arquivos até que você instale o **Ops Agent** na VM.
:::

:::predict Uma equipe de operações quer um painel central do Cloud Monitoring com CPU e taxas de erro de doze projetos de produção, sem conceder a todos acesso a painéis separados de cada projeto. Qual recurso do Cloud Monitoring atende a isso?
Configure um **Monitoring metrics scope** em um projeto central dedicado à observabilidade e adicione os doze projetos de produção como **monitored projects**.
:::

:::exam-lens O que o exame testa
- Saiba o que é coletado automaticamente e o que precisa do Ops Agent.
- Use um escopo de métricas para monitorar vários projetos juntos.
- Monte gráficos com filtros, alinhadores e redutores.
- Escolha métricas baseadas em logs para sinais que existem apenas nos logs.
- Use verificações de disponibilidade para a disponibilidade externa.
:::
