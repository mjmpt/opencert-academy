---
id: dva3-l-4.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
lang: pt-br
title: 'Otimizando aplicações: cache, memória e concorrência do Lambda, e padrões de mensageria'
summary: 'Torne as aplicações mais rápidas e baratas: cache no API Gateway e no CloudFront, ajuste de memória do Lambda e concorrência provisionada, caminhos de leitura no DynamoDB e no ElastiCache, e processamento em lote e assíncrono com o SQS.'
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
  title: Understand the cache key (CloudFront)
  checked: 2026-12-13
  expect:
  - cache key
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
  title: Configure Lambda function memory
  checked: 2026-12-13
  expect:
  - memory
  - cpu
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency for a function
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-lambda-recommendations.html
  title: Viewing Lambda function recommendations (Compute Optimizer)
  checked: 2026-12-13
  expect:
  - lambda
  - memory
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - partial batch
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to identify optimization opportunities
  - Detect performance bottlenecks by using AWS services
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

:::brief Crescimento de tráfego eleva custo de computação e latência de cauda
A API do catálogo de produtos atende 2.000 requisições por segundo no pico. A maioria delas lê os mesmos 500 produtos populares. A fatura mensal mostra que o custo de leitura do Lambda e do DynamoDB cresce mais rápido que o tráfego, a latência p99 fica em 900 ms depois de cada implantação, e uma função de importação noturna estoura o tempo limite com arquivos grandes. O chamado do gerente de engenharia diz: "Reduza em um terço o custo do catálogo e mantenha o p99 abaixo de 300 ms, sem reescrever tudo." Esta lição cobre as ferramentas de otimização que se espera que um desenvolvedor conheça e como medir o efeito delas.
:::

## Otimizar com cache, ajuste de memória Lambda, concorrência e mensageria

### Meça primeiro

A otimização começa com dados: métricas do CloudWatch (`Duration`, `ConcurrentExecutions` e `Throttles` do Lambda; `Latency`, `CacheHitCount` e `CacheMissCount` do API Gateway; capacidade consumida do DynamoDB), traces do X-Ray para ver onde o tempo é gasto, e as linhas `REPORT` do Lambda para a memória usada e a duração da inicialização. O AWS Compute Optimizer analisa funções Lambda e recomenda tamanhos de memória com base no histórico delas.

### Camadas de cache

| Camada | O que armazena em cache | Configurações principais | Melhor para |
|---|---|---|---|
| CloudFront | Respostas HTTP nos pontos de borda | Política de cache (TTL, chave de cache: cabeçalhos, cookies, parâmetros de consulta) | Respostas GET públicas e cacheáveis, ativos estáticos |
| Cache do API Gateway (estágio de REST API) | Respostas de endpoints por estágio | TTL padrão de 300 s, máximo de 3600 s; parâmetros da chave de cache; capacidade | Chamadas de API repetidas e idênticas |
| ElastiCache (Redis OSS, Valkey, Memcached) | Qualquer dado que o seu código grave ali | TTL, política de remoção, tamanho do cluster | Sessões, resultados calculados, resultados de consultas ao banco |
| DynamoDB Accelerator (DAX) | Itens e resultados de consultas do DynamoDB | TTL do cache de itens e de consultas | Tabelas do DynamoDB com muitas leituras, leituras em microssegundos |
| Cache na função | Dados em variáveis globais de um ambiente de execução do Lambda | Expiração definida por você | Configurações, tokens, buscas pequenas reutilizadas entre invocações |

O cache do API Gateway se aplica por padrão aos métodos `GET` quando você o ativa em um estágio, é cobrado por hora conforme o tamanho do cache e funciona em regime de melhor esforço. Os clientes podem enviar `Cache-Control: max-age=0` para ignorar o cache, mas só se você permitir e autorizar isso. A **chave de cache** decide o que torna duas requisições "iguais": inclua apenas os parâmetros que mudam a resposta, ou a taxa de acerto despenca.

### Memória e CPU do Lambda

O Lambda dá à função CPU proporcional à configuração de memória (de 128 MB a 10.240 MB). Uma função limitada por CPU que roda 1.000 ms com 512 MB pode rodar em 300 ms com 1.536 MB, o que pode custar o mesmo ou menos, porque você paga memória multiplicada pela duração. Ajuste com testes reais ou com o Compute Optimizer. A arquitetura `arm64` (AWS Graviton) costuma oferecer melhor relação preço-desempenho para o mesmo código.

### Cold starts e concorrência

Um **cold start** acontece quando o Lambda cria um novo ambiente de execução: ele baixa o código, inicia o runtime e roda o seu código de inicialização. Formas de reduzir o efeito:

- Mantenha o pacote pequeno e faça a configuração cara (clientes do SDK, conexões) uma única vez, fora do handler.
- **Concorrência provisionada** mantém um número definido de ambientes inicializados em uma versão ou alias. Ela elimina cold starts para essa capacidade e é cobrada enquanto estiver configurada. O Application Auto Scaling pode agendá-la para os horários de pico.
- **SnapStart** (para runtimes compatíveis, como Java, Python e .NET) cria um snapshot de um ambiente inicializado quando você publica uma versão e restaura a partir dele.

A **concorrência reservada** é diferente: ela separa capacidade para uma função e também a limita, o que protege um banco de dados downstream de chamadas paralelas demais. Definir a concorrência reservada como 0 interrompe todas as invocações de uma função.

### Processamento assíncrono e em lote

Nem toda requisição precisa terminar no caminho da requisição do usuário. Coloque trabalhos lentos (processamento de imagens, e-mails, importações) em uma **fila SQS** ou no EventBridge e responda rapidamente. Com o SQS como origem de eventos do Lambda:

- **Tamanho do lote** e **janela de lote** permitem que uma invocação processe muitas mensagens, reduzindo invocações e custo.
- **Respostas de lote parcial** (`ReportBatchItemFailures`) devolvem apenas os IDs das mensagens que falharam, então as mensagens bem-sucedidas não são reprocessadas.
- O **tempo de visibilidade** da fila deve ser de pelo menos seis vezes o tempo limite da função mais a janela máxima de processamento em lote, conforme a orientação do Lambda para origens SQS.
- A concorrência máxima do mapeamento de origem de eventos limita a velocidade com que a fila é esvaziada.

Trabalhos grandes podem ser divididos com o Step Functions (Distributed Map para muitos itens), em vez de uma única invocação longa do Lambda.

### Otimização do acesso a dados

- DynamoDB: use `Query` com chaves, não `Scan`; busque apenas os atributos necessários (`ProjectionExpression`); use `BatchGetItem`; modele as chaves para distribuir a carga; use leituras eventualmente consistentes onde for aceitável (metade do custo das leituras fortemente consistentes).
- S3: use leituras por intervalo de bytes e upload em múltiplas partes para objetos grandes; use o CloudFront na frente do conteúdo estático.
- Reutilize conexões HTTP (keep-alive) nos clientes do SDK.

### Assistência de IA para decisões de otimização

A DVA-C03 inclui ferramentas de IA da AWS para encontrar oportunidades de otimização. Um assistente de programação pode revisar um caminho de código lento e sugerir uma refatoração, enquanto uma recomendação de serviço da AWS pode apontar uma configuração de recurso para medir. Trate cada resultado como uma hipótese. Confirme o caminho de solicitação afetado, estabeleça uma linha de base de latência, erros, taxa de transferência e custo e altere um fator por vez. Repita a carga com entradas representativas e compare o resultado. Uma função mais curta não é automaticamente mais barata se aumentar novas tentativas, memória ou chamadas a dependências.

No Lambda, compare a duração e a duração faturável com as configurações de memória e arquitetura. Em serviços de contêiner, examine o uso de CPU e memória, as reinicializações de tarefas e o tempo de resposta do balanceador. Em filas, analise a idade da mensagem mais antiga e as contagens de recebimento antes de alterar o tamanho do lote ou a simultaneidade. Uma recomendação é útil quando gera uma melhoria medida que preserva a correção e o nível de serviço exigido.

O AWS Quick pode pedir ao Kiro que refatore um módulo. Revise a alteração proposta, execute a mesma carga e compare as medições com a linha de base antes de aceitá-la.

## Medir latência p95/p99 e custo antes e depois de cada alteração

A equipe mede e depois muda uma coisa por vez.

**1. Colocar em cache as leituras mais acessadas.** O endpoint de detalhe de produto `GET /products/{id}` muda raramente. A equipe ativa o cache do estágio do API Gateway com TTL de 300 segundos e a chave de cache apenas no parâmetro de caminho `id`:

```bash
aws apigateway update-stage --rest-api-id a1b2c3d4e5 --stage-name prod \
  --patch-operations \
    op=replace,path=/cacheClusterEnabled,value=true \
    op=replace,path=/cacheClusterSize,value=0.5 \
    op=replace,path=/*/*/caching/ttlInSeconds,value=300
```

O `CacheHitCount` mostra 85 por cento de acertos depois de uma hora, e as invocações do Lambda para esse caminho caem na mesma proporção.

**2. Ajustar a memória.** Um teste com o mesmo evento em tamanhos diferentes:

| Memória | Duração média | Custo relativo por invocação |
|---|---|---|
| 512 MB | 820 ms | 1,00 |
| 1.024 MB | 390 ms | 0,95 |
| 1.769 MB | 240 ms | 1,01 |

Eles escolhem 1.024 MB em `arm64`: mais rápido e um pouco mais barato.

**3. Eliminar cold starts no pico.** Concorrência provisionada de 50 no alias `live`, agendada com o Application Auto Scaling das 08:00 às 20:00:

```bash
aws lambda put-provisioned-concurrency-config --function-name catalog \
  --qualifier live --provisioned-concurrent-executions 50
```

**4. Corrigir a importação noturna.** A importação agora grava as linhas de cada arquivo no SQS em lotes; uma função consumidora lê lotes de 100 com uma janela de lote de 10 segundos e informa as falhas parciais:

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            upsert_product(json.loads(record["body"]))
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

Resultado depois de duas semanas: p99 de 210 ms, e o custo de leitura do Lambda e do DynamoDB caiu 38 por cento.

:::predict Por que aumentar a memória da Lambda pode às vezes reduzir o custo total por invocação?
Mais memória adiciona CPU proporcional, podendo encurtar a duração o bastante para reduzir os GB-segundos faturados.
:::

:::warning Evitar ajustar várias variáveis ao mesmo tempo sem linha base
- **Otimizar sem medir.** Use métricas, traces e o Compute Optimizer antes e depois de cada mudança.
- **Supor que menos memória é mais barato.** Mais memória pode terminar mais rápido e custar menos. Teste.
- **Uma chave de cache com todos os cabeçalhos e parâmetros de consulta.** A taxa de acerto cai para quase zero. Inclua apenas o que muda a resposta.
- **Confundir concorrência reservada e provisionada.** A reservada limita e garante capacidade; a provisionada pré-inicializa ambientes para eliminar cold starts.
- **Repetir o lote inteiro.** Sem respostas de lote parcial, uma mensagem ruim faz o lote inteiro ser processado de novo.
- **Armazenar em cache dados que precisam estar atualizados ou que são por usuário, sem o usuário na chave.** Um usuário pode ver os dados de outro. Não armazene em cache respostas personalizadas sem a chave certa, ou não as armazene de forma alguma.
:::

:::exam-lens Relacionar gargalos a cache, batching ou dimensionamento
- Escolha a camada de cache (CloudFront, cache do API Gateway, ElastiCache, DAX, na função) para um cenário, e defina TTLs e chaves de cache.
- Ajuste a memória, a arquitetura e o código de inicialização do Lambda para reduzir duração e custo.
- Distinga concorrência reservada, concorrência provisionada e SnapStart.
- Mova trabalhos lentos para o processamento assíncrono com o SQS, e use lotes e respostas de lote parcial.
- Otimize o acesso a dados no DynamoDB e no S3.

Pontos principais:

- Meça com métricas, traces e o Compute Optimizer antes de mudar qualquer coisa.
- Coloque em cache na borda, na API, em armazenamentos em memória ou na função, com chaves de cache cuidadosas.
- A memória do Lambda define a CPU; a configuração mais barata muitas vezes não é a menor.
- A concorrência provisionada e o SnapStart reduzem cold starts; a concorrência reservada limita e protege.
- Filas assíncronas, lotes e respostas de lote parcial tornam o trabalho em segundo plano mais rápido e barato.
:::
