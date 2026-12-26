---
id: dbx-l-2.4
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-2.4
lang: pt-br
title: Escrever texto fragmentado em tabelas Delta Lake no Unity Catalog
summary: Tabelas de fragmentos no Unity Catalog substituem cópias divergentes de notebooks. Chaves estáveis tornam atualização e retirada de documentos
  operações seguras. A validação pertence antes da escrita, e não depois de reclamações de consumidores. O modo de escrita é consequência do desenho
  de chaves e do escopo do trabalho. Fragmentos herdam a sensibilidade de seus documentos de origem.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/delta/
  title: What is Delta Lake in Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - Delta Lake
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
  title: What is Unity Catalog (Databricks docs)
  checked: 2026-12-10
  expect:
  - Unity Catalog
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
Fragmentos agora existem na memória do notebook com texto e metadados, mas três equipes precisam do mesmo corpus para experimentos, construção de índices e avaliação. Cópias em notebooks pessoais divergem em dias. O engenheiro deve definir as operações e a sequência que persistem fragmentos como tabela Delta Lake governada no Unity Catalog, com chaves estáveis e caminho de atualização para documentos alterados.
:::

## O que você precisa saber

### Persista fragmentos como tabela governada, e não como estado do notebook

O Unity Catalog governa tabelas com nomes de catálogo, esquema e tabela, mais privilégios que decidem quem pode ler ou escrever. O Delta Lake fornece o formato de tabela que o Databricks gerencia para essas cargas de trabalho. Escrever fragmentos em tal tabela transforma um artefato de notebook em um ativo compartilhado, consultável e com permissões que construções de índice e avaliações podem consumir identicamente. A sequência importa: extrair, filtrar, fragmentar, anexar metadados e depois escrever com um modo definido. Escrever antes de anexar metadados, ou sobrescrever sem chaves, cria uma tabela que parece completa e se comporta mal na atualização. Enunciados de exame que citam cópias divergentes de notebooks apontam diretamente para esta etapa de persistência.

### Desenhe chaves antes de escolher um modo de escrita

Uma tabela de fragmentos precisa de uma identidade estável por fragmento, geralmente um identificador de documento mais uma sequência de fragmento dentro desse documento. Chaves estáveis tornam atualizações seguras: um documento alterado pode substituir seus fragmentos, um documento retirado pode apagar seus fragmentos e documentos inalterados ficam intocados. Sem chaves, o modo overwrite é a única opção e cada atualização reconstrói tudo, enquanto o modo append duplica conteúdo em cada execução. Decida o desenho de chaves antes da chamada de escrita, porque o modo de escrita é consequência do desenho de chaves. Enunciados que descrevem respostas duplicadas após reingestão descrevem chaves ausentes, independentemente de como o pipeline foi escrito.

### Escreva em uma sequência controlada

Uma sequência sólida extrai documentos, filtra conteúdo irrelevante, fragmenta com metadados, valida o lote e o escreve na tabela destino. Verificações de validação incluem texto não vazio, campos de metadados presentes e contagens esperadas de documentos. A própria escrita pode usar overwrite para reconstrução completa de uma tabela definida ou append para lotes incrementais sob semântica controlada de trabalho, e a escolha deve ser declarada com seu motivo. Em código Spark no Databricks, uma escrita de DataFrame com formato delta e um nome de tabela é a expressão direta da etapa final. Opções de exame costumam embaralhar essa ordem, como indexar antes de persistir ou escrever antes de filtrar, e o embaralhamento é o erro a detectar.

### A governança segue os dados até a tabela

Quando fragmentos vivem no Unity Catalog, privilégios de catálogo e esquema governam quem pode lê-los, e esses privilégios devem espelhar quem pode ver os documentos de origem. Um fragmento derivado de um manual restrito herda a sensibilidade desse manual. A linhagem das tabelas de origem pela tabela de fragmentos até um índice construído dela permite que donos rastreiem por que um trecho pode ser recuperado. Trate a tabela de fragmentos como um conjunto de dados publicado com dono, agenda de atualização e regra de retenção, e não como saída temporária de rascunho. Enunciados que mencionam vazamento por uma cópia compartilhada de notebook contrastam persistência sem governança com exatamente esta tabela governada.

## Como funciona na prática

O exemplo escreve um pequeno DataFrame de fragmentos em uma tabela Unity Catalog usando o formato Delta. As chaves são construídas antes da escrita, para uma atualização posterior poder visar documentos inteiros.

```python
rows = [
    ("manual-42", 0, "heading path text", "manual-42.md", 3),
    ("manual-42", 1, "procedure step text", "manual-42.md", 4),
]
columns = ["doc_id", "chunk_seq", "text", "source_path", "page"]
chunks = spark.createDataFrame(rows, columns)
chunks.write.format("delta").mode("overwrite").saveAsTable(
    "main.rag.manual_chunks"
)
```

Leia a sequência, e não a API. Linhas carregam doc_id e chunk_seq antes de qualquer escrita acontecer, o que torna possível depois uma atualização no nível do documento. O nome da tabela usa a forma catálogo.esquema.tabela que o Unity Catalog espera. Em um pipeline real, o modo overwrite mostrado aqui seria delimitado pelo desenho do trabalho, substituindo a partição ou o conjunto de documentos pretendido sob agenda controlada, em vez de esmagar dados sem relação. Quando você explicar esta lição em uma revisão, enfatize chaves primeiro, validação depois, modo de escrita por último. Essa ordem é a sequência avaliada neste objetivo.

Ensaio de atualização pertence à primeira semana de produção para tabelas de fragmentos. Pegue um documento de origem, altere um parágrafo, execute o caminho de atualização e verifique por consulta que a recuperação agora retorna a nova redação, e não ambas as versões lado a lado. Depois retire um documento de teste e confirme que seus fragmentos desaparecem da tabela e dos resultados do índice após a sincronização. Esses dois exercícios exercitam chaves, escopo de escrita e comportamento de exclusão enquanto os riscos ainda são sintéticos. Equipes que pulam ensaio de atualização costumam descobrir falhas de desenho de chaves durante uma correção real, quando ambas as versões de uma política respondem perguntas em paralelo e ninguém sabe qual cópia o modelo viu por último.

### Comparação

| Etapa da sequência | Decisão tomada ali | Falha se pulada |
| --- | --- | --- |
| Extrair e filtrar | Quais documentos e linhas entram | Lixo e texto obsoleto chegam à tabela |
| Fragmentar com metadados | Limites mais chaves de documento e localizações | Fragmentos sem chave que não podem atualizar com segurança |
| Validar o lote | Verificações de contagens, campos e texto vazio | Lotes ruins publicados para cada consumidor |
| Escrever no Unity Catalog | Modo escolhido pelo desenho de chaves | Cópias divergentes ou fragmentos duplicados |

O modo de escrita segue o desenho de chaves. Append sem chaves duplica, e overwrite sem escopo destrói documentos sem relação.

Uma segunda execução grava outra cópia de cada parágrafo em um manual revisado. Compare o identificador da fonte, a revisão e a posição do trecho nas duas execuções. Decida se a tabela deve manter o histórico ou expor apenas a revisão atual. Verifique se a repetição da mesma entrada produz a quantidade de registros esperada e preserva o vínculo com a fonte.

:::predict Três equipes precisam dos mesmos fragmentos para experimentos, criação de índices e avaliação. Cópias em notebooks pessoais divergem, e um documento de origem corrigido precisa substituir os fragmentos antigos. Que contrato de persistência está faltando?
Grave os fragmentos validados em uma tabela Delta Lake governada no Unity Catalog, com chaves estáveis para documentos e fragmentos, metadados de origem e um caminho de atualização. Reconcilie substituições e remoções pelas chaves em vez de anexar outra cópia. Assim, leituras compartilhadas e correções podem ser repetidas.
:::

```oca-lab
{
  "id": "dbx-genai-2-4-delta-refresh",
  "type": "branch",
  "title": "Persista e atualize os fragmentos compartilhados",
  "start": "write",
  "nodes": {
    "write": {
      "prompt": "Três equipes precisam do mesmo corpus de fragmentos para experimentos, criação de índices e avaliação. As cópias nos notebooks divergem, e cada fragmento não tem uma chave de origem estável. O que o engenheiro deve fazer antes de compartilhar o corpus?",
      "choices": [
        {
          "label": "Mantenha cada cópia em notebook e peça às equipes que as comparem antes de criar índices.",
          "verdict": "avoid",
          "outcome": "O corpus continua divergente e difícil de atualizar",
          "explain": "Uma comparação manual não oferece uma fonte compartilhada da verdade nem uma forma confiável de identificar fragmentos substituídos."
        },
        {
          "label": "Grave os fragmentos validados em uma tabela Delta governada no Unity Catalog com chaves estáveis para documentos e fragmentos, além de metadados de origem.",
          "verdict": "best",
          "outcome": "As equipes podem consumir um único corpus governado e rastreável",
          "explain": "Chaves estáveis e metadados dão suporte a leituras compartilhadas, avaliação e atualizações futuras. Validar antes da publicação impede que um lote incorreto chegue a todos os consumidores.",
          "next": "correction"
        }
      ]
    },
    "correction": {
      "prompt": "Um documento de origem é corrigido e ingerido novamente. Os novos fragmentos são anexados e os antigos permanecem sob o mesmo documento. O que o processo de atualização deve fazer?",
      "choices": [
        {
          "label": "Anexe cada correção e confie na classificação da recuperação para escolher o texto mais recente.",
          "verdict": "avoid",
          "outcome": "Versões contraditórias continuam disponíveis para recuperação",
          "explain": "A classificação não determina qual versão é oficial. Remova os fragmentos substituídos ou marque-os pelo processo de atualização definido."
        },
        {
          "label": "Use as chaves estáveis do documento e dos fragmentos para substituir a versão afetada e remover os fragmentos antigos conforme a regra aprovada.",
          "verdict": "best",
          "outcome": "Os consumidores veem a versão corrigida sem duplicatas desatualizadas",
          "explain": "O projeto de atualização precisa tratar tanto substituições quanto remoções. Chaves estáveis permitem reconciliar o documento alterado sem expor ao mesmo tempo o texto antigo e o novo."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Manter fragmentos apenas na memória do notebook enquanto equipes constroem cópias privadas divergentes.
- Anexar reexecuções sem chaves estáveis de documento e fragmento, duplicando evidência.
- Escrever antes de filtragem, fragmentação, metadados e validação concluírem.
- Ignorar privilégios do Unity Catalog para fragmentos derivados de origens restritas.
- Tratar overwrite como padrão inofensivo sem delimitar o que ele substitui.
:::

:::exam-lens Foco do exame
- Persista fragmentos como tabela Delta Lake governada no Unity Catalog.
- Desenhe chaves estáveis de documento e fragmento antes de escolher um modo de escrita.
- Ordene corretamente extração, filtragem, fragmentação, validação e escrita.
- Aplique disciplina de sensibilidade da origem e linhagem à tabela de fragmentos.
:::

## Resumo

- Tabelas de fragmentos no Unity Catalog substituem cópias divergentes de notebooks.
- Chaves estáveis tornam atualização e retirada de documentos operações seguras.
- A validação pertence antes da escrita, e não depois de reclamações de consumidores.
- O modo de escrita é consequência do desenho de chaves e do escopo do trabalho.
- Fragmentos herdam a sensibilidade de seus documentos de origem.
