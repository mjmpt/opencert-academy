---
id: clf-l-3.4
exam: clf-c02
lang: pt-br
title: "Bancos de dados na AWS: RDS, Aurora, DynamoDB e motores específicos"
summary: "Bancos autogerenciados versus gerenciados, relacional versus NoSQL, qual motor específico serve para cache, grafos ou documentos, e como o AWS DMS move um banco com pouco tempo de parada."
---

## Cenário

Uma empresa de reservas de viagens roda Oracle em dois servidores no seu próprio datacenter. A equipe de banco de dados passa dois dias a cada trimestre em patches e verificação de backups, e uma falha de disco no ano passado causou uma queda de seis horas. O novo aplicativo móvel precisa de um armazenamento de carrinho de compras que responda em poucos milissegundos em qualquer escala, inclusive durante vendas relâmpago. A equipe de fraude quer encontrar grupos de contas ligadas que compartilham cartões, dispositivos e endereços. O líder de dados recebe um chamado: "Proponha um banco de dados para cada necessidade, e uma forma de migrar o Oracle com menos de uma hora de parada."

## O que você precisa saber

### Autogerenciado ou gerenciado

Você pode rodar um banco de dados na AWS de duas formas.

| Abordagem | Você gerencia | A AWS gerencia | Quando escolher |
|---|---|---|---|
| **Banco no Amazon EC2** | Instalação do motor, patches, backups, replicação, failover, SO | Hardware, hypervisor | Motor ou versão incomum, é preciso acesso ao nível do SO |
| **Serviço de banco gerenciado** | Esquema, dados, usuários, ajustes e configurações que você escolhe | Provisionamento, patches, backups, failover, hardware | A maioria das cargas de trabalho, para tirar o trabalho rotineiro |

Os fins de semana trimestrais de patches e backups são o tipo de trabalho que um serviço gerenciado elimina.

### Bancos relacionais: Amazon RDS

Um **banco de dados relacional** armazena dados em tabelas com linhas e colunas, impõe relacionamentos e é consultado com SQL. O **Amazon Relational Database Service (Amazon RDS)** roda motores relacionais como um serviço gerenciado. Os motores suportados incluem MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server e IBM Db2. O RDS cuida de:

- **Backups automatizados** com recuperação em um ponto no tempo, e snapshots manuais.
- **Patches** dentro de uma janela de manutenção que você escolhe.
- **Implantações Multi-AZ**: um standby em outra Zona de Disponibilidade, com failover automático.
- **Réplicas de leitura**: cópias que atendem o tráfego de leitura e aliviam o banco principal.

### Amazon Aurora

O **Amazon Aurora** é um motor de banco relacional criado pela AWS para a nuvem e compatível com **MySQL** e **PostgreSQL**. Sua camada de armazenamento é distribuída por várias Zonas de Disponibilidade e cresce automaticamente. O **Aurora Serverless** ajusta a capacidade conforme a demanda. Escolha o Aurora quando quiser compatibilidade com MySQL ou PostgreSQL com desempenho e disponibilidade maiores do que um motor padrão no RDS.

### NoSQL: Amazon DynamoDB

Bancos **NoSQL** armazenam dados em formatos flexíveis, como pares chave-valor ou documentos, e escalam horizontalmente. O **Amazon DynamoDB** é um banco **NoSQL serverless** para dados de chave-valor e de documentos. Você cria uma tabela e escolhe uma chave primária; não há servidores nem tamanhos de instância. Ele entrega desempenho de um dígito em milissegundos em qualquer escala. A capacidade **sob demanda** cobra por requisição, e as **tabelas globais** replicam os dados entre Regiões. O carrinho de compras se encaixa no DynamoDB.

### Bancos específicos

| Necessidade | Serviço | Observações |
|---|---|---|
| Cache em memória, armazenamento de sessões | **Amazon ElastiCache** | Valkey, Redis OSS ou Memcached; leituras em microssegundos na frente de um banco |
| Banco em memória com durabilidade | **Amazon MemoryDB** | Compatível com Valkey e Redis OSS, com durabilidade |
| Relacionamentos em grafo | **Amazon Neptune** | Grupos de fraude, redes sociais, grafos de recomendação |
| Documentos JSON com compatibilidade com MongoDB | **Amazon DocumentDB** | Cargas de trabalho de documentos que usam drivers do MongoDB |
| Data warehouse para análises | **Amazon Redshift** | Consultas analíticas grandes, tratadas na aula de análise de dados |

### Relacional ou NoSQL

| Pergunta | Relacional (RDS, Aurora) | NoSQL (DynamoDB) |
|---|---|---|
| Formato dos dados | Esquema fixo, tabelas relacionadas | Itens flexíveis, acesso por chave |
| Consultas | Junções complexas e SQL ad hoc | Padrões de acesso conhecidos, por chave |
| Escalonamento | Principalmente vertical, mais réplicas de leitura | Horizontal, praticamente ilimitado |
| Uso típico | Pedidos, contabilidade, ERP | Carrinhos, sessões, perfis de usuário, estado de jogos |

### Migrando bancos: AWS DMS

O **AWS Database Migration Service (AWS DMS)** move dados de um banco de origem para um destino na AWS. A origem continua em uso durante a migração, e o DMS pode continuar replicando as mudanças até o cutover, o que mantém a parada curta. Ele suporta migrações **homogêneas** (Oracle para Oracle) e **heterogêneas** (Oracle para Aurora PostgreSQL). Nas mudanças heterogêneas, o **AWS Schema Conversion Tool** e o DMS Schema Conversion convertem o esquema e os objetos de código.

## Como funciona na prática

O líder de dados escreve a proposta.

```text
Necessidade                   Serviço                       Motivo
Banco de reservas (Oracle)    Amazon RDS for Oracle,        Mesmo motor; patches e
                              Multi-AZ                      backups tratados; standby
                                                            em uma 2ª AZ
Carrinho de compras           Amazon DynamoDB, sob demanda  Milissegundos em qualquer
                                                            escala, sem servidores,
                                                            pagamento por requisição
Cache de sessão e busca       Amazon ElastiCache (Valkey)   Leituras em microssegundos
                                                            para dados quentes
Grupos de fraude              Amazon Neptune                Consultas de grafo sobre
                                                            cartões, dispositivos e
                                                            endereços compartilhados
Migração                      AWS DMS, carga completa mais  Origem continua ativa,
                              replicação contínua           cutover em uma janela curta
                                                            de mudança
```

### O plano de cutover do Oracle

1. Crie a instância RDS for Oracle com Multi-AZ, um período de retenção de backup e uma janela de manutenção fora dos horários de pico de reservas.
2. Crie uma instância de replicação do DMS, os endpoints de origem e de destino, e uma tarefa com **carga completa e captura de dados de mudança (CDC)**.
3. Deixe a carga completa terminar enquanto as reservas continuam nos servidores antigos. Depois, o DMS aplica as mudanças contínuas.
4. Na janela de mudança, pare as gravações na origem, deixe o DMS aplicar as últimas mudanças, aponte a aplicação para o endpoint do RDS e teste.
5. Mantenha os servidores antigos somente leitura por uma semana, como plano de contingência.

### Configurações que a equipe ainda controla

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

O comando mostra o que um serviço gerenciado ainda pede que você decida: motor, tamanho, armazenamento, Multi-AZ, retenção de backup e criptografia. A senha mestre é armazenada no AWS Secrets Manager, e não na linha de comando.

## Armadilhas comuns

- **Rodar um banco no EC2 para economizar sem contar o tempo da equipe.** Patches, backups e failover são trabalho real; o RDS os faz.
- **Confundir Multi-AZ com réplicas de leitura.** O Multi-AZ serve para disponibilidade, com failover automático. As réplicas de leitura servem para escalar leituras.
- **Escolher o DynamoDB para junções complexas e relatórios ad hoc.** O NoSQL se encaixa em padrões de acesso conhecidos; o relacional se encaixa em consultas complexas.
- **Achar que o Aurora é um dialeto SQL separado.** Ele é compatível com MySQL e PostgreSQL.
- **Tratar o ElastiCache como sistema de registro.** Ele é um cache; mantenha os dados autoritativos em um banco de dados.

## Foco do exame

- Explique a diferença entre um banco no EC2 e um serviço de banco gerenciado.
- Escolha RDS ou Aurora para necessidades relacionais e DynamoDB para necessidades de NoSQL serverless.
- Associe necessidades específicas ao ElastiCache, MemoryDB, Neptune e DocumentDB.
- Saiba o que o Multi-AZ e as réplicas de leitura oferecem, cada um.
- Reconheça o AWS DMS para migrar bancos com parada mínima, inclusive entre motores diferentes.

## Resumo

- Bancos gerenciados tiram da sua equipe o trabalho de provisionamento, patches, backups e failover.
- O RDS roda MySQL, PostgreSQL, MariaDB, Oracle, SQL Server e Db2; o Aurora é o motor compatível com MySQL e PostgreSQL da AWS.
- O DynamoDB é NoSQL serverless com desempenho de um dígito em milissegundos em qualquer escala.
- O ElastiCache faz cache, o Neptune trata grafos e o DocumentDB trata documentos compatíveis com MongoDB.
- O AWS DMS migra bancos enquanto a origem continua rodando.
