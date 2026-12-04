---
id: cdl-l-2.1
exam: gcp-cdl
lang: pt-br
title: "O papel dos dados: bancos de dados, data warehouses, data lakes, tipos de dados, a cadeia de suprimentos de dados e governança"
summary: "Por que os dados importam, como bancos de dados, data warehouses e data lakes diferem, quais tipos de dados existem, como os dados vão da criação à ação e por que governança e abertura evitam silos."
---

## Cenário

Uma rede de supermercados com 300 lojas tem dados por toda parte. Os sistemas de ponto de venda guardam as vendas em um banco de dados. O app de fidelidade guarda perfis de clientes em outro. O marketing compra dados de clima e dados demográficos de fornecedores externos. Os caminhões de entrega enviam sinais de GPS. Cada equipe tem sua própria planilha de "vendas totais", e os números não batem. O novo diretor de dados abre um chamado de projeto: "Construir uma visão única e confiável do negócio para prever demanda e treinar modelos de IA."

Este objetivo trata de por que os dados têm valor e de como uma organização os organiza, movimenta e governa.

## O que você precisa saber

### Por que os dados têm valor

O guia do exame lista quatro razões. Os dados permitem:

- **Gerar insights de negócio em tempo real**, como ver quais lojas estão ficando sem pão agora.
- **Identificar tendências**, como a alta na demanda por produtos à base de plantas.
- **Orientar decisões estratégicas**, como onde abrir a próxima loja.
- **Alimentar a IA**, porque modelos de machine learning aprendem com dados. Dados ruins ou espalhados significam modelos ruins.

### Bancos de dados, data warehouses e data lakes

Esses três repositórios têm finalidades diferentes.

- Um **banco de dados** (operacional ou transacional) guarda dados atuais de uma aplicação e lida com muitas leituras e gravações pequenas. O sistema de ponto de venda registra cada venda em um banco de dados.
- Um **data warehouse** guarda dados limpos e estruturados de muitas fontes, organizados para análise e relatórios. Responde a perguntas como "vendas por região por semana em três anos". O BigQuery é o data warehouse do Google Cloud.
- Um **data lake** guarda grandes volumes de dados brutos em formato nativo, estruturados ou não, a baixo custo. Cientistas de dados exploram e escolhem o que refinar. No Google Cloud, data lakes geralmente ficam no Cloud Storage.

| Repositório | Guarda | Otimizado para | Usuário típico |
|---|---|---|---|
| Banco de dados | Registros atuais e estruturados | Transações rápidas para um app | Aplicação |
| Data warehouse | Histórico limpo e estruturado | Análise, relatórios, dashboards | Analista, usuário de BI |
| Data lake | Dados brutos de qualquer tipo | Armazenamento barato, exploração, ML | Engenheiro de dados, cientista de dados |

Muitas organizações hoje combinam as ideias de lake e warehouse em um "lakehouse", em que uma plataforma consulta tanto dados brutos quanto curados.

### Tipos de dados

**Pela origem:**

- **Dados primários (first-party)**: coletados diretamente pela organização de seus próprios clientes e sistemas. Atividade no app de fidelidade e registros de vendas.
- **Dados de segunda parte (second-party)**: dados primários de outra organização, compartilhados diretamente com você por meio de um acordo. Um fornecedor que compartilha seus dados de entrega.
- **Dados de terceiros (third-party)**: coletados por uma parte externa que não é a coletora original e vendidos ou compartilhados amplamente. Dados demográficos comprados.

**Pela estrutura:**

- **Estruturados**: cabem em linhas e colunas com um esquema fixo. Transações de venda.
- **Semiestruturados**: têm alguma organização, como tags ou chaves, mas não um esquema fixo de tabela. JSON do app de fidelidade, arquivos de log.
- **Não estruturados**: sem modelo predefinido. Imagens, áudio, vídeo, texto livre como avaliações de clientes.

A maior parte dos dados de uma organização típica é não estruturada, e é a IA que os torna úteis em escala.

### A cadeia de suprimentos de dados

O guia descreve os dados passando por etapas:

1. **Gênese dos dados**: o dado é criado, por uma venda, um sensor ou uma ação do cliente.
2. **Coleta**: ele é capturado e trazido, por exemplo transmitido das lojas.
3. **Processamento**: ele é limpo, transformado e combinado.
4. **Armazenamento**: ele é guardado no repositório certo, como um lake ou um warehouse.
5. **Análise**: pessoas e modelos o consultam em busca de insight.
6. **Ativação**: o insight gera ação, como uma reposição automática ou uma oferta personalizada no app.

A ativação é onde o valor aparece. Dados que são guardados e analisados, mas nunca geram ação, são um custo, não um ativo.

### Governança de dados

**Governança de dados** é o conjunto de políticas, papéis e processos que tornam os dados confiáveis, seguros e corretamente usados. Abrange quem é dono de cada conjunto de dados, quem pode acessá-lo, como a qualidade é medida, por quanto tempo os dados são mantidos e como as regras de privacidade são cumpridas. Boa governança é o que permite à rede ter finalmente uma única definição de "vendas totais". No Google Cloud, o Dataplex Universal Catalog ajuda a descobrir, catalogar e governar dados entre lakes e warehouses.

### Abertura e interoperabilidade

**Silos** de dados surgem quando cada equipe guarda dados em sua própria ferramenta, que não conversa com as outras. **Dependência de fornecedor (vendor lock-in)** acontece quando os dados ficam em um formato proprietário caro de mover. Formatos abertos e plataformas interoperáveis, como formatos abertos de tabela e SQL padrão, deixam os dados circular entre ferramentas e nuvens. Isso elimina silos e mantém opções abertas para o futuro.

## Como funciona na prática

O diretor de dados mapeia os dados da rede na cadeia de suprimentos.

```text
Stage        Grocery example                       Store / tool
Genesis      sale at till, app tap, truck GPS ping  POS, app, sensors
Collection   events streamed every few seconds      streaming ingestion
Processing   remove duplicates, convert currencies  pipeline jobs
Storage      raw events -> data lake (Cloud Storage)
             curated sales -> data warehouse (BigQuery)
Analysis     dashboards, demand forecast model      BI tool, ML
Activation   auto reorder bread; app coupon         store systems, app
Governance   owner per dataset, access by role, quality checks, retention
```

### Resolvendo o problema das "vendas totais"

A equipe define um único dono para o conjunto de dados de vendas e uma única definição. As vendas curadas vão para o warehouse. O dashboard de cada equipe lê essa única tabela. As planilhas deixam de ser a fonte da verdade.

### Medindo a qualidade

O grupo de governança publica verificações de qualidade: nenhum ID de loja faltando, nenhum recibo duplicado, dados com no máximo quinze minutos. Essas verificações importam ainda mais quando modelos de IA treinam com os dados, porque os modelos repetem os erros com que aprendem.

## Armadilhas comuns

- **Chamar um data lake de warehouse.** Um lake guarda dados brutos de qualquer tipo; um warehouse guarda dados estruturados e limpos para análise.
- **Confundir dados de segunda parte com dados de terceiros.** Dados de segunda parte são compartilhados diretamente pela organização que os coletou; dados de terceiros vêm de um agregador externo.
- **Parar antes da ativação.** Insight que ninguém usa não traz valor.
- **Tratar governança apenas como segurança.** Ela também cobre propriedade, qualidade, definições e retenção.
- **Escolher formatos fechados por conveniência.** Isso cria silos e dependência que custam mais depois.

## Foco do exame

- Explicar por que os dados têm valor: insight, tendências, decisões e IA.
- Diferenciar bancos de dados, data warehouses e data lakes por finalidade e usuário.
- Classificar dados como primários, de segunda parte ou de terceiros, e como estruturados, semiestruturados ou não estruturados.
- Ordenar as etapas da cadeia de suprimentos de dados e explicar a ativação.
- Explicar por que governança e abertura evitam silos e dependência de fornecedor.

## Resumo

- Os dados geram insight, identificação de tendências, estratégia e IA.
- Banco de dados: dados atuais do app. Warehouse: analytics curado. Lake: dados brutos de qualquer tipo.
- Os dados vêm de primeira, segunda ou terceira parte e podem ser estruturados, semiestruturados ou não estruturados.
- A cadeia de suprimentos vai da gênese à ativação.
- A governança torna os dados confiáveis; a abertura evita silos e dependência.
