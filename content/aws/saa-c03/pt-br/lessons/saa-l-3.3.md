---
id: saa-l-3.3
exam: saa-c03
lang: pt-br
title: "Escolha de bancos de dados de alto desempenho: motores, relacional versus não relacional e opções específicas para a finalidade"
summary: "Selecione o tipo de banco de dados, o serviço e o motor que se encaixam no modelo de dados e no padrão de acesso."
---

## Cenário

Uma empresa de jogos para celular está criando três novos recursos: perfis e inventário de jogadores (milhões de consultas por ID de jogador com latência de um dígito em milissegundos), um placar de líderes atualizado o tempo todo e lido por todos, e um trabalho noturno de relatórios que cruza bilhões de eventos para encontrar tendências de retenção. A equipe propõe um único banco MySQL grande para tudo. Você deve associar cada requisito ao armazenamento de dados e ao motor certos.

## O que você precisa saber

### Comece pelo padrão de acesso

A escolha do banco de dados segue as perguntas que a aplicação faz. Pergunte sobre:

- **Modelo de dados**: tabelas com relacionamentos e junções, documentos, chave-valor, grafos, séries temporais, colunas largas.
- **Padrão de acesso**: intensivo em leitura ou em escrita, consultas pontuais ou consultas complexas, OLTP (muitas transações pequenas) ou OLAP (grandes varreduras analíticas).
- **Consistência e transações**: consistência forte, transações ACID entre linhas ou tabelas.
- **Escala e latência**: tamanho, requisições por segundo, distribuição global.
- **Modelo operacional**: gerenciado, sem servidor, compatibilidade com um motor já existente.

### Relacional: Amazon RDS e Aurora

O **Amazon RDS** gerencia MySQL, MariaDB, PostgreSQL, Oracle Database, SQL Server e Db2: provisionamento, patches, backups, Multi-AZ e réplicas de leitura. Você escolhe a classe de instância e o armazenamento (gp3, io2 e assim por diante). O **Amazon Aurora** é o motor relacional nativo da nuvem da AWS, compatível com MySQL e PostgreSQL. Ele armazena os dados em um volume de cluster distribuído, que cresce automaticamente em segmentos (até 256 TiB em versões compatíveis. O limite depende da versão do motor), e oferece, segundo a AWS, até várias vezes o throughput do MySQL e do PostgreSQL padrão. O Aurora acrescenta promoção rápida de réplicas, Aurora Replicas, Global Database, Serverless v2 e o Aurora I/O-Optimized para cargas com muita E/S. Use bancos relacionais para dados estruturados, junções e transações.

**Escolha do motor**: MySQL ou PostgreSQL é uma questão principalmente de habilidades existentes e de recursos (o PostgreSQL tem tipos de dados e extensões mais ricos, como o PostGIS). Oracle e SQL Server são escolhidos por compatibilidade de aplicação ou por licenciamento. Para **migrações homogêneas** (mesmo motor, por exemplo, Oracle para RDS for Oracle), use ferramentas nativas ou o AWS DMS. Para **migrações heterogêneas** (Oracle para Aurora PostgreSQL), use o AWS Schema Conversion Tool ou o DMS Schema Conversion mais o DMS para mover os dados.

### Não relacional: DynamoDB

O DynamoDB é um banco de dados sem servidor de chave-valor e de documentos, que entrega latência de um dígito em milissegundos em qualquer escala, com replicação multi-AZ automática. Os dados são organizados por uma **chave de partição** (e uma chave de classificação opcional). As consultas são eficientes quando usam a chave. Projete a tabela em torno dos padrões de acesso, e não das entidades, e evite partições quentes escolhendo chaves com alta cardinalidade. Recursos: **modos de capacidade** (sob demanda, que cobra por requisição e serve a tráfego imprevisível, e provisionado com auto scaling, para tráfego previsível), índices secundários globais, índices secundários locais, **transações**, TTL, Streams, tabelas globais, **DAX** para leituras em microssegundos e recuperação de ponto no tempo. O DynamoDB não é adequado para junções ad hoc e análises complexas.

### Outros bancos de dados específicos para a finalidade

| Necessidade | Serviço |
|---|---|
| Cache em memória, placares de líderes, sessões, latência de submilissegundos | Amazon ElastiCache (Redis OSS ou Valkey, Memcached), Amazon MemoryDB (banco principal durável compatível com Redis) |
| Análise, data warehouse sobre dados estruturados | Amazon Redshift (colunar, processamento massivamente paralelo, Redshift Serverless, Spectrum para o S3) |
| Documentos com compatibilidade com MongoDB | Amazon DocumentDB |
| Colunas largas, compatível com Cassandra | Amazon Keyspaces |
| Relacionamentos em grafos | Amazon Neptune |
| Séries temporais (IoT, métricas) | Amazon Timestream for InfluxDB. O Timestream for LiveAnalytics é restrito a clientes existentes. |
| Busca e análise de logs | Amazon OpenSearch Service |

### Aplicando ao cenário

- Perfis de jogadores por ID: **DynamoDB** (chave-valor, escala, baixa latência), possivelmente com DAX.
- Placar de líderes: um **conjunto ordenado** (sorted set) do Redis no ElastiCache ou no MemoryDB, que ranqueia e atualiza em memória.
- Relatórios de retenção: **Redshift** ou Athena sobre dados no S3. Consultas analíticas pesadas não devem rodar no banco transacional.
- Cobranças e compras que exigem transações e integridade relacional: **Aurora** ou RDS.

### Planejamento de capacidade de bancos de dados

Para RDS e Aurora, escolha a classe de instância (vCPU e memória), o tipo de armazenamento e o IOPS. O IOPS provisionado (io2 ou io1) serve a E/S pesada e sustentada. O Aurora Serverless v2 mede a capacidade em Aurora Capacity Units (ACUs), que escalam em pequenos passos. Para o DynamoDB, a capacidade é medida em **unidades de capacidade** de leitura e escrita (provisionado) ou por requisição (sob demanda). Uma RCU dá uma leitura fortemente consistente por segundo para itens de até 4 KB, e uma WCU dá uma escrita por segundo para itens de até 1 KB. Leituras eventualmente consistentes custam metade. Planeje para o pico mais o crescimento, e use auto scaling.

## Como funciona na prática

Projeto para a empresa de jogos:

1. Crie uma tabela DynamoDB `Players` com chave de partição `playerId`, modo sob demanda para o lançamento, recuperação de ponto no tempo ativada e TTL para itens temporários.
2. Coloque o DAX na frente se as leituras de perfil dominarem e a latência de microssegundos importar.
3. Crie um cluster MemoryDB ou ElastiCache for Redis para o placar de líderes. Use `ZADD` e `ZREVRANGE`.
4. Envie os eventos do jogo para o S3 pelo Amazon Data Firehose e consulte com Redshift ou Athena para a análise de retenção.
5. Mantenha os pagamentos no Aurora PostgreSQL com Multi-AZ e um endpoint de leitor para os relatórios que precisam ser consistentes com as transações.

```bash
aws dynamodb create-table --table-name Players \
  --attribute-definitions AttributeName=playerId,AttributeType=S \
  --key-schema AttributeName=playerId,KeyType=HASH --billing-mode PAY_PER_REQUEST
```

```text
ZADD leaderboard 4200 player:991
ZREVRANGE leaderboard 0 9 WITHSCORES
```

Exemplo de capacidade: um item de 6 KB lido com consistência forte precisa de 2 RCUs por leitura (6 dividido por 4, arredondado para cima). Com 500 leituras por segundo, são 1.000 RCUs, ou 500 RCUs com leituras eventualmente consistentes.

## Armadilhas comuns

- **Um único banco de dados para todas as cargas.** As necessidades transacionais, analíticas e de cache são diferentes.
- **Modelar o DynamoDB como um esquema relacional.** Comece pelos padrões de acesso.
- **Chaves de partição quentes.** Uma chave como a data concentra as escritas. Acrescente sufixos ou escolha uma chave bem distribuída.
- **Rodar análises no banco OLTP.** Isso deixa a aplicação lenta. Use Redshift, Athena ou uma réplica.
- **Escolher a ferramenta de migração sem verificar a mudança de motor.** Motores diferentes exigem conversão de esquema.
- **Ignorar o tamanho do item no cálculo de capacidade.** Itens grandes multiplicam as unidades de capacidade.

## Foco do exame

- Escolha entre RDS, Aurora, DynamoDB, ElastiCache, Redshift e outros bancos específicos para a finalidade.
- Decida um motor de banco de dados, incluindo MySQL versus PostgreSQL e migrações homogêneas versus heterogêneas.
- Planeje a capacidade: classes de instância, IOPS provisionado, modos e unidades de capacidade do DynamoDB.
- Reconheça padrões de acesso: intensivos em leitura, intensivos em escrita, chave-valor, analíticos.
- Selecione opções de banco sem servidor para cargas variáveis.

## Resumo

- Escolha o banco pelo modelo de dados e pelo padrão de acesso, e não por hábito.
- RDS e Aurora atendem cargas relacionais. O Aurora acrescenta escala e disponibilidade nativas da nuvem.
- O DynamoDB é o armazenamento sem servidor de chave-valor e documentos, com latência de um dígito em milissegundos em escala.
- ElastiCache e MemoryDB atendem necessidades em memória. Redshift atende análises.
- Migrações homogêneas usam ferramentas nativas ou o DMS. Migrações heterogêneas acrescentam conversão de esquema.
- Planeje a capacidade com classes de instância, IOPS e unidades de capacidade.
