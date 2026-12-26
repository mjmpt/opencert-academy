---
id: dbx-l-4.10
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.10
lang: pt-br
title: Configurar Vector Search para contagem de embeddings, frequência de atualização, latência e custo
summary: Contagem de embeddings é aritmética de fragmentos e dimensão de modelo. Cadência de atualização escolhe padrões de sincronização e janelas
  honestas de desatualização. Latência é protegida por alocação de capacidade entre classes de carga. Custo abrange armazenamento, sincronização,
  consultas e reconstruções episódicas. Registros de configuração declaram trocas entre os quatro direcionadores juntos.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-search/create-ai-search
  title: Create AI Search endpoints and indexes (Databricks docs)
  checked: 2026-12-10
  expect:
  - Create AI Search endpoints and indexes
  - Delta Sync Index
- url: https://docs.databricks.com/aws/en/ai-search/ai-search
  title: Databricks AI Search (Databricks docs)
  checked: 2026-12-10
  expect:
  - Databricks AI Search
  - Delta Sync Index
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---
:::brief Cenário
O índice de manuais serve executivos e um trabalho de avaliação em lote a partir do mesmo endpoint. Crescimento de corpus dobrou volume de embeddings, documentos mudam a cada hora, orçamento interativo de latência é apertado e o financeiro questiona a conta. A equipe deve configurar a busca trocando contagem de embeddings, frequência de atualização, latência e custo, em vez de copiar inalterada uma configuração de tutorial.
:::

## O que você precisa saber

### Contagem de embeddings orienta custo de armazenamento, sincronização e reconstrução

Cada fragmento no índice carrega um vetor cuja dimensão e contagem determinam armazenamento e carga de sincronização. Dobrar fragmentos aproximadamente dobra essa carga, e mudar fragmentação ou modelos de embedding invalida vetores existentes por completo. Configuração começa, portanto, de contagens honestas: linhas de origem, fragmentos esperados por documento, dimensão vetorial do modelo de embedding escolhido e colunas sincronizadas para retorno. Equipes que estimam de tamanhos atuais de pasta subdimensionam o corpus de amanhã. Enunciados de exame plantam fatos de crescimento, como documentos dobrados ou uma mudança de fragmentação, para forçar recontagem. Declare a aritmética de contagem no registro de desenho, com a consequência de reconstrução de mudanças de embedding explicitada.

### Frequência de atualização decide expectativas de sincronização

Mudanças horárias de documentos precisam de comportamento de sincronização que mantenha o índice alinhado nessa cadência, enquanto um corpus atualizado mensalmente pode tolerar padrões mais lentos. Pipelines acionados de Delta Sync alinham atualizações a mudanças na origem sob o contrato de criação. Frequência também decide se janelas de evidência obsoleta são aceitáveis em horário comercial e devem ser comunicadas a donos da aplicação. Um desenho que promete respostas em tempo real sobre um padrão de sincronização noturno está mentindo com configuração. Combine o padrão de sincronização da lição dividida com o requisito de atualidade no enunciado e depois declare a janela aceita de desatualização em palavras simples para revisores.

### Latência é comprada com capacidade de endpoint e disciplina de consulta

Consultas interativas precisam de capacidade de endpoint dimensionada para carga interativa concorrente, profundidades de consulta combinadas à necessidade medida e filtros que estreitam a busca onde metadados permitem. Tráfego de avaliação em lote compartilhando o mesmo endpoint deve ser agendado ou separado para não consumir o orçamento interativo. Seleção de colunas também importa, porque retornar payloads amplos para cada resultado taxa o tratamento de respostas. Configuração de latência é, portanto, uma decisão de alocação de carga, e não um único botão. Enunciados de exame que contrastam usuários ao vivo com trabalhos em lote em um endpoint esperam raciocínio de separação ou agendamento. Nomeie cujo orçamento de latência a configuração protege primeiro.

### Custo decorre de armazenamento, sincronização, consultas e reconstruções juntas

Custo de busca tem componentes permanentes para endpoints e índices, componentes de volume para consultas e atividade de sincronização e componentes episódicos para reconstruções após mudanças de embedding ou fragmentação. Perguntas financeiras durante crescimento geralmente remontam a um componente ignorado, frequentemente reconstruções após troca de modelo ou colunas sincronizadas grandes demais. Revisão de configuração deve listar cada direcionador de custo com sua configuração atual e sua sensibilidade a crescimento. Disciplina de profundidade de consulta e colunas reduz custo em tempo de execução sem tocar atualidade. Disciplina de contagem de embeddings reduz custo de armazenamento ao preço de trabalho de fragmentação. Trocas declaradas assim permitem a aprovadores escolher conscientemente. Opções que prometem economia de custo excluindo um índice ou filtro exigido estão trocando função, e não custo.

## Como funciona na prática

O exemplo registra direcionadores de configuração como lista de verificação com donos. Nomes de endpoint, índice e tabela pertencem ao registro de implantação ao lado desses direcionadores.

```python
CONFIG_REVIEW = [
    'count chunks and vector dimension from the embedding model',
    'state sync pattern and accepted staleness window',
    'size endpoint capacity for interactive queries',
    'separate or schedule batch query traffic',
    'list storage, sync, query, and rebuild cost drivers',
]
```

Percorra os fatos do cenário pela lista de verificação. Crescimento dobrado de corpus invalida estimativas antigas de contagem, então volume de embeddings e carga de sincronização devem ser recontados antes de alegações de capacidade serem feitas. Mudanças horárias exigem um padrão de sincronização cuja janela de atualidade corresponda a expectativas de negócio, declarado com clareza. Latência interativa precisa de capacidade protegida de endpoint com avaliação em lote agendada ao redor dela. O financeiro recebe uma lista de direcionadores onde custo de reconstrução após mudanças de embedding é visível, em vez de surpreendente. Nenhum parâmetro único corrige as quatro pressões, que é exatamente o julgamento de configuração que o objetivo testa. Apresente direcionadores, configurações e trocas juntos e a revisão vira uma decisão, em vez de uma fatura surpresa.

Um registro de configuração deve expirar alto, e não silenciosamente. Escreva gatilhos de revisão no registro, como crescimento de corpus além de uma contagem declarada de fragmentos, um novo modelo de embedding, uma mudança de orçamento de latência ou uma variância mensal de custo além de uma faixa acordada. Quando um gatilho dispara, a revisão de configuração reexecuta com contagens novas, em vez de debater configurações obsoletas de tutorial. Esse hábito de expiração evita o padrão comum em que uma configuração sensata de lançamento se torna um acidente caro após dois trimestres de crescimento. O exame planta fatos de crescimento e mudança em enunciados de configuração para testar exatamente isso. Declare os gatilhos no momento da decisão e engenheiros futuros herdam uma agenda de revisão, em vez de um mistério.

### Comparação

| Direcionador | Alavanca de configuração | Troca incorrida |
| --- | --- | --- |
| Contagem e dimensão de embeddings | Disciplina de fragmentação e escolha de embedding | Custo de reconstrução quando qualquer um muda |
| Frequência de atualização | Padrão de sincronização e janela aceita de desatualização | Atualidade contra custo de sincronização e serviço |
| Latência interativa | Capacidade de endpoint, profundidade e filtros | Custo permanente de capacidade por responsividade de pico |
| Custo total | Colunas sincronizadas, profundidades, agendas, reconstruções | Economias que não devem excluir função exigida |

Quatro direcionadores interagem. Configuração declara os quatro com suas trocas, nunca um botão isolado.

Um catálogo recebe uma pequena correção a cada minuto, mas a maioria dos clientes consulta um instantâneo diário. Meça separadamente o maior tempo de espera aceitável para alterações urgentes de preço e descrições comuns. Compare o intervalo entre cada atualização de origem e o primeiro resultado de pesquisa correto na programação de sincronização proposta. Inclua a quantidade de embeddings processados e o custo da capacidade ociosa. Uma consulta rápida com o preço de ontem ainda pode deixar de atender ao objetivo comercial.

:::predict Um endpoint Vector Search atende usuários interativos e à avaliação em lote. O volume do corpus dobrou, os documentos mudam a cada hora, a latência interativa precisa ser baixa e o custo está subindo. Que evidências de configuração devem orientar as mudanças?
Meça o volume de embeddings, a frequência de sincronização e a defasagem, a capacidade do endpoint, a profundidade das consultas e os filtros, a latência e o custo total das duas cargas de trabalho. Defina explicitamente a janela de atualização e o orçamento de interação. Reduza custos somente quando a alteração preservar as funções necessárias e não tornar a latência interativa inaceitável.
:::

:::warning Armadilhas comuns
- Dimensionar a partir de contagens atuais de pasta enquanto o corpus dobra sob o desenho.
- Prometer respostas frescas sobre um padrão de sincronização cuja janela é noturna.
- Deixar tráfego de avaliação em lote consumir a capacidade de endpoint de que usuários interativos precisam.
- Esconder custo de reconstrução após mudanças de embedding até o financeiro descobri-lo.
- Cortar filtros ou colunas exigidos como falsa economia de custo.
:::

:::exam-lens Foco do exame
- Conte embeddings de volume de fragmentos e dimensão de modelo antes de dimensionar.
- Combine padrão de sincronização com cadência de atualização e declare a janela de desatualização.
- Proteja latência interativa com capacidade, profundidade, filtros e agendamento.
- Liste cada direcionador de custo, incluindo reconstruções, antes de aprovar configuração.
:::

## Resumo

- Contagem de embeddings é aritmética de fragmentos e dimensão de modelo.
- Cadência de atualização escolhe padrões de sincronização e janelas honestas de desatualização.
- Latência é protegida por alocação de capacidade entre classes de carga.
- Custo abrange armazenamento, sincronização, consultas e reconstruções episódicas.
- Registros de configuração declaram trocas entre os quatro direcionadores juntos.
