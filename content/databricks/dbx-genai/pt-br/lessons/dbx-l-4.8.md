---
id: dbx-l-4.8
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.8
lang: pt-br
title: Conceitos-chave e componentes do Mosaic AI Vector Search
summary: AI Search foi anteriormente Vector Search e compartilha um único modelo de componentes. Endpoints servem consultas, enquanto índices
  guardam vetores e colunas sincronizadas. Propriedade de embedding molda custo, reconstruções e deveres de mudança de modelo. Comportamento de
  sincronização decide quão fresca permanece evidência recuperada. Tabelas governadas de origem permanecem a fonte da verdade de conteúdo.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-search/ai-search
  title: Databricks AI Search (Databricks docs)
  checked: 2026-12-10
  expect:
  - Databricks AI Search
  - Delta Sync Index
- url: https://docs.databricks.com/aws/en/ai-search/create-ai-search
  title: Create AI Search endpoints and indexes (Databricks docs)
  checked: 2026-12-10
  expect:
  - Create AI Search endpoints and indexes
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
Uma revisão de desenho usa vocabulário antigo de exame e nomes atuais de produto intercambiavelmente, o que confunde a equipe. Um slide diz Vector Search, o próximo diz AI Search, e ninguém consegue declarar os componentes: endpoints, índices, tabelas de origem, modelos de embedding, comportamento de sincronização e caminho de consulta. O engenheiro deve explicar o modelo de componentes com clareza, incluindo o nome anterior, para lições posteriores de configuração terem termos estáveis.
:::

## O que você precisa saber

### Nome atual, nome anterior, mesmo modelo de componentes

O Databricks AI Search foi anteriormente conhecido como Databricks Vector Search, e a documentação atual usa AI Search, enquanto material antigo de exame e exemplos de código ainda podem dizer Vector Search. Aprenda ambos os termos e mapeie-os para um único modelo de componentes, senão cada documento parece um produto diferente. Os componentes são endpoints de busca que servem consultas, índices que guardam vetores e colunas sincronizadas sobre tabelas de origem, modelos de embedding que computam vetores e as tabelas governadas Unity Catalog donas dos dados de origem. Manter esse modelo em quatro partes firmemente é o conhecimento avaliado neste objetivo. Quando um enunciado usa vocabulário Vector Search, traduza silenciosamente para componentes AI Search e responda sobre endpoints, índices, embeddings e sincronização.

### Endpoints servem capacidade e índices guardam evidência

Um endpoint de busca é capacidade de serviço que responde consultas em tempo de execução. Um índice é a estrutura sobre uma tabela de origem que o endpoint busca, guardando vetores mais as colunas sincronizadas para retorno e filtragem. Confundir os dois produz erros de desenho como esperar que um novo índice adicione capacidade de consulta, ou esperar que um endpoint maior corrija conteúdo obsoleto. Perguntas de capacidade pertencem a endpoints. Perguntas de atualidade e formato de conteúdo pertencem a índices e suas tabelas de origem. Enunciados de exame plantam um lado da confusão em uma cláusula cada, como consultas lentas após crescimento de corpus que realmente precisam de revisão de capacidade de endpoint, ou trechos errados que precisam de revisão de origem e sincronização. Nomeie o componente a que o sintoma pertence.

### Propriedade de embedding tem dois formatos principais

Índices obtêm vetores computando embeddings de uma coluna de texto com um endpoint nomeado de modelo de embedding, ou sincronizando vetores pré-computados guardados na tabela de origem. O primeiro formato, representado por Delta Sync com origem de texto, permite à plataforma computar e manter vetores conforme texto muda. O segundo formato permite a equipes trazer vetores computados externamente e gerenciar essa computação por conta própria. A escolha afeta quem é dono de custo de embedding, mudanças de modelo e trabalho de reconstrução. Embeddings do lado de consulta devem corresponder ao espaço vetorial do índice em ambos os formatos. Enunciados que descrevem uma equipe pré-computando vetores em seu pipeline descrevem o formato autogerenciado, e deveres operacionais decorrem dessa propriedade.

### Comportamento de sincronização decide semântica de atualidade

Índices Delta Sync permanecem alinhados a suas tabelas de origem conforme linhas são inseridas, atualizadas ou excluídas, sob o comportamento de pipeline escolhido na criação. Esse alinhamento é o que torna a tabela de fragmentos uma fonte confiável da verdade para recuperação. Padrões de acesso direto colocam responsabilidade de atualização no chamador por operações explícitas de upsert e exclusão, trocando atualidade automática por controle. Perguntas de atualidade no exame são, portanto, perguntas de sincronização. Se documentos excluídos ainda aparecem, pergunte como o índice soube das exclusões. Se atualizações atrasam, pergunte qual modo de sincronização e gatilho o desenho escolheu. Vocabulário de componentes transforma reclamações vagas de desatualização em fatos verificáveis de configuração.

## Como funciona na prática

O exemplo nomeia o modelo de componentes como dados. Lições posteriores configuram cada componente, então este vocabulário compartilhado vale ser explicitado uma vez.

```python
COMPONENTS = {
    'search_endpoint': 'serving capacity for queries',
    'index': 'vectors and synced columns over a source table',
    'embedding_model': 'computes vectors for chunks and queries',
    'source_table': 'governed Unity Catalog table owning the content',
}
```

Leia os slides do cenário outra vez com o modelo de componentes em mãos. Vector Search e AI Search nomeiam a mesma família entre gerações de documentação. Endpoints respondem perguntas de capacidade e latência. Índices respondem perguntas de conteúdo, chave e colunas. Propriedade de embedding responde quem computa vetores e quem deve reconstruir em mudança de modelo. Comportamento de sincronização responde atualidade. Uma revisão que mantém esses quatro substantivos separados para de misturar sintomas entre camadas. O objetivo do exame pede que você explique conceitos e componentes, o que na prática significa usar este vocabulário com precisão sob pressão de tempo quando um enunciado mistura deliberadamente termos antigos e novos.

Vocabulário de componentes rende durante triagem de incidentes quando tempo é curto. Abra o canal do incidente com os quatro substantivos, endpoint, índice, modelo de embedding e tabela de origem, e atribua o sintoma a exatamente um substantivo antes de propor correções. Latência sob carga pertence a conversas de capacidade de endpoint. Resultados obsoletos pertencem a conversas de sincronização de índice e origem. Classificações lixo após uma mudança de modelo pertencem a alinhamento de embedding. Equipes que misturam substantivos depuram tudo ao mesmo tempo e não corrigem nada com confiança. O exame recompensa esta disciplina de triagem porque enunciados misturam deliberadamente sintomas de componentes. Nomear primeiro o componente dono é metade da resposta correta na maioria dos cenários Vector Search.

### Comparação

| Componente | Papel | Pergunta que responde |
| --- | --- | --- |
| Endpoint de busca | Serve consultas de similaridade em tempo de execução | Ele consegue responder com capacidade e latência exigidas |
| Índice | Vetores e colunas sincronizadas sobre uma tabela de origem | Que conteúdo é pesquisável e quão fresco ele está |
| Modelo de embedding | Computa vetores de fragmentos e consultas | Espaço vetorial de quem está sendo buscado |
| Tabela de origem | Conteúdo governado no Unity Catalog | Quem é dono da evidência e de sua atualização |

AI Search foi anteriormente Vector Search. Traduza vocabulário antigo para este modelo de componentes e responda por componente.

Um resultado de pesquisa contém o parágrafo correto, mas aponta para uma política sem relação. Inspecione a linha de origem e os metadados retornados com a correspondência. Se dois documentos reutilizarem um número de seção local, verifique como o índice os distingue. Teste uma consulta para cada política e compare os identificadores retornados com a tabela de origem.

:::predict Um slide de arquitetura alterna entre Vector Search e AI Search, mas omite a tabela de origem, o endpoint, o índice e a relação com embeddings. Que mapa conceitual deve ser restaurado?
Identifique o endpoint como capacidade de serviço, o índice como representação pesquisável, a tabela governada como registros indexados e o modelo de embeddings como definição do espaço vetorial. Documente os vínculos de sincronização e consulta.
:::

:::warning Armadilhas comuns
- Tratar Vector Search e AI Search como produtos diferentes em discussões de revisão.
- Esperar que escala de endpoint corrija conteúdo obsoleto de índice, ou reconstruções de índice corrijam capacidade.
- Esquecer que embedding do lado de consulta deve corresponder ao espaço vetorial do índice.
- Ignorar semântica de sincronização ao diagnosticar evidência excluída ou atualizada ainda aparecendo.
- Perder de vista a tabela governada de origem que é dona da verdade de conteúdo.
:::

:::exam-lens Foco do exame
- Mapeie vocabulário anterior Vector Search para componentes atuais AI Search.
- Separe perguntas de capacidade de endpoint de perguntas de conteúdo e atualidade de índice.
- Distinga embeddings computados pela plataforma de vetores pré-computados autogerenciados.
- Diagnostique falhas de desatualização e atualização por comportamento de sincronização e chaves.
:::

## Resumo

- AI Search foi anteriormente Vector Search e compartilha um único modelo de componentes.
- Endpoints servem consultas, enquanto índices guardam vetores e colunas sincronizadas.
- Propriedade de embedding molda custo, reconstruções e deveres de mudança de modelo.
- Comportamento de sincronização decide quão fresca permanece evidência recuperada.
- Tabelas governadas de origem permanecem a fonte da verdade de conteúdo.
