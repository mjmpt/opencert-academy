---
id: aif-l-3.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: pt-br
title: 'Projetando aplicações com FMs: seleção de modelo, parâmetros de inferência, custo de personalização e agentes'
summary: Como escolher um modelo de fundação, o que fazem temperatura, top P e limites de tamanho, como o cache de prompts ajuda, como pré-treinamento,
  ajuste fino, aprendizado em contexto, RAG e destilação se comparam em custo, e onde entram os agentes.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Inference request parameters (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - temperature
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - prompt caching
  - cache checkpoint
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - distillation
  - fine-tuning
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
  title: Amazon Bedrock Agents
  checked: 2026-11-24
  expect:
  - agents
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - prompt caching
  - in-context learning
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
A equipe digital de um banco está criando um assistente para gerentes de relacionamento. Ele precisa responder perguntas sobre as regras internas de produtos, resumir notas longas de reuniões com clientes, funcionar em inglês e espanhol e responder em menos de três segundos. O primeiro protótipo usou o maior modelo disponível com as configurações padrão: as respostas eram boas, mas lentas e caras, e às vezes "criativas" demais com taxas de juros. O líder técnico recebe um chamado de revisão de design: "Escolha o modelo e as configurações certas, decida como personalizá-lo e estime o custo de cada opção."
:::

## O que você precisa saber

### Critérios de seleção de um modelo de fundação

O guia da prova lista os principais critérios:

- **Custo**: preço por token de entrada e de saída (ou por imagem), no volume esperado.
- **Modalidade**: somente texto, imagens, áudio, vídeo, embeddings ou multimodal.
- **Latência**: tempo até o primeiro token e tempo total de resposta. Modelos menores costumam ser mais rápidos.
- **Suporte multilíngue**: qualidade em cada idioma que você precisa, e não apenas "suporta espanhol".
- **Tamanho e complexidade do modelo**: mais parâmetros costumam significar melhor raciocínio, mas custo e latência maiores.
- **Personalização**: se o modelo aceita fine-tuning ou destilação quando o prompting não basta.
- **Tamanho de entrada e de saída**: a janela de contexto e o máximo de tokens de saída.
- **Cache de prompts**: se o modelo aceita o cache de prefixos de prompt repetidos, para reduzir custo e latência.

### Parâmetros de inferência

Os parâmetros de inferência mudam a forma como o modelo escolhe cada próximo token. O Amazon Bedrock os documenta por modelo; os mais comuns são:

| Parâmetro | Efeito | Uso típico |
|---|---|---|
| Temperatura | Valores altos deixam a saída mais aleatória e variada; valores baixos a tornam mais focada e previsível | Baixa para fatos e regras; alta para brainstorming |
| Top P | Limita as escolhas aos tokens mais prováveis cujas probabilidades somam P | Mais baixo para respostas focadas |
| Top K | Limita as escolhas aos K tokens mais prováveis | Mais baixo para respostas focadas |
| Tamanho máximo (max tokens) | Limita o número de tokens de saída | Controla custo, latência e verbosidade |
| Sequências de parada | Cadeias de texto que encerram a geração quando aparecem | Parar no fim de um campo ou seção |

O tamanho da entrada também importa: um prompt maior custa mais e demora mais para ser processado. Para as respostas sobre regras de produto do banco, uma temperatura baixa reduz números inventados. Para resumos de reuniões, um limite de tamanho de saída mantém os resumos curtos e baratos.

### Cache de prompts

O **cache de prompts** no Amazon Bedrock permite que modelos compatíveis reutilizem um prefixo de prompt que se repete entre solicitações, como instruções longas de sistema ou um documento de referência. Ele reduz a latência e o custo dos tokens de entrada. Você marca um **ponto de cache** depois da parte estática do prompt; o cache tem um tempo de vida (muitos modelos aceitam cinco minutos) que é renovado a cada acerto. Mantenha o conteúdo estático no início do prompt e o conteúdo variável no final.

### Abordagens de personalização e seus custos

| Abordagem | O que muda | Perfil de custo | Indicada quando |
|---|---|---|---|
| Aprendizado em contexto (prompting, exemplos few-shot) | Nada no modelo; exemplos e instruções vão no prompt | Menor custo inicial; mais tokens de entrada por chamada | Primeira escolha; rápida de alterar |
| RAG | Nada no modelo; documentos relevantes são recuperados e adicionados ao prompt | Moderado: embeddings, banco vetorial, recuperação em cada chamada | As respostas precisam usar documentos atuais ou privados |
| Fine-tuning | Pesos do modelo ajustados com exemplos rotulados | Custo de treinamento por token processado, armazenamento do modelo, muitas vezes hospedagem dedicada | Estilo, formato ou comportamento consistente que o prompting não alcança |
| Destilação | Um modelo aluno menor é ajustado com as respostas de um modelo professor maior | Custo de treinamento, depois inferência mais barata e rápida | Alto volume em que um modelo menor precisa igualar um grande em uma tarefa |
| Pré-treinamento contínuo | Modelo treinado com mais texto de domínio, grande e sem rótulos | Alto custo de treinamento | Vocabulário especializado ou conhecimento de domínio |
| Pré-treinamento do zero | Um novo modelo construído com dados enormes | De longe o mais alto | Raramente justificado fora dos provedores de modelos |

Regra prática: comece com prompting, adicione RAG para conhecimento, considere fine-tuning ou destilação para comportamento e custo em escala, e deixe o pré-treinamento para os provedores de modelos.

### Agentes de IA e suas aplicações de negócio

Um **agente de IA** usa um FM para planejar etapas e chamar ferramentas a fim de concluir uma tarefa, e não apenas responder a uma pergunta. Aplicações de negócio incluem agentes de atendimento que alteram pedidos, agentes de TI que redefinem acessos ou abrem chamados, agentes financeiros que conciliam faturas e agentes de pesquisa que reúnem e resumem informações. Agentes agregam valor quando uma tarefa exige várias etapas em diferentes sistemas. Eles também trazem risco, porque agem, e por isso precisam de ferramentas restritas, aprovações e registro de logs.

## Como funciona na prática

O líder técnico faz uma pequena comparação com 150 perguntas reais e 30 notas de reunião nos dois idiomas.

```text
Comparação de modelos (revisão de design DR-114), mesmos prompts, temperatura 0,2

Modelo        Qualidade (nota)  Qualidade ES  Latência p50  Custo por 1.000 solicitações
Grande        94%               93%           6,8 s         alto
Médio         92%               91%           2,1 s         médio
Pequeno       81%               74%           0,9 s         baixo

Decisão: modelo médio
  Configurações: temperatura 0,2, top P 0,9, max tokens 400 (respostas), 250 (resumos)
  Sequência de parada: "</answer>"
  Cache de prompts: ponto de cache depois do prompt de sistema de 3.500 tokens + resumo das regras de produto
  Conhecimento: RAG sobre a biblioteca de regras de produto (as respostas citam o ID da regra)
  Personalização: nenhuma por enquanto; reavaliar destilação se o volume passar de 1 milhão de solicitações por mês
```

### Por que não fazer fine-tuning agora

Os erros de taxa de juros vieram do modelo adivinhando números que ele não tinha. O fine-tuning ensinaria as regras como estavam na data do treinamento, e toda mudança de taxa exigiria um novo treinamento. O RAG busca o documento de regras atual para cada pergunta, então uma atualização é uma mudança de documento, e não um job de treinamento. O fine-tuning faria sentido mais adiante, se a equipe precisar de um estilo de resposta fixo que o prompting não consiga manter.

### Efeito das configurações

Com temperatura 0,2, o modelo se mantém próximo das regras recuperadas. O limite de 400 tokens impede respostas longas e prolixas, o que reduziu ainda mais a latência p50 e cortou cerca de um terço dos tokens de saída por chamada. O prompt de sistema em cache é lido do cache na maioria das chamadas, então a grande parte fixa de cada prompt custa menos e é processada mais rápido.

:::predict Na avaliação comparativa, o modelo grande pontua 94% e leva 6.8 segundos, enquanto o modelo médio pontua 92% e responde em 2.1 segundos, dentro da meta de três segundos. Qual deles a equipe deve escolher para o projeto atual?
Escolha o modelo médio, pois ele atende à meta de resposta e sua qualidade medida é próxima à do modelo grande, com custo menor. Mantenha o conjunto de testes e as avaliações por idioma, e reavalie a escolha se um requisito de negócios mudar ou se o monitoramento indicar qualidade abaixo do limite acordado.
:::

:::warning Armadilhas comuns
- **Escolher o maior modelo por padrão.** Teste nos seus próprios dados; um modelo médio pode atingir o padrão com custo e latência menores.
- **Aumentar a temperatura em tarefas factuais.** Temperatura mais alta acrescenta aleatoriedade e pode aumentar detalhes inventados.
- **Fazer fine-tuning para acrescentar fatos que mudam.** Use RAG para conhecimento que muda; faça fine-tuning para comportamento e formato.
- **Colocar texto variável antes do texto estático.** O cache de prompts funciona sobre um prefixo estável; mudar o início quebra o cache.
- **Tratar agentes como chatbots.** Agentes agem por meio de ferramentas e precisam de controles sobre o que podem fazer.
:::

:::exam-lens Foco do exame
- Escolha um FM usando custo, modalidade, latência, idiomas, tamanho, personalização, tamanho de entrada e saída e cache de prompts.
- Explique o efeito de temperatura, top P, top K, tamanho máximo e sequências de parada.
- Ordene as abordagens de personalização por custo: aprendizado em contexto, RAG, fine-tuning, destilação, pré-treinamento.
- Descreva o que são agentes de IA e cite aplicações de negócio.
:::

## Resumo

- Selecione modelos pela qualidade, latência e custo medidos nos seus idiomas, e não apenas pelo tamanho.
- Temperatura baixa gera saídas focadas e repetíveis; o máximo de tokens controla tamanho, custo e latência.
- O cache de prompts reutiliza um prefixo estático do prompt para reduzir custo e latência.
- Prompting e RAG são baratos e flexíveis; fine-tuning e destilação custam mais no início; o pré-treinamento custa mais.
- Agentes planejam e agem por meio de ferramentas para concluir tarefas de negócio com várias etapas.
