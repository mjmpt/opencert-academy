---
id: cdl-l-2.2
exam: gcp-cdl
lang: pt-br
title: "Escolhendo um produto de dados do Google Cloud: Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery e Cloud Storage"
summary: "Dados relacionais e não relacionais, SQL e NoSQL, armazenamento de objetos e qual produto de dados do Google Cloud serve a cada caso de uso de negócio."
---

## Cenário

Uma empresa de viagens está reconstruindo sua plataforma. O comitê de arquitetura tem cinco novos sistemas na pauta e uma pergunta para cada um: qual banco de dados? Os sistemas são um motor de reservas usado no mundo todo, um app móvel que precisa sincronizar detalhes da viagem offline, um fluxo de dados de sensores de voo de companhias aéreas parceiras, um sistema financeiro que hoje roda em PostgreSQL e uma plataforma de relatórios com dez anos de reservas. O presidente do comitê escreve na ata: "Chega de um banco de dados para tudo. Escolham o repositório certo para cada trabalho e expliquem isso ao negócio."

O exame Cloud Digital Leader não pede que você desenhe esquemas. Pede que associe uma necessidade de negócio ao produto de dados certo do Google Cloud e use os termos básicos corretamente.

## O que você precisa saber

### Termos-chave

- **Banco de dados relacional**: guarda dados em tabelas com linhas e colunas, ligadas por chaves. Impõe um esquema e suporta transações, para que um pagamento e uma reserva sejam atualizados juntos ou não sejam atualizados.
- **SQL (Structured Query Language)**: a linguagem padrão para consultar e alterar dados relacionais. Como é um padrão aberto, habilidades e ferramentas servem para vários produtos.
- **Banco de dados não relacional (NoSQL)**: guarda dados em outros modelos, como documentos, pares chave-valor ou colunas largas. Abre mão de alguns recursos relacionais em troca de esquemas flexíveis e escala muito grande.
- **Armazenamento de objetos**: guarda arquivos como objetos em buckets, cada um com dados, metadados e um nome único. É ideal para imagens, vídeo, backups e arquivos de data lake. Não é um banco de dados que você consulta linha a linha.

### As opções relacionais

O **Cloud SQL** é um serviço de banco de dados relacional totalmente gerenciado para **MySQL, PostgreSQL e SQL Server**. O Google cuida de patches, backups, replicação e failover. Serve à maioria das aplicações de negócio padrão, como um CRM, um site de e-commerce ou o back-end de um ERP, especialmente quando já usam um desses motores. A migração exige poucas mudanças.

O **AlloyDB for PostgreSQL** é um banco de dados totalmente gerenciado e compatível com PostgreSQL, feito para cargas exigentes. Busca maior desempenho em transações e acrescenta consultas analíticas rápidas sobre os mesmos dados. Serve a um sistema PostgreSQL que superou a hospedagem padrão, ou a uma aplicação que precisa de transações e analytics em tempo real ao mesmo tempo.

O **Spanner** é um banco de dados relacional totalmente gerenciado que escala **horizontalmente** entre muitos servidores e regiões, mantendo consistência forte e SQL. Serve a aplicações globais que precisam de transações relacionais em escala muito grande e disponibilidade muito alta, como um motor de reservas mundial, um livro-razão de pagamentos ou o estoque de um varejista global.

### As opções não relacionais

O **Bigtable** é um banco de dados NoSQL de colunas largas, totalmente gerenciado, para volumes muito grandes de dados com baixa latência consistente. Serve a séries temporais, dados de sensores IoT, dados de mercado financeiro, personalização e ad tech, em que você grava e lê um número enorme de linhas por chave.

O **Firestore** é um banco de dados NoSQL de **documentos** e serverless. Os dados ficam em documentos agrupados em coleções. Serve a apps móveis e web que precisam de dados flexíveis, atualizações em tempo real e sincronização offline, como um roteiro de viagem que continua funcionando dentro do avião.

### A opção de analytics

O **BigQuery** é o **data warehouse** serverless e totalmente gerenciado do Google Cloud. Você carrega ou conecta dados e roda SQL sobre conjuntos muito grandes sem gerenciar servidores. Foi feito para análise, não para as muitas transações pequenas de uma aplicação. Serve a relatórios, dashboards, análises ad hoc e machine learning com SQL.

### Armazenamento de objetos

O **Cloud Storage** guarda objetos não estruturados de qualquer tamanho: imagens, vídeo, documentos, backups e arquivos brutos de um data lake. Os dados são distribuídos para alta durabilidade, e você escolhe um local (região, região dupla ou multirregião) e uma classe de armazenamento. As classes de armazenamento são tratadas na próxima lição.

### Comparação

| Produto | Tipo | Melhor para | Exemplo |
|---|---|---|---|
| Cloud SQL | Relacional, MySQL/PostgreSQL/SQL Server gerenciados | Apps de negócio padrão | CRM regional |
| AlloyDB | Relacional, compatível com PostgreSQL, alto desempenho | PostgreSQL exigente, transações e analytics juntos | Sistema financeiro com relatórios ao vivo |
| Spanner | Relacional, escala horizontal, global | Transações globais em escala | Motor de reservas mundial |
| Bigtable | NoSQL de colunas largas | Volumes enormes, baixa latência por chave | Séries temporais de sensores de voo |
| Firestore | NoSQL de documentos, serverless | Apps móveis e web, sincronização offline | App de roteiro de viagem |
| BigQuery | Data warehouse, serverless | Analytics sobre dados grandes | Dez anos de reservas |
| Cloud Storage | Armazenamento de objetos | Arquivos, mídia, backups, data lakes | Passaportes digitalizados, imagens |

## Como funciona na prática

O comitê de arquitetura preenche uma tabela de decisão, uma linha por sistema, e registra o porquê.

```text
System               Need                                 Choice
Booking engine       relational, global, always on        Spanner
Trip app             flexible docs, offline, real time    Firestore
Flight sensors       billions of rows, ms reads by key    Bigtable
Finance (Postgres)   keep Postgres, faster, live reports  AlloyDB for PostgreSQL
Back office CRM      MySQL app, regional, standard        Cloud SQL for MySQL
Reporting            10 years, SQL analysis, dashboards   BigQuery
Documents, images    files of any size, cheap, durable    Cloud Storage
```

### Lendo as decisões

Três perguntas guiam a maioria das escolhas:

1. **Os dados são relacionais, com transações?** Se sim, escolha Cloud SQL, AlloyDB ou Spanner. Decida por escala e motor: Cloud SQL para necessidades padrão, AlloyDB para PostgreSQL exigente, Spanner para escala horizontal global.
2. **É um volume enorme de leituras e gravações por chave, ou documentos flexíveis de um app?** Bigtable para o primeiro, Firestore para o segundo.
3. **É para análise, e não para rodar um app?** BigQuery.

Arquivos e mídia vão para o Cloud Storage, muitas vezes com uma referência guardada no banco de dados.

### A explicação para o negócio

O presidente do comitê explica o resultado à diretoria com uma linha por escolha. O Spanner permite que as reservas cresçam no mundo todo sem dividir o banco por país. O Firestore mantém o app funcionando offline. O BigQuery dá a finanças e marketing um só lugar para fazer perguntas. Cada escolha é totalmente gerenciada, então a equipe não gasta tempo aplicando patches em servidores de banco de dados.

## Armadilhas comuns

- **Usar o BigQuery como banco de dados de aplicação.** Ele foi feito para analytics, não para muitas transações pequenas.
- **Escolher Spanner para um app regional pequeno.** O Cloud SQL é mais simples e barato quando escala global não é necessária.
- **Guardar arquivos grandes dentro de um banco de dados.** Mantenha a mídia no Cloud Storage e guarde o link.
- **Achar que NoSQL significa sem estrutura.** Firestore e Bigtable têm modelos de dados; só não são tabelas com esquema fixo.
- **Esquecer que o AlloyDB é compatível com PostgreSQL.** É o passo natural para uma carga PostgreSQL que precisa de mais desempenho.

## Foco do exame

- Definir relacional, não relacional, SQL, NoSQL e armazenamento de objetos.
- Associar um caso de uso de negócio a Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery ou Cloud Storage.
- Diferenciar repositórios transacionais do data warehouse analítico.
- Explicar o valor de negócio de serviços de dados totalmente gerenciados.

## Resumo

- Relacional: Cloud SQL (padrão), AlloyDB (PostgreSQL de alto desempenho), Spanner (escala global).
- NoSQL: Bigtable (enorme, baixa latência por chave), Firestore (documentos para apps).
- O BigQuery é o data warehouse serverless para analytics.
- O Cloud Storage guarda objetos como arquivos, mídia e dados de data lake.
- Escolha pelo formato dos dados, pela escala e pelo objetivo: rodar um app ou analisar.
