---
id: dva3-l-1.3d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: pt-br
title: Estratégias de cache com Amazon ElastiCache e DynamoDB Accelerator
summary: Estratégias de carregamento sob demanda, write-through e TTL, mecanismos do ElastiCache, DAX para DynamoDB, e onde mais o cache se encaixa na AWS.
sources:
- url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
  title: Caching strategies (Amazon ElastiCache)
  checked: 2026-12-13
  expect:
  - lazy loading
  - write-through
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html
  title: In-memory acceleration with DynamoDB Accelerator (DAX)
  checked: 2026-12-13
  expect:
  - dax
  - microsecond
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
---

:::brief Consultas intensas ao catálogo elevam a CPU do banco durante promoções
Um site de notícias lê os mesmos 2.000 artigos populares de um banco de dados milhares de vezes por minuto. A CPU do banco está em 80 por cento e os tempos de página dobraram. Os editores também reclamam que, depois que corrigem um erro de digitação, o texto antigo continua aparecendo por uma hora. Um cache vai resolver a carga, mas a estratégia errada traz dados desatualizados, um cold start depois de uma reinicialização ou um cache cheio de artigos que ninguém lê. Você vai escolher uma estratégia de cache e um serviço.
:::

## Comparar Amazon ElastiCache e DynamoDB Accelerator (DAX)

### Por que usar cache

Um **cache** mantém dados lidos com frequência em memória rápida, perto da aplicação. Ele reduz a carga de leitura sobre o banco de dados, corta a latência de milissegundos para microssegundos ou menos de um milissegundo, e baixa o custo. O preço é a **desatualização** (o cache pode divergir do banco) e mais peças em movimento. O cache funciona melhor para dados lidos com frequência, que mudam raramente e que toleram ficar desatualizados por pouco tempo.

### Amazon ElastiCache

O Amazon ElastiCache é um armazenamento gerenciado em memória. Ele suporta mecanismos compatíveis com **Valkey** e **Redis OSS**, e com o **Memcached**. No contexto da prova:

| | Redis OSS / Valkey | Memcached |
|---|---|---|
| Estruturas de dados | Strings, hashes, listas, conjuntos, conjuntos ordenados, streams | Chave-valor simples |
| Persistência e replicação | Sim (réplicas, failover Multi-AZ, snapshots) | Não |
| Multithread | Não é o ponto principal | Sim, escala entre núcleos |
| Uso típico | Sessões, placares, pub/sub, cache rico | Cache simples de objetos, em grande escala |

Se você precisa de replicação, failover automático, backups ou estruturas como conjuntos ordenados, escolha o mecanismo compatível com Redis. Se só precisa de um cache simples de objetos, particionado horizontalmente, o Memcached funciona. O ElastiCache fica dentro da sua VPC. Os clientes se conectam pelo endpoint do cluster, e o grupo de segurança precisa permitir a aplicação.

### Estratégias de cache

A documentação do ElastiCache descreve estas:

1. **Carregamento sob demanda** (lazy loading, também chamado de cache-aside): a aplicação consulta o cache primeiro. Em um **acerto** (hit), ela devolve o valor. Em uma **falta** (miss), lê o banco, grava o valor no cache e o devolve. Só os dados solicitados acabam no cache, e uma falha do cache é suportável, porque a aplicação volta para o banco. Desvantagens: a primeira requisição é mais lenta (uma falta custa três viagens), e os dados podem ficar desatualizados, porque nada atualiza o cache quando o banco muda.
2. **Write-through** (gravação direta): sempre que a aplicação grava no banco, ela também grava no cache. Isso pode manter os dois armazenamentos alinhados quando ambas as gravações têm sucesso. Uma falha entre a gravação no banco e no cache ainda pode deixar dados desatualizados ou ausentes. Invalide ou corrija a chave se qualquer gravação falhar. Desvantagens: uma penalidade na gravação, muitos dados que talvez nunca sejam lidos, e um nó de cache novo ou reiniciado fica vazio até que algo seja gravado, por isso normalmente essa estratégia é combinada com o carregamento sob demanda.
3. **TTL** (time to live, tempo de vida): cada item em cache expira depois de um tempo definido. Combinado com o carregamento sob demanda, ele limita a desatualização: mesmo que o cache não seja invalidado, o item é renovado depois do TTL. Escolha o TTL pelo tempo em que dados desatualizados são aceitáveis (segundos para preços, horas para o texto de um artigo).

Uma combinação comum é carregamento sob demanda mais TTL, com **invalidação** explícita (apagar a chave) quando a aplicação atualiza o dado. Use TTLs com jitter para que milhares de chaves não expirem no mesmo instante e criem uma **avalanche (thundering herd)** sobre o banco.

### DynamoDB Accelerator (DAX)

O **DAX** é um cache em memória totalmente gerenciado, **feito para o DynamoDB**. Ele fica entre a aplicação e o DynamoDB e atende leituras eventualmente consistentes em **microssegundos**, mesmo com milhões de requisições por segundo. É compatível com a API: você troca o cliente do DynamoDB pelo cliente do DAX e mantém as mesmas chamadas. Ele tem um **cache de itens** (para `GetItem` e `BatchGetItem`) e um **cache de consultas** (para resultados de `Query` e `Scan`). As gravações passam pelo DAX até o DynamoDB (comportamento de write-through). Leituras fortemente consistentes e leituras transacionais ignoram o cache e vão para o DynamoDB. O DAX não ajuda cargas com muitas gravações nem aplicações que precisam de consistência forte. Para cachear um banco relacional ou resultados calculados arbitrários, use o ElastiCache.

### Outros caches na AWS

- **Cache do API Gateway** (APIs REST): um cache por estágio, com TTL, indexado pela requisição, que evita chamar o back-end.
- **Amazon CloudFront**: guarda conteúdo em pontos de borda perto dos usuários, com base em uma chave de cache e um TTL (veja as lições de otimização).
- **Cache na aplicação**: um mapa local dentro do processo para dados pequenos e raramente alterados, como configurações, com o limite de que cada instância tem a sua própria cópia. No Lambda, uma variável fora do handler funciona como cache por ambiente.
- **Amazon S3 mais CloudFront** para ativos estáticos.

**Cachear dados por usuário sob uma chave compartilhada.** Um usuário vê os dados de outro. Inclua o usuário ou o tenant na chave.

## Aplicar cache-aside, write-through e invalidação por TTL

Implemente o carregamento sob demanda com TTL e invalidação. O exemplo usa o cliente `redis` do Python com um endpoint do ElastiCache:

```python
import json, random
import redis                      # works with Valkey and Redis OSS engines

cache = redis.Redis(host="articles.abc123.use1.cache.amazonaws.com",
                    port=6379, ssl=True, decode_responses=True)

BASE_TTL = 3600

def get_article(article_id: str) -> dict:
    key = f"article:{article_id}"
    cached = cache.get(key)
    if cached:                                   # hit
        return json.loads(cached)
    article = load_from_database(article_id)     # miss: read the source of truth
    ttl = BASE_TTL + random.randint(0, 300)      # jitter avoids synchronized expiry
    cache.setex(key, ttl, json.dumps(article))
    return article

def update_article(article_id: str, data: dict) -> None:
    save_to_database(article_id, data)
    cache.delete(f"article:{article_id}")        # invalidate so editors see fixes at once
```

A correção de digitação dos editores agora aparece imediatamente, porque `update_article` apaga a chave. Se preferir write-through, troque a exclusão por `cache.setex(f"article:{article_id}", BASE_TTL, json.dumps(data))` depois da gravação no banco.

Crie o cluster (grupo de replicação compatível com Redis, com uma réplica para failover):

```bash
aws elasticache create-replication-group \
  --replication-group-id articles \
  --replication-group-description "article cache" \
  --engine valkey --cache-node-type cache.t4g.small \
  --num-cache-clusters 2 --automatic-failover-enabled \
  --transit-encryption-enabled --at-rest-encryption-enabled
```

Para um catálogo de produtos apoiado no DynamoDB, você criaria um cluster DAX e mudaria apenas a construção do cliente. Por exemplo, com o pacote `amazondax` em Python:

```python
import amazondax
dax = amazondax.AmazonDaxClient.resource(endpoint_url="daxs://catalog.abc123.dax-clusters.eu-west-1.amazonaws.com")
table = dax.Table("Products")
item = table.get_item(Key={"sku": "A-100"})["Item"]   # served from the item cache when present
```

Meça depois: acompanhe a taxa de acertos do cache, as remoções (evictions) e a carga de leitura do banco. Uma taxa de acertos baixa significa que o TTL é curto demais, que as chaves são específicas demais, ou que o conjunto de trabalho não cabe na memória.

:::predict Um catálogo no DynamoDB precisa de latência em microssegundos com mínima mudança de código. Qual cache se encaixa melhor?
DynamoDB Accelerator (DAX) fornece um cache em memória compatível com a API projetado especificamente para DynamoDB.
:::

:::warning Evitar armazenar em cache dados altamente mutáveis sem estratégia
- **Nenhum plano de invalidação.** Os usuários veem dados desatualizados até o TTL acabar. Apague ou atualize as chaves nas gravações, e escolha um TTL que combine com a tolerância do negócio.
- **Cache sem TTL.** O cache enche de dados desatualizados e não usados, e remove chaves úteis.
- **TTLs idênticos para muitas chaves.** Uma expiração em massa envia um pico ao banco. Adicione jitter.
- **Usar DAX para leituras fortemente consistentes.** Essas leituras ignoram o cache e não ganham nada.
- **Usar o cache como única cópia.** Caches são descartáveis. O banco continua sendo a fonte da verdade.
- **Colocar o ElastiCache fora do caminho de rede da aplicação.** Ele é exclusivo da VPC. Uma função Lambda precisa estar na VPC (com uma rota até ele) para alcançá-lo.
:::

:::exam-lens Escolher DAX para leituras em microssegundos no DynamoDB versus ElastiCache
- Escolha carregamento sob demanda, write-through ou TTL a partir das necessidades declaradas (frescor, custo de gravação, resiliência a falhas do cache).
- Escolha DAX para acesso ao DynamoDB com muitas leituras e consistência eventual, e o ElastiCache para outros bancos ou estruturas mais ricas.
- Escolha entre compatível com Redis e Memcached pela necessidade de replicação, persistência e tipos de dados.
- Reconheça onde o cache do API Gateway ou do CloudFront tira carga do back-end.
- Identifique problemas de desatualização, de cache frio e de avalanche.

Pontos principais:

- Caches trocam frescor por velocidade e alívio do banco.
- O carregamento sob demanda preenche o cache conforme a necessidade. O write-through mantém o cache atual ao custo de uma gravação extra. Um TTL limita a desatualização.
- O ElastiCache oferece mecanismos compatíveis com Valkey e Redis OSS, e com Memcached. O DAX é o cache específico do DynamoDB, compatível com a API.
- Leituras fortemente consistentes ignoram o DAX.
- Invalide na gravação, coloque jitter nos TTLs e use chaves corretas para o cache.
:::
