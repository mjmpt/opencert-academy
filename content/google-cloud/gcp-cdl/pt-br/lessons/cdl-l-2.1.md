---
id: cdl-l-2.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.1]
lang: pt-br
title: "O papel dos dados: bancos de dados, data warehouses, data lakes, tipos de dados, a cadeia de suprimento de dados e governança"
summary: "Por que os dados importam, como bancos de dados, data warehouses e data lakes diferem, quais tipos de dados existem, como os dados vão da criação à ação e por que governança e abertura evitam silos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-a-data-lake
    title: "What is a data lake? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data lake"]
  - url: https://cloud.google.com/learn/what-is-a-data-warehouse
    title: "What is a data warehouse? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/knowledge-catalog/docs/metadata-overview
    title: "About metadata in Knowledge Catalog (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Knowledge Catalog", "formerly Dataplex Universal Catalog"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket de dados: quatro definições conflitantes de "vendas totais"
Uma rede com 300 supermercados acumula dados em silos: caixas POS gravam vendas localmente, o app de fidelidade registra cliques à parte, marketing compra dados climáticos e caminhões enviam GPS. Cada área leva uma planilha diferente para a reunião de segunda. O novo CDO pede uma visão única, confiável e governada para prever demanda e reabastecer com IA.
:::

## Repositórios, tipos de dados e cadeia de suprimento de dados

Armazenar bytes sem organização gera custo; dados bem governados entregam vantagem competitiva em quatro frentes: **insights em tempo real** (detectar falta de pão nas lojas antes do almoço), **tendências** (crescimento de produtos plant-based), **decisões estratégicas** (novas filiais, preços, fornecedores) e **combustível para IA** (modelos aprendem diretamente da qualidade dos dados).

| Repositório | O que guarda | Otimização | Exemplo no Google Cloud |
|---|---|---|---|
| **Banco operacional** | Registros transacionais atuais | Leituras/escritas pequenas e rápidas | Cloud SQL, Spanner |
| **Data warehouse** | Histórico estruturado e curado | Consultas analíticas SQL e BI | **BigQuery** |
| **Data lake** | Arquivos brutos de qualquer formato | Armazenamento barato e exploração ML | **Cloud Storage** |
| **Lakehouse** | Camada unificada lago + warehouse | Governança única sobre formatos abertos | BigQuery + Cloud Storage |

Classifique os conjuntos em **duas dimensões independentes**:

- **Por origem**: **first-party** (coletado diretamente dos seus clientes, apps e caixas POS), **second-party** (dados first-party de um parceiro compartilhados por acordo direto, como cronogramas de entrega de um fornecedor) e **third-party** (agregados e vendidos amplamente por corretores externos, como dados demográficos e meteorológicos).
- **Por estrutura**: **estruturado** (tabelas rígidas com linhas e colunas fixas), **semiestruturado** (chaves flexíveis como JSON, XML e logs) e **não estruturado** (fotos, vídeos, áudios, avaliações em texto livre e PDFs). A maior parte dos dados corporativos hoje é não estruturada.

## A cadeia de suprimento de dados em seis etapas e governança

Os dados geram retorno real somente quando percorrem todo o ciclo até a **ativação**:

1. **Gênese**: criados quando um cliente compra, um caminhão envia GPS ou alguém toca no app.
2. **Coleta**: ingeridos por lotes ou pipelines contínuos em streaming.
3. **Processamento**: limpos, deduplicados, validados, enriquecidos e transformados.
4. **Armazenamento**: gravados no repositório certo (lago bruto no Cloud Storage, dados curados no BigQuery).
5. **Análise**: consultados por SQL, painéis BI, modelos preditivos ou agentes de IA.
6. **Ativação**: convertidos em ação operacional concreta (reposição automática de estoque ou cupons personalizados).

A **governança de dados** (**Knowledge Catalog (antes Dataplex Universal Catalog)**) define donos, regras de qualidade, linhagem, controle de acesso, retenção e privacidade em lakes e warehouses. Ao mesmo tempo, **formatos abertos e interoperáveis** (Parquet, Apache Iceberg e SQL padrão) eliminam silos departamentais e reduzem o risco de *vendor lock-in*.

## Diferenças práticas entre banco, data warehouse e data lake

Equipes iniciantes costumam confundir os três repositórios porque todos armazenam dados digitais. Na prática, cada um resolve um problema diferente:

- **Banco de dados operacional**: otimizado para milhares de pequenas leituras e escritas por segundo. Quando um cliente passa no caixa do supermercado, o banco registra a venda, baixa o estoque e confirma o pagamento em milissegundos. Rodar relatórios históricos pesados diretamente ali deixaria o caixa lento para todos os clientes.
- **Data warehouse (BigQuery)**: recebe cópias históricas curadas e organizadas para análises SQL em larga escala. Permite cruzar anos de vendas com promoções, clima e regiões em segundos, abastecendo painéis executivos e previsões de demanda sem interferir na operação das lojas.
- **Data lake (Cloud Storage)**: guarda grandes volumes de dados brutos em seu formato nativo (JSON, CSV, imagens, áudios, logs de sensores e PDFs). É econômico para armazenar tudo agora e explorar depois com ciência de dados, machine learning e IA generativa.

## Como os dados geram valor em cada etapa da cadeia de suprimento

Na rede com 300 supermercados, perder qualidade em uma única etapa compromete todas as seguintes. Se os caixas POS gravam datas em formatos diferentes (**gênese**) ou se pipelines perdem eventos durante picos de sábado (**coleta**), relatórios de segunda-feira divergirão mesmo usando as ferramentas mais modernas. Por isso, o **processamento** aplica regras automáticas de limpeza, deduplicação, padronização de moeda e validação de esquema antes de gravar dados curados no **armazenamento**.

Na etapa de **análise**, times de negócio usam painéis no **Looker** e consultas SQL no **BigQuery** para entender padrões sazonais e rupturas frequentes. Mas o verdadeiro retorno financeiro aparece apenas na **ativação**: enviar um pedido automático de reposição para a padaria antes do almoço, ajustar preços regionais ou entregar um cupom relevante diretamente no aplicativo de fidelidade.

## Governança, qualidade e formatos abertos contra silos

Muitos projetos de dados falham não por falta de armazenamento, mas por falta de confiança. Quando marketing, finanças e logística calculam "vendas totais" de três maneiras distintas (com ou sem impostos, devoluções ou pedidos cancelados), reuniões viram disputas sobre qual planilha está correta. O **Knowledge Catalog** ajuda a resolver esse problema centralizando catálogo de metadados, linhagem de ponta a ponta, regras automáticas de qualidade e políticas unificadas de acesso tanto para data lakes quanto para data warehouses.

Além disso, adotar **formatos abertos** (como Apache Parquet, Apache Iceberg e SQL padrão) permite que diferentes motores de análise, ferramentas de BI e pipelines de IA consumam os mesmos conjuntos de dados sem cópias duplicadas e sem prender a empresa a um único formato proprietário. Com propriedade clara, checagens automatizadas e acesso governado, os dados deixam de ser um custo passivo de arquivamento e se tornam um ativo confiável para toda a organização.

Comece sempre pequeno: escolha um único indicador crítico (como "vendas totais diárias por loja"), documente sua fórmula oficial, conecte uma verificação automática de duplicatas e atrasos, e publique o painel compartilhado. Quando outras áreas enxergarem números consistentes em tempo real, a adesão à governança acontece de forma natural e sustentável.

## Superando silos organizacionais na prática

Tecnologia sozinha nunca resolve relatórios conflitantes porque **silos costumam refletir o organograma**, não limites de software. Designar um único dono para "vendas totais", aplicar checagens automáticas (zero IDs ausentes, zero recibos duplicados, atraso máximo de 15 minutos) e centralizar métricas no **Knowledge Catalog** garante confiança tanto para executivos quanto para modelos de IA.

```text
Etapa        Implementação na rede de supermercados           Plataforma / ferramenta
-----------  ----------------------------------------------  ----------------------
Gênese       Leitura no caixa POS, toque no app, GPS do caminhão Sistemas da loja, sensores
Coleta       Ingestão de eventos em tempo real por loja       Pipeline de streaming
Processamento Remover recibos duplicados, padronizar imposto/moeda Tarefas ETL gerenciadas
Armazenamento JSON/arquivos brutos -> lake; curados -> warehouse Cloud Storage, BigQuery
Análise      Painel executivo único + previsão de demanda     Looker, BigQuery ML
Ativação     Reposição automática de pão + cupom personalizado APIs de estoque e do app
Governança   1 responsável por "vendas totais", SLAs de qualidade, RBAC Knowledge Catalog
```

:::predict Uma varejista cria um data lake e envia gráficos PDF semanais, mas faltas na prateleira continuam iguais. Qual etapa falta?
**Ativação de dados.** Armazenar e visualizar só gera retorno quando processos ou automações **agem** sobre os insights.
:::

:::warning Não confunda data lake com warehouse nem governança com segurança
**Data lake** guarda dados brutos variados; **warehouse** guarda tabelas estruturadas para SQL analítico. **Governança** cobre donos, definições, qualidade, linhagem e retenção, além de controle de acesso.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-2.1
Diferencie **banco, warehouse e lake**, classifique dados por **origem e estrutura**, ordene as **seis etapas** (ênfase em **ativação**) e explique **Knowledge Catalog** e formatos abertos.
:::
