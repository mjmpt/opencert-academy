---
id: aif-l-2.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: pt-br
title: 'Conceitos de IA generativa: tokens, embeddings, transformers, ciclo de vida de FMs e preço por token'
summary: Os blocos básicos da IA generativa (tokens, fragmentação, embeddings, vetores, transformers, modelos multimodais e de difusão), o ciclo
  de vida de modelos de fundação, como funciona a cobrança por token e o que é engenharia de contexto.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - token-based pricing
  - context engineering
  - diffusion models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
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
A equipe de suporte de uma empresa de software quer um assistente que responda perguntas de clientes com base em 4.000 páginas de manuais do produto. O controller financeiro viu a primeira fatura de um piloto de duas semanas e pergunta por que a conta triplicou, já que a equipe "só colocou os manuais no prompt". O gerente de engenharia também ouve termos como "tokens", "embeddings" e "janela de contexto" em todas as reuniões e não consegue explicá-los às finanças. Ela abre um chamado para o arquiteto de nuvem: "Explique o básico de IA generativa, como estamos sendo cobrados e como controlar o custo sem prejudicar a qualidade."
:::

## O que você precisa saber

### Tokens

Um **token** é a unidade de texto que um modelo de linguagem lê e escreve. Muitas vezes é uma palavra ou parte de uma palavra, mais a pontuação. Uma regra aproximada para o inglês é que um token equivale a cerca de três quartos de uma palavra, mas cada modelo tem o seu próprio tokenizador, então a contagem varia entre modelos. Toda solicitação tem **tokens de entrada** (o prompt, incluindo as instruções e os documentos que você cola) e **tokens de saída** (a resposta do modelo).

Cada modelo tem uma **janela de contexto**: o número máximo de tokens que ele pode considerar em uma solicitação, somando entrada e saída. Um contexto maior permite incluir mais material, mas custa mais e pode deixar o modelo mais lento.

### Fragmentação (chunking)

Documentos grandes não cabem em um prompt, e enviar todos eles a cada vez é um desperdício. A **fragmentação** divide os documentos em partes menores, por exemplo de algumas centenas de tokens cada, muitas vezes com alguma sobreposição. Cada fragmento pode então ser indexado, e só os fragmentos relevantes são enviados ao modelo. O Amazon Bedrock Knowledge Bases oferece estratégias de fragmentação como tamanho fixo, hierárquica e semântica.

### Embeddings e vetores

Um **embedding** é uma lista de números (um **vetor**) que representa o significado de um trecho de texto, de uma imagem ou de outro dado. Um **modelo de embeddings** o produz. Textos com significado parecido recebem vetores próximos entre si, mesmo que não compartilhem nenhuma palavra. "Como redefino minha senha?" e "esqueci meu login" acabam próximos um do outro. Os vetores são guardados em um **banco de dados vetorial** e pesquisados por similaridade. É assim que um sistema encontra o fragmento certo do manual para uma pergunta.

### Transformers, LLMs e modelos de fundação

- Um **transformer** é a arquitetura de rede neural por trás dos LLMs modernos. Sua ideia central, a **atenção**, permite ao modelo avaliar quanto cada token da entrada se relaciona com todos os outros, então ele captura contexto em textos longos.
- Um **grande modelo de linguagem (LLM)** é um transformer treinado com enormes volumes de texto para prever o próximo token. Esse objetivo simples, em grande escala, dá a ele a capacidade de responder, resumir, traduzir e escrever código.
- Um **modelo de fundação (FM)** é um modelo grande, pré-treinado com dados amplos, que pode ser adaptado a muitas tarefas. LLMs são um tipo de FM.
- Um **modelo multimodal** aceita ou produz mais de um tipo de dado, como texto e imagem juntos: descrever uma foto ou responder uma pergunta sobre um gráfico.
- Um **modelo de difusão** gera imagens (e outras mídias) aprendendo a remover ruído passo a passo. Ele começa com ruído aleatório e o refina até obter uma imagem que combine com o prompt de texto.

### Engenharia de prompts em uma linha

A **engenharia de prompts** é desenhar a entrada (instruções, contexto, exemplos, formato) para que o modelo dê uma saída útil. Ela é tratada em profundidade no domínio 3.

### Casos de uso típicos de IA generativa

Geração de texto, imagem, vídeo e áudio; resumos; assistentes e chatbots de IA; tradução; geração de código; agentes de atendimento ao cliente; busca semântica; mecanismos de recomendação.

### O ciclo de vida de um modelo de fundação

| Etapa | O que acontece |
|---|---|
| Seleção de dados | Escolher e limpar dados de treinamento grandes e variados |
| Seleção de modelo | Escolher uma arquitetura ou um FM existente que se encaixe na tarefa |
| Pré-treinamento | Treinar com dados amplos e não rotulados (muito caro, feito pelos provedores de modelos) |
| Ajuste fino (fine-tuning) | Adaptar o modelo com dados menores da tarefa ou do domínio |
| Avaliação | Testar qualidade, segurança e custo com benchmarks e com os seus próprios dados |
| Implantação | Disponibilizar o modelo por meio de uma API ou endpoint |
| Retroalimentação | Coletar avaliações de usuários e erros para melhorar prompts, dados ou o modelo |

### Cobrança por token

A maioria dos FMs gerenciados, incluindo os modelos sob demanda do Amazon Bedrock, é cobrada **por token**, com preços separados para tokens de entrada e tokens de saída. Os tokens de saída costumam custar mais por token do que os de entrada. Isso tem efeitos diretos:

- **Prompts longos custam dinheiro a cada chamada.** Colar um manual de 30.000 tokens em cada pergunta gera 30.000 tokens de entrada cobrados por pergunta.
- **Respostas longas custam mais e demoram mais.** A saída é gerada token por token, então a latência cresce com o tamanho da resposta.
- **Modelos maiores costumam custar mais por token** e responder mais devagar do que os menores.

### Engenharia de contexto

A **engenharia de contexto** é decidir o que entra na janela de contexto do modelo em cada solicitação: as instruções do sistema, os fragmentos recuperados relevantes, o histórico da conversa, os resultados de ferramentas e a pergunta do usuário. Uma boa engenharia de contexto entrega ao modelo exatamente o que ele precisa e nada além disso. Ela melhora a precisão (menos ruído, menos contradições), reduz o custo (menos tokens de entrada) e reduz a latência.

## Como funciona na prática

O arquiteto extrai as contagens de tokens dos registros do piloto e compara dois desenhos.

```text
Desenho do piloto A: seção inteira do manual colada em cada prompt
  Instruções do sistema         800 tokens
  Seções do manual coladas   28.000 tokens
  Pergunta                       60 tokens
  Resposta                      400 tokens
  Por pergunta: 28.860 de entrada + 400 de saída
  Perguntas por dia: 3.000
  Tokens de entrada por dia:  86.580.000
  Tokens de saída por dia:     1.200.000

Desenho B: fragmentar e gerar embeddings dos manuais, enviar só os 5 fragmentos mais relevantes
  Instruções do sistema         800 tokens
  Fragmentos recuperados (5 x 300) 1.500 tokens
  Pergunta                       60 tokens
  Resposta (limitada)           300 tokens
  Por pergunta: 2.360 de entrada + 300 de saída
  Tokens de entrada por dia:   7.080.000
  Tokens de saída por dia:       900.000
  Além disso: embeddings únicos para 4.000 páginas, pequeno custo diário para páginas novas
```

O desenho B reduz os tokens de entrada diários em mais de 90 por cento. Como só entram fragmentos relevantes, o modelo também tem menos texto não relacionado que possa confundi-lo, então as respostas melhoram.

### Explicando para as finanças

O arquiteto envia ao controller três pontos. A conta cresceu porque cada pergunta carregava uma fatia grande dos manuais como tokens de entrada. A correção é a recuperação: guardar os manuais como embeddings, encontrar os poucos fragmentos que combinam com cada pergunta e enviar só esses. A equipe também vai limitar o tamanho das respostas e usar um modelo menor para perguntas simples, o que reduz o custo de saída e a latência.

### Verificando a qualidade

Antes de trocar, a equipe roda 200 perguntas reais do passado pelos dois desenhos, e dois engenheiros de suporte avaliam as respostas. O desenho B tem nota igual ou melhor em 93 por cento delas, por uma fração do custo.

:::predict A equipe de suporte colou 28.000 tokens de texto dos manuais de suporte em cada uma das 3.000 solicitações diárias, embora as respostas relevantes para o projeto-piloto geralmente viessem de algumas poucas seções. Que projeto o arquiteto deve recomendar e por quê?
Use recuperação de informações sobre manuais divididos em trechos e envie apenas os trechos relevantes junto com a pergunta. Isso reduz a repetição de dados de entrada, os custos com tokens e a latência, além de fornecer ao modelo um contexto relacionado à solicitação de suporte. Antes de substituir o projeto-piloto, a equipe deve comparar a qualidade da recuperação e o total de tokens usando as mesmas perguntas.
:::

:::warning Armadilhas comuns
- **Tratar tokens como palavras.** A contagem de tokens depende do tokenizador; estime com as contagens do próprio modelo, obtidas dos registros.
- **Ignorar os tokens de saída.** Eles costumam ter preço maior por token e determinam a latência.
- **Lotar a janela de contexto.** Mais contexto nem sempre é melhor. Texto irrelevante aumenta o custo e pode reduzir a precisão.
- **Confundir embeddings com a resposta gerada.** Embeddings são vetores usados para busca e similaridade; não são texto para o usuário.
- **Confundir modelos de difusão com transformers.** Modelos de difusão são a escolha comum para gerar imagens por remoção de ruído; transformers dominam o texto.
:::

:::exam-lens Foco do exame
- Defina tokens, fragmentação, embeddings, vetores, transformers, LLMs, FMs, modelos multimodais e de difusão.
- Reconheça casos de uso de IA generativa como resumo, assistentes, tradução, geração de código e busca.
- Coloque as etapas do ciclo de vida de FMs em ordem, da seleção de dados à retroalimentação.
- Explique como o preço por token de entrada e de saída afeta custo e latência.
- Descreva a engenharia de contexto e por que ela melhora qualidade e custo.
:::

## Resumo

- Tokens são a unidade de cobrança e de processamento; entrada e saída são contados separadamente.
- Fragmentação e embeddings permitem encontrar e enviar só as partes relevantes de documentos grandes.
- Transformers usam atenção e alimentam os LLMs; modelos de difusão geram imagens a partir de ruído.
- O ciclo de vida de FMs vai da seleção de dados e de modelos ao pré-treinamento, ajuste fino, avaliação e implantação, até a retroalimentação.
- A engenharia de contexto coloca a informação certa, e só ela, em cada solicitação.
