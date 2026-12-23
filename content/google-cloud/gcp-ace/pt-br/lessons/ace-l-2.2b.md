---
id: ace-l-2.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: pt-br
title: "Escolhendo um banco de dados: Cloud SQL, Spanner, Firestore, Bigtable e BigQuery"
summary: "Associe um requisito de dados ao banco de dados gerenciado ou ao serviço de análise corretos e crie a primeira instância."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["spanner"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["firestore"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigtable"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Quatro equipes pedem um banco de dados na mesma semana. Pedidos precisa de um banco relacional com transações para uma loja online que roda em uma única região. Um livro-razão global precisa de consistência forte entre continentes. Um aplicativo móvel precisa de documentos flexíveis com sincronização offline. Um grupo de análise quer consultar 20 TB de logs de cliques com SQL, e a equipe de IoT precisa ingerir milhões de gravações de sensores por segundo e lê-las por chave. Você precisa escolher um serviço para cada uma.
:::

## Comparando serviços de banco de dados

### A decisão em uma tabela

| Serviço | Tipo | Escala | Bom para | Não serve para |
|---|---|---|---|---|
| Cloud SQL | Relacional (MySQL, PostgreSQL, SQL Server) | Verticalmente, réplicas de leitura | Aplicações web típicas, migração sem reescrita | Escrita em escala global |
| AlloyDB para PostgreSQL | Relacional, compatível com PostgreSQL | Verticalmente, pools de leitura | Cargas exigentes de PostgreSQL e cargas pesadas de análise | Aplicações muito pequenas |
| Spanner | Relacional, escalável horizontalmente | Horizontalmente, global | Transações globais consistentes, escala muito alta | Aplicações pequenas e simples |
| Firestore | Documentos (NoSQL) | Automaticamente | Aplicações móveis e web, esquema flexível, sincronização offline | Junções relacionais pesadas |
| Bigtable | NoSQL de colunas largas | Horizontalmente, por nós | Séries temporais, IoT, vazão muito alta por chave de linha | SQL ad hoc, transações entre linhas |
| BigQuery | Data warehouse sem servidor | Automaticamente | Análises em SQL sobre conjuntos de dados enormes | Transações de linha com baixa latência |

Uma divisão inicial útil: a carga é **transacional (OLTP)** ou **analítica (OLAP)**? Sistemas transacionais leem e gravam registros pequenos com rapidez e precisam de consistência. Sistemas analíticos varrem grandes volumes para responder perguntas. O BigQuery é analítico. Cloud SQL, Spanner e Firestore são transacionais. O Bigtable é um armazenamento de chave-valor de alta vazão.

### Cloud SQL

O **Cloud SQL** é MySQL, PostgreSQL ou SQL Server gerenciados. O Google cuida das correções, dos backups e do failover, e você gerencia o esquema e as consultas. Para alta disponibilidade, ative a opção de **alta disponibilidade**, que coloca um standby em outra zona da mesma região com replicação síncrona e failover automático. As **réplicas de leitura** descarregam as leituras e podem estar em outras regiões, mas não são alvos automáticos de failover do primário. O armazenamento pode crescer automaticamente, mas a computação é ampliada ou reduzida alterando o tamanho da máquina, o que causa um reinício curto.

### Spanner

O **Spanner** é um banco relacional que escala horizontalmente e oferece consistência forte, inclusive entre regiões, com SQL e esquemas. Você dimensiona por unidades de processamento ou nós e escolhe uma configuração regional ou multirregional. Escolha-o quando um modelo relacional precisa escalar além do que um primário do Cloud SQL consegue suportar, ou quando usuários de vários continentes precisam de gravações consistentes.

### Firestore

O **Firestore** é um banco de dados de documentos sem servidor. Os dados são guardados em coleções de documentos com campos flexíveis. Ele tem listeners em tempo real, suporte offline nos SDKs de cliente e escalonamento automático. As consultas usam índices e precisam corresponder aos índices disponíveis. É uma boa escolha para aplicações móveis e dados de perfil de usuário.

### Bigtable

O **Bigtable** é um armazenamento NoSQL esparso de colunas largas, com latência muito baixa e vazão muito alta. Você projeta uma **chave de linha** que distribui a carga e atende ao seu padrão de leitura, como o ID do sensor seguido de um carimbo de tempo invertido. Ele não tem junções SQL nem transações entre várias linhas.

### BigQuery

O **BigQuery** separa o armazenamento da computação, cobra pelos dados armazenados e pelo processamento das consultas (sob demanda, por bytes processados, ou por capacidade reservada), e executa SQL padrão. Você carrega os dados em lotes, transmite-os por streaming ou consulta-os no lugar, a partir do Cloud Storage, com tabelas externas. O **particionamento** (normalmente por data) e o **agrupamento (clustering)** reduzem os dados que uma consulta varre, que é o principal controle de custo.

## Combinar cada carga ao banco adequado

Crie o banco de dados de pedidos como uma instância do Cloud SQL para PostgreSQL com alta disponibilidade e IP privado:

```bash
gcloud sql instances create orders-db \
  --database-version=POSTGRES_16 \
  --region=europe-west4 \
  --tier=db-custom-4-16384 \
  --availability-type=REGIONAL \
  --network=projects/net-hub-prod/global/networks/retail-vpc \
  --no-assign-ip \
  --backup-start-time=02:00 --enable-point-in-time-recovery

gcloud sql databases create orders --instance=orders-db
gcloud sql users create app --instance=orders-db --password="$(openssl rand -base64 24)"
```

`--availability-type=REGIONAL` ativa o standby de alta disponibilidade. Guarde a senha gerada no Secret Manager, e não em um script.

Crie um banco de dados Firestore e um conjunto de dados do BigQuery com uma tabela particionada:

```bash
gcloud firestore databases create --location=eur3 --type=firestore-native

bq --location=EU mk --dataset ecom-data-dev-4823:clickstream
bq mk --table --time_partitioning_field=event_date --clustering_fields=user_id \
  ecom-data-dev-4823:clickstream.events event_date:DATE,user_id:STRING,page:STRING
```

Uma instância e uma tabela do Bigtable para os sensores:

```bash
gcloud bigtable instances create iot-sensors --display-name="IoT sensors" \
  --cluster-config=id=iot-c1,zone=europe-west4-a,nodes=3
cbt -instance=iot-sensors createtable readings
cbt -instance=iot-sensors createfamily readings m
```

### Associando as cinco equipes

| Equipe | Escolha | Motivo |
|---|---|---|
| Loja online de pedidos | Cloud SQL (HA regional) | Relacional padrão, uma região |
| Livro-razão global | Spanner multirregional | Consistência forte entre continentes |
| Aplicativo móvel | Firestore | Modelo de documentos, sincronização offline |
| Análise de cliques | BigQuery | SQL sem servidor sobre terabytes |
| Sensores IoT | Bigtable | Alta vazão de gravação, leituras por chave |

A migração de bancos existentes é tratada pelo **Database Migration Service** para MySQL, PostgreSQL e outros mecanismos, que usa replicação contínua para reduzir a indisponibilidade na troca.

### Operando a escolha: conectividade, escala e migração

Escolher o serviço é só metade do trabalho. Para o Cloud SQL, conecte as aplicações pelo **Cloud SQL Auth Proxy** ou pelos conectores das linguagens, que usam autorização baseada em IAM e criptografam o tráfego, em vez de liberar faixas de IP público na lista de permissões. O IP privado exige o acesso privado a serviços, que reserva uma faixa na sua VPC para serviços gerenciados pelo Google. A janela de manutenção da instância e o período de negação de manutenção permitem manter os reinícios longe dos dias de movimento.

Para a escala, a escada muda conforme o serviço. O Cloud SQL escala para cima trocando o tier (um reinício curto) e para fora, nas leituras, com réplicas. O Spanner adiciona nós ou unidades de processamento com o serviço no ar. O Firestore escala sem ação manual, embora as gravações concentradas em um mesmo documento tenham limite por segundo. O Bigtable adiciona nós online e redistribui os dados. O BigQuery escala a computação nos bastidores, e, para um custo previsível, você pode comprar slots reservados com uma edição em vez de pagar por terabyte varrido.

Quando as equipes perguntam sobre mover um banco existente, trate isso como uma decisão separada. O Database Migration Service cuida de migrações homogêneas para o Cloud SQL e o AlloyDB, com replicação contínua e uma promoção controlada. Uma migração heterogênea, por exemplo do Oracle para o PostgreSQL, acrescenta conversão de esquema e mudanças nas aplicações, então planeje tempo para testes. Use `bq load` ou o BigQuery Data Transfer Service para levar arquivos e dados de SaaS para a análise, e mantenha os bancos operacionais fora das consultas analíticas, replicando ou exportando os dados para o BigQuery.

Por fim, lembre-se do licenciamento e da conformidade. O SQL Server no Cloud SQL inclui a licença no preço, enquanto trazer a sua própria licença para o Compute Engine usa nós sole-tenant em algumas regras. As chaves gerenciadas pelo cliente protegem os dados em repouso no Cloud SQL, no Spanner, no Bigtable, no Firestore e no BigQuery, se a política exigir controle seu sobre a chave.

```oca-lab
{
  "id": "ace-l-2-2b-db-choice",
  "type": "branch",
  "title": "Escolher o serviço de banco de dados ou analytics correto",
  "prompt": "Associe cada requisito de carga de trabalho ao serviço gerenciado recomendado no Google Cloud.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "Um livro-razão global de pagamentos exige SQL relacional, consistência ACID forte entre continentes e escrita horizontal. Qual serviço atende?",
      "choices": [
        {
          "label": "Cloud Spanner",
          "next": "q2",
          "verdict": "best",
          "outcome": "Consistência global forte",
          "explain": "O Spanner combina SQL relacional com consistência externa e escala horizontal multirregião."
        },
        {
          "label": "Cloud SQL",
          "verdict": "avoid",
          "outcome": "Limite regional de escrita",
          "explain": "O Cloud SQL é relacional regional sem particionamento horizontal global de escrita."
        }
      ]
    },
    "q2": {
      "prompt": "Uma equipe de analytics quer rodar SQL em petabytes de arquivos Parquet com cobrança serverless por consulta. Qual serviço atende?",
      "choices": [
        {
          "label": "BigQuery",
          "next": "q3",
          "verdict": "best",
          "outcome": "Data warehouse serverless",
          "explain": "O BigQuery foi criado para OLAP SQL em larga escala separando armazenamento e computação."
        },
        {
          "label": "Cloud Bigtable",
          "verdict": "avoid",
          "outcome": "Focado em NoSQL de baixa latência",
          "explain": "O Bigtable atende séries temporais chave-valor de alta vazão, não BI SQL ad-hoc."
        }
      ]
    },
    "q3": {
      "prompt": "Uma frota IoT envia 200.000 leituras por segundo exigindo latência de milissegundos por ID e timestamp. Qual serviço atende?",
      "choices": [
        {
          "label": "Cloud Bigtable",
          "verdict": "best",
          "outcome": "Escala colunar de baixa latência",
          "explain": "O Bigtable se destaca em ingestão massiva de séries temporais e IoT."
        },
        {
          "label": "Firestore",
          "verdict": "avoid",
          "outcome": "Voltado a documentos de app",
          "explain": "O Firestore prioriza dados de documentos para apps web/móveis, não vazão extrema IoT."
        }
      ]
    }
  }
}
```

## Pontos de atenção operacionais

- **Usar o Cloud SQL quando a escala global é um requisito rígido.** Um primário único tem limites. O Spanner é a opção relacional escalável horizontalmente.
- **Usar o BigQuery como banco de dados de aplicação.** Ele foi feito para análise, não para milhares de atualizações de uma linha por segundo.
- **Tratar réplicas de leitura como alta disponibilidade.** Ative a opção de HA para failover e use as réplicas para escalar leituras.
- **Uma chave de linha ruim no Bigtable.** Chaves sequenciais, como carimbos de tempo, criam pontos de concentração. Adicione um prefixo que distribua as gravações.
- **Tabelas do BigQuery sem particionamento.** Varreduras completas custam mais e rodam mais devagar.
- **IP público em um banco de dados.** Prefira o IP privado e o Cloud SQL Auth Proxy ou os conectores.

:::exam-lens O que o exame testa
- Escolha um banco de dados a partir do tipo de carga, da escala, da consistência e do estilo de consulta.
- Saiba o que a opção de HA faz e o que uma réplica de leitura não faz.
- Saiba como reduzir o custo do BigQuery com particionamento, agrupamento e limites de consulta.
- Reconheça o projeto da chave de linha do Bigtable como a chave do desempenho.
- Crie instâncias com comandos básicos de gcloud, bq e cbt.
:::
