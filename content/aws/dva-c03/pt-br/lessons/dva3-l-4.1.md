---
id: dva3-l-4.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.1
lang: pt-br
title: 'Análise de causa raiz: CloudWatch Logs Insights, métricas e traces do AWS X-Ray'
summary: 'Descubra por que uma aplicação falha: leia erros do Lambda e do API Gateway, consulte logs com o CloudWatch Logs Insights, acompanhe requisições com mapas de serviço e traces do AWS X-Ray, e interprete códigos de erro HTTP e de serviços comuns.'
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-enabling-xray.html
  title: "Set up AWS X-Ray with API Gateway REST APIs"
  checked: 2026-12-23
  expect: ["REST APIs", "active tracing"]
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html
  title: Analyzing log data with CloudWatch Logs Insights
  checked: 2026-12-13
  expect:
  - logs insights
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax.html
  title: CloudWatch Logs Insights query syntax
  checked: 2026-12-13
  expect:
  - filter
  - stats
- url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
  title: What is AWS X-Ray?
  checked: 2026-12-13
  expect:
  - trace
  - segment
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-concepts.html
  title: AWS X-Ray concepts
  checked: 2026-12-13
  expect:
  - annotations
  - subsegment
- url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
  title: Sending Lambda function logs to CloudWatch Logs
  checked: 2026-12-13
  expect:
  - log group
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html
  title: Throttle requests to your REST APIs (API Gateway)
  checked: 2026-12-13
  expect:
  - throttl
  - '429'
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to analyze errors and to generate troubleshooting suggestions
  - Interpret application metrics, logs, and traces
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/troubleshooting.html
  title: Troubleshooting CloudFormation
  checked: 2026-12-13
  expect:
  - stack events
  - failure event
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding

---

:::brief Timeouts 504 intermitentes cruzam API Gateway, Lambda e DynamoDB
Às 09:40, a fila de suporte se enche de chamados "falha no checkout". O painel do API Gateway mostra erros 5xx subindo de quase zero para 8 por cento, e a latência p99 saltando de 300 ms para 6 segundos. Nada foi implantado hoje. O desenvolvedor de plantão precisa achar a causa antes da chamada de incidente às 10:30: é o código, uma dependência, uma cota ou dados ruins? Esta lição percorre as evidências que a AWS oferece e como lê-las rapidamente.
:::

## Correlacionar CloudWatch Logs Insights, métricas e traces AWS X-Ray

### Comece pelos sintomas e depois restrinja

Uma análise de causa raiz vai do sintoma visível ao usuário até o componente que falhou e, depois, até o motivo. Na AWS, as principais fontes de evidência são:

- **Métricas do CloudWatch**: contagens e durações por serviço (API Gateway `5XXError`, `4XXError`, `Latency`, `IntegrationLatency`; Lambda `Errors`, `Throttles`, `Duration`, `ConcurrentExecutions`; DynamoDB `ThrottledRequests`, `ConsumedReadCapacityUnits`; SQS `ApproximateAgeOfOldestMessage`).
- **Logs do CloudWatch**: o que o código e os serviços gravaram. Cada função Lambda grava no grupo de logs `/aws/lambda/<function-name>`, com um stream de log por ambiente de execução. O Lambda adiciona linhas `START`, `END` e `REPORT`; a linha `REPORT` mostra a duração, a duração cobrada, a memória usada e a duração da inicialização em cold starts.
- **Traces do AWS X-Ray**: o caminho de uma única requisição pelos serviços, com o tempo de cada segmento.
- **AWS CloudTrail**: quem mudou o quê na conta (uma permissão apagada, uma configuração alterada).

### Lendo a latência do API Gateway

`Latency` é o tempo total que o API Gateway leva para responder. `IntegrationLatency` é o tempo gasto no backend (por exemplo o Lambda). Se as duas sobem juntas, o backend está lento. Se só `Latency` sobe, olhe para o próprio API Gateway: authorizers, templates de mapeamento, limitação de taxa. As integrações REST do API Gateway expiram depois de um tempo máximo de integração (29 segundos por padrão), e o cliente vê isso como um 504.

### Códigos de erro comuns e o que costumam significar

| Código ou erro | Onde | Causa habitual |
|---|---|---|
| 400 Bad Request | API Gateway, SDK | Entrada inválida, falha na validação da requisição |
| 403 Forbidden / AccessDenied | API Gateway, qualquer serviço | Permissão do IAM ausente, authorizer negou, política de recurso errada, bloqueio do WAF |
| 404 Not Found | API Gateway | Caminho ou estágio errado, API não reimplantada |
| 429 Too Many Requests | API Gateway | Limitação de taxa por conta, estágio, método ou limites do plano de uso |
| 500 Internal Server Error | API Gateway com Lambda | O Lambda devolveu um erro não tratado ou uma resposta de proxy malformada |
| 502 Bad Gateway | API Gateway com proxy Lambda | Resposta da função fora do formato esperado |
| 503 / 504 | API Gateway | Backend indisponível ou tempo esgotado na integração |
| `ThrottlingException`, `ProvisionedThroughputExceededException` | Chamadas do SDK | Cota do serviço ou capacidade do DynamoDB excedida; tente de novo com backoff |
| `TooManyRequestsException` | Invoke do Lambda | Limite de concorrência atingido |
| `Task timed out after N seconds` | Logs do Lambda | A função atingiu o tempo limite, muitas vezes esperando uma dependência lenta |

### CloudWatch Logs Insights

O Logs Insights roda consultas sobre um ou mais grupos de logs em um intervalo de tempo. Os comandos são encadeados com pipe: `fields`, `filter`, `stats`, `sort`, `limit`, `parse`. Ele descobre os campos de logs em JSON automaticamente, e, para o Lambda, expõe `@duration`, `@billedDuration`, `@maxMemoryUsed`, `@initDuration` e `@requestId` a partir das linhas `REPORT`. Logs estruturados em JSON facilitam muito as consultas em comparação com texto livre.

### AWS X-Ray

O X-Ray coleta **traces**. Um trace acompanha uma requisição (identificada por um ID de trace passado no cabeçalho `X-Amzn-Trace-Id`) e é formado por **segmentos** (um por serviço que tratou a requisição) e **subsegmentos** (chamadas a serviços downstream, como um `PutItem` no DynamoDB ou uma chamada HTTP a uma API de parceiro). **Anotações** são pares chave-valor indexados que você pode usar em filtros (por exemplo `customer_tier = "gold"`); **metadados** são dados extras que não são indexados. O **mapa de serviços** (trace map) desenha cada serviço e a taxa de erro e de latência entre eles, então um nó vermelho aponta para a dependência que falha. **Regras de amostragem** decidem quantas requisições são rastreadas (por padrão, a primeira requisição de cada segundo e uma porcentagem das demais).

Para rastrear o Lambda, ative o **active tracing** da função; para uma API REST do API Gateway, ative o rastreamento do X-Ray no estágio. As chamadas downstream do SDK da AWS aparecem como subsegmentos quando o SDK está instrumentado (SDK do X-Ray ou AWS Distro for OpenTelemetry).

### Outras verificações rápidas

- **Mudanças recentes**: histórico de eventos do CloudTrail para `UpdateFunctionConfiguration`, `PutRolePolicy`, `UpdateTable` e similares.
- **Cotas**: console do Service Quotas e a métrica `Throttles` do Lambda.
- **Filas de mensagens mortas e destinos de falha**: as mensagens ali mostram quais entradas falharam.

### Evidências de implantação e assistência de IA para solução de problemas

Quando um lançamento falhar, colete a saída do serviço antes de alterar o código. No CodeBuild, identifique a fase com falha e abra o log de compilação e o relatório de testes. No CodeDeploy, examine o status da implantação, o evento do ciclo de vida e os logs do agente ou da função associados ao evento. Em uma implantação do CloudFormation, leia os eventos da pilha para encontrar o primeiro recurso com falha e o motivo registrado. No ECS, compare os eventos do serviço com o motivo de parada da tarefa e o fluxo de logs do contêiner. Preserve o identificador e o horário da implantação para comparar esses registros com o rastreamento do aplicativo.

A DVA-C03 inclui ferramentas de IA da AWS que analisam erros e sugerem etapas de solução de problemas. Um assistente pode resumir um trecho de erro ou explicar uma causa provável. Forneça somente o contexto mínimo aprovado e verifique a sugestão nos logs, métricas, rastreamento e documentação do serviço. Reproduza o problema ou teste a correção proposta em um ambiente que não seja de produção. Uma explicação gerada é uma pista para a investigação. As evidências e uma alteração controlada permitem determinar a causa raiz.

O AWS Quick pode delegar a análise ou depuração de código ao Kiro. Compartilhe um trecho de erro sanitizado e a função relevante; depois verifique cada sugestão nos logs, métricas, rastreamentos e na documentação dos serviços da AWS.

```oca-walkthrough
{
  "id": "dva3-l-4-1-observability-flow",
  "mode": "flow",
  "platform": "CloudWatch and AWS X-Ray",
  "title": "Rastreando uma requisição lenta entre serviços AWS",
  "caption": "IDs de trace correlacionam logs, métricas e segmentos entre saltos distribuídos.",
  "trademark": "Diagrama ilustrativo baseado na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "nodes": [
    {
      "id": "apigw",
      "label": "API Gateway",
      "sub": "Adiciona header de trace"
    },
    {
      "id": "lambda",
      "label": "Lambda",
      "sub": "Segmento do handler"
    },
    {
      "id": "ddb",
      "label": "DynamoDB",
      "sub": "Latência de subsegmento"
    },
    {
      "id": "xray",
      "label": "X-Ray & Logs",
      "sub": "Visão de causa raiz"
    }
  ],
  "steps": [
    {
      "label": "1. Trace inicia na borda",
      "note": "O API Gateway anexa o header de ID de trace na entrada.",
      "activeNodes": [
        "apigw"
      ]
    },
    {
      "label": "2. Lambda registra segmento",
      "note": "O rastreamento ativo captura tempo de inicialização e execução.",
      "activeNodes": [
        "lambda"
      ]
    },
    {
      "label": "3. Capturar subsegmento downstream",
      "note": "O SDK instrumentado registra latência e retentativas do DynamoDB.",
      "activeNodes": [
        "ddb"
      ]
    },
    {
      "label": "4. Correlacionar no X-Ray e Logs",
      "note": "Filtre traces lentos e veja logs estruturados usando o mesmo request ID.",
      "activeNodes": [
        "xray"
      ]
    }
  ]
}
```

## Isolar segmentos lentos de destino frente ao tempo da função

O desenvolvedor de plantão analisa as evidências em ordem.

**1. Métricas.** O `IntegrationLatency` do API Gateway sobe junto com o `Latency`, então o backend está lento. Os `Errors` do Lambda subiram, os `Throttles` estão em zero, e o `Duration` da função de checkout está perto do tempo limite de 6 segundos.

**2. Logs Insights** em `/aws/lambda/checkout` na última hora:

```
fields @timestamp, @requestId, @message
| filter @message like /Task timed out/ or level = "ERROR"
| sort @timestamp desc
| limit 50
```

A maioria dos erros é `Task timed out after 6.00 seconds`. Uma segunda consulta compara as durações a cada cinco minutos:

```
filter @type = "REPORT"
| stats avg(@duration), max(@duration), count(*) by bin(5m)
```

As durações subiram bruscamente às 09:38.

**3. X-Ray.** O mapa de serviços mostra a função de checkout em amarelo e uma aresta vermelha para o endpoint HTTP externo `payments.partner.example`. Um trace de uma requisição com falha mostra um subsegmento de 5,8 segundos na chamada ao parceiro. Filtrar os traces pela anotação `payment_provider = "partner-a"` confirma que todas as requisições lentas usam esse provedor.

**4. Conclusão e ação.** A API do parceiro está lenta, a função espera até o próprio tempo limite, e o API Gateway devolve 5xx. A equipe reduz o timeout do cliente HTTP para 2 segundos com uma nova tentativa, devolve uma resposta de "tente novamente" em vez de travar, e ativa o provedor de backup por meio de uma chave de funcionalidade. A latência cai em minutos. Ações de acompanhamento: um alarme na latência das chamadas ao parceiro e um circuit breaker.

Em outro incidente, um pico de 429, a análise começaria nas configurações de limitação de taxa do API Gateway e nos planos de uso; uma `ProvisionedThroughputExceededException` nos logs apontaria para a capacidade do DynamoDB ou para uma chave de partição muito concentrada (hot partition).

:::predict Uma API mostra latência p99 alta com p50 normal. Qual ferramenta revela qual chamada downstream travou?
O rastreamento distribuído AWS X-Ray mostra a latência segmento a segmento entre API Gateway, Lambda e serviços AWS.
:::

:::warning Evitar deduzir a causa raiz a partir de uma média agregada
- **Ler só a mensagem de erro do código.** "Timed out" é o sintoma; os traces mostram qual chamada estava esperando.
- **Aumentar o timeout do Lambda como solução.** Isso esconde a dependência lenta e faz os usuários esperarem mais. Defina os timeouts do cliente abaixo do timeout da função.
- **Logs em texto livre.** São difíceis de consultar. Grave logs em JSON com um ID de requisição e campos principais.
- **Rastreamento desligado em produção.** Ative o X-Ray com amostragem, para que os traces existam quando um incidente começar.
- **Confundir 403 e 429.** 403 é permissão ou authorizer; 429 é limitação de taxa.
- **Ignorar mudanças recentes de configuração.** Verifique o CloudTrail mesmo quando "nada foi implantado".
:::

:::exam-lens Escolher consultas Logs Insights, métricas ou X-Ray por sintoma
- Leia métricas e logs do CloudWatch para localizar um componente com falha, incluindo as linhas `REPORT` do Lambda.
- Escreva consultas simples do Logs Insights com `filter`, `stats` e `bin`.
- Use mapas de serviços, traces, segmentos, subsegmentos e anotações do X-Ray para encontrar chamadas lentas ou com falha.
- Interprete códigos de status HTTP do API Gateway e exceções comuns do SDK.
- Distinga problemas de limitação de taxa, de permissão, de timeout e de resposta malformada.

Pontos principais:

- Trabalhe do sintoma até o componente e depois até a causa, usando métricas, logs, traces e CloudTrail.
- `Latency` versus `IntegrationLatency` no API Gateway indica se o backend está lento.
- O Logs Insights consulta logs estruturados com rapidez; os campos `REPORT` do Lambda mostram duração e memória.
- Os traces do X-Ray e o mapa de serviços mostram qual chamada downstream falha ou espera.
- Corrija a causa (timeouts, novas tentativas, capacidade, permissões), não apenas o sintoma.
:::
