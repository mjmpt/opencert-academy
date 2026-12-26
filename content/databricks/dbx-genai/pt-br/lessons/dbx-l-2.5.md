---
id: dbx-l-2.5
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-2.5
lang: pt-br
title: Identificar documentos de origem que fornecem conhecimento necessário e qualidade
summary: A seleção de fontes começa das perguntas exigidas, e não dos arquivos disponíveis. Autoridade, atualidade e completude são testes separados
  de admissão. Fontes contraditórias devem ser resolvidas antes da ingestão, e não pelo modelo. O registro de fontes registra donos, datas, cobertura
  e motivos de exclusão. Lacunas de cobertura encontradas na seleção são lacunas baratas.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
  title: Build an unstructured data pipeline for RAG (Databricks docs)
  checked: 2026-12-10
  expect:
  - unstructured data pipeline for RAG
- url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
  title: RAG on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - retrieval-augmented generation
  - Delta Lake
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
Um projeto de assistente de suporte começa ingerindo cada documento de um disco compartilhado. Ele recupera posts de blog, notas antigas de versão e arquivos pessoais de trabalho junto com manuais atuais, e respostas misturam afirmações promocionais com política normativa. O patrocinador pergunta quais documentos a aplicação realmente precisa. O engenheiro deve definir critérios de seleção de fontes com base nas perguntas que o assistente deve responder e no padrão de qualidade que cada documento deve atingir.
:::

## O que você precisa saber

### Comece pelas perguntas que o sistema deve responder

A seleção de fontes começa pelo conjunto de perguntas, e não pelo compartilhamento de arquivos. Liste os temas sobre os quais usuários perguntarão, as decisões que essas respostas apoiam e a evidência de que cada resposta precisa. Um documento merece admissão se cobre um tema exigido na profundidade exigida. Material de marketing pode cobrir um tema superficialmente enquanto falha no teste de profundidade para uma pergunta de política. Arquivos pessoais de trabalho falham no teste de autoridade mesmo quando seu conteúdo por acaso está certo. Escrever primeiro a lista de admissão orientada por perguntas dá a cada decisão posterior de aceitar ou rejeitar um motivo que pode ser declarado em uma frase durante a revisão.

### Qualidade significa autoridade, atualidade e completude

Três testes de qualidade cobrem a maioria das decisões de admissão. Autoridade pergunta quem é o dono do documento e se esse dono pode fazer a afirmação que ele contém. Atualidade pergunta se o documento ainda descreve o produto, a política ou o processo atual. Completude pergunta se o documento cobre seu tema sem depender de contexto não declarado. Um documento pode passar em um teste e falhar em outro, razão pela qual os três são perguntados em voz alta. Enunciados de exame plantam falhas em uma cláusula cada, como um rascunho de dois anos atrás ou um post escrito por autor sem nome. Combine a cláusula com o teste falhado e a decisão de admissão decorre.

### Exclua deliberadamente fontes contraditórias e duplicadas

Duas fontes admitidas que se contradizem são piores que uma fonte admitida, porque a recuperação exibirá ambas com satisfação e a geração terá então de inventar uma reconciliação. Cópias duplicadas com datas diferentes de edição criam o mesmo risco em forma mais sutil. A seleção de fontes inclui, portanto, uma passagem de contradição e duplicação, onde quase duplicadas são colapsadas em uma única cópia autorizada e contradições são resolvidas por propriedade ou atualidade antes da ingestão. A decisão e seu motivo pertencem a um registro de fontes que revisores podem auditar. Quando um enunciado descreve respostas citando uma política antiga e uma nova, a etapa ausente é esta passagem de reconciliação.

### Cubra o conjunto de perguntas e prove a cobertura

A admissão termina com uma verificação de cobertura: para cada tipo de pergunta exigido, deve existir pelo menos uma fonte autorizada admitida, e tipos deliberadamente descobertos devem ser nomeados para o assistente poder recusá-los. Lacunas de cobertura descobertas aqui são baratas, porque nenhum pipeline foi construído ainda. Lacunas de cobertura descobertas por usuários são caras e públicas. Mantenha o registro de fontes admitidas com dono, data de atualidade, temas cobertos e motivos de exclusão para candidatos rejeitados. Esse registro se torna a entrada de desenho para fragmentação, filtragem e avaliação, razão pela qual este objetivo fica a montante deles na ordem do domínio.

## Como funciona na prática

O exemplo codifica testes de admissão como uma entrada de registro por documento. Cada candidato é julgado pelas mesmas três perguntas, para decisões de inclusão e exclusão permanecerem comparáveis.

```python
CANDIDATES = [
    {"path": "manuals/current-policy.md", "owner": "policy team", "current": True, "covers": "returns"},
    {"path": "blog/tagged-post.md", "owner": "marketing", "current": True, "covers": "returns"},
    {"path": "shared/old-notes.md", "owner": "unknown", "current": False, "covers": "returns"},
]

def admit(doc, needed_topic):
    return doc["covers"] == needed_topic and doc["current"] and doc["owner"] != "unknown"
```

O post de blog passa em atualidade, mas seu dono não pode fazer afirmações normativas de política, então o teste de autoridade o rejeita para pergunta de política mesmo com o tema correspondente. As notas antigas falham em atualidade e propriedade juntas. Apenas o manual atual de políticas passa nos três testes para o tema de devoluções. Estenda o registro com motivos de exclusão e a revisão de desenho vira uma conversa curta. Note que nenhum código de pipeline aparece nesta lição, porque seleção de fontes é uma disciplina de decisão que precede ferramentas. Opções de exame que pulam para mecânica de ingestão diante de pergunta sobre quais documentos pertencem pularam a etapa avaliada.

A revisão de cobertura melhora quando o conjunto de perguntas é escrito por público, e não apenas por tema. Equipe, clientes e auditores fazem perguntas com redação diferente sobre a mesma política, e uma fonte que satisfaz a redação de especialista ainda pode perder a redação de cliente que a recuperação deve combinar. Listar temas exigidos por público expõe lacunas e recusas deliberadas, como temas sobre os quais apenas a equipe pode perguntar. O registro de fontes mostra então qual documento cobre qual pergunta de qual público, tornando concretos os debates de admissão. Enunciados de exame costumam codificar o público em uma cláusula, como respostas voltadas ao cliente, e a decisão correta de fonte decorre de combinar autoridade e profundidade com esse público, e não apenas com o rótulo do tema.

### Comparação

| Teste de admissão | Pergunta feita | Falha típica |
| --- | --- | --- |
| Autoridade | Este dono pode fazer esta afirmação | Post promocional usado como evidência de política |
| Atualidade | Isto ainda descreve o presente | Notas antigas de versão respondendo perguntas atuais |
| Completude | Isto cobre o tema por si só | Fragmento que precisa de contexto não declarado |
| Cobertura | Cada tema exigido tem uma fonte | Um tema sem nenhum documento admitido |

Um documento que falha em qualquer teste único é excluído, por mais conveniente que sua localização no compartilhamento seja.

Duas páginas de política discordam sobre o prazo de devolução. Uma delas é um rascunho que aparece em posição alta porque repete o nome do produto. Peça ao responsável pela política que confirme a revisão em vigor e o mercado aplicável. Acrescente uma pergunta de teste para cada mercado e verifique se as evidências recuperadas vêm da versão aprovada para aquele cliente.

:::predict Um corpus em unidade compartilhada inclui manuais atuais, publicações promocionais em blogs, notas antigas de versão e rascunhos pessoais. O assistente responde a uma pergunta sobre política com uma alegação promocional. O que a admissão da fonte deve verificar?
Admite documentos somente quando o responsável tem autoridade sobre a alegação, o conteúdo é atual e completo o bastante para o público, e os tópicos obrigatórios têm cobertura. Exclua rascunhos pessoais e materiais substituídos; registre lacunas de cobertura em vez de preenchê-las com fontes fracas.
:::

:::warning Armadilhas comuns
- Ingerir todo o compartilhamento porque o acesso foi fácil e depois depurar respostas construídas sobre fontes lixo.
- Admitir um documento por correspondência de tema ignorando falhas de autoridade e atualidade.
- Deixar documentos contraditórios entrarem ambos e forçar o modelo a reconciliá-los.
- Pular a verificação de cobertura, para temas exigidos ficarem sem fonte e o assistente inventar respostas.
- Não manter registro de fontes, o que torna decisões de admissão inauditáveis depois.
:::

:::exam-lens Foco do exame
- Derive critérios de admissão das perguntas que o assistente deve responder.
- Teste autoridade, atualidade e completude de cada documento candidato.
- Colapse duplicadas e resolva contradições antes da ingestão.
- Prove cobertura por tema exigido e nomeie temas deliberados de recusa.
:::

## Resumo

- A seleção de fontes começa das perguntas exigidas, e não dos arquivos disponíveis.
- Autoridade, atualidade e completude são testes separados de admissão.
- Fontes contraditórias devem ser resolvidas antes da ingestão, e não pelo modelo.
- O registro de fontes registra donos, datas, cobertura e motivos de exclusão.
- Lacunas de cobertura encontradas na seleção são lacunas baratas.
