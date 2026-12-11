---
id: dbx-l-1.4
exam: dbx-genai
lang: pt-br
title: "Traduzir objetivos de negócio em entradas e saídas de pipeline"
summary: "['Objetivos de negócio se tornam três listas: entradas, saídas e condições de recusa.', 'Toda saída precisa de um consumidor e de uma verificação que prove sua correção.', 'Entrada em tempo de execução, entrada de conhecimento e dados de controle pertencem a classes separadas.', 'O entregável é uma descrição a partir da qual outro engenheiro possa construir sem nova entrevista com o patrocinador.', 'Escolhas de ferramentas e modelo são julgadas pelas listas, nunca antes delas.']"
---
## Cenário

A gestão de produtos aprova um assistente de suporte com este objetivo: reduzir perguntas repetidas sobre manuais de produto respondendo a partir de documentos atuais, mostrar a fonte de cada resposta e recusar-se a adivinhar quando nenhuma fonte cobre a pergunta. O engenheiro deve transformar esse parágrafo em uma descrição de desenho listando as entradas de que o pipeline precisa, as saídas que deve produzir e as condições sob as quais deve se abster. Sem essa descrição, fabricantes e escolhas de modelo não podem ser avaliados de forma justa.

## O que você precisa saber

### Traduza objetivos em entradas, saídas e recusas

Um parágrafo de objetivo de negócio contém três artefatos de desenho escondidos à vista. Entradas são tudo o que o pipeline pode usar, como a pergunta do usuário, o corpus de documentos e o contexto do usuário, como direitos de acesso. Saídas são tudo o que ele deve produzir, como uma resposta, citações e uma recusa estruturada. Recusas são os casos em que produzir uma resposta estaria errado, por exemplo quando a recuperação não encontra trecho que cubra a pergunta. Escrever as três listas antes de selecionar ferramentas força as perguntas difíceis no início. A maioria dos projetos fracassados pula a lista de recusas e descobre nos testes que o sistema responde a tudo, inclusive perguntas que deveria recusar.

### Saídas precisam de donos e verificações de aceitação

Cada saída exigida deve nomear seu consumidor e a verificação que prova sua correção. Citações são verificadas contra os trechos realmente recuperados. Uma recusa é verificada contra perguntas deliberadamente fora do corpus. Uma resposta é verificada contra um conjunto rotulado com fontes conhecidas. Essa disciplina converte um objetivo como responder a partir de documentos atuais em afirmações testáveis sobre atualidade, fundamentação e abstenção. Enunciados de exame costumam embutir a verificação de aceitação em uma cláusula, como cada afirmação deve ser rastreável a um trecho. Trate essa cláusula como requisito de pipeline, e não como decoração, porque a opção correta de desenho costuma incluir um componente que a impõe.

### Entradas se dividem em entrada do usuário, conhecimento e dados de controle

A entrada do usuário chega em tempo de execução e não pode ser totalmente prevista. A entrada de conhecimento é o corpus, as tabelas e os documentos dos quais a aplicação pode recuperar, que a equipe controla e atualiza. Dados de controle orientam o comportamento, como instruções, categorias permitidas e limites para abstenção. Confundir essas classes causa erros de desenho. Uma equipe que trata conhecimento como instrução de prompt atualizará documentos editando prompts. Uma equipe que trata limites de controle como conhecimento os ajustará adicionando trechos. Manter as classes separadas mostra onde cada mudança pertence na manutenção, e opções de exame testam frequentemente exatamente essa alocação.

### Escreva a descrição para que um estranho possa construir a partir dela

O entregável deste objetivo é uma descrição curta de desenho que outro engenheiro possa implementar sem entrevistar o patrocinador novamente. Ela deve declarar o formato de pergunta que o sistema aceita, as fontes de evidência que pode usar, o formato de resposta que retorna, a exigência de citação e as condições de abstenção. Ela também deve declarar o que o sistema nunca deve fazer, como enviar evidência de um contexto de usuário para outro. O objetivo não é o comprimento; é a completude das três listas. Quando um enunciado pergunta qual artefato captura melhor um caso de uso antes do início do desenvolvimento, escolha a descrição com entradas, saídas e recusas explícitas em vez de uma lista curta de modelos ou um rascunho de prompt.

## Como funciona na prática

O exemplo transforma o parágrafo do patrocinador em três listas explícitas em comentários de código que espelham um documento de desenho. Cada item da lista se torna um caso de teste posterior.

```python
# Inputs
# - user question (runtime)
# - manuals from the approved corpus (knowledge)
# - user entitlement context (control)
# Outputs
# - grounded answer text
# - citations to retrieved passages
# - structured refusal when no passage covers the question
# Refusal conditions
# - retrieval returns no covering passage
# - evidence conflicts and no source is authoritative
```

Compare esse artefato com uma lista curta de modelos. A lista curta não pode ser julgada até que as entradas e saídas estejam fixas, porque um modelo que escreve prosa bonita ainda pode falhar nos requisitos de citação e recusa. A descrição de desenho também dá à equipe de avaliação a estrutura do seu conjunto rotulado: perguntas cobertas, perguntas descobertas que devem ser recusadas e perguntas cuja evidência mudou recentemente. No exame, enunciados formulam objetivos em linguagem de negócio e depois oferecem opções em níveis diferentes de abstração. A opção que reformula o objetivo como entradas, saídas e condições de recusa é a que este objetivo recompensa. Uma nota de desenho que separa o pedido do usuário, a evidência que a resposta pode usar e a ação que o sistema pode tomar evita a maior parte da confusão posterior. Escreva essas três listas antes de escolher qualquer modelo ou ferramenta. Se um requisito não puder ser colocado em uma lista, o desenho ainda tem uma etapa oculta que aparecerá nos testes como um prompt vago ou uma chamada de ferramenta descontrolada. Enunciados do exame recompensam o candidato que nomeia primeiro a entrada ou saída ausente, porque a escolha correta do componente costuma decorrer dessa nomeação. Quando os requisitos ainda estão fluidos, congele uma pequena amostra de aceitação antes de otimizar qualquer coisa. Escolha pedidos representativos e pedidos incômodos, registre o comportamento desejado de cada um em palavras simples e mantenha essa amostra fixa enquanto os desenhos mudam. Amostras de aceitação evitam um desvio comum em que cada nova demonstração redefine sucesso em torno do que o protótipo atual produz. Elas também dão aos patrocinadores um artefato concreto para aprovar, o que é mais rápido e honesto do que debater adjetivos como útil ou inteligente. Na avaliação posterior, a mesma amostra cresce para um conjunto rotulado sem mudar seu propósito, então o trabalho inicial de aceitação nunca é esforço desperdiçado.

### Comparação

| Frase do objetivo | Artefato de desenho que ela cria | Teste que o comprova |
| --- | --- | --- |
| Responder a partir de documentos atuais | Lista de entrada de conhecimento com dono da atualização | Pergunta respondida a partir de trecho atualizado recentemente |
| Mostrar a fonte de cada resposta | Saída de citação com identificadores de trecho | Citação corresponde ao texto do trecho recuperado |
| Recusar adivinhar fora do corpus | Condições de abstenção e saída de recusa | Pergunta descoberta retorna uma recusa |
| Respeitar os direitos do usuário | Dados de controle verificados antes da recuperação | Usuário recebe apenas trechos que pode ver |

Uma afirmação de objetivo que não produz lista de recusas está incompleta, porque o sistema de outro modo responderá perguntas que deveria recusar.

## Armadilhas comuns

- Pular para uma lista curta de modelos antes de entradas, saídas e recusas estarem escritas.
- Tratar o corpus como texto de prompt em vez de entrada de conhecimento governada.
- Esquecer o caso de abstenção, para perguntas descobertas receberem respostas inventadas.
- Declarar saídas sem consumidores ou verificações, o que torna a aceitação impossível de julgar.
- Misturar limites de controle na base de conhecimento em vez de mantê-los como configurações de desenho.

## Foco do exame

- Traduza um parágrafo de objetivo de negócio em listas de entradas, saídas e recusas.
- Anexe um consumidor e uma verificação de aceitação a cada saída exigida.
- Separe entrada em tempo de execução, conhecimento governado e dados de controle na descrição.
- Reconheça a descrição de desenho como o artefato a produzir antes da seleção de ferramentas.

## Resumo

- Objetivos de negócio se tornam três listas: entradas, saídas e condições de recusa.
- Toda saída precisa de um consumidor e de uma verificação que prove sua correção.
- Entrada em tempo de execução, entrada de conhecimento e dados de controle pertencem a classes separadas.
- O entregável é uma descrição a partir da qual outro engenheiro possa construir sem nova entrevista com o patrocinador.
- Escolhas de ferramentas e modelo são julgadas pelas listas, nunca antes delas.
