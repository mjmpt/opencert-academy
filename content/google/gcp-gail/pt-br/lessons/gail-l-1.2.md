---
id: gail-l-1.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.2
lang: pt-br
title: 'Dados para IA generativa: qualidade, tipos, embeddings e recuperação'
summary: Como a qualidade dos dados, formatos estruturados e não estruturados, conjuntos rotulados e não rotulados e embeddings vetoriais afetam
  a precisão e o custo de IA generativa no Google Cloud.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/embeddings
  title: Embeddings APIs overview
  checked: 2026-12-13
  expect:
  - capture the meaning
  - Semantic search
  - Outlier Detection
  - text and multimodal embedding models
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/vector-search/overview
  title: Vector Search
  checked: 2026-12-13
  expect:
  - Dense embeddings
  - Sparse embeddings
  - Hybrid search
  - Dataset size and restricts
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning/supervised-tuning
  title: About supervised fine-tuning for Gemini models
  checked: 2026-12-13
  expect:
  - Extractive question answering
  - 1GB for JSONL
  - us and eu multi-region endpoints
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/rag-engine/use-feature-store-with-rag
  title: Use Agent Platform Feature Store in RAG Engine
  checked: 2026-12-13
  expect:
  - approximate nearest neighbors
  - BigQuery table or view
  - CreateRagCorpus API
- url: https://cloud.google.com/products/gemini-enterprise-agent-platform/pricing
  title: Google Cloud pricing for Gemini Enterprise Agent Platform
  checked: 2026-12-13
  expect:
  - Vector Search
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
Uma varejista de roupas apresenta à liderança seu primeiro projeto-piloto de IA generativa após três semanas de testes, mas os resultados decepcionam. Clientes que pesquisam por "vestido preto de verão" não encontram peças sem mangas porque os títulos só mostram códigos internos de marca. Em outro teste, o ajuste fino para classificar o catálogo produz rótulos inconsistentes, pois as equipes de merchandising formataram as planilhas de maneiras diferentes em cada região. A equipe de segurança também questiona o uso de chaves de criptografia gerenciadas pelo cliente e a residência de dados no ajuste e na recuperação. Antes de ampliar os gastos, a liderança precisa entender como qualidade, tipos de dados, rótulos e embeddings determinam os resultados da IA generativa.
:::

## O que você precisa saber

### Dimensões de qualidade e disponibilidade dos dados

Modelos de base não compensam dados ausentes, inconsistentes ou inacessíveis. No Google Cloud, líderes avaliam conjuntos de dados corporativos em seis dimensões:

- **Completude.** A falta de atributos prejudica a recuperação e o ajuste. No exemplo de chatbot para livros da API Embeddings, indexar apenas títulos aproxima livros com nomes parecidos, mesmo que tenham enredos distintos. Resumos e gêneros melhoram a comparação semântica. Esquemas do Feature Store para RAG também exigem `corpus_id`, `file_id` e `chunk_id` preenchidos.
- **Consistência.** Formatação uniforme evita comportamento ruidoso. Dados rotulados para supervised fine-tuning devem seguir convenções consistentes, como substituir nomes de interlocutores por `#Person1` e `#Person2` para remover informações de identificação pessoal (PII) dos resumos de conversas.
- **Relevância.** Índices com arquivos antigos ou fora do assunto prejudicam a recuperação. Vector Search usa conjuntos de referência para medir recall, a proporção de vizinhos mais próximos corretos retornados. Por exemplo, 19 de 20 correspondem a 95% de recall. O serviço também oferece Streaming Update para ingestão em tempo real.
- **Disponibilidade.** Confirme onde os dados podem ser processados e armazenados. No Gemini Enterprise Agent Platform, tarefas de supervised fine-tuning só usam endpoints multirregionais `us` e `eu`. A região global não oferece Customer-Managed Encryption Keys (CMEK) nem Data Residency Zones (DRZ). RAG Engine oferece VPC-SC e CMEK, mas não controles de residência de dados e AXT.
- **Custo.** O tamanho do conjunto de dados e a filtragem afetam o gasto com infraestrutura. O [preço do Vector Search](https://cloud.google.com/products/gemini-enterprise-agent-platform/pricing) inclui as VMs que hospedam o índice, além da criação e das atualizações. Para volumes moderados, até uma configuração mínima pode oferecer alta vazão. Conjuntos maiores e mais restricts, ou regras de filtragem, aumentam o uso de memória e a quantidade de shards. O supervised fine-tuning cobra tokens de treinamento, calculados pelos tokens do conjunto multiplicados pelas épocas.
- **Formato.** Os serviços do Google Cloud têm limites específicos. Supervised fine-tuning usa JSONL de até 1 GB, com até 10 milhões de exemplos só de texto ou 300 mil multimodais e 131.072 tokens de entrada e saída por exemplo. No RAG Engine com Feature Store, trechos e embeddings `ARRAY<FLOAT64>` vêm de uma tabela ou visualização do BigQuery.

### Dados estruturados e não estruturados, rotulados e não rotulados

Iniciativas de IA corporativa combinam duas distinções independentes: estrutura dos dados e presença de rótulos.

- **Dados estruturados** seguem um esquema definido, com campos tipados, linhas e colunas. Um exemplo é uma tabela BigQuery com `corpus_id`, `file_id`, `chunk_id`, `chunk_data_type`, `chunk_data`, `file_original_uri` e `embeddings`, ou um arquivo JSONL de registros de classificação formatados.
- **Dados não estruturados** não têm esquema tabular fixo e abrangem boa parte do conteúdo operacional: descrições de produtos, avaliações, conversas de suporte, PDFs, fotos, gravações de áudio e vídeos.
- **Dados rotulados** associam entradas a saídas esperadas verificadas. O supervised fine-tuning no Gemini Enterprise Agent Platform usa esses conjuntos para ensinar formatos de saída, rótulos de classificação, regras de resumo, extractive question answering, que retorna trechos exatos do contexto, ou personas de conversa em texto, imagem, áudio, vídeo e documentos.
- **Dados não rotulados** não têm respostas esperadas atribuídas por pessoas. Organizações usam texto, imagens e vídeos não rotulados em modelos de embeddings para busca semântica, agrupamento, detecção de valores atípicos e RAG, sem criar rótulos de treinamento manualmente.

### Transformar dados não estruturados em vetores pesquisáveis com embeddings

Embeddings são representações numéricas de texto, imagens ou vídeos que codificam significado e relações semânticas em vetores de números de ponto flutuante. O comprimento do vetor é sua dimensionalidade. A distância numérica entre dois vetores, como a distância por produto escalar no Feature Store, permite medir semelhança mesmo sem palavras-chave em comum.

O Gemini Enterprise Agent Platform oferece modelos de embeddings de texto e multimodais:

- **Embeddings de texto** apoiam busca semântica, que classifica trechos por significado, além de classificação, agrupamento, Outlier Detection, que encontra registros menos relacionados ao conjunto, e interfaces de conversação.
- **Embeddings multimodais** convertem imagens, texto e vídeo em vetores. Assim, aplicações classificam imagens, buscam semelhanças visuais, recomendam produtos e pesquisam conteúdo em vídeo. A pesquisa pode relacionar consultas de texto a quadros de vídeo ou encontrar vídeos parecidos com uma imagem.

No varejo online, embeddings multimodais transformam fotos de produtos em vetores de imagem, que representam estilo, paleta de cores e corte, e descrições e avaliações em vetores de texto. A combinação permite que a busca por "vestido preto de verão" encontre vestidos pretos sem mangas com aparência semelhante, aumentando o engajamento e as conversões.

### Armazenar e recuperar embeddings com Vector Search, Feature Store e RAG Engine

Gerar vetores é só parte do fluxo. Aplicações também precisam indexá-los e filtrá-los com baixa latência. Vector Search no Gemini Enterprise Agent Platform usa o algoritmo ScaNN do Google Research e SOAR para redundância controlada. A mesma tecnologia é usada no Google Search, YouTube e Google Play. eBay e Mercari usam Vector Search para recomendações de catálogo em grande escala.

Vector Search oferece três modos de recuperação: embeddings densos, vetores com a maioria dos valores não zero que capturam significado; embeddings esparsos, vetores de alta dimensão com poucos valores não zero que representam sintaxe para busca por palavra-chave; e busca híbrida, que combina os dois para corresponder à intenção semântica e a códigos de produto ou termos específicos. Índices também aceitam restricts, filtros booleanos, numéricos e de texto, e podem ser automatizados com Agent Platform Pipelines.

Para RAG corporativo em grande escala, equipes podem usar Agent Platform Feature Store como banco vetorial dentro do RAG Engine. Criam um esquema de tabela no BigQuery, provisionam um `FeatureOnlineStore` otimizado, associam um `FeatureView` com `DOT_PRODUCT_DISTANCE` para busca aproximada dos vizinhos mais próximos e chamam a API `CreateRagCorpus`. Assim, desenvolvedores conectam a API `generateContent` do Gemini à recuperação corporativa de baixa latência.

| Categoria de dados | Exemplo corporativo | Mecanismo do Google Cloud | Uso principal |
|---|---|---|---|
| Estruturados | Tabela BigQuery com IDs tipados e colunas de metadados | BigQuery, Feature Store, restricts do Vector Search | Filtragem, serviço de atributos e junções exatas de metadados |
| Não estruturados | Fotos de produtos, PDFs, avaliações, áudio e vídeo | Embeddings API, RAG Engine, Vector Search | Descoberta semântica, busca multimodal e perguntas com grounding |
| Rotulados | Pares JSONL que associam chamados a categorias | Supervised fine-tuning no Agent Platform | Classificação, resumo com PII protegida e extractive QA |
| Não rotulados | Descrições brutas de catálogo e documentos históricos de ajuda | Embeddings de texto e multimodais, agrupamento e corpora RAG | Recuperação sem rótulos, agrupamento e detecção de valores atípicos |

## Como funciona na prática

Para corrigir o projeto-piloto, a responsável pelos dados separa o problema de recuperação do problema de ajuste e padroniza os formatos antes de repetir as avaliações.

```text
Plano de correção de dados de varejo (Agent Platform)

1. Corrigir a busca por "vestido preto de verão" (dados não estruturados e sem rótulo)
   * Gere embeddings de texto para descrições e avaliações e embeddings de imagem para fotos.
   * Armazene texto de chunks, metadados e embeddings FLOAT64 no BigQuery -> FeatureOnlineStore.
   * Habilite busca híbrida (embeddings densos + esparsos) + restrições (in_stock = true, price).
   * Conecte FeatureView ao RAG Engine pela API CreateRagCorpus para chat fundamentado.

2. Corrigir erros de classificação regional (dados estruturados e rotulados)
   * Padronize os rótulos de categoria entre regiões em um único esquema (até 1GB JSONL).
   * Verifique <= 131,072 tokens por exemplo e reserve uma divisão de validação (máximo de 5,000 linhas).
   * Execute supervised fine-tuning em um endpoint multirregional us ou eu com thinking definido como baixo.

3. Verificação de governança
   * Mantenha artefatos ajustados na multirregião us ou eu (evite global se forem necessários CMEK/DRZ).
   * Habilite VPC-SC e CMEK no RAG Engine; exclua PII sensível do JSONL de treinamento.
```

A combinação de embeddings multimodais, busca híbrida e JSONL rotulado limpo melhora a relevância das pesquisas em linguagem natural e reduz erros de classificação.

:::predict Uma busca por uma jaqueta azul retorna um item descontinuado quase idêntico. A descrição antiga está correta, e os dois itens têm embeddings semelhantes. Onde o varejista deve intervir?
Filtre os candidatos pela disponibilidade atual e pelos identificadores dos produtos antes de redigir a resposta. Teste com itens parecidos que tenham estados de estoque diferentes. Similaridade semântica mede relevância e não certifica que um item está à venda.
:::

:::warning Erros comuns
- **Fazer fine-tuning quando a lacuna está na recuperação.** Exemplos de treinamento não indexam catálogos que mudam. Use embeddings, Vector Search e RAG Engine para inventário dinâmico.
- **Indexar campos curtos sem contexto.** Embeddings de títulos isolados confundem itens diferentes. Inclua descrições, resumos e atributos.
- **Sobrecarregar o Vector Search com filtros.** Muitos restricts aumentam memória e shards, elevando o custo de hospedagem.
- **Ignorar limites regionais de criptografia.** Supervised fine-tuning no endpoint global não oferece CMEK ou DRZ. Adaptadores ajustados globalmente ficam armazenados nos EUA.
- **Deixar a geração controlada ativa em modelos ajustados.** Aplicar restrições de geração controlada na inferência de um modelo Gemini ajustado por supervised fine-tuning causa desalinhamento dos dados e reduz a qualidade.
:::

:::exam-lens Foco no exame
- Saiba quais são as seis dimensões de qualidade e disponibilidade: completude, consistência, relevância, disponibilidade, custo e formato. Entenda seus efeitos em RAG e ajuste.
- Diferencie dados estruturados, como tabelas BigQuery e JSONL, de dados não estruturados, como documentos, avaliações, imagens, áudio e vídeo; diferencie também dados rotulados dos não rotulados.
- Entenda embeddings como vetores numéricos que representam relações semânticas e saiba quando usar embeddings de texto ou multimodais.
- Compare embeddings densos, que representam semelhança semântica, esparsos, que representam palavras-chave, e busca híbrida no Vector Search. Conheça ScaNN, recall e restricts.
- Saiba quando usar supervised fine-tuning, para tarefas definidas com JSONL rotulado, e quando usar RAG Engine com Feature Store, para corpora corporativos grandes e mutáveis.
:::

## Resumo

- A qualidade dos dados, em completude, consistência, relevância, disponibilidade, custo e formato, determina a precisão e o custo da IA generativa.
- Dados estruturados seguem esquemas tipados, como tabelas BigQuery. Dados não estruturados incluem texto livre, imagens, áudio e vídeo.
- Dados rotulados treinam modelos para classificação, resumo e extractive QA. Dados não rotulados alimentam embeddings, agrupamento e corpora RAG.
- Embeddings de texto e multimodais convertem conteúdo em vetores para busca semântica e híbrida com Vector Search, baseado em ScaNN, e Feature Store.
- Antes de iniciar ajuste ou RAG em produção, confirme regras regionais, CMEK, VPC-SC e limites de formato JSONL.
