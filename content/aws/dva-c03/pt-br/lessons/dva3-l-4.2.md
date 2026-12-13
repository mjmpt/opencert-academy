---
id: dva3-l-4.2
exam: dva-c03
lang: pt-br
title: "Instrumentando o código para observabilidade: logs estruturados, métricas personalizadas, traces e alarmes"
summary: "Adicione observabilidade ao código da aplicação: logs em JSON, métricas personalizadas do CloudWatch com PutMetricData e o Embedded Metric Format, filtros de métrica, anotações e subsegmentos do X-Ray, e alarmes sobre o que importa para o usuário."
---

## Cenário

Depois do incidente de checkout do mês passado, a revisão descobriu que a equipe via erros do Lambda, mas não o impacto no negócio: ninguém sabia quantos pedidos falharam, qual provedor de pagamento estava lento, nem se os clientes gold foram afetados. O item de ação diz: "Instrumente o serviço de checkout. Emita uma métrica de pedidos realizados e outra de pedidos com falha por provedor, grave logs em JSON com um ID de requisição, adicione anotações de trace para provedor e nível do cliente, e crie um alarme sobre a taxa de falhas." Esta lição mostra como escrever esse código e quais recursos da AWS usar.

## O que você precisa saber

### Logs, métricas e traces

- **Logs** registram eventos com detalhes: o que aconteceu com uma requisição.
- **Métricas** são números ao longo do tempo: quantos, quão rápido, quão cheio. São baratas para armazenar e rápidas para gerar alarmes.
- **Traces** mostram o caminho e o tempo de uma requisição pelos serviços.

A boa instrumentação emite os três com identificadores compartilhados (ID da requisição, ID do trace, ID do pedido), para que você consiga ir de um alarme aos logs e traces por trás dele.

### Log estruturado

Grave cada entrada de log como um objeto JSON com chaves consistentes: `level`, `message`, `request_id`, `order_id`, `provider`, `duration_ms`. O Lambda oferece a configuração **formato de log JSON**, que transforma as próprias linhas de log do runtime em JSON e permite definir **níveis de log** da aplicação e do sistema sem mudar o código. Bibliotecas como o Powertools for AWS Lambda (Python, TypeScript, Java, .NET) adicionam o ID da requisição e a marca de cold start a cada linha. Nunca registre segredos nem dados pessoais completos.

### Conceitos de métricas do CloudWatch

Uma métrica vive em um **namespace** (por exemplo `Checkout`), tem um nome (`OrdersFailed`) e até 30 **dimensões** (pares nome-valor como `Provider=partner-a`). Cada combinação única de dimensões é uma métrica separada, então não coloque valores de alta cardinalidade (IDs de pedido, IDs de usuário) em dimensões. As métricas têm uma **resolução**: padrão (1 minuto) ou alta resolução (até 1 segundo). As **estatísticas** (Sum, Average, Minimum, Maximum, SampleCount, percentis como p99) resumem os pontos de dados em um período.

### Três formas de publicar métricas personalizadas

| Método | Como | Bom para | Cuidados |
|---|---|---|---|
| API `PutMetricData` | Chamada do SDK no código | Contadores simples em aplicações de longa duração | Adiciona latência e uma chamada de API a cada publicação; envie valores em lote |
| Embedded Metric Format (EMF) | Uma linha de log em JSON com um bloco de metadados `_aws` | Lambda e contêineres: métricas extraídas dos logs de forma assíncrona | Precisa seguir exatamente o esquema EMF |
| Filtro de métrica | Um padrão em um grupo de logs que conta as linhas que batem | Logs existentes, sem mudança de código | Só conta ou extrai valores dos logs; vale apenas para eventos novos |

O EMF é a resposta habitual para o Lambda: a função grava uma linha de log, o CloudWatch cria a métrica, e não há chamada de API síncrona no caminho da requisição.

### Instrumentação do X-Ray

Com o active tracing ligado, o Lambda cria o segmento da função. No código você adiciona:

- **Subsegmentos** em volta de chamadas importantes (o SDK do X-Ray aplica patch automaticamente nos clientes do SDK da AWS e HTTP, ou você abre um subsegmento manualmente).
- **Anotações**: pares chave-valor indexados (string, número, booleano) para filtrar traces, como `provider` e `customer_tier`. O X-Ray indexa até 50 anotações por trace.
- **Metadados**: quaisquer objetos extras, não indexados, para detalhes de depuração.

O AWS Distro for OpenTelemetry (ADOT) é um caminho alternativo de instrumentação que pode enviar traces ao X-Ray e métricas ao CloudWatch.

### Alarmes

Um **alarme** do CloudWatch observa uma métrica ou uma expressão de **metric math** (por exemplo falhas divididas pelo total) e muda de estado entre `OK`, `ALARM` e `INSUFFICIENT_DATA`. As configurações são: período, períodos de avaliação, pontos de dados para alarmar (M de N), limite e como tratar dados ausentes. As ações enviam uma notificação SNS, acionam o Auto Scaling ou ações do EC2, ou criam um OpsItem ou um incidente. **Alarmes compostos** combinam alarmes com AND e OR para reduzir o ruído. Alarme sobre sintomas que o usuário sente (taxa de falhas, percentis de latência), não apenas sobre CPU.

### Verificações de integridade e a direção atual do rastreamento

Um processo ativo e um aplicativo pronto são sinais diferentes. No Amazon EKS, uma sonda de liveness pode detectar um processo travado que precisa ser reiniciado. Uma sonda de readiness controla se um pod deve receber tráfego enquanto ainda inicializa ou aguarda uma dependência. Uma sonda de startup dá tempo para um contêiner de inicialização lenta antes que as verificações de liveness se apliquem. No ECS, verificações de integridade do contêiner e do balanceador ajudam a determinar se uma tarefa pode atender solicitações. Configure verificações que testem o comportamento relevante do aplicativo e evite uma verificação de dependência que marque todas as instâncias como não saudáveis durante uma interrupção breve de um serviço posterior.

A AWS anunciou que os SDKs do X-Ray e o daemon entraram em modo de manutenção em 25 de fevereiro de 2026, com lançamentos limitados a correções de segurança. A AWS recomenda instrumentação OpenTelemetry para aplicativos novos e existentes. O AWS Distro for OpenTelemetry pode exportar rastreamentos para o X-Ray. Ao manter código antigo, entenda como o SDK e o daemon coletam o contexto do rastreamento. Para instrumentação nova ou atualizações planejadas, use a orientação atual do OpenTelemetry e confira qual coletor e endpoint a carga de trabalho utiliza.

## Como funciona na prática

A equipe instrumenta o handler de checkout em Python:

```python
import json, time
from aws_xray_sdk.core import xray_recorder, patch_all

patch_all()  # traces boto3 and requests calls as subsegments

def emit_order_metric(provider, ok, duration_ms):
    print(json.dumps({
        "_aws": {
            "Timestamp": int(time.time() * 1000),
            "CloudWatchMetrics": [{
                "Namespace": "Checkout",
                "Dimensions": [["Provider"]],
                "Metrics": [
                    {"Name": "OrdersPlaced", "Unit": "Count"},
                    {"Name": "OrdersFailed", "Unit": "Count"},
                    {"Name": "PaymentLatency", "Unit": "Milliseconds"}
                ]
            }]
        },
        "Provider": provider,
        "OrdersPlaced": 1 if ok else 0,
        "OrdersFailed": 0 if ok else 1,
        "PaymentLatency": duration_ms
    }))

def handler(event, context):
    order = json.loads(event["body"])
    provider = choose_provider(order)
    xray_recorder.put_annotation("provider", provider)
    xray_recorder.put_annotation("customer_tier", order.get("tier", "standard"))
    start = time.time()
    ok = charge(order, provider)
    duration = int((time.time() - start) * 1000)
    emit_order_metric(provider, ok, duration)
    print(json.dumps({"level": "INFO", "message": "order processed",
                      "request_id": context.aws_request_id,
                      "order_id": order["id"], "provider": provider, "ok": ok}))
    return {"statusCode": 200 if ok else 502, "body": json.dumps({"ok": ok})}
```

`choose_provider` e `charge` são funções próprias da aplicação. Observe que `Provider` é uma dimensão (poucos valores), enquanto `order_id` aparece apenas na linha de log.

Um alarme sobre a taxa de falhas com metric math:

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-failure-rate \
  --evaluation-periods 3 --datapoints-to-alarm 2 --threshold 5 \
  --comparison-operator GreaterThanThreshold --treat-missing-data notBreaching \
  --alarm-actions arn:aws:sns:eu-west-1:111122223333:oncall \
  --metrics '[
    {"Id":"f","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersFailed"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"p","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersPlaced"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"rate","Expression":"100*f/(f+p)","Label":"Failure %","ReturnData":true}
  ]'
```

Para o app legado, que não pode mudar, um filtro de métrica conta as linhas `"level":"ERROR"` no grupo de logs dele, e um alarme observa essa contagem. O mesmo alarme é depois associado ao grupo de implantação do CodeDeploy, para que uma liberação que aumente a taxa de falhas sofra rollback.

## Armadilhas comuns

- **Dimensões de alta cardinalidade.** Cada ID de usuário vira uma métrica própria e a conta cresce. Coloque IDs em logs e anotações de trace, não em dimensões.
- **`PutMetricData` a cada requisição no Lambda.** Isso adiciona latência e chamadas de API. Use EMF.
- **Anotações versus metadados.** Só as anotações são indexadas para expressões de filtro. Coloque as chaves pesquisáveis em anotações.
- **Alarmes apenas sobre métricas de infraestrutura.** Os usuários sentem erros e latência. Alarme sobre taxas e percentis.
- **Alarmes ruidosos com um único ponto de dados.** Use M de N pontos de dados e alarmes compostos.
- **Registrar segredos ou números de cartão completos.** Mascare antes de gravar e use a proteção de dados de logs.

## Foco do exame

- Escolha entre `PutMetricData`, Embedded Metric Format e filtros de métrica.
- Conheça namespaces, dimensões, resolução e estatísticas, e evite dimensões de alta cardinalidade.
- Adicione anotações, metadados e subsegmentos do X-Ray, e saiba quais deles são pesquisáveis.
- Escreva logs estruturados em JSON com IDs de requisição e defina níveis de log.
- Configure alarmes com metric math, pontos de dados para alarmar, tratamento de dados ausentes e ações.

## Resumo

- Instrumente com logs, métricas e traces ligados por identificadores compartilhados.
- Logs em JSON com um ID de requisição tornam as consultas e a correlação fáceis.
- O EMF transforma uma linha de log em métrica personalizada sem chamada de API; filtros de métrica funcionam em logs existentes.
- Anotações do X-Ray são indexadas para pesquisa; metadados guardam detalhes extras.
- Alarmes sobre taxas voltadas ao usuário, com configurações de avaliação sensatas, detectam problemas e podem reverter implantações.
