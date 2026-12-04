---
id: saa-l-3.3b
exam: saa-c03
lang: pt-br
title: "Desempenho de bancos de dados: réplicas de leitura, cache, gestão de conexões e migração"
summary: "Melhore o desempenho de bancos de dados com réplicas de leitura, ElastiCache e DAX, RDS Proxy, armazenamento ajustado e o caminho de migração certo com o DMS."
---

## Cenário

Um site de reservas de viagens vê o banco relacional ficar lento no início de cada promoção de feriado. O monitoramento mostra que 85% das consultas são leituras de tabelas de tarifas que mudam a cada poucos minutos, que a aplicação abre uma nova conexão para cada requisição, e que outra equipe quer migrar para a AWS um banco Oracle de relatórios que está no local, com tempo de indisponibilidade mínimo. Você deve aliviar a pressão de leitura, controlar as conexões e planejar a migração.

## O que você precisa saber

### Lendo os sintomas

Encontre o gargalo antes de escolher a ferramenta. O CloudWatch e o Performance Insights mostram CPU, memória, IOPS, latência, número de conexões, eventos de espera e o SQL mais custoso. Se a CPU está alta por causa de leituras repetidas e idênticas, o cache ajuda. Se as leituras são muitas, mas diferentes entre si, as réplicas ajudam. Se o problema são as conexões, um proxy ajuda. Se uma única consulta lenta domina, um índice ou a reescrita da consulta ajuda primeiro. Aumentar a instância (uma classe maior) é a resposta vertical simples, e tem um limite máximo.

### Réplicas de leitura

Uma réplica de leitura atende consultas somente de leitura a partir de uma cópia do primário, replicada de forma assíncrona. No RDS, você cria réplicas para MySQL, MariaDB, PostgreSQL, Oracle e SQL Server, na mesma Região ou em outra (réplicas entre Regiões). Cada réplica tem o próprio endpoint, e a aplicação escolhe para onde enviar as consultas, ou usa um endpoint de proxy de leitura. As réplicas podem ser promovidas a bancos independentes. No Aurora, as réplicas compartilham o volume do cluster, então o atraso normalmente é de milissegundos, e o **endpoint de leitor** distribui a carga entre elas. O Aurora Auto Scaling adiciona ou remove réplicas conforme a CPU ou as conexões.

Use réplicas de leitura para: cargas intensivas em leitura, consultas de relatórios e análises que deixariam o primário lento, atender usuários em outra Região, e como parte de um plano de recuperação de desastres. Não espere que elas escalem as escritas, e projete a aplicação para o **atraso de replicação**: um usuário que acabou de salvar uma reserva não pode ler uma cópia antiga. Leia as próprias escritas do primário por alguns segundos, ou direcione essa sessão para o gravador.

### Cache com ElastiCache e DAX

Um cache atende leituras frequentes a partir da memória. O **ElastiCache** (Redis OSS ou Valkey, Memcached) fica ao lado do RDS ou do Aurora: a aplicação consulta o cache primeiro (carregamento tardio), grava nos dois lados nas atualizações e define um TTL. O Redis suporta replicação, failover Multi-AZ, persistência e tipos ricos, como conjuntos ordenados e streams. O Memcached é multithread e simples. As opções sem servidor escalam automaticamente.

O **DynamoDB Accelerator (DAX)** é um cache em memória de escrita direta, criado para o DynamoDB. Ele reduz a latência de leitura de milissegundos para microssegundos e é compatível com a API: a aplicação troca o cliente do DynamoDB pelo cliente do DAX. Ele serve a cargas com muitas leituras repetidas dos mesmos itens. Não ajuda em leituras fortemente consistentes que contornam o cache, nem em cargas intensivas em escrita.

| Pergunta | Uso |
|---|---|
| Leituras repetidas de dados relacionais que mudam pouco | ElastiCache na frente do RDS ou do Aurora |
| Leituras repetidas de itens do DynamoDB | DAX |
| Muitas leituras diferentes, tolerantes a alguns segundos de desatualização | Réplicas de leitura |
| Armazenamento de sessões, placares de líderes | ElastiCache for Redis ou MemoryDB |
| Respostas HTTP, recursos estáticos | CloudFront |

### Gestão de conexões com o RDS Proxy

Os bancos de dados lidam com um número limitado de conexões simultâneas. Funções Lambda e grandes frotas de contêineres podem abrir milhares delas. O **RDS Proxy** agrupa e compartilha conexões, mantém-nas aquecidas, reduz a CPU gasta para abrir e fechar conexões e suporta autenticação do IAM e o Secrets Manager. Ele também oferece um failover mais rápido e mais suave. Suporta MySQL, PostgreSQL, MariaDB e SQL Server no RDS e no Aurora. Combine-o com o Lambda que se conecta a um banco em uma VPC.

### Ajuste de armazenamento e de instância

Associe o armazenamento à E/S: gp3 para uso geral, com IOPS ajustável, e io2 para IOPS alto e sustentado. O armazenamento do Aurora escala automaticamente, e a configuração I/O-Optimized elimina as cobranças por operação de E/S em cargas intensas. Use classes de instância com memória suficiente para que o conjunto de trabalho caiba no pool de buffers. Ative o **Performance Insights** e o monitoramento aprimorado para visibilidade. Os grupos de parâmetros guardam as configurações do motor. Para o DynamoDB, desempenho significa um bom projeto de chaves, capacidade suficiente (ou sob demanda), evitar partições quentes e usar índices.

### Migração com o AWS DMS e o SCT

O **AWS Database Migration Service (DMS)** move dados de uma origem para um destino com uma instância de replicação (ou o DMS Serverless). Ele faz uma **carga completa** (full load) e depois a **captura contínua de alterações (CDC)**, então a origem fica online até a troca, com indisponibilidade mínima. Para migrações **homogêneas**, o DMS pode mover os dados diretamente, e ferramentas nativas (como `pg_dump` ou o Oracle Data Pump) podem ajudar. Para migrações **heterogêneas**, o **AWS Schema Conversion Tool (SCT)** ou o DMS Schema Conversion converte esquemas, código e procedimentos armazenados, e informa o que precisa de retrabalho manual. O DMS também carrega dados no S3, no Redshift, no DynamoDB e em streams.

## Como funciona na prática

Corrigindo o site de reservas:

1. Ative o Performance Insights e confirme que a consulta de busca de tarifas representa 70% da carga.
2. Adicione um cluster ElastiCache for Redis com Multi-AZ. Armazene em cache os resultados de tarifas por 120 segundos, usando carregamento tardio.
3. Crie duas Aurora Replicas e envie o tráfego de busca e de relatórios para o endpoint de leitor. Mantenha as leituras de confirmação de reserva no gravador.
4. Coloque um RDS Proxy na frente do cluster. A aplicação e a função Lambda de alertas de preço se conectam ao endpoint do proxy.
5. Para o banco Oracle de relatórios: execute o SCT para avaliar a conversão para Aurora PostgreSQL, converta o esquema, faça uma carga completa com o DMS e com CDC, e troque em uma janela curta.

```bash
aws rds create-db-instance --db-instance-identifier fares-r1 --db-cluster-identifier fares-cluster \
  --db-instance-class db.r6g.xlarge --engine aurora-postgresql
aws rds create-db-proxy --db-proxy-name fares-proxy --engine-family POSTGRESQL \
  --auth '[{"AuthScheme":"SECRETS","SecretArn":"arn:aws:secretsmanager:eu-west-1:111122223333:secret:fares-db","IAMAuth":"DISABLED"}]' \
  --role-arn arn:aws:iam::111122223333:role/proxy-secrets --vpc-subnet-ids subnet-0a subnet-0b
```

Uma verificação de cache no código da aplicação, com fallback:

```python
fare = cache.get(key)
if fare is None:
    fare = reader_db.fetch_fare(route)
    cache.setex(key, 120, fare)
```

## Armadilhas comuns

- **Adicionar réplicas para resolver um problema de escrita.** Réplicas só absorvem leituras.
- **Ler dados recém-gravados a partir de uma réplica.** O atraso mostra dados antigos. Leia do gravador quando for preciso.
- **Usar cache sem TTL ou invalidação.** Tarifas e estoques ficam desatualizados.
- **Abrir uma conexão a cada invocação do Lambda.** Use o RDS Proxy.
- **Usar o DMS sem converter o esquema entre motores diferentes.** O DMS move dados, o SCT converte a estrutura.
- **Otimizar a infraestrutura antes da consulta.** Um índice ausente vence qualquer instância maior.

## Foco do exame

- Escolha réplicas de leitura, cache ou proxy a partir do sintoma (leituras, leituras repetidas, conexões).
- Escolha o DAX para DynamoDB e o ElastiCache para caches relacionais.
- Configure leitores do Aurora e o endpoint de leitor, e entenda o atraso de replicação.
- Planeje migrações homogêneas e heterogêneas com DMS e SCT, com CDC para indisponibilidade mínima.
- Associe as configurações de armazenamento e de instância ao padrão de E/S.

## Resumo

- Diagnostique primeiro: o Performance Insights e o CloudWatch mostram onde o tempo é gasto.
- Réplicas de leitura escalam leituras de forma assíncrona. As réplicas do Aurora compartilham o armazenamento e têm atraso baixo.
- ElastiCache e DAX servem leituras repetidas a partir da memória.
- O RDS Proxy agrupa conexões para o Lambda e para frotas grandes.
- O DMS com CDC migra com pouca indisponibilidade. O SCT converte esquemas entre motores.
- Ajuste consultas e índices antes de escalar o hardware.
