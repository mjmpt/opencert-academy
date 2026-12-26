---
id: dbx-l-2.2
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-2.2
lang: pt-br
title: Filtrar conteúdo irrelevante que degrada a qualidade do RAG
summary: Boilerplate polui embeddings, classificações, prompts e citações. A repetição em todo o corpus identifica com segurança a maior parte
  das linhas removíveis. Regras de admissão e filtros dentro do documento são camadas diferentes. Registre padrões removidos e revise-os antes
  de confiar no filtro. A redação do prompt não desfaz uma preparação que admitiu lixo.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
  title: Build an unstructured data pipeline for RAG (Databricks docs)
  checked: 2026-12-10
  expect:
  - unstructured data pipeline for RAG
- url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
  title: AI Search retrieval quality guide (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Search retrieval quality guide
  - metadata filtering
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
O mesmo corpus de manuais agora recupera corretamente em estrutura, mas respostas citam menus de navegação, avisos de cookies, cabeçalhos repetidos e um rodapé desatualizado que contradiz o texto atual da política. Usuários reclamam que respostas mencionam opções que o produto não oferece mais. O engenheiro deve encontrar onde conteúdo irrelevante entra nos fragmentos e removê-lo na preparação, em vez de pedir ao modelo que o ignore no momento da resposta.
:::

## O que você precisa saber

### Conteúdo irrelevante polui embeddings e prompts

Texto boilerplate não é preenchimento inofensivo. Termos repetidos de navegação deslocam embeddings de fragmentos para vocabulário genérico, então uma pergunta sobre cláusula de política pode classificar alto um fragmento de menu. Boilerplate também consome espaço de prompt de que evidência real precisa e pode introduzir contradições, como um rodapé antigo descrevendo uma opção aposentada ao lado de texto atual. Filtrar na preparação protege tanto a classificação da recuperação quanto a fundamentação da geração. Filtrar no momento do prompt, dizendo ao modelo para ignorar lixo, falha porque o lixo já influenciou quais fragmentos foram recuperados e ainda pode ser citado. A pista no enunciado do exame é matéria irrelevante aparecendo em citações ou respostas, o que aponta para a preparação, e não para a redação do prompt.

### Identifique lixo por repetição e por função

Conteúdo que se repete identicamente em muitos documentos, como menus, rodapés e avisos legais, é forte candidato a remoção porque não discrimina nada sobre o documento em que está. Conteúdo cuja função é navegacional, e não substantiva, como fragmentos de sumário e links de próxima página, é outro candidato. O teste é simples: se apagar o texto de cada fragmento não remover nenhum conhecimento respondível, apague-o na preparação. Mantenha a decisão reversível registrando o que foi removido por documento, para um filtro equivocado poder ser auditado. A repetição em todo o corpus é mensurável, o que torna esta etapa baseada em evidência, e não questão de gosto.

### Filtre tipos de fonte que nunca devem ser conhecimento

Algumas fontes devem ser excluídas antes da fragmentação, e não aparadas depois. Documentos em rascunho, versões substituídas, notas pessoais e páginas escritas para outro público podem degradar um corpus que afirma responder a partir de manuais atuais. Seleção de fontes e filtragem de conteúdo trabalham juntas aqui: regras de admissão decidem quais documentos entram, e filtragem dentro do documento remove boilerplate de documentos admitidos. Um enunciado que menciona rodapé desatualizado aponta para filtragem dentro do documento, enquanto um enunciado que menciona rascunhos e versões aposentadas aponta para admissão de fontes. Nomear a camada correta importa, porque corrigir admissão quando a falha é boilerplate mantém o rodapé no lugar.

### Verifique filtros inspecionando o que mudou

Após filtrar, compare uma amostra de documentos antes e depois e execute novamente as perguntas rotuladas que antes citavam lixo. Confirme que texto com conhecimento sobreviveu, especialmente linhas curtas mas críticas como exceções e definições que um filtro de repetição pode confundir com boilerplate. Filtros ajustados apenas para repetição podem apagar um aviso repetido que aparece em cada procedimento porque importa em cada procedimento. A inspeção humana do texto removido, agrupado por padrão, evita essa classe de perda. O hábito de relatório é mostrar padrões removidos e suas contagens, para revisores julgarem o filtro em vez de confiarem em uma etapa silenciosa do pipeline.

## Como funciona na prática

O exemplo remove linhas que se repetem no corpus e linhas claramente navegacionais, mantendo um registro do que foi descartado para auditoria.

```python
def keep_line(line, repeated_lines, total_docs):
    stripped = line.strip()
    if not stripped:
        return False
    if repeated_lines.get(stripped, 0) >= total_docs * 0.9:
        return False
    lowered = stripped.lower()
    if lowered.startswith(('cookie', 'next page', 'table of contents')):
        return False
    return True
```

O teste de repetição usa contagens de todo o corpus, e não um palpite sobre um documento. Uma linha presente em quase cada documento não carrega conhecimento discriminante, enquanto um aviso repetido porque cada procedimento precisa dele ainda será pego pelo mesmo teste e deve ser protegido por revisão. Essa tensão é intencional no exemplo: automatize o lixo óbvio e depois inspecione remoções agrupadas antes de confiar no filtro. Quando um enunciado descreve respostas citando menus ou rodapés aposentados, esta etapa de preparação é onde intervir. Instruções de prompt para ignorar texto irrelevante não podem descontaminar um embedding calculado sobre boilerplate.

Uma regra protetora mantém honesta a filtragem agressiva. Mantenha uma pequena lista de permissão de frases com conhecimento que se repetem legitimamente, como avisos de segurança que pertencem a cada procedimento, e revise essa lista sempre que um novo tipo de documento entrar no corpus. Estatísticas de repetição sozinhas não distinguem um aviso repetido de um rodapé repetido, pois ambos aparecem em toda parte por desenho. A lista de permissão registra o julgamento humano de que uma linha repetida carrega conhecimento, com um dono que pode defender a exceção em auditoria. Filtros mais listas de permissão mais registros de remoção dão aos revisores três artefatos para verificar, evidência bem mais forte do que uma única afirmação de que lixo foi removido na preparação.

### Comparação

| Padrão irrelevante | Onde prejudica | Correção na preparação |
| --- | --- | --- |
| Menus de navegação e listas de links | Classificação se desloca para vocabulário genérico | Remova linhas navegacionais na preparação |
| Cabeçalhos e rodapés repetidos | Contradições e espaço de prompt desperdiçado | Descarte linhas repetidas em todo o corpus com registro de auditoria |
| Avisos e rodapés desatualizados | Respostas atuais ganham opções aposentadas | Filtre boilerplate obsoleto e atualize a admissão de fontes |
| Documentos em rascunho ou substituídos | Evidência da versão errada recuperada | Exclua na admissão da fonte antes da fragmentação |

Uma instrução de prompt para ignorar lixo não repara classificações ou embeddings que o lixo já distorceu.

Um manual do funcionário repete um aviso legal em todas as páginas. Para uma pergunta conhecida sobre licença, registre quantos dos cinco primeiros resultados contêm a cláusula real de elegibilidade. Remova apenas o aviso repetido do corpo pesquisável, preserve sua localização na fonte e execute a mesma pergunta novamente. Verifique se uma exceção substantiva ao lado do rodapé ainda aparece.

:::predict Os fragmentos recuperados incluem links de navegação, avisos de cookies, cabeçalhos repetidos e um rodapé desatualizado que contradiz um manual atual. O prompt de resposta deve pedir ao modelo que ignore essas linhas?
Remova ou filtre o ruído durante a preparação dos documentos, mantendo registros das fontes e remoções. Exclua materiais desatualizados ou substituídos na etapa de admissão e atualize as fontes. Instruções no prompt não corrigem de forma confiável textos contraditórios ou genéricos que já chegaram aos candidatos de recuperação.
:::

:::warning Armadilhas comuns
- Dizer ao modelo para ignorar boilerplate em vez de removê-lo antes do embedding.
- Apagar texto repetido às cegas, inclusive avisos repetidos porque cada procedimento precisa deles.
- Corrigir admissão de fontes quando a falha é boilerplate dentro de documentos admitidos.
- Filtrar silenciosamente sem registro de padrões removidos para auditoria.
- Culpar o modelo de geração por respostas que citam menus e rodapés.
:::

:::exam-lens Foco do exame
- Remova boilerplate baseado em repetição antes de embedding e fragmentação.
- Separe decisões de admissão de fontes de decisões de filtragem dentro do documento.
- Inspecione remoções agrupadas para proteger linhas repetidas com conhecimento.
- Verifique o filtro executando novamente perguntas que antes citavam lixo.
:::

## Resumo

- Boilerplate polui embeddings, classificações, prompts e citações.
- A repetição em todo o corpus identifica com segurança a maior parte das linhas removíveis.
- Regras de admissão e filtros dentro do documento são camadas diferentes.
- Registre padrões removidos e revise-os antes de confiar no filtro.
- A redação do prompt não desfaz uma preparação que admitiu lixo.
