---
id: aif-l-1.2b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: pt-br
title: Serviços gerenciados de IA da AWS, e quando escolher ML tradicional ou um modelo de fundação
summary: O que cada um faz o Amazon Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize e o SageMaker AI, e como
  regulação, explicabilidade e operação decidem entre ML clássico e um modelo de fundação.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend?
  checked: 2026-11-24
  expect:
  - comprehend
  - natural language
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-11-24
  expect:
  - transcribe
  - speech
- url: https://docs.aws.amazon.com/translate/latest/dg/what-is.html
  title: What is Amazon Translate?
  checked: 2026-11-24
  expect:
  - translate
- url: https://docs.aws.amazon.com/polly/latest/dg/what-is.html
  title: What is Amazon Polly?
  checked: 2026-11-24
  expect:
  - polly
  - speech
- url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
  title: What is Amazon Lex V2?
  checked: 2026-11-24
  expect:
  - lex
  - conversational
- url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
  title: What is Amazon Rekognition?
  checked: 2026-11-24
  expect:
  - rekognition
- url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
  title: What is Amazon Textract?
  checked: 2026-11-24
  expect:
  - textract
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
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
O centro de contatos de uma seguradora quer se modernizar. O briefing do projeto lista seis necessidades: transformar em texto cada ligação gravada, detectar se o cliente estava irritado, traduzir cartas de clientes que escrevem em português ou polonês, ler formulários de sinistro que chegam como PDFs digitalizados, oferecer um bot de voz que possa registrar por telefone o primeiro aviso de sinistro, e pontuar o risco de fraude de cada sinistro. A chefe de TI tem uma equipe pequena, sem cientistas de dados. A pergunta dela na revisão de arquitetura: "Quais destes podemos comprar como serviço pronto da AWS, quais precisam de um modelo personalizado e onde um modelo de fundação faz sentido?"
:::

## O que você precisa saber

### Serviços gerenciados de IA: pré-treinados, chamados por API

A AWS oferece serviços de IA que vêm com modelos já treinados pela AWS. Você envia dados para uma API e recebe um resultado. Não precisa de conhecimento de ML, dados de treinamento nem servidores. Estes são os serviços que a prova espera que você reconheça:

| Serviço | O que faz | Uso no centro de contatos |
|---|---|---|
| Amazon Transcribe | Reconhecimento automático de fala: fala para texto | Transcrever ligações gravadas |
| Amazon Comprehend | NLP: sentimento, entidades, frases-chave, detecção de idioma, detecção de PII, classificação personalizada | Detectar clientes irritados, encontrar números de apólice em texto |
| Amazon Translate | Tradução automática neural entre idiomas | Traduzir cartas de clientes |
| Amazon Polly | Texto para fala: vozes naturais | Ler as respostas em voz alta no bot de voz |
| Amazon Lex | Criar interfaces conversacionais (chatbots e bots de voz) com intenções e slots | Bot por telefone para o primeiro aviso de sinistro |
| Amazon Rekognition | Análise de imagens e vídeos: objetos, rostos, texto em imagens, moderação de conteúdo | Verificar fotos de danos em veículos |
| Amazon Textract | Extrair texto impresso e manuscrito, formulários e tabelas de documentos | Ler formulários de sinistro digitalizados |
| Amazon Personalize | Recomendações personalizadas em tempo real a partir de dados de interação | Sugerir coberturas extras relevantes |

Esses serviços costumam ser o caminho mais rápido e mais barato quando o problema corresponde ao que eles fazem. Vários podem ser combinados: o Transcribe transforma a ligação em texto, o Comprehend avalia o sentimento e o Translate cuida de outros idiomas.

### Amazon SageMaker AI: construa o seu

O **Amazon SageMaker AI** é a plataforma para construir, treinar e implantar modelos de ML próprios. Use-a quando nenhum serviço gerenciado se encaixa, por exemplo um modelo de fraude treinado com o histórico de sinistros da própria empresa. Ele cobre preparação de dados, treinamento, ajuste de hiperparâmetros, implantação em endpoints e monitoramento. Exige mais habilidades do que os serviços gerenciados, mas dá controle total sobre dados, algoritmo e modelo.

### Modelos de fundação

Um **modelo de fundação (FM)** é um modelo muito grande, pré-treinado com dados amplos, que consegue lidar com muitas tarefas por meio de prompts: resumir, responder perguntas, escrever, classificar e outras. Na AWS você acessa FMs pelo **Amazon Bedrock** (API gerenciada) ou pelo **SageMaker JumpStart** (implantar modelos no seu próprio ambiente do SageMaker). Os FMs são flexíveis, mas são maiores, mais lentos por chamada e mais difíceis de explicar do que um modelo pequeno e específico para uma tarefa.

### ML tradicional ou modelo de fundação?

O guia da prova cita três fatores de decisão: exigências regulatórias, requisitos de explicabilidade e restrições operacionais.

| Fator | Aponta para ML tradicional | Aponta para um modelo de fundação |
|---|---|---|
| Regulação | Decisões auditadas por reguladores (crédito, sinistros, contratações) precisam de um modelo documentado e estável | Redação e resumos em que uma pessoa revisa a saída |
| Explicabilidade | É preciso mostrar quais entradas levaram a uma decisão | Uma resposta plausível e revisada basta |
| Formato dos dados | Dados estruturados e tabulares, com rótulos | Texto não estruturado, imagens, perguntas abertas |
| Operação | Latência apertada, alto volume, custo baixo por chamada, saída previsível | Muitas tarefas diferentes, início rápido sem dados de treinamento |
| Saída | Uma pontuação, uma classe, um número | Linguagem natural ou conteúdo gerado |

Uma pontuação de fraude em dados tabulares de sinistros é um problema clássico de ML: exige resultados consistentes e auditáveis em escala. Resumir uma ligação de 40 minutos para o analista de sinistros é uma boa tarefa para um FM: a entrada é não estruturada, a saída é texto, e uma pessoa a lê.

## Como funciona na prática

A revisão de arquitetura produz um mapa de serviços para as seis necessidades.

```text
Modernização do centro de contatos: mapa de serviços (revisão de arquitetura AR-212)

Necessidade                       Abordagem               Serviço
Gravações de ligações -> texto    Serviço gerenciado de IA Amazon Transcribe
Detecção de cliente irritado      Serviço gerenciado de IA Amazon Comprehend (sentimento)
Cartas em português / polonês     Serviço gerenciado de IA Amazon Translate
Formulários de sinistro digitalizados Serviço gerenciado de IA Amazon Textract (formulários, tabelas)
Bot de voz para o primeiro aviso  Serviço gerenciado de IA Amazon Lex + Amazon Polly
Pontuação de risco de fraude      ML tradicional personalizado Amazon SageMaker AI
Resumo da ligação para o analista Modelo de fundação     Amazon Bedrock (humano revisa)

Habilidades necessárias: integração de API para 5 de 7 itens; um engenheiro de ML (contratado) para o modelo de fraude.
```

### O pipeline da ligação, em ordem

1. Uma gravação de ligação chega a um bucket do Amazon S3.
2. O Amazon Transcribe produz uma transcrição.
3. Se o idioma não for inglês, o Amazon Translate converte a transcrição.
4. O Amazon Comprehend retorna o sentimento e detecta entidades, como números de apólice.
5. Um FM no Amazon Bedrock escreve um resumo curto da ligação para o analista de sinistros.
6. Os campos do sinistro vão para o endpoint de fraude do SageMaker AI, que devolve uma pontuação de risco.

### Por que o modelo de fraude não é um FM

O responsável por conformidade exige que cada sinistro recusado ou escalado possa ser explicado ao cliente e ao regulador. Um modelo de árvores com gradient boosting, treinado no SageMaker AI com sinistros rotulados, dá uma pontuação estável, pode ser explicado com a atribuição de importância das características e custa uma fração de centavo por chamada. Um FM poderia receber o prompt "avalie o risco de fraude", mas as respostas variariam entre execuções, seriam difíceis de explicar e custariam muito mais em um milhão de sinistros por ano.

### Exemplo resolvido: defina a fronteira entre APIs e desenvolvimento personalizado

Para a central de atendimento, liste a saída desejada para cada chamada e verifique se ela corresponde a um recurso padrão ou a uma previsão específica do negócio. Transcrição, análise de sentimento, tradução e extração de texto de documentos podem ser avaliadas como chamadas de APIs gerenciadas, pois são tarefas comuns e a equipe tem pouca capacidade para desenvolver modelos. Um bot de voz não é simplesmente um endpoint de transcrição: ele precisa combinar entrada de fala, uma resposta conversacional e qualquer fluxo de ação aprovado. Por isso, a revisão da arquitetura deve identificar quais partes já estão disponíveis como serviços e onde um modelo de base pode ser útil. A pontuação de fraude é diferente, pois a empresa precisa de uma estimativa de risco aprendida com os resultados rotulados de suas próprias reclamações; um modelo generativo de uso geral não substitui essa definição da tarefa. Para cada serviço, defina quais dados saem do aplicativo, qual resultado é armazenado e onde uma pessoa tratará resultados incertos ou de grande consequência. Estime o volume e o custo das chamadas e teste amostras representativas antes de assumir um compromisso operacional. Um serviço gerenciado reduz o trabalho de infraestrutura, mas não elimina a responsabilidade pela privacidade, pelas verificações de qualidade, pelo tratamento de exceções nem por decidir se a saída é adequada para uma decisão sobre uma reclamação.

### Nota de revisão: proteja os limites do fluxo de processamento

Verifique amostras de idiomas e documentos antes de enviá-las a qualquer serviço e restrinja o acesso às saídas armazenadas de acordo com sua sensibilidade. Mantenha a referência ao arquivo original junto ao texto extraído para que uma pessoa revisora consiga rastrear um erro até a fonte. Defina o comportamento de novas tentativas quando um serviço atingir o tempo limite e evite armazenar resultados duplicados quando um fluxo de trabalho for repetido. No bot de voz, separe a fala de uma resposta da execução de uma ação, como alterar o registro de uma reclamação; a autorização e a confirmação devem fazer parte do fluxo do aplicativo. Essas verificações permitem que a equipe pequena use recursos gerenciados e continue responsável pelos dados e pela decisão de negócio.

:::predict A seguradora quer transcrição, análise de sentimento, tradução, extração de formulários digitalizados, um bot de voz e uma pontuação de fraude, mas não tem uma equipe de ciência de dados. O que a revisão da arquitetura deve separar?
Avalie APIs gerenciadas para tarefas comuns de transcrição, análise de sentimento, tradução e extração de documentos. Avalie um modelo de base para a experiência conversacional do bot de voz, com controles explícitos para as ações. Mantenha a pontuação de fraude em reclamações como um problema de ML supervisionado personalizado, se houver resultados rotulados e validação adequada, em vez de tratá-la como geração de texto genérica.
:::

:::warning Armadilhas comuns
- **Treinar um modelo personalizado para um problema já resolvido.** Conversão de fala em texto, tradução e OCR já existem como serviços gerenciados. Comece por eles.
- **Confundir Polly e Transcribe.** O Transcribe transforma fala em texto. O Polly transforma texto em fala.
- **Confundir Textract e Rekognition.** O Textract lê documentos, formulários e tabelas. O Rekognition analisa imagens e vídeos para objetos, rostos e cenas.
- **Usar um FM para pontuação regulada.** Saída não determinística e difícil de explicar não serve para decisões auditadas sobre dados estruturados.
- **Esquecer o Lex para bots.** O Lex oferece intenções, slots e gerenciamento de diálogo; é o serviço gerenciado para interfaces conversacionais.
:::

:::exam-lens Foco do exame
- Associe uma necessidade de negócio ao Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize ou SageMaker AI.
- Explique que os serviços gerenciados de IA são pré-treinados e não exigem conhecimento de ML, enquanto o SageMaker AI serve para modelos personalizados.
- Decida entre ML tradicional e um FM usando regulação, explicabilidade e restrições operacionais.
- Reconheça pipelines combinados, como Transcribe seguido de Comprehend.
:::

## Resumo

- Serviços gerenciados de IA oferecem capacidades pré-treinadas por meio de uma API, sem treinamento.
- Transcribe: fala para texto. Polly: texto para fala. Translate: idiomas. Comprehend: análise de texto. Lex: bots. Rekognition: imagens e vídeos. Textract: documentos.
- O SageMaker AI constrói, treina e hospeda modelos personalizados quando nenhum serviço gerenciado se encaixa.
- ML tradicional serve para pontuação estruturada, regulada, de alto volume e que precisa ser explicada.
- Modelos de fundação servem para tarefas não estruturadas e abertas, em que uma pessoa revisa a saída.
