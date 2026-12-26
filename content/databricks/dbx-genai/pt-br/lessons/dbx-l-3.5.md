---
id: dbx-l-3.5
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.5
lang: pt-br
title: Criar prompts que ajustam respostas de uma linha de base a uma saída desejada
summary: O ajuste de linha de base a desejado muda a apresentação, e não o contrato da tarefa. Invariantes de fundamentação e recusa permanecem
  fixos entre versões de prompt. Um exemplo alvo especifica o formato desejado melhor do que adjetivos de estilo. Uma variável de cada vez mantém
  regressões atribuíveis. Fatos e apresentação são pontuados separadamente no mesmo conjunto rotulado.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
  title: AI Playground (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Playground
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
  title: Evaluate and improve agents with MLflow (Databricks docs)
  checked: 2026-12-10
  expect:
  - scorers
  - Evaluation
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
Um prompt de linha de base produz respostas precisas mas concisas que a equipe de suporte considera inutilizáveis. A saída desejada mantém os mesmos fatos, adiciona uma saudação curta, explica a próxima etapa em linguagem simples e termina com uma oferta clara de ajuda. A equipe deve ajustar o prompt de linha de base a desejado e provar que fatos não mudaram enquanto a apresentação mudou.
:::

## O que você precisa saber

### De linha de base a desejado é uma mudança controlada de prompt

O objetivo descreve mover um prompt funcionante em direção a um comportamento alvo mantendo a tarefa constante. O método é uma disciplina de diferença: mantenha estáveis instruções de evidência, regras de fundamentação e definição da tarefa, e mude apenas a camada de apresentação, como tom, estrutura, saudação e encerramento. Depois avalie as mesmas perguntas rotuladas sob ambos os prompts e compare precisão de fatos ao lado de verificações de apresentação. Se fatos se moverem quando apenas apresentação deveria ter mudado, a edição do prompt vazou para instruções da tarefa. Enunciados de exame codificam isso descrevendo uma linha de base correta em conteúdo e uma saída desejada que difere em estilo ou formato. A resposta correta edita a camada de apresentação e retesta fatos, em vez de reescrever todo o prompt.

### A saída desejada precisa de um exemplo do formato alvo

Palavras abstratas de estilo, como amigável ou profissional, produzem resultados inconsistentes. Uma resposta concreta de exemplo, com fatos deixados como marcadores ligados à evidência, mostra ao modelo o comprimento da saudação, o formato de parágrafos, o nível de linguagem simples e o movimento de encerramento que a equipe quer. As instruções nomeiam então os fatos não negociáveis que devem sobreviver à mudança de estilo, como valores, datas e comportamento de recusa. O ajuste orientado por exemplo também dá aos revisores um alvo contra o qual avaliar. Enunciados que mencionam uma amostra de saída desejada convidam você a usá-la como especificação, com instruções que protegem o núcleo factual enquanto a apresentação é imitada.

### Ajuste uma variável de apresentação de cada vez

Tom, comprimento, estrutura e persona são variáveis separadas. Mudar as quatro em uma edição torna regressões impossíveis de depurar, porque um erro de fato pode vir da nova instrução de comprimento, e não da saudação. Mova uma variável, reexecute o conjunto rotulado e registre precisão de fatos e pontuações de apresentação separadamente. Itere até a apresentação passar sem movimento de fatos. Essa é a mesma disciplina de uma variável das lições anteriores, aplicada à revisão de prompts. A armadilha do exame é a reescrita completa que melhora o tom em uma demonstração e silenciosamente descarta instruções de fundamentação que protegiam fatos.

### Guardrails e recusas sobrevivem à mudança de estilo

Um prompt mais amigável deve recusar os mesmos pedidos proibidos, citar a mesma evidência e se abster em perguntas descobertas com a mesma disciplina. Instruções de apresentação ficam a jusante de regras de segurança e fundamentação em precedência, para um encerramento caloroso nunca anular uma recusa. Teste o prompt ajustado nas amostras de segurança e abstenção da revisão qualitativa, e não apenas em perguntas do caminho feliz. Quando um enunciado descreve uma saída desejada mais calorosa e curta, o desenho correto declara quais comportamentos de linha de base são invariantes. O estilo ajusta a apresentação. Ele nunca renegocia fundamentação ou segurança.

## Como funciona na prática

O exemplo emparelha um bloco de instrução de linha de base com adições somente de apresentação e pontua as mesmas perguntas sob ambos. O bloco invariante fica deliberadamente inalterado entre versões.

```python
INVARIANTS = (
    'Answer only from the evidence. Cite passages. '
    'Refuse when no passage covers the question.'
)
BASELINE = INVARIANTS + '\nReply in plain sentences.'
DESIRED = INVARIANTS + (
    '\nOpen with a brief greeting. Explain the next step in plain '
    'language. End by asking whether the customer needs anything else.'
)
```

A string de invariantes é idêntica byte a byte nas duas versões, que é o ponto. A apresentação mudou, fundamentação e recusa não. Avaliadores pontuam então as mesmas perguntas rotuladas duas vezes: o apoio factual deve permanecer nivelado enquanto verificações de saudação, clareza da próxima etapa e encerramento sobem. Se o apoio factual cair, a edição de apresentação é revisada em vez de aceita, por mais charmosas que as respostas de amostra pareçam. No exame, procure a opção que preserva invariantes da tarefa e muda a apresentação com um exemplo, e depois retesta ambas as dimensões. Opções que reescrevem tudo, ou que deixam instruções de tom prevalecerem sobre regras de recusa, quebram o contrato que este objetivo ensina.

Uma variável de apresentação merece cuidado especial: orientação de comprimento. Pedir respostas mais calorosas ou úteis frequentemente infla o comprimento da saída até latência e paciência do usuário sofrerem, enquanto fatos permanecem inalterados. Meça o comprimento da resposta antes e depois do ajuste no mesmo conjunto rotulado e trate o crescimento como custo da mudança de estilo a aprovar conscientemente. Se o comprimento dobrar por uma saudação e um encerramento, aperte o exemplo em vez de aceitar a taxa silenciosamente. O exame ocasionalmente codifica mudanças de saída desejada com expectativas inalteradas de comprimento. Candidatos que medem dimensões de apresentação separadamente, incluindo comprimento, pegam regressões que pontuações de fatos sozinhas esconderiam por completo.

### Comparação

| Camada do prompt | Comportamento de linha de base | Ajuste desejado |
| --- | --- | --- |
| Invariantes da tarefa | Fundamentação, citações, recusa | Inalterado, byte a byte onde prático |
| Apresentação | Apenas frases simples | Saudação, próxima etapa simples, encerramento útil |
| Exemplo alvo | Nenhum fornecido | Uma amostra mostrando o formato desejado |
| Avaliação | Pontuações de linha de base registradas | Mesmo conjunto repontuado em fatos e apresentação |

O estilo muda apenas a apresentação. Fundamentação, citação e comportamento de recusa são invariantes a retestar, e não variáveis a redecorar.

A resposta de referência usa três parágrafos para explicar um reembolso e nunca diz o que o cliente precisa fazer. Dê ao prompt candidato um contrato específico. Peça a decisão, uma referência de apoio à política e a próxima ação. Use os mesmos casos nas duas versões, incluindo uma compra elegível, um prazo de devolução expirado e um comprovante ausente. Verifique separadamente cada campo obrigatório. No caso sem comprovante, pedir evidências pode ser melhor do que inventar uma decisão. Mantenha essa distinção nos critérios de revisão para que apenas ser conciso não baste para vencer a comparação.

:::predict A resposta de referência está fundamentada nos fatos, mas é concisa. A resposta desejada acrescenta uma saudação, uma próxima etapa em linguagem simples e uma oferta de ajuda. Quais elementos do prompt devem permanecer invariáveis durante a alteração?
Mantenha inalterados o embasamento, as citações e o comportamento de recusa, modificando as instruções de apresentação e acrescentando um exemplo do formato pretendido. Avalie novamente o mesmo conjunto de testes quanto à precisão factual e à apresentação para que a equipe consiga atribuir qualquer mudança ao ajuste de estilo planejado.
:::

:::warning Armadilhas comuns
- Reescrever todo o prompt por uma mudança de tom e perder instruções de fundamentação.
- Descrever estilo desejado com adjetivos em vez de um exemplo alvo concreto.
- Mudar tom, comprimento e estrutura ao mesmo tempo para regressões não poderem ser atribuídas.
- Retestar apenas perguntas felizes e amigáveis e perder mudanças de recusa.
- Deixar uma instrução calorosa de encerramento anular a abstenção em perguntas descobertas.
:::

:::exam-lens Foco do exame
- Mantenha invariantes da tarefa estáveis enquanto ajusta apresentação de linha de base a desejado.
- Especifique a saída desejada com um formato concreto de resposta de exemplo.
- Mude uma variável de apresentação de cada vez e repontue o mesmo conjunto.
- Reteste fundamentação, citações e recusas após cada ajuste de estilo.
:::

## Resumo

- O ajuste de linha de base a desejado muda a apresentação, e não o contrato da tarefa.
- Invariantes de fundamentação e recusa permanecem fixos entre versões de prompt.
- Um exemplo alvo especifica o formato desejado melhor do que adjetivos de estilo.
- Uma variável de cada vez mantém regressões atribuíveis.
- Fatos e apresentação são pontuados separadamente no mesmo conjunto rotulado.
