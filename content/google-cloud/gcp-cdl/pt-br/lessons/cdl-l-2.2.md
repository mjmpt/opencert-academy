---
id: cdl-l-2.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: pt-br
title: "Escolhendo um produto de dados do Google Cloud: Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery e Cloud Storage"
summary: "Dados relacionais e não relacionais, SQL e NoSQL, armazenamento de objetos e qual produto de dados do Google Cloud serve a cada caso de uso de negócio."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/alloydb/docs/overview
    title: "AlloyDB overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["PostgreSQL"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Spanner", "horizontal"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Bigtable", "low latency"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["document"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console
    title: "Load and query data (BigQuery documentation)"
    checked: 2026-12-23
    expect: ["Preview table data", "Query table data", "assigned_sex_at_birth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão de arquitetura: cinco cargas sem "um banco para tudo"
Uma empresa global de viagens reconstrói sua plataforma com cinco necessidades distintas: reservas mundiais consistentes, app móvel com sync offline, telemetria de sensores de voo, financeiro em PostgreSQL exigente e histórico analítico de dez anos. A diretoria pede o produto gerenciado ideal do Google Cloud para cada caso.
:::

## Modelos fundamentais: relacional, NoSQL e armazenamento de objetos

Escolher o serviço certo exige dominar quatro termos centrais:

- **Banco de dados relacional**: organiza registros em tabelas de linhas e colunas ligadas por chaves, impondo esquemas rígidos e transações ACID (pagamento e reserva confirmam juntos ou são revertidos juntos).
- **SQL (Structured Query Language)**: padrão aberto para consultar e atualizar dados relacionais entre ferramentas e provedores.
- **Banco não relacional (NoSQL)**: armazena documentos flexíveis, pares chave-valor ou colunas anchas em vez de tabelas normalizadas rígidas, priorizando escala horizontal elástica e baixa latência.
- **Armazenamento de objetos**: grava arquivos binários não estruturados (fotos, PDFs, vídeos, backups e arquivos brutos de data lake) em **buckets** planos com metadados ricos.

## Os sete produtos de dados do Google Cloud comparados

| Produto | Modelo e categoria | Ponto forte principal | Exemplo em viagens |
|---|---|---|---|
| **Cloud SQL** | Relacional gerenciado (MySQL, PostgreSQL, SQL Server) | Apps padrão e migração simples | CRM regional |
| **AlloyDB for PostgreSQL** | Compatível com PostgreSQL, alta performance | PostgreSQL exigente + analytics em tempo real | Financeiro ao vivo |
| **Spanner** | Relacional global, **escala horizontal** | Consistência forte, SQL e alta disponibilidade | Motor mundial de reservas |
| **Bigtable** | NoSQL **wide-column** | Escala petabyte e baixa latência por chave | Telemetria de sensores |
| **Firestore** | NoSQL **documento** serverless | Tempo real e **sync offline móvel** | App de itinerários |
| **BigQuery** | **Data warehouse** serverless | Analytics SQL em petabytes, BI e ML | Dez anos de reservas |
| **Cloud Storage** | **Armazenamento de objetos** | Fotos, PDFs, backups e data lakes | Cartões de embarque |

Todos esses serviços são **totalmente gerenciados** ou **serverless**: o Google Cloud cuida de provisionamento, patches, replicação e durabilidade enquanto sua equipe foca em modelagem, segurança e valor de negócio.

### Compare a prévia da tabela e os resultados da consulta no BigQuery

A equipe de viagens quer analisar anos de reservas no data warehouse. Use um conjunto de dados público pequeno para localizar onde conferir as colunas de origem e onde ler o relatório. As capturas vêm do guia de nomes de bebês do Google. O guia carrega a tabela de exemplo `babynames.names_2024`.

```oca-walkthrough
{
  "id": "cdl-l-2-2-bigquery-console",
  "mode": "screen",
  "platform": "Google Cloud console: BigQuery",
  "title": "Compare a prévia da tabela e os resultados da consulta no BigQuery",
  "trademark": "O Google publicou as duas capturas no guia do BigQuery. Elas são reproduzidas para ensino conforme as orientações do Google. O destaque é exibido separadamente. Google Cloud and BigQuery are trademarks of Google LLC.",
  "steps": [
    {
      "label": "Abra Preview",
      "img": "/static/course/gcp-cdl/bigquery-table-preview.webp",
      "alt": "Abra Preview",
      "hotspots": [
        {
          "x": 32.02846975,
          "y": 0.79681275,
          "w": 16.72597865,
          "h": 14.34262948
        }
      ],
      "note": "Veja as colunas name, assigned_sex_at_birth e count em algumas linhas da tabela antes de escrever a consulta."
    },
    {
      "label": "Abra Results",
      "img": "/static/course/gcp-cdl/bigquery-query-results.webp",
      "alt": "Abra Results",
      "hotspots": [
        {
          "x": 38.52242744,
          "y": 19.26229508,
          "w": 23.4828496,
          "h": 14.75409836
        }
      ],
      "note": "Depois de rodar a consulta, leia as cinco linhas filtradas e ordenadas em Results."
    }
  ]
}
```

```sql
SELECT name, count
FROM `babynames.names_2024`
WHERE assigned_sex_at_birth = 'M'
ORDER BY count DESC
LIMIT 5;
```

A aba Preview mostra algumas linhas de origem, inclusive valores excluídos pela consulta. No editor SQL, o exemplo seleciona registros com sexo masculino atribuído ao nascer, ordena por count e devolve cinco nomes. A aba Results mostra as linhas retornadas nessa execução.

Crédito das capturas ([Google BigQuery documentation](https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console), [Google screenshot guidance](https://about.google/brand-resource-center/guidance/)).

## Justificativa executiva por sistema

```text
Sistema                Produto escolhido      Justificativa de negócio em uma linha
---------------------  ---------------------  ----------------------------------------------------
Reservas mundiais      Spanner                Escala global sem dividir bancos por país
App móvel de itinerário Firestore              Sincroniza facilmente offline quando viajantes embarcam
Telemetria de voos     Bigtable               Ingere bilhões de linhas de sensores com leituras em ms
Financeiro (PostgreSQL) AlloyDB for PostgreSQL Mantém as habilidades em PostgreSQL e acelera relatórios ao vivo
Back-office regional   Cloud SQL (MySQL)      Menor atrito, totalmente gerenciado, sem patches de SO
Data warehouse de BI de 10 anos BigQuery       Um hub SQL serverless para finanças e marketing
Documentos e imagens   Cloud Storage          Armazenamento de objetos durável e econômico para arquivos de qualquer tamanho
```

Separe sempre arquivos grandes no **Cloud Storage** e análises pesadas no **BigQuery** para nunca atrasar transações ativas. Documente tamanho, TPS de pico, downtime aceitável e motor antes de migrar.

## Como evitar escolhas excessivas ou inadequadas de banco de dados

Na revisão arquitetural da empresa global de viagens, o erro mais caro seria padronizar "um único banco para tudo". Cada serviço do Google Cloud foi desenhado para um padrão específico de leitura, escrita, latência e consistência:

- **Quando escolher Cloud SQL em vez de Spanner**: aplicações regionais padrão (CRM, back-office, portais internos) em MySQL, PostgreSQL ou SQL Server rodam com menor custo e mínima complexidade no **Cloud SQL**. Reservar **Spanner** apenas para sistemas que realmente exigem consistência forte em escala horizontal global evita gastos e complexidade desnecessários.
- **Quando evoluir de Cloud SQL para AlloyDB**: cargas PostgreSQL críticas que atingem limites de desempenho ou exigem análises em tempo real sobre dados operacionais se beneficiam diretamente do **AlloyDB for PostgreSQL**, mantendo compatibilidade com o código existente da equipe.
- **Quando escolher Firestore em vez de Bigtable**: ambos são NoSQL totalmente gerenciados, mas atendem a necessidades opostas. **Firestore** brilha em aplicativos móveis e web que precisam de documentos flexíveis, atualizações em tempo real e sincronização offline nativa. **Bigtable** é ideal para ingestão massiva de séries temporais, telemetria de sensores e dados IoT em escala de petabytes com latência consistente de milissegundos por chave.
- **Por que nunca usar BigQuery como banco transacional**: embora aceite SQL padrão, o **BigQuery** é otimizado para varreduras colunares em milhões ou bilhões de linhas (OLAP), não para atualizações individuais de carrinho ou reserva a cada milissegundo (OLTP).

## Checklist prático antes de aprovar uma plataforma de dados

Antes de escolher definitivamente o serviço de dados para um novo sistema, valide seis pontos com engenharia, segurança e finanças:

1. **Modelo dos dados**: tabelas relacionais rígidas, documentos JSON flexíveis, séries temporais maciças ou arquivos binários não estruturados?
2. **Escopo geográfico e disponibilidade**: uma única região com alta disponibilidade basta, ou há exigência de escritas consistentes em múltiplos continentes?
3. **Padrão de acesso e latência**: leituras pontuais abaixo de 10 ms, sincronização offline em celulares ou agregações históricas sobre terabytes?
4. **Habilidades existentes da equipe**: preservar experiência em SQL/PostgreSQL reduz tempo de entrega e risco operacional durante a migração.
5. **Requisitos de conformidade e criptografia**: residência regional de dados, retenção legal, auditoria de acessos e chaves gerenciadas pelo cliente (CMEK).
6. **Crescimento e custo total (TCO)**: estime volume anual, transações por segundo em datas de pico e custos de replicação ou backup.

## Combinando múltiplos serviços de forma limpa

Arquiteturas modernas combinam produtos complementares naturalmente: um aplicativo de viagens grava reservas críticas no **Spanner**, armazena cartões de embarque em PDF no **Cloud Storage**, sincroniza itinerários no celular via **Firestore**, coleta sensores de voo no **Bigtable** e envia cópias históricas para o **BigQuery**, onde equipes de negócio executam análises e modelos de ML sem afetar os clientes em viagem.

Separar cada responsabilidade no serviço certo reduz incidentes de plantão, simplifica o dimensionamento automático em temporadas altas e mantém os custos alinhados diretamente ao valor entregue por cada aplicação. Revise anualmente essa matriz junto com relatórios de consumo e métricas de latência para confirmar que cada sistema continua no produto mais adequado conforme o negócio evolui.

:::predict Um desenvolvedor quer guardar fotos de 5 MB em colunas do Cloud SQL e rodar relatórios de dez anos nele. Quais duas opções são melhores?
Salve imagens no **Cloud Storage** (mantendo só referências no banco) e envie dados históricos para o **BigQuery** sem onerar o banco transacional.
:::

:::warning Evite exagerar com Spanner ou usar BigQuery para OLTP
Use **Cloud SQL** para apps regionais simples; reserve **Spanner** para escala global. Nunca use **BigQuery** como banco transacional de checkout.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-2.2
Associe cada necessidade a **Cloud SQL**, **AlloyDB**, **Spanner**, **Bigtable**, **Firestore**, **BigQuery** e **Cloud Storage**.
:::
