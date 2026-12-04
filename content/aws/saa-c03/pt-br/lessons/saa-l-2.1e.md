---
id: saa-l-2.1e
exam: saa-c03
lang: pt-br
title: "Arquitetura em várias camadas, cache, aceleração na borda e réplicas de leitura"
summary: "Projete arquiteturas em várias camadas e aplique cache, entrega de conteúdo, réplicas de leitura e o tipo de armazenamento certo para cada camada."
---

## Cenário

Um site de notícias atende milhões de leitores. A página inicial é montada a cada requisição a partir de um banco relacional que roda com 90% de CPU. As imagens ficam no disco local dos servidores web, então um servidor novo precisa copiá-las antes de poder atender. Leitores na Ásia reclamam de páginas lentas, enquanto os servidores estão na Irlanda. Você deve aplicar cache em várias camadas, levar o conteúdo estático para o armazenamento certo e tirar a carga de leitura do banco de dados.

## O que você precisa saber

### Arquitetura em várias camadas

Um projeto em várias camadas separa as responsabilidades em níveis: apresentação (web), aplicação (regras de negócio) e dados. Cada camada pode escalar, ser protegida e ser alterada separadamente. Um mapeamento típico na AWS: CloudFront e ALB na borda e na entrada, EC2, contêineres ou Lambda na camada de aplicação, e RDS, Aurora ou DynamoDB na camada de dados, com caches entre elas. Coloque cada camada nas próprias sub-redes e permita que só a camada acima se conecte a ela, usando referências a grupos de segurança.

### Estratégias de cache

O cache armazena uma cópia dos dados mais perto do consumidor ou em um meio mais rápido. O cache pode ficar em várias camadas:

| Camada | Serviço | O que armazena em cache |
|---|---|---|
| Navegador e borda | CloudFront | Conteúdo web estático e dinâmico em pontos de presença do mundo todo |
| API | Cache do API Gateway | Respostas de métodos de API REST, com um TTL |
| Aplicação | ElastiCache for Redis OSS ou Valkey, ElastiCache for Memcached | Resultados de consultas, dados de sessão, fragmentos calculados |
| DynamoDB | DynamoDB Accelerator (DAX) | Leituras em microssegundos para o DynamoDB, sem mudar o modelo de dados |
| Banco de dados | Réplicas de leitura, réplicas do Aurora | Não é um cache, mas tira carga de leitura do banco |

Estratégias que você precisa conhecer:

- **Carregamento tardio (lazy loading, cache-aside)**: a aplicação consulta o cache e, em caso de falta (miss), lê o banco e preenche o cache. Só os dados solicitados entram no cache, mas uma falta custa três viagens e os dados podem ficar desatualizados.
- **Escrita direta (write-through)**: toda escrita vai para o cache e para o banco, então o cache fica atualizado, mas guarda dados que talvez nunca sejam lidos.
- **TTL (time to live)**: expira as entradas para limitar o tempo de desatualização.

O ElastiCache oferece Redis OSS/Valkey (tipos de dados ricos, persistência, replicação, failover Multi-AZ, pub/sub) e Memcached (simples, multithread, sem replicação). Escolha mecanismos compatíveis com Redis para a maioria dos projetos e Memcached para caches simples com particionamento horizontal.

### Aceleração na borda com CloudFront

O Amazon CloudFront é uma rede de entrega de conteúdo. As requisições são roteadas para o ponto de presença mais próximo. Ele armazena o conteúdo em cache pela chave de cache, controlada por políticas de cache, TTLs e invalidações. Suporta HTTPS, WAF, URLs assinadas, Lambda@Edge e CloudFront Functions para lógica leve de requisição, e failover de origem entre duas origens. Ele também acelera conteúdo dinâmico, porque as conexões com a origem trafegam pela rede da AWS. O AWS Global Accelerator (tratado nas lições de rede) é a alternativa para necessidades que não são HTTP ou que exigem IP estático.

### Réplicas de leitura

Uma **réplica de leitura** é uma cópia de um banco de dados que atende o tráfego de leitura. O RDS suporta réplicas de leitura para MySQL, MariaDB, PostgreSQL, Oracle e SQL Server, incluindo réplicas entre Regiões. A replicação é assíncrona, então as réplicas podem ficar atrasadas, e a aplicação precisa tolerar leituras um pouco desatualizadas. Réplicas de leitura escalam leituras, não escritas, e podem ser promovidas a bancos independentes (um possível passo de recuperação de desastres). O Aurora tem as Aurora Replicas, que compartilham o mesmo volume de armazenamento, o que dá menor atraso de replicação, e funcionam como alvos de failover. A aplicação precisa de endpoints separados: o endpoint de escrita para as escritas e um endpoint de leitura que distribui as leituras. Um **standby Multi-AZ** é diferente: ele serve à disponibilidade e não atende leituras em uma implantação padrão de instância RDS Multi-AZ.

### Tipos de armazenamento e características

| Tipo | Serviço | Acesso | Uso típico |
|---|---|---|---|
| Objeto | Amazon S3 | API HTTP, escala ilimitada, por objeto | Imagens, mídia, backups, data lakes, sites estáticos |
| Bloco | Amazon EBS, instance store | Conectado a uma instância (EBS Multi-Attach em casos limitados) | Volumes de inicialização, bancos de dados, E/S aleatória de baixa latência |
| Arquivo | Amazon EFS, Amazon FSx | Compartilhado por muitos clientes via NFS ou SMB | Conteúdo compartilhado, diretórios pessoais, aplicações migradas sem refatoração |

Mover as imagens dos usuários dos discos das instâncias para o S3 (e entregá-las pelo CloudFront) tira o estado da camada web e permite escalar sem custo de gestão.

### Serviços específicos para a finalidade

Escolha o serviço de dados que corresponde ao padrão de acesso: DynamoDB para chave-valor em escala, ElastiCache para memória, OpenSearch Service para busca, Redshift para análise, Neptune para grafos, Timestream para séries temporais. Evite forçar tudo para dentro de um único banco relacional.

## Como funciona na prática

Melhorando o site de notícias:

1. Coloque o CloudFront na frente do ALB com uma política de cache que armazene a página inicial por 60 segundos e as imagens por um dia. Origens: S3 para as imagens (com OAC) e ALB para as páginas.
2. Mova as imagens para o S3 e atualize a aplicação para gravar lá. Remova a dependência do disco local.
3. Adicione um cluster ElastiCache for Redis. A aplicação armazena em cache o resultado da consulta da página inicial com TTL de 30 segundos, usando carregamento tardio.
4. Adicione duas réplicas de leitura do RDS em AZs diferentes. Envie as consultas de relatório e de busca para os endpoints das réplicas.
5. Guarde as sessões no ElastiCache, para que qualquer servidor web atenda qualquer leitor.
6. Monitore o `CacheHitRate` no CloudFront, `CacheHits` e `Evictions` no ElastiCache, e `ReplicaLag` no RDS.

Um trecho de carregamento tardio:

```python
def get_article(article_id):
    key = f"article:{article_id}"
    cached = redis.get(key)
    if cached:
        return json.loads(cached)
    row = db.query_one("SELECT * FROM articles WHERE id = %s", article_id)
    redis.setex(key, 300, json.dumps(row))
    return row
```

Crie uma réplica de leitura pela CLI:

```bash
aws rds create-db-instance-read-replica --db-instance-identifier news-db-r1 --source-db-instance-identifier news-db
```

## Armadilhas comuns

- **Usar cache sem um plano de invalidação.** Os usuários veem conteúdo desatualizado. Use TTLs e invalidações direcionadas.
- **Usar réplicas de leitura para alta disponibilidade.** Multi-AZ serve ao failover. Réplicas servem à escala de leitura (embora possam ser promovidas).
- **Supor que as réplicas estão sempre atualizadas.** A replicação assíncrona pode ficar atrasada.
- **Armazenar em cache páginas personalizadas na borda por engano.** Inclua os cabeçalhos ou cookies certos na chave de cache, ou ignore o cache.
- **Manter sessões na memória local.** Uma instância removida na redução de escala perde essas sessões.
- **Escolher o EFS para o que o S3 faz melhor.** O armazenamento de objetos é mais barato e escala mais para conteúdo estático.

## Foco do exame

- Escolha a camada de cache: CloudFront, cache do API Gateway, ElastiCache ou DAX.
- Diferencie carregamento tardio e escrita direta, e Redis versus Memcached.
- Decida quando as réplicas de leitura ajudam e quando a resposta é Multi-AZ ou cache.
- Associe os tipos de armazenamento (objeto, bloco, arquivo) às necessidades da carga de trabalho.
- Projete arquiteturas em várias camadas em que as camadas sejam sem estado e escaláveis separadamente.

## Resumo

- Projetos em várias camadas separam as camadas web, de aplicação e de dados, para escalar e proteger cada uma de forma independente.
- Armazene em cache na borda (CloudFront), na aplicação (ElastiCache), para o DynamoDB (DAX) e na API.
- O carregamento tardio preenche o cache sob demanda. A escrita direta mantém o cache atualizado. O TTL limita a desatualização.
- Réplicas de leitura escalam leituras de forma assíncrona. Multi-AZ oferece failover.
- Armazenamento de objeto, de bloco e de arquivo atendem a padrões de acesso diferentes.
- Prefira serviços de dados específicos para cada padrão de acesso.
