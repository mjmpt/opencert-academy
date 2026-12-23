---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: pt-br
title: "Projeto multicamadas, cache, aceleração na borda e réplicas de leitura"
summary: "Escolha um caminho de leitura na borda, na aplicação ou no banco de dados com base em latência, atualidade e risco de compartilhar a resposta errada."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the CloudFront cache key"
    checked: 2026-12-23
    expect: ["cache key", "query strings"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html
    title: "Use managed CloudFront cache policies"
    checked: 2026-12-23
    expect: ["cachingdisabled", "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-how-origin-request-policies-and-cache-policies-work-together.html
    title: "How CloudFront origin request policies and cache policies work together"
    checked: 2026-12-23
    expect: ["origin request policy", "cache key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html
    title: "AWS CLI reference: cloudfront get-cache-policy"
    checked: 2026-12-23
    expect: ["cachepolicyconfig", "minTTL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["asynchronous", "read replica"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Um lançamento de produto sobrecarrega o caminho de leitura da loja
Um varejista serve fotos de produtos, estimativas de estoque e uma página de pedidos autenticada por meio de uma única camada de aplicação. Um lançamento internacional aumenta a latência e esgota o pool de conexões do banco de dados. O ticket de mudança pede leituras mais rápidas do catálogo público preservando o estoque mais recente no checkout e mantendo cada página de pedido restrita ao seu cliente.
:::

## Escolha onde solicitações repetidas podem compartilhar trabalho

Um cache na borda pode retornar um objeto perto do usuário sem ir à origem. Coloque imagens públicas versionadas do catálogo em um comportamento do CloudFront com política de cache e origem adequadas. Um cache de aplicação, como o Amazon ElastiCache, pode reutilizar um resultado de banco de dados ou cálculo caro em solicitações repetidas do backend. Uma réplica de leitura de instância de banco RDS pode executar consultas sobre uma cópia do banco. Esses mecanismos retiram trabalhos diferentes da origem. Pergunte se você precisa reutilizar a resposta HTTP pública, o objeto calculado ou a consulta completa.

| Solicitação | Caminho de leitura | Decisão de atualidade ou compartilhamento |
|---|---|---|
| Imagem de catálogo com versão no caminho | CloudFront com origem S3 | Clientes podem compartilhar exatamente os mesmos bytes até nova versão |
| Detalhes públicos de produto tolerantes a leve atraso | Cache de aplicação no ElastiCache | Invalide ou deixe o TTL configurado expirar após mudança no catálogo |
| Relatório interno que varre muitos pedidos | Réplica de leitura do RDS | Registre o horário do relatório e confirme que o atraso da réplica é aceitável |
| Confirmar estoque e criar um pedido | Armazenamento transacional principal | Use o estoque atual e registre a reserva de forma atômica |
| Ver o pedido do cliente conectado | Solicitação autenticada à aplicação | Mantenha autorização na aplicação e use comportamento com cache desativado |

Camadas independentes podem escalar separadamente. Uma pequena frota de processos atende menos solicitações após o CloudFront armazenar imagens em cache. Um relatório interno roda em uma réplica sem disputar capacidade de consulta com o gravador. A reserva de estoque continua indo pelo caminho transacional. Uma leitura em cache é uma base ruim para vender um item se o valor puder seguir disponível após a última unidade ser reservada.

## Projete juntas a chave de cache do CloudFront e a solicitação à origem

Uma política de cache do CloudFront define quais valores da solicitação entram na chave de cache e o tempo de vida permitido do objeto. Uma política de solicitação à origem pode encaminhar valores adicionais à origem sem usá-los para distinguir respostas em cache. Se um parâmetro de país altera a resposta do catálogo, inclua-o na chave de cache ou use caminhos separados. Se um parâmetro de campanha de marketing não altera a página, excluí-lo evita armazenar várias cópias idênticas. Verifique strings de consulta, cabeçalhos e cookies frente à resposta real da origem.

Para o status do pedido autenticado, use um comportamento com cache desativado e configure o encaminhamento de autenticação necessário para a origem. Desativar o cache não configura o encaminhamento sozinho. Verifique a política de solicitação à origem e confirme que a aplicação recebe as informações necessárias. Confira também a correspondência de caminhos para que a rota protegida use o comportamento previsto. Se a origem servir uma resposta privada, nenhum outro cache compartilhado pode reutilizá-la entre usuários. Um TTL mínimo positivo pode fazer o CloudFront armazenar objetos mesmo quando a origem pede para não armazenar em cache.

A AWS documenta o ID da política gerenciada [CachingDisabled](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled). Inspecione essa política real usando o comando somente leitura [get-cache-policy](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html). Use credenciais da AWS CLI v2 com permissão de leitura. Isso recupera a definição independentemente de qual comportamento a usa.

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

Todos os três valores de TTL desta política são zero. Examine separadamente a configuração de comportamento da distribuição para confirmar o ID real da política e a origem de destino. Em um ambiente isolado, solicite um recurso versionado do catálogo várias vezes pela mesma distribuição do CloudFront e compare o status de cache na borda com a contagem de solicitações à origem. Logs ou métricas da origem oferecem uma segunda observação quando o tráfego passa por vários locais. Use dois usuários sintéticos para checar a página de pedidos: cada um deve ver apenas seus próprios registros e receber recusa ao tentar ver o pedido de outra pessoa. Não salve cabeçalhos de autenticação nem cookies em logs compartilhados.

## Limite o custo de um cache de aplicação frio

O [guia de cache do ElastiCache Memcached](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html) traz um pseudocódigo de carregamento preguiçoso (lazy loading). Esta adaptação busca texto público de produto por mercado e ID. A vida útil do cache é um valor de treinamento ajustável à exigência de atualidade do catálogo público. Ela pressupõe que a aplicação já decidiu o que pode ser compartilhado publicamente.

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

Uma falha de cache custa tanto uma consulta ao cache quanto uma consulta ao banco de dados, podendo somar uma gravação em cache. Se produtos raramente são pedidos duas vezes dentro do TTL, há pouca reutilização. Um cache frio causa muitas falhas ao substituir um nó ou lançar nova versão de chaves. Limite leituras simultâneas ao banco e evite que todo um catálogo ativo expire exatamente ao mesmo tempo. Quando uma descrição mudar, atualize ou invalide o registro e defina o efeito de uma breve falha nessa atualização. Inclua temporizadores e taxas de falha observáveis em vez de supor que uma invalidação nunca falha.

Teste um produto comum e outro raramente pedido. Leia ambos primeiro com o cache vazio, repita e compare as consultas ao banco. Depois altere a descrição do produto comum na origem, cheque sua vida restante no cache e inspecione a resposta após a atualização ou invalidação. Se o negócio aceita dois minutos de atraso, avalie se o TTL e o restante do caminho atendem essa janela. Verifique os dois mercados ao invalidar porque cada um pode ter chave própria.

## Mantenha a atualidade visível ao descarregar consultas do banco

Uma réplica de leitura RDS recebe alterações de forma assíncrona. Use-a para relatórios e outras leituras tolerantes a atraso. Um cliente que acabou de enviar um pedido pode precisar ler do gravador para ver a confirmação imediatamente, mesmo quando outras leituras vão para uma réplica. Acompanhe o atraso da réplica e a idade do registro visível ao usuário. Em um painel, exiba um carimbo de atualização e defina o atraso máximo aceito. Escolha a resposta se o atraso exceder esse limite, como adiar o relatório ou mostrar o último resultado concluído com horário.

Uma mudança bem-sucedida de desempenho deve relatar latência e correção. Registre solicitações à origem, taxa de acerto do cache da aplicação, latência de gravação no banco e atraso da réplica antes e depois da implantação isolada. Depois atualize um produto e faça um pedido sintético observando catálogo público, página de pedidos e relatório. A evidência explica qual camada atendeu cada solicitação e quando a mudança ficou visível.

:::exam-lens Ajuste o requisito de atualidade à camada que responde
O CloudFront evita idas à origem para respostas HTTP reutilizáveis. O ElastiCache evita cálculos ou consultas repetidas na aplicação. Uma réplica de leitura do RDS atende leituras a partir de uma cópia replicada de forma assíncrona. Use o caminho de gravação para a decisão atual de estoque e verifique o comportamento personalizado separadamente do cache público.
:::
