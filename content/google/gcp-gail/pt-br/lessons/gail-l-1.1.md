---
id: gail-l-1.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.1
lang: pt-br
title: 'Conceitos centrais de IA generativa: modelos, prompts, ajuste e tipos de aprendizado'
summary: Definições fundamentais de inteligência artificial, machine learning, processamento de linguagem natural, modelos de base, engenharia
  de prompts e personalização de modelos no Google Cloud.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/beginners-guide
  title: Generative AI beginner's guide
  checked: 2026-12-06
  expect:
  - field of machine learning
  - called multimodal models
  - safety filters to block prompts
- url: https://docs.cloud.google.com/docs/ai-ml
  title: AI and ML
  checked: 2026-12-06
  expect:
  - natural language understanding technologies
  - Gemini Enterprise Agent Platform
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning
  title: Introduction to tuning
  checked: 2026-12-06
  expect:
  - Parameter-efficient tuning
  - Supervised fine-tuning
  - Reinforcement learning fine-tuning
  - Preference tuning
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/introduction-prompt-design
  title: Introduction to prompting
  checked: 2026-12-06
  expect:
  - process of creating prompts
  - called prompt engineering
  - System instructions
  - Few-shot examples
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
Um banco regional realiza uma reunião trimestral de planejamento de produtos para analisar três propostas internas de IA. A equipe de compliance quer um assistente que responda perguntas sobre políticas em linguagem simples. O call center quer uma ferramenta que classifique notas de suporte recebidas e produza resumos estruturados. A equipe de marketing quer um mecanismo que crie imagens para banners de produtos em campanhas sazonais. Durante a discussão, dois patrocinadores discordam sobre como criar essas ferramentas. Um diretor insiste que todo projeto exige meses de treinamento de modelo personalizado desde o início. Outro acredita que escrever um único prompt resolverá todos os erros de formatação e as alucinações. Antes de aprovar os orçamentos, o comitê precisa compartilhar definições de IA, machine learning, IA generativa, modelos de base, engenharia de prompts e ajuste de modelos.
:::

## O que você precisa saber

### Inteligência artificial, machine learning e IA generativa

IA, machine learning e IA generativa têm escopos distintos. Inteligência artificial é a disciplina de criar sistemas que executam tarefas associadas à inteligência humana, como raciocínio, percepção visual ou compreensão de linguagem. Machine learning (ML) é uma área da IA em que os sistemas aprendem padrões com dados, em vez de seguir apenas regras programadas. Processamento de linguagem natural (NLP) compreende, interpreta e gera linguagem humana. O Google Cloud oferece serviços como Cloud Natural Language API e modelos generativos modernos.

IA generativa é uma área de machine learning que desenvolve e usa modelos de ML para gerar conteúdo novo. Em vez de apenas prever um rótulo ou uma pontuação com base em registros existentes, um modelo generativo produz resultados inéditos, como texto, código, imagens, áudio ou vídeo. No Google Cloud, equipes criam, implantam e gerenciam modelos tradicionais de ML e aplicações de IA generativa no Gemini Enterprise Agent Platform. Essa hierarquia evita usar um modelo generativo em um fluxo simples baseado em regras ou confundir uma mudança de prompt com o retreinamento completo.

### Modelos de base, LLMs, modelos multimodais e modelos de difusão

A IA generativa moderna depende de modelos de base, que são modelos grandes, pré-treinados e projetados para executar tarefas gerais em vários domínios. No Gemini Enterprise Agent Platform, modelos de base podem ser acessados por APIs gerenciadas e explorados no Model Garden. Duas categorias comuns no exame:

- **Large language models (LLMs).** Modelos de IA generativa costumam ser chamados de LLMs por seu tamanho e pela capacidade de compreender e gerar linguagem natural. Eles dão suporte a assistentes de conversação, redação de documentos, resumo e geração de código.
- **Modelos multimodais.** Modelos que trabalham com várias modalidades de dados são multimodais. Dependendo dos dados usados no treinamento, eles podem receber e gerar combinações de texto, imagens, vídeos, áudio e documentos. O Google oferece a família Gemini de modelos generativos, projetada especificamente para casos de uso multimodais.
- **Modelos de difusão.** Em termos conceituais, modelos de difusão são arquiteturas generativas usadas com frequência para criar mídia. Por exemplo, podem gerar imagens refinando ruído aleatório em etapas até formar elementos visuais coerentes, guiados por um prompt.

Prontos para uso, os modelos de base conhecem apenas o que estava nos dados de treinamento e podem produzir resultados inesperados ou ofensivos. No Gemini Enterprise Agent Platform, transformar um modelo de base geral em uma aplicação corporativa confiável exige três recursos de apoio descritos na documentação do Google Cloud: grounding, que conecta as respostas a dados externos ou à pesquisa na Web para reduzir alucinações, junto com RAG e chamadas de função para APIs externas; verificações de citações, que registram metadados de origem quando um texto se aproxima muito de uma fonte; e filtros de segurança, que bloqueiam prompts ou respostas que ultrapassam os limites de categorias de segurança e retornam uma resposta alternativa.

### Engenharia de prompts e personalização de modelos

O fluxo de trabalho de IA generativa geralmente começa com prompting. Um prompt é uma solicitação em linguagem natural que pode incluir texto, imagens, áudio, vídeo ou documentos. O design cria prompts para obter a resposta desejada. A engenharia de prompts atualiza prompts e avalia as respostas do modelo de forma iterativa. Um prompt organiza até quatro componentes:

- **Tarefa (obrigatória).** A pergunta ou instrução que informa ao modelo o que produzir.
- **Instruções do sistema (opcionais).** Regras enviadas no parâmetro `systemInstruction` antes da entrada do usuário para definir personalidade, tom e limites de assunto.
- **Exemplos few-shot (opcionais).** Demonstrações de entrada e saída incluídas no prompt para mostrar ao modelo como é uma resposta correta.
- **Informações contextuais (opcionais).** Texto de referência ou tabelas que o modelo usa para gerar a resposta.

O design de prompts funciona para prototipagem rápida ou quando há poucos dados rotulados. As equipes podem armazenar e refinar prompts usando a ferramenta de gerenciamento de prompts do Agent Studio e o otimizador de prompts. Porém, quando os prompts ficam muito longos, com muitos exemplos few-shot, ou quando o modelo ainda erra uma formatação rigorosa ou a sintaxe de um domínio, as equipes passam ao ajuste de modelos no Gemini Enterprise Agent Platform. O ajuste adapta o comportamento de um modelo de base usando um conjunto de dados de treinamento, normalmente com pelo menos 100 exemplos rotulados, para que o modelo execute tarefas específicas de modo consistente sem instruções extensas. Remover instruções longas e exemplos few-shot reduz a quantidade de tokens de entrada, diminuindo a latência e o custo de inferência.

Observe que o guia do exame também menciona prompt tuning junto com engenharia de prompts como conceito de personalização. No Gemini Enterprise Agent Platform, o Google documenta o ajuste com eficiência de parâmetros, também chamado de adapter tuning, que atualiza um subconjunto relativamente pequeno de parâmetros para adaptar o modelo com mais rapidez e menor custo, e o fine-tuning completo, que atualiza todos os parâmetros do modelo para tarefas muito complexas, com maior custo computacional.

### Abordagens de machine learning: supervisionada, não supervisionada e por reforço

Líderes de negócios também precisam diferenciar os três paradigmas fundamentais de aprendizado de ML e entender como eles se aplicam à personalização do Gemini:

- **Aprendizado supervisionado.** Os modelos aprendem com conjuntos de dados rotulados, em em que cada entrada tem uma saída desejada. Em IA generativa, o Gemini Enterprise Agent Platform oferece supervised fine-tuning (SFT), treinado com centenas a milhares de demonstrações de entrada e saída rotuladas. O SFT é adequado para formatação rigorosa de saídas, classificação, análise de sentimento, extração de entidades, resumos simples e tom específico de um domínio.
- **Aprendizado não supervisionado.** Em termos conceituais, o aprendizado não supervisionado encontra estruturas, agrupamentos ou padrões ocultos em dados sem rótulos e sem respostas predefinidas, como agrupar comentários de clientes por assunto.
- **Aprendizado por reforço.** Os modelos aprendem por exploração e tentativa e erro, guiados por feedback ou pontuações de recompensa, em vez de rótulos fixos. No Gemini Enterprise Agent Platform, o reinforcement learning fine-tuning (RLFT) gera possíveis trajetórias de raciocínio e respostas, nos níveis de pensamento MINIMAL ou HIGH, atribui notas em uma escala de [-1, 1] usando até 16 funções de recompensa ponderadas, como correspondência de texto, avaliador automático baseado em Gemini, execução de código Python em um sandbox ou verificador personalizado do Cloud Run, e atualiza um adaptador LoRA com eficiência de parâmetros. O RLFT generaliza a partir de dezenas a algumas centenas de prompts e é eficaz em raciocínio com várias etapas e tarefas verificáveis, como geração de código ou SQL.

O Agent Platform também oferece preference tuning, que parte do supervised fine-tuning e otimiza preferências humanas em pares de respostas escolhidas e rejeitadas, para ajustar aspectos subjetivos como utilidade ou estilo de conversa. Também oferece ajuste contínuo entre checkpoints: `SFT -> SFT`, `SFT -> RLFT` e `RLFT -> RLFT`.

| Abordagem ou método | Sinal de treinamento usado | Tamanho típico do conjunto de dados | Melhor aplicação de negócios |
|---|---|---|---|
| Engenharia de prompts | Tarefa em linguagem natural, instruções e exemplos | Nenhum a alguns exemplos no prompt | Prototipagem rápida, tarefas gerais e poucos dados rotulados |
| Supervised fine-tuning (SFT) | Pares rotulados de entrada e saída | Centenas a milhares de exemplos | Classificação, extração de entidades e formatos de saída rigorosos |
| Preference tuning | Pares de respostas escolhidas e rejeitadas | Centenas a milhares de pares | Tom subjetivo, utilidade e alinhamento de conversação |
| Reinforcement learning fine-tuning (RLFT) | Pontuações de recompensa programáticas ou de avaliador automático | Dezenas a algumas centenas de prompts | Raciocínio com várias etapas, verificação de código ou SQL e regras de domínio |

## Como funciona na prática

De volta à reunião de planejamento do banco, o comitê avalia cada proposta por etapas, em vez de começar pelo treinamento do modelo. Para a ferramenta de classificação e resumo do call center, a equipe começa com engenharia de prompts no Agent Studio, usando instruções do sistema e três exemplos few-shot. Depois de testar 200 chamados históricos, a equipe identifica inconsistências na formatação JSON e custos altos de tokens devido aos prompts longos. Então, decide avançar para supervised fine-tuning no Gemini Enterprise Agent Platform, usando 500 resumos de chamados rotulados.

```text
Análise de proposta bancária: projeto de prompt -> avaliação -> decisão de ajuste

Etapa 1: comece com um projeto de prompt estruturado (classificador de central de atendimento)
  Instrução do sistema : "Você é um classificador de suporte bancário. Retorne somente JSON."
  Exemplos few-shot   : 3 pares de chamado rotulado -> categoria + resumo
  Tarefa              : Classificar e resumir a anotação de suporte recebida.

Etapa 2: meça a linha de base antes de investir em treinamento
  Resultado em 200 chamados : 84% de conformidade de formato; prompt longo aumenta a latência.
  Ação                     : Coletar 500 exemplos verificados de entrada e saída.

Etapa 3: escolha o método de personalização conforme a necessidade da tarefa
  Formatação JSON da central de atendimento -> supervised fine-tuning (SFT, ajuste de adapter)
  Perguntas e respostas sobre políticas bancárias -> projeto de prompt + grounding/RAG (sem ajuste primeiro)
  Imagens de banners de marketing -> modelo de geração de imagens multimodais via API
```

Como as políticas mudam mensalmente, o comitê rejeita fine-tuning para o assistente de compliance. Grounding e RAG fornecem documentos atuais sem retreinar pesos. Para banners, a equipe escolhe geração visual gerenciada, sem treinar modelo personalizado.

:::predict O banco muda o nome de uma categoria toda semana. O modelo ainda retorna o rótulo da semana passada, embora o resumo do chamado esteja correto. O que a equipe deve testar antes de agendar um treinamento?
Forneça o conjunto atual de rótulos e alguns exemplos representativos. Valide a categoria retornada com essa lista em chamados reservados para teste. Acompanhe a precisão do resumo separadamente para que uma correção de formato não esconda uma perda de significado.
:::

:::warning Erros comuns
- **Começar pelo fine-tuning sem testar prompts.** O design de prompts é mais rápido, não exige um trabalho de treinamento e estabelece uma linha de base para avaliar se o ajuste é realmente necessário.
- **Confundir lacunas de conhecimento com lacunas de estilo.** O ajuste de modelos ensina sintaxe, tom e estrutura da tarefa. Grounding e RAG fornecem fatos externos atualizados.
- **Esperar que mais dados corrijam rótulos ruidosos.** As orientações do Google Cloud favorecem dados de alta qualidade, bem rotulados e no formato dos prompts de produção, em vez de conjuntos maiores e inconsistentes.
- **Ignorar o custo computacional do fine-tuning completo.** Atualizar todos os parâmetros do modelo exige muito mais computação para treinamento e inferência do que ajustar adaptadores com eficiência de parâmetros.
- **Deixar de usar filtros de segurança em protótipos de produção.** Modelos bem ajustados ainda podem receber entradas inesperadas ou gerar texto sensível. Filtros de segurança e respostas alternativas continuam necessários.
:::

:::exam-lens Foco no exame
- Conheça a hierarquia entre IA, machine learning, processamento de linguagem natural e IA generativa.
- Diferencie LLMs, modelos de linguagem com foco em texto, modelos multimodais, como Gemini, que processam texto, imagens, áudio e vídeo, e modelos de difusão.
- Reconheça os quatro componentes de um prompt: tarefa, instruções do sistema, exemplos few-shot e informações contextuais. Saiba por que a engenharia de prompts vem antes do ajuste do modelo.
- Diferencie supervised fine-tuning, baseado em pares rotulados de entrada e saída, preference tuning, baseado em feedback humano em pares, e reinforcement learning fine-tuning, baseado em funções de recompensa e trajetórias de raciocínio. Entenda também o aprendizado não supervisionado.
- Lembre-se de que o adapter tuning com eficiência de parâmetros reduz o custo e a latência ao encurtar prompts e atualizar apenas um pequeno subconjunto dos parâmetros.
:::

## Resumo

- Inteligência artificial é o campo amplo. Machine learning aprende padrões com dados, e IA generativa cria conteúdo novo em texto, código, imagens, áudio e vídeo.
- Modelos de base como Gemini oferecem recursos multimodais gerais por APIs gerenciadas, com apoio de grounding, RAG, chamadas de função, verificações de citações e filtros de segurança.
- Engenharia de prompts refina tarefas, instruções do sistema, exemplos few-shot e contexto por meio de iterações, antes de investir em personalização.
- O ajuste de modelos no Gemini Enterprise Agent Platform inclui adapter tuning com eficiência de parâmetros e fine-tuning completo, reduzindo o tamanho dos prompts, a latência de inferência e o custo.
- Supervised fine-tuning aprende com demonstrações rotuladas; preference tuning ajusta qualidade subjetiva; reinforcement learning fine-tuning otimiza raciocínio por recompensas; aprendizado não supervisionado identifica estruturas sem rótulos.
