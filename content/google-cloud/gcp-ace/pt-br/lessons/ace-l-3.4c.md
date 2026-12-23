---
id: ace-l-3.4c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: pt-br
title: "Alertas, incidentes, verificações de disponibilidade e diagnóstico de aplicações"
summary: "Crie políticas de alerta e canais de notificação, use verificações de disponibilidade, pense em SLOs e use ferramentas de erros, traces e perfilamento para encontrar falhas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
  - url: https://cloud.google.com/error-reporting/docs
    title: "Error Reporting (Google Cloud)"
    checked: 2026-11-23
    expect: ["error reporting"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["trace"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
No mês passado, o serviço de checkout ficou lento por duas horas antes que alguém percebesse. O alerta existente disparava com base na CPU, que ficou normal o tempo todo. Pedem a você que crie alertas sobre o que o usuário sente, que notifique o engenheiro de plantão, que evite acordar as pessoas por falhas momentâneas e que dê aos desenvolvedores as ferramentas para encontrar o código lento.
:::

## Alertas, uptime checks e diagnósticos

### Políticas de alerta

Uma **política de alerta** monitora uma condição e abre um **incidente** quando ela é verdadeira. Uma política tem uma ou mais **condições**, **canais de notificação** e uma documentação opcional que diz ao responsável o que fazer. Tipos de condição:

| Tipo | Dispara quando |
|---|---|
| Limite de métrica | Uma métrica fica acima ou abaixo de um valor por um período |
| Ausência de métrica | Nenhum dado chega durante um período |
| Previsão | Uma métrica deve cruzar um limite, segundo a previsão |
| Correspondência em log | Aparece uma entrada de log correspondente |
| Falha de verificação de disponibilidade | Sondagens de vários locais falham |
| PromQL | Uma expressão PromQL é verdadeira |

A **duração** (por quanto tempo a condição deve se manter) evita ruído causado por falhas momentâneas. Use uma janela deslizante e um percentil para a latência, como o percentil 95 da latência de requisições acima de 1,5 segundo por 5 minutos. Os **canais de notificação** incluem e-mail, SMS, notificação push no celular, Slack, Pub/Sub, webhooks e PagerDuty. As políticas podem combinar condições com E e OU, e podem usar uma **soneca (snooze)** para silenciar manutenções planejadas.

### Desenho dos alertas

Alerte sobre **sintomas**: erros que o usuário vê e latência, em vez de alertar sobre cada causa. CPU em 90 por cento pode estar tudo bem. Taxas altas de erro e respostas lentas nunca estão. Um **objetivo de nível de serviço (SLO)** define uma meta, como 99,9 por cento das requisições com sucesso em 30 dias. O Cloud Monitoring oferece monitoramento de SLO com alertas de **taxa de consumo (burn rate)**, que disparam quando o orçamento de erro está sendo consumido rápido demais. Escreva a documentação de cada política com o link do painel e os primeiros passos de diagnóstico, para que o responsável aja sobre o alerta.

### Verificações de disponibilidade

Uma **verificação de disponibilidade** envia requisições a um endpoint público a partir de várias regiões, em intervalos. Ela pode validar códigos de status, o conteúdo da resposta e a data de expiração do certificado TLS. As **verificações privadas** alcançam recursos internos usando um diretório de serviços e uma VPC. Uma verificação que falha em mais de um local sugere uma indisponibilidade real, e não um problema da sondagem.

### Diagnóstico de aplicações

| Ferramenta | Responde |
|---|---|
| **Error Reporting** | Agrupa exceções e rastros de pilha, contagens, primeira e última ocorrência, e notifica sobre novos erros |
| **Cloud Trace** | Onde o tempo é gasto em uma requisição entre serviços (spans e latência) |
| **Cloud Profiler** | Quais funções usam CPU e memória em produção, com baixa sobrecarga |
| **Logs e Cloud Code** | Inspecionam código em execução por meio de logs e de ferramentas da IDE, já que o Cloud Debugger já não está disponível |
| **Gemini Cloud Assist** | Ajuda em linguagem natural para investigar problemas e explicar logs e erros |

O Trace funciona com a instrumentação do OpenTelemetry. O Cloud Run, o App Engine e o GKE com as bibliotecas adequadas emitem traces. A amostragem mantém o custo baixo.

## Transformar sinais em incidentes acionáveis

Crie um canal de notificação e uma política de alerta para a latência do checkout. Primeiro o canal:

```bash
gcloud beta monitoring channels create --display-name="On-call email" \
  --type=email --channel-labels=email_address=oncall@retail.example
gcloud beta monitoring channels list --format="table(displayName,name)"
```

Depois a política, a partir de um arquivo. Ela alerta quando o percentil 95 da latência de requisições do Cloud Run passa de 1500 ms por cinco minutos:

```yaml
displayName: "checkout p95 latency high"
combiner: OR
conditions:
- displayName: "p95 latency over 1.5 s"
  conditionThreshold:
    filter: 'resource.type="cloud_run_revision" AND resource.labels.service_name="checkout" AND metric.type="run.googleapis.com/request_latencies"'
    aggregations:
    - alignmentPeriod: 60s
      perSeriesAligner: ALIGN_PERCENTILE_95
    comparison: COMPARISON_GT
    thresholdValue: 1500
    duration: 300s
notificationChannels:
- projects/ecom-web-prod-4821/notificationChannels/1234567890
documentation:
  content: "Open the checkout dashboard. Compare revisions. Roll back with gcloud run services update-traffic."
  mimeType: text/markdown
```

```bash
gcloud alpha monitoring policies create --policy-from-file=checkout-latency.yaml
```

Crie uma verificação de disponibilidade para o site público e um alerta que dispara quando ela falha em dois locais:

```bash
gcloud monitoring uptime create shop-homepage --resource-type=uptime-url \
  --resource-labels=host=shop.retail.example,project_id=ecom-web-prod-4821 \
  --protocol=https --path=/healthz --period=1 --regions=europe,usa-oregon,asia-pacific
```

Use o Error Reporting para ver um novo grupo de exceções depois de uma versão. Ele aparece automaticamente para logs que contêm rastros de pilha de linguagens compatíveis. No Cloud Trace, abra a lista de traces, filtre por latência acima de 1 segundo, abra um trace e leia a cascata de spans. Se um span de `GET /inventory` leva 1,4 segundo enquanto os outros levam milissegundos, a chamada ao inventário é a causa. Ative o profiler em um serviço para ver um flame graph:

```bash
pip install google-cloud-profiler
# in application start-up code: googlecloudprofiler.start(service="checkout", service_version="1.5.0")
```

### Do alerta à resolução

1. O alerta dispara e o responsável abre o painel vinculado.
2. Compare as revisões ou versões para ver se a mudança coincide com uma versão.
3. Reverta se sim (lição 3.1c). Investigue com trace e logs.
4. Resolva, e registre a causa e uma ação de prevenção.
5. Ajuste a política se ela foi barulhenta ou tardia.

### Ruído, responsabilidade e revisão

Uma política de alerta é uma promessa de que alguém vai agir. Dê a cada política um dono, uma severidade e um link para o runbook, e revise a lista a cada trimestre. Exclua as políticas que nunca disparam de forma útil, aumente a duração das políticas que disparam e se resolvem sozinhas, e crie políticas para incidentes que aconteceram sem alerta. Conte os acionamentos de plantão por turno, porque mais de alguns por turno pela mesma causa indicam um problema de desenho, e não de alertas.

Use **múltiplas condições** para cortar falsos positivos: por exemplo, acione apenas se a taxa de erro estiver acima de 2 por cento E o volume de requisições estiver acima de um piso, para que uma noite tranquila com três requisições e um erro não acorde ninguém. Use **limites de taxa de notificação** para evitar tempestades de mensagens, e **agrupamento de alertas** para que incidentes relacionados formem uma única conversa. Durante trabalhos planejados, crie uma soneca para as políticas afetadas em vez de desativá-las, para que as políticas voltem sozinhas.

Para serviços internos sem URLs públicas, uma verificação de disponibilidade privada ou um monitor sintético rodando em um job do Cloud Run pode testar o caminho do usuário, incluindo login e checkout. As verificações sintéticas pegam falhas que as métricas de componentes não veem, como um redirecionamento de pagamento quebrado. Mantenha as verificações pequenas, use contas de teste e alerte apenas depois de duas falhas consecutivas em locais diferentes.

## Pontos de atenção operacionais

- **Alertar apenas sobre métricas de infraestrutura.** Os usuários não sentem a CPU. Alerte sobre erros e latência.
- **Não ter duração.** Uma única requisição lenta chama alguém à noite.
- **Nenhuma documentação na política.** O responsável começa do zero.
- **Usar médias para latência.** Percentis mostram as caudas lentas.
- **Um canal de notificação com uma só pessoa.** Use escalas de plantão e um segundo canal.
- **Alertar sobre tudo.** O ruído ensina as pessoas a ignorar os alertas.

:::warning Gere alertas sobre sintomas, não sobre oscilações transitórias ruidosas
Configure políticas de alerta com uma **janela de duração** significativa, por exemplo, taxa de erros acima de 2% por cinco minutos contínuos, para que uma única sonda de health check perdida às 03:00 não acorde a pessoa de plantão. Inclua um bloco conciso de **documentação** com links diretos para o runbook e o painel relevante.
:::

:::predict Um site externo de marketing retorna HTTP `503` para usuários na Europa, enquanto as métricas internas de CPU das VMs continuam estáveis em 5%. Qual ferramenta do Cloud Monitoring detecta isso imediatamente a partir de fora?
Configure um **Cloud Monitoring Uptime Check** que consulte o endpoint HTTPS público de várias regiões globais e associe uma política de alerta diretamente às falhas do uptime check.
:::

:::exam-lens O que o exame testa
- Crie uma política de alerta com a condição, a duração e o canal corretos.
- Escolha verificações de disponibilidade, alertas de correspondência em log ou alertas de métrica a partir do sintoma.
- Use o Error Reporting, o Trace e o Profiler para a pergunta de diagnóstico certa.
- Explique SLOs e alertas de taxa de consumo do orçamento de erro em um nível básico.
- Silencie manutenções planejadas com sonecas.
:::
