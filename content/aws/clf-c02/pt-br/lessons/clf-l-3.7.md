---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: pt-br
title: "Serviços de IA e aprendizado de máquina na AWS"
summary: "Serviços de IA prontos para documentos, texto, imagens, fala e chat, o Amazon SageMaker AI para construir seus próprios modelos, e o Amazon Bedrock e o Amazon Q para IA generativa."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

Uma seguradora recebe 5.000 formulários de sinistro por dia como PDFs digitalizados, e os atendentes digitam os campos no sistema de sinistros à mão. Os clientes querem registrar um sinistro por telefone fora do horário comercial. A equipe de reclamações lê todos os e-mails para encontrar os clientes irritados, e a equipe de ciência de dados, com duas pessoas, quer construir um modelo que preveja quais sinistros são prováveis fraudes. O diretor de operações pergunta ao arquiteto de nuvem quais serviços da AWS ajudam cada grupo, e quais deles exigem habilidades em aprendizado de máquina.

## O que você precisa saber

### Três camadas de IA na AWS

A AWS oferece IA e aprendizado de máquina em três níveis. Quanto mais você constrói sozinho, mais controle tem e mais habilidade precisa ter.

| Camada | O que você recebe | Habilidades necessárias | Exemplos |
|---|---|---|---|
| **Serviços de IA** | Um modelo treinado atrás de uma API para uma tarefa comum | Desenvolvedores chamam uma API; sem habilidades de ML | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate |
| **Serviços de IA generativa** | Modelos fundacionais e assistentes | Criação de prompts, integração em aplicações | Amazon Bedrock, Amazon Q |
| **Plataforma de ML** | Ferramentas para construir, treinar e implantar seus próprios modelos | Cientistas de dados e engenheiros de ML | Amazon SageMaker AI |

### Serviços de IA prontos

| Serviço | Tarefa | Exemplo na seguradora |
|---|---|---|
| **Amazon Textract** | Extrai texto impresso e manuscrito, formulários e tabelas de documentos digitalizados | Ler os campos do formulário de sinistro |
| **Amazon Comprehend** | Processamento de linguagem natural: entidades, frases-chave, sentimento, idioma | Sinalizar e-mails irritados pelo sentimento negativo |
| **Amazon Rekognition** | Analisa imagens e vídeos: objetos, cenas, rostos, textos, conteúdo impróprio | Verificar se as fotos de danos mostram um veículo |
| **Amazon Lex** | Cria interfaces conversacionais (chatbots) com voz e texto | Registro de sinistro por telefone fora do horário |
| **Amazon Polly** | Transforma texto em fala natural | Ler em voz alta o status do sinistro na linha telefônica |
| **Amazon Transcribe** | Transforma fala em texto | Transcrever as ligações gravadas para revisão |
| **Amazon Translate** | Traduz textos entre idiomas | Traduzir sinistros enviados em outros idiomas |
| **Amazon Kendra** | Busca inteligente em documentos da empresa | Pesquisar documentos de apólice por pergunta |

Esses serviços são pagos conforme o uso. Você envia dados para a API e recebe resultados. Você não escolhe servidores nem treina modelos, embora alguns serviços permitam acrescentar rótulos ou vocabulários personalizados.

### Amazon SageMaker AI

O **Amazon SageMaker AI** é um serviço totalmente gerenciado para construir, treinar e implantar modelos de aprendizado de máquina. Ele oferece notebooks para preparação de dados, treinamento gerenciado em computação escalável, ajuste automático de modelos e endpoints para servir previsões. Cientistas de dados o usam quando nenhum serviço pronto serve, como um modelo de fraude treinado no histórico de sinistros da própria empresa. O SageMaker AI elimina o trabalho de construir e operar a infraestrutura de ML; ele não elimina a necessidade de entender os dados e o modelo.

### Amazon Bedrock

O **Amazon Bedrock** dá acesso a **modelos fundacionais** da Amazon e de outras empresas de IA por meio de uma única API. Você pode usá-los para gerar textos, resumir, responder perguntas e construir agentes, sem gerenciar infraestrutura. Você pode personalizar os modelos com seus próprios dados e conectá-los ao conhecimento da empresa com recuperação de informações. O Bedrock se encaixa em aplicações de IA generativa, como rascunhar respostas a clientes ou resumir arquivos longos de sinistros.

### Amazon Q

O **Amazon Q** é o assistente de IA generativa da AWS. O **Amazon Q Developer** ajuda desenvolvedores e equipes de TI a escrever, explicar e diagnosticar código, e a entender os recursos da AWS. O **Amazon Q Business** responde perguntas e executa tarefas usando as fontes de dados da empresa, com controles de acesso.

### Qual escolher

| Necessidade | Escolha |
|---|---|
| Uma tarefa comum, como OCR, tradução ou fala | Um serviço de IA (Textract, Translate, Transcribe) |
| Um chatbot ou um bot de voz | Amazon Lex |
| Um aplicativo de IA generativa com modelos fundacionais | Amazon Bedrock |
| Um assistente para desenvolvedores ou para o conhecimento da empresa | Amazon Q |
| Um modelo personalizado treinado com seus próprios dados | Amazon SageMaker AI |

## Como funciona na prática


```bash
# Extraia formulários e tabelas de uma solicitação sintética de uma página no bucket de treinamento.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```


O arquiteto associa a necessidade de cada equipe a um serviço.

### O fluxo de entrada

1. Um PDF digitalizado chega a um bucket do S3.
2. Um evento do S3 inicia uma função Lambda.
3. A função chama o Textract para analisar o documento em busca de formulários e tabelas.
4. O Textract retorna pares de chave e valor, como "Número da apólice" e o seu valor, com uma pontuação de confiança.
5. A função grava os campos no banco de dados de sinistros. Campos com baixa confiança vão para um atendente revisar.

Os atendentes deixam de digitar todos os campos e verificam apenas os incertos.

### O modelo de fraude

A equipe de ciência de dados exporta dois anos de sinistros rotulados para o S3, prepara as características em um notebook do SageMaker AI, treina um modelo em computação gerenciada e o implanta em um endpoint. O sistema de sinistros chama o endpoint para obter uma pontuação de risco de cada novo sinistro. O modelo precisa ser retreinado conforme os padrões de fraude mudam, o que a equipe agenda a cada trimestre.

### Uso responsável

O arquiteto acrescenta duas regras ao projeto. Uma pessoa revisa qualquer sinistro que o modelo sinalizar antes de ele ser recusado, e a equipe verifica os resultados do modelo entre grupos de clientes para detectar viés injusto. A AWS documenta práticas de IA responsável tanto para o Bedrock quanto para o SageMaker AI, e a prova espera que você saiba que a revisão humana e o monitoramento continuam sendo responsabilidade sua.

### Revisar o escopo de IA antes de escolher o serviço

Para um pedido de extração de campos de um formulário digitalizado, o Amazon Textract é o serviço pronto que analisa documentos e retorna blocos, pares de chave e valor e tabelas. A leitura de `analyze-document` nesta aula usa um arquivo sintético já colocado no bucket de treinamento. Ela solicita somente `FORMS` e `TABLES`, limita a resposta a páginas e tipos de bloco e não envia conteúdo real de sinistro. O resultado de uma chamada real ainda precisa ser avaliado: confira a página, os blocos retornados e a pontuação de confiança antes de incorporar um campo a um processo.

Um pedido para classificar sentimentos em mensagens não é o mesmo que OCR: Amazon Comprehend analisa texto. Amazon Transcribe converte áudio em texto, enquanto Amazon Polly converte texto em fala. Amazon Lex oferece interfaces conversacionais. Amazon Rekognition analisa imagens e vídeo. Escolha pela tarefa de entrada e saída, não pelo uso genérico da palavra “IA”. Para um resumo generativo de um arquivo longo com modelos fundacionais, Amazon Bedrock é a família adequada. Para construir, treinar e implantar um modelo próprio com dados rotulados, Amazon SageMaker AI oferece a plataforma de ML.

Antes de automatizar uma decisão de fraude, mantenha um proprietário humano responsável pelo resultado. Registre os dados de treino autorizados, a versão do modelo, as métricas e os grupos avaliados. Um escore não deve recusar automaticamente um sinistro sem revisão e sem um processo de contestação. Observe falsos positivos e falsos negativos ao longo do tempo, pois a distribuição de fraude muda. Não envie documentos pessoais para uma conta de teste nem use uma pontuação de confiança como garantia de decisão correta.


:::brief Estratégia de automação de sinistros com IA
Uma seguradora recebe formulários digitalizados, gravações de chamadas e mensagens de clientes. A equipe quer extrair campos, identificar sentimento e resumir arquivos longos, mas precisa que uma pessoa revise qualquer decisão de fraude antes de negar um sinistro. O chamado pede o serviço adequado para cada tarefa e uma verificação segura em um arquivo sintético.
:::

:::predict Preveja antes de conferir: uma equipe de atendimento precisa (1) converter gravações telefônicas em transcrições, (2) detectar quais e-mails expressam irritação e (3) criar um assistente generativo que resuma arquivos longos de sinistro com modelos fundacionais, sem gerenciar GPUs. Quais serviços AWS correspondem?
Use **Amazon Transcribe**, **Amazon Comprehend** e **Amazon Bedrock**, nessa ordem. O SageMaker AI é a plataforma para construir e treinar modelos próprios.
:::

:::warning Confusões comuns de IA e ML
OCR de documentos aponta para Textract; análise de sentimento de texto, para Comprehend; reconhecimento de imagem, para Rekognition. Bedrock oferece modelos fundacionais para IA generativa. SageMaker AI atende quem precisa construir, treinar e implantar modelos próprios. Um resultado de modelo não substitui revisão humana em decisões de alto impacto.
:::

:::exam-lens Pontos de verificação do CLF-C02 para clf-3.7
Associe documentos, fala, texto, imagens e chat ao serviço gerenciado adequado. Diferencie serviços de IA prontos, modelos fundacionais do Bedrock e a plataforma de ML SageMaker AI. Considere supervisão humana, dados permitidos e avaliação contínua.
:::

:::warning IA gerenciada ainda precisa de um responsável pela decisão
Serviços gerenciados reduzem a operação de infraestrutura, mas a organização continua responsável por dados, finalidade, revisão e impacto. Registre quem aprova o modelo e como usuários contestam uma decisão.
:::

:::exam-lens Escolha de serviço para o objetivo clf-3.7
Leia primeiro a entrada e a saída solicitadas. OCR, sentimento, transcrição, tradução, geração e treinamento próprio são tarefas diferentes. Não escolha SageMaker somente porque o ticket menciona IA, nem use Bedrock como substituto automático de um serviço pronto de análise.
:::

## Armadilhas comuns

- **Escolher o SageMaker AI para uma tarefa que um serviço de IA já faz.** Se o Textract ou o Translate servem, use-os; não é preciso treinar nada.
- **Confundir Lex com Polly e Transcribe.** O Lex constrói a conversa. O Polly fala texto. O Transcribe converte fala em texto.
- **Achar que o Bedrock treina modelos do zero.** Ele dá acesso a modelos fundacionais existentes, que você pode personalizar.
- **Confundir Comprehend com Textract.** O Textract extrai texto de documentos. O Comprehend encontra significado em textos.
- **Presumir que a saída da IA não precisa de revisão.** Mantenha uma pessoa no processo para decisões que afetam clientes.

## Foco do exame

- Associe uma tarefa de negócio a um serviço de IA pronto, como Textract, Comprehend, Rekognition, Lex, Polly, Transcribe ou Translate.
- Saiba que o SageMaker AI serve para construir, treinar e implantar modelos personalizados.
- Reconheça o Amazon Bedrock como o serviço para modelos fundacionais e aplicações de IA generativa.
- Identifique o Amazon Q como o assistente de IA generativa para desenvolvedores e usuários de negócio.
- Entenda que os serviços de IA não exigem especialização em ML, enquanto o SageMaker AI exige.

## Resumo

- Os serviços de IA da AWS expõem modelos treinados por meio de APIs para documentos, texto, imagens, fala e chat.
- O Textract lê documentos, o Comprehend analisa textos, o Rekognition analisa imagens e vídeos.
- O Lex constrói chatbots; o Polly fala; o Transcribe escuta; o Translate traduz.
- O SageMaker AI constrói, treina e implanta modelos personalizados.
- O Bedrock dá acesso a modelos fundacionais; o Amazon Q é o assistente de IA generativa.
