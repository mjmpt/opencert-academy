---
id: clf-l-3.7
exam: clf-c02
lang: pt-br
title: "Serviços de IA e aprendizado de máquina na AWS"
summary: "Serviços de IA prontos para documentos, texto, imagens, fala e chat, o Amazon SageMaker AI para construir seus próprios modelos, e o Amazon Bedrock e o Amazon Q para IA generativa."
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

O arquiteto associa a necessidade de cada equipe a um serviço.

```text
Equipe            Necessidade                              Serviço
Entrada de        Ler 5.000 formulários digitalizados      Amazon Textract (formulários
sinistros         por dia                                  e tabelas)
Central de        Registro de sinistro por voz fora        Bot Amazon Lex, voz Amazon Polly,
atendimento       do horário                               pela central de contato
Reclamações       Encontrar e-mails irritados              Sentimento do Amazon Comprehend
Ciência de dados  Modelo de previsão de fraude             Amazon SageMaker AI
Analistas de      Resumos de arquivos longos de sinistros  Modelo fundacional do Amazon Bedrock
sinistros
```

### O fluxo de entrada

1. Um PDF digitalizado chega a um bucket do S3.
2. Um evento do S3 inicia uma função Lambda.
3. A função chama o Textract para analisar o documento em busca de formulários e tabelas.
4. O Textract retorna pares de chave e valor, como "Número da apólice" e o seu valor, com uma pontuação de confiança.
5. A função grava os campos no banco de dados de sinistros. Campos com baixa confiança vão para um atendente revisar.

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

Os atendentes deixam de digitar todos os campos e verificam apenas os incertos.

### O modelo de fraude

A equipe de ciência de dados exporta dois anos de sinistros rotulados para o S3, prepara as características em um notebook do SageMaker AI, treina um modelo em computação gerenciada e o implanta em um endpoint. O sistema de sinistros chama o endpoint para obter uma pontuação de risco de cada novo sinistro. O modelo precisa ser retreinado conforme os padrões de fraude mudam, o que a equipe agenda a cada trimestre.

### Uso responsável

O arquiteto acrescenta duas regras ao projeto. Uma pessoa revisa qualquer sinistro que o modelo sinalizar antes de ele ser recusado, e a equipe verifica os resultados do modelo entre grupos de clientes para detectar viés injusto. A AWS documenta práticas de IA responsável tanto para o Bedrock quanto para o SageMaker AI, e a prova espera que você saiba que a revisão humana e o monitoramento continuam sendo responsabilidade sua.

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
