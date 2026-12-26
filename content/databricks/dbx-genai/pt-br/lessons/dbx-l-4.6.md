---
id: dbx-l-4.6
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.6
lang: pt-br
title: Criar e consultar um índice Vector Search
summary: AI Search, anteriormente Vector Search, serve índices gerenciados sobre tabelas de origem. Parâmetros de criação vinculam origem, chaves,
  embeddings e comportamento de sincronização. Delta Sync mantém índices alinhados a tabelas governadas de fragmentos. Parâmetros de consulta
  expressam filtros, colunas e profundidade medida em tempo de execução. Índices são dependências versionadas da aplicação, e não estruturas de
  fundo.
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
Manuais fragmentados agora vivem em uma tabela Delta do Unity Catalog. A equipe deve criar um índice pesquisável sobre esses fragmentos e consultá-lo a partir do construtor de cadeias. A primeira tentativa carrega cada fragmento na memória do notebook para matemática manual de similaridade, o que colapsa em escala de corpus. O engenheiro deve criar um índice AI Search adequado, anteriormente Vector Search, e consultá-lo com o cliente da plataforma.
:::

## O que você precisa saber

### Um índice é uma estrutura servida sobre uma tabela de origem

O Databricks AI Search, anteriormente conhecido como Vector Search, constrói índices sobre tabelas governadas de origem e serve consultas de similaridade a partir de endpoints gerenciados. Criar um índice vincula uma tabela de origem, uma chave primária, a coluna de texto ou vetor a incorporar e o endpoint de modelo de embedding que computa vetores, dependendo do tipo de índice. O padrão Delta Sync mantém o índice sincronizado com a tabela de origem conforme linhas mudam, o que serve à tabela de fragmentos do domínio dois. Matemática manual de similaridade em notebook não tem endpoint, sincronização nem história de escala. Enunciados de exame que descrevem busca limitada a notebook em tamanho crescente de corpus apontam para criação de índice gerenciado como correção. Nomeie o componente de serviço por seu nome atual e note o nome anterior uma vez quando o vocabulário do exame exige.

### Parâmetros de criação são um contrato com mudança

A chamada de criação declara nome do endpoint, tabela de origem, nome do índice, chave primária, origem de embedding ou coluna vetorial e comportamento de pipeline, como sincronização acionada de atualizações. Cada parâmetro tem consequências. Uma chave primária errada corrompe o tratamento de atualizações. Um endpoint de embedding diferente do lado de consulta quebra o alinhamento do espaço vetorial. Colunas a sincronizar decidem quais metadados viajam ao índice para filtragem e citações. Revise esses parâmetros como um contrato antes da criação, porque corrigi-los depois significa reconstruir. Enunciados que descrevem resultados obsoletos após atualizações de origem frequentemente remontam a comportamento de sincronização ou escolhas de chave neste contrato, e a correção fica aqui, e não no código de consulta.

### Consulta retorna trechos classificados com colunas escolhidas

A chamada de consulta do cliente toma texto de consulta ou um vetor, seleciona colunas a retornar, define profundidade de resultados e pode aplicar filtros ou um tipo híbrido de consulta que combina busca vetorial e por palavras-chave. Esses parâmetros são a expressão em tempo de execução do desenho de recuperação dos domínios dois e três. Filtros impõem direitos e roteamento por metadados. Seleção de colunas decide qual evidência e identificadores chegam ao prompt. Profundidade é a profundidade final que a lição de reclassificação mediu. Código em notebook deve tratar parâmetros de consulta como configuração pertencente a um único lugar. Opções de exame que buscam cada coluna em profundidade ilimitada, ou que consultam sem os filtros de metadados que o desenho prometeu, falham em orçamento e governança simultaneamente.

### Ciclo de vida do índice faz parte das operações da aplicação

Índices são criados, sincronizados, consultados, reconstruídos quando embedding ou fragmentação mudam e eventualmente aposentados com a versão da aplicação que serviram. O artefato de cadeia vincula a um índice nomeado, então mudanças de índice são eventos de implantação, e não edições de fundo. Monitoramento verifica prontidão do índice e status de sincronização ao lado da saúde do endpoint. Operações de atualização do desenho de pipeline do domínio quatro incluem acionar sincronizações pelo caminho controlado que o tipo de índice exige. Um enunciado que descreve respostas recuperadas de documentos excluídos geralmente descreve negligência de sincronização ou ciclo de vida. Trate o índice como dependência versionada da aplicação, registrada ao lado da versão de modelo que ele serve.

## Como funciona na prática

O exemplo cria um índice Delta Sync sobre uma tabela de fragmentos e executa uma consulta filtrada de similaridade. Nomes de endpoint, tabela e índice são valores de implantação para o espaço de trabalho em uso.

```python
# AISearchClient is imported from the Databricks Python SDK in the notebook.
client = AISearchClient()
index = client.create_delta_sync_index(
    endpoint_name='manuals-search-endpoint',
    source_table_name='main.rag.manual_chunks',
    index_name='main.rag.manual_chunks_index',
    pipeline_type='TRIGGERED',
    primary_key='chunk_id',
    embedding_source_column='text',
    embedding_model_endpoint_name='manuals-embedding-endpoint',
)
results = index.similarity_search(
    query_text='how do returns work',
    columns=['chunk_id', 'text', 'doc_id'],
    num_results=5,
)
```

A chamada de criação merece revisão linha por linha. O endpoint é a capacidade gerenciada de serviço de busca. A tabela de origem é a tabela governada de fragmentos do domínio dois. A chave primária é a identidade estável de fragmento que torna a sincronização acionada segura em atualizações e exclusões. A coluna de origem de embedding e o endpoint vinculam o espaço vetorial, que deve corresponder ao lado de consulta. A consulta seleciona então apenas as colunas de que prompt e citações precisam, na profundidade medida. Note a nomenclatura histórica de cliente em importações nos exemplos do Databricks. O serviço é chamado AI Search agora, anteriormente Vector Search, e enunciados de exame podem usar qualquer termo. Julgue respostas pelos parâmetros de contrato, e não por qual nome o enunciado prefere.

Verificações de prontidão de índice pertencem à inicialização da aplicação e a portões de pipeline igualmente. Após criação ou reconstrução, espere o índice relatar pronto, execute consultas rotuladas rápidas e verifique que identificadores retornados pertencem ao instantâneo atual de origem antes de apontar a cadeia a ele. Pular a prontidão deixa os primeiros usuários se tornarem o tráfego de teste de um índice meio construído. A mesma verificação após mudanças de embedding evita consultar um espaço vetorial que já não corresponde ao lado de consulta. Enunciados de exame que descrevem resultados vazios ou obsoletos logo após implantação frequentemente remontam a verificação ausente de prontidão. Trate status pronto mais consultas rápidas como parte da criação, e não como polimento opcional depois.

### Comparação

| Parâmetro de criação ou consulta | Decisão que codifica | Falha quando errado |
| --- | --- | --- |
| Tabela de origem e chave primária | Quais linhas governadas sincronizam e como atualizações mapeiam | Trechos obsoletos ou duplicados após mudanças |
| Origem e endpoint de embedding | Espaço vetorial para índice e consultas | Vetores de consulta que não conseguem corresponder ao índice |
| Comportamento de pipeline | Quando o índice ressincroniza | Evidência excluída ainda recuperada |
| Colunas de consulta, filtros, profundidade | Evidência, direitos e orçamento em tempo de execução | Prompts inchados ou vazamento de direitos |

Parâmetros de criação de índice são um contrato. Parâmetros de consulta são a expressão em tempo de execução do desenho de recuperação.

:::predict Manuais divididos em trechos estão em uma tabela Delta do Unity Catalog, mas o notebook carrega todos os trechos para calcular similaridade localmente. Há valores estáveis de `chunk_id` e um endpoint de embeddings de texto disponíveis. O que deve substituir essa abordagem?
Crie um índice Delta Sync usando a tabela de origem governada, `chunk_id` como chave primária, a coluna de texto e um endpoint de embeddings compatível. Consulte somente os campos de citação necessários na profundidade medida e verifique a prontidão antes de vinculá-lo à cadeia.
:::

```oca-lab
{
  "id": "dbx-genai-4-6-index-lifecycle",
  "type": "branch",
  "title": "Crie e verifique o índice de manuais",
  "start": "create",
  "nodes": {
    "create": {
      "prompt": "A tabela governada de trechos tem um `chunk_id` estável, texto e ID de documento. Atualmente, o notebook carrega todas as linhas para fazer cálculos locais de similaridade. Que projeto de índice deve ser testado?",
      "choices": [
        {
          "label": "Crie um índice Delta Sync na tabela de origem com `chunk_id` como chave primária e vincule o endpoint de embeddings compatível.",
          "verdict": "best",
          "outcome": "As atualizações do índice podem acompanhar as identidades governadas dos trechos",
          "explain": "A chave primária identifica atualizações e exclusões. A coluna de origem e o endpoint de embeddings definem o espaço vetorial usado pelo índice e pelo caminho de consulta.",
          "next": "ready"
        },
        {
          "label": "Reúna todos os trechos na memória do notebook e calcule as similaridades ali.",
          "verdict": "avoid",
          "outcome": "A abordagem não escala com o corpus",
          "explain": "A tentativa atual já entra em colapso conforme o tamanho do corpus cresce. Um índice gerenciado e pesquisável evita carregar cada linha em um único processo de notebook."
        }
      ]
    },
    "ready": {
      "prompt": "A chamada de criação do índice retorna. O que deve ser aprovado antes de a cadeia usá-lo?",
      "choices": [
        {
          "label": "Aponte a cadeia para o índice imediatamente e deixe o primeiro usuário informar que falta um trecho.",
          "verdict": "avoid",
          "outcome": "Um índice incompleto recebe tráfego de produção",
          "explain": "O ciclo de vida do índice é uma dependência do lançamento. Verifique a sincronização e o comportamento da recuperação antes de alterar o vínculo de serviço."
        },
        {
          "label": "Aguarde o estado de pronto, execute consultas rápidas rotuladas e confirme que os identificadores retornados pertencem ao instantâneo atual da fonte.",
          "verdict": "best",
          "outcome": "A cadeia só é vinculada a um estado de índice verificado",
          "explain": "A aceitação da criação não comprova uma sincronização completa. A prontidão e as consultas rápidas detectam resultados vazios, desatualizados ou incompatíveis antes de os usuários virarem tráfego de teste."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Calcular similaridade na memória do notebook em vez de em um índice gerenciado servido.
- Escolher chaves ou comportamento de sincronização casualmente e descobrir recuperação obsoleta depois.
- Vincular um endpoint de embedding que descasa o espaço vetorial do lado de consulta.
- Consultar sem filtros, disciplina de colunas ou profundidade medida de resultados.
- Tratar reconstruções de índice como edições de fundo, em vez de eventos de implantação.
:::

:::exam-lens Foco do exame
- Crie índices AI Search sobre tabelas governadas de origem com contratos explícitos.
- Vincule parâmetros de origem, chave, embedding e sincronização deliberadamente na criação.
- Consulte com escolhas de coluna, filtro, profundidade e híbrida pertencentes como configuração.
- Versione índices com a aplicação e reconstrua em mudanças de embedding ou fragmentação.
:::

## Resumo

- AI Search, anteriormente Vector Search, serve índices gerenciados sobre tabelas de origem.
- Parâmetros de criação vinculam origem, chaves, embeddings e comportamento de sincronização.
- Delta Sync mantém índices alinhados a tabelas governadas de fragmentos.
- Parâmetros de consulta expressam filtros, colunas e profundidade medida em tempo de execução.
- Índices são dependências versionadas da aplicação, e não estruturas de fundo.
