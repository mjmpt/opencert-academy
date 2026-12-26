---
id: gail-l-1.4
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.4
lang: pt-br
title: 'Modelos de base do Google: Gemini, Gemma, Veo e usos multimodais'
summary: Como escolher entre as famílias Gemini, Gemma, Veo, Lyria e Embeddings no Gemini Enterprise Agent Platform e criar prompts multimodais
  eficazes.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
  title: Google models
  checked: 2026-12-13
  expect:
  - deep work in complex
  - long-horizon coding and autonomous
  - Generates full-length music tracks
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/open-models/use-gemma
  title: Use Gemma open models
  checked: 2026-12-13
  expect:
  - available in several sizes
  - Mobile devices and laptops
  - trained with human language
- url: https://gemma.ai/
  title: Gemma Documentation
  checked: 2026-12-13
  expect:
  - Our most capable open models
  - Quantization-Aware Training
  - Tool calling
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/video/overview
  title: Generate videos with Agent Platform
  checked: 2026-12-13
  expect:
  - Text to video
  - First and last frames
  - reproducible video outputs
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/design-multimodal-prompts
  title: Design multimodal prompts
  checked: 2026-12-13
  expect:
  - Clear and detailed prompts
  - Specify the output format
  - degree of randomness
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - custom values for token sampling parameters
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - gemini-live-2.5-flash-native-audio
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
Uma empresa de bens de consumo e mídia quer padronizar seu portfólio de modelos de base para quatro equipes. A equipe jurídica precisa de raciocínio profundo sobre contratos extensos. Marketing digital precisa de imagens de produtos com personagens consistentes e vídeos curtos de campanha em 1080p ou 4K gerados a partir de fotos da marca. Atendimento ao cliente quer um chatbot rápido e econômico, além de voz com síntese de fala natural. Por fim, a equipe de engenharia de campo precisa de um modelo aberto compacto que funcione localmente em laptops robustos, em depósitos sem conexão. A liderança precisa associar cada caso de uso à família de modelos do Google adequada e definir orientações práticas para prompts multimodais.
:::

## O que você precisa saber

### Gemini: multimodal, contexto longo e variantes especializadas

Gemini é a principal família de modelos de base multimodais do Google. Compreende e gera texto, código, imagens, áudio e vídeo. No Gemini Enterprise Agent Platform, seus modelos têm capacidades e faixas de preço diferentes, permitindo adequar a computação à tarefa:

- **Modelos avançados de raciocínio e Pro.** `Gemini 4 Argon` e `Gemini 4 Carbon` atendem a tarefas complexas de programação, finanças, direito, cibersegurança e ciência. Argon oferece geração de saída longa de até 1 milhão de tokens, que não deve ser confundida com contexto de entrada. `Gemini 4 Argon`, `Gemini 4 Carbon` e `Gemini 4 Neon` também têm variantes de cibersegurança defensiva com acesso autorizado. O `Gemini 4 Hydrogen` e a versão Preview do `Gemini 3.1 Pro` têm contexto de entrada de 1 milhão de tokens. O `Gemini 2.5 Pro` foi descontinuado em 20 de outubro de 2026.
- **Modelos de uso geral e velocidade.** `Gemini 3.8 Flash` é indicado para tarefas longas de programação e agentes autônomos; `Gemini 4 Hydrogen` e `Gemini 3.5 Flash` oferecem execução rápida de agentes e uso de ferramentas; `Gemini 3.1 Flash-Lite` e `Gemini 3.5 Flash-Lite` atendem tráfego de alto volume, baixa latência e custo reduzido. `Gemini 2.5 Flash` e `Gemini 2.5 Flash-Lite` foram descontinuados em 20 de outubro de 2026 e são exemplos históricos.
- **Modelos de voz ao vivo e fala.** Para conversas de áudio em tempo real, o `Gemini 3.8 Live` substitui a versão de áudio nativo do `Gemini 2.5 Flash`, descontinuada em 13 de dezembro de 2026. `Gemini 3.8 Flash TTS` e `Gemini 3.8 Flash-Lite TTS` sintetizam fala expressiva.
- **Modelos de imagem Gemini.** Para criar e editar conteúdo visual, o Google oferece `Gemini Nano Banana 2.1`, `Gemini 3.1 Flash Image`, `Gemini 3.1 Flash-Lite Image` (`Nano Banana 2 Lite`), `Gemini 3 Pro Image`, com composição aprimorada por raciocínio, texto legível e consistência de personagem em até 14 imagens de referência, e `Gemini 2.5 Flash Image`, com descontinuação prevista para 15 de março de 2027. Todos os modelos Gemini aceitam mais de 100 idiomas.

Ao receber imagens, PDFs, áudio ou vídeo, a qualidade do prompt importa. O Google recomenda quatro práticas: instruções claras e detalhadas, como pedir para extrair horários e cidades em uma lista em vez de descrever genericamente um painel de aeroporto; exemplos few-shot para fixar o formato; divisão de tarefas visuais complexas em etapas; e especificação de uma saída Markdown ou JSON. Em modelos que aceitam parâmetros de amostragem personalizados, é possível começar temperature em 0,4 e reduzi-la se ocorrerem alucinações; os padrões e controles disponíveis variam por modelo. Confirme se o Service Agent do Agent Platform tem `roles/storage.objectViewer` ao ler arquivos `gs://`.

### Gemma: modelos leves com pesos abertos para implantação flexível

Gemma é uma família de modelos generativos leves, com pesos abertos e baseada na mesma pesquisa e tecnologia do Gemini. Atende organizações que querem controlar os pesos, personalizar o modelo ou escolher onde hospedá-lo. Há vários tamanhos. As equipes podem implantar Gemma no Gemini Enterprise Agent Platform, no Google Kubernetes Engine por vLLM ou JetStream, em pipelines de inferência do Dataflow ou localmente em laptops, desktops e celulares com Ollama, llama.cpp, LM Studio ou Hugging Face Transformers.

Gemma tem variantes pré-treinadas, que precisam de ajuste, instruction-tuned, prontas para prompts de conversa, e versões ajustadas por combinação. Também oferece Quantization-Aware Training e chamadas de ferramentas:

- **Gemma geral e multimodal.** `Gemma 4` tem variantes 31B, 26B A4B, E4B e E2B. Todas aceitam texto e imagens; as versões compactas E4B e E2B também aceitam áudio. `Gemma 3` tem contexto de 128 mil tokens e aceita texto e imagens em mais de 140 idiomas. `Gemma 3n`, nas variantes E4B e E2B, inclui entrada de vídeo e áudio para dispositivos com poucos recursos.
- **Variantes Gemma para tarefas específicas.** `CodeGemma` completa e gera código; `PaliGemma` e `PaliGemma 2` fazem legendas de imagens e perguntas visuais; `ShieldGemma 2` avalia segurança de texto e imagem; `TranslateGemma` traduz em 55 idiomas; `FunctionGemma` especializa-se em chamadas de função; `EmbeddingGemma` gera embeddings; `MedGemma`, `MedSigLIP` e `TxGemma` são voltados à área da saúde.

### Veo, Gemini Omni, Lyria e Embeddings

Para cargas específicas de vídeo, música, áudio e recuperação vetorial, o Google complementa Gemini e Gemma com outras famílias no Gemini Enterprise Agent Platform:

- **Geração de vídeo (`Veo` e `Gemini Omni`).** `Veo 3.1 Generate`, `Veo 3.1 Fast` e `Veo 3.1 Lite preview` criam vídeos de alta qualidade a partir de prompts e imagens de referência, em faixas distintas de latência e custo. `Gemini Omni 1.2 Flash` gera e edita vídeos em conversas, de 3 a 15 segundos, em 360p, 720p, 1080p ou 4K, junto com respostas de texto. Agent Platform Media Studio e as APIs oferecem texto para vídeo, geração a partir do primeiro quadro ou dos quadros inicial e final, geração com referências, extensão, edição e aumento de resolução. `generation_config.seed` permite gerar resultados reproduzíveis, e o campo `labels` permite personalizar os rótulos de faturamento.
- **Música e áudio (`Lyria`).** `Lyria 3 Pro` em Preview gera faixas completas com prompts de texto e imagem; `Lyria 3 Clip` em Preview cria trechos de áudio de 30 segundos; e `Lyria 2` gera música a partir de texto.
- **Embeddings (`Embeddings for Text` e `Multimodal Embeddings`).** Convertem texto e imagens em vetores para busca semântica, classificação e agrupamento em mais de 100 idiomas.

### Associar uma família de modelos a um caso de uso

A escolha começa com quatro perguntas: a equipe precisa de uma API gerenciada ou de pesos locais e auto-hospedados? Quais modalidades entram e saem? Qual o tamanho da janela de contexto? A carga exige o custo de Flash-Lite ou o raciocínio avançado?

| Família de modelos | Modalidades aceitas | Hospedagem e controle | Casos de uso adequados |
|---|---|---|---|
| Gemini, texto e multimodal | Texto, código, imagem, áudio, vídeo e PDFs; saída de texto ou áudio | API gerenciada no Agent Platform | Raciocínio profundo, contexto de 1 milhão de tokens, agentes autônomos, chatbots e voz ao vivo |
| Modelos Gemini Image | Texto e até 14 imagens de referência; saída de imagem em alta resolução | API gerenciada no Agent Platform | Imagens de produto, edição de campanhas em várias etapas e consistência de personagem |
| Gemma | Entrada de texto, imagem, áudio ou vídeo conforme a variante; saída de texto ou embeddings | Pesos abertos no Agent Platform, GKE ou dispositivos locais | Aplicações offline em laptop ou celular, ajuste PEFT e tarefas especializadas |
| Veo e Gemini Omni | Texto, quadros ou vídeos de referência; saída de vídeo de 360p a 4K | Media Studio e APIs gerenciadas no Agent Platform | Vídeos de marketing, storyboard para vídeo, aumento de resolução e edição |
| Embeddings e Lyria | Vetores de texto e imagem; música gerada de texto ou imagem | APIs gerenciadas no Agent Platform | Busca semântica e RAG com Embeddings; trilhas de marca com Lyria |

## Como funciona na prática

A empresa associa cada equipe à família de modelos adequada e testa o refinamento de um prompt multimodal para analisar seu catálogo visual.

```text
Atribuição de portfólio e refinamento de prompt multimodal

1. Mapeamento de equipe para modelo
   * Revisão de contratos jurídicos -> Gemini 4 Hydrogen (contexto de 1M tokens)
   * Imagem + vídeo de marketing -> Gemini 3 Pro Image (até 14 referências) + Veo 3.1 / Omni 1.2 Flash
   * Chat com cliente + agente de voz -> Gemini 3.1 Flash-Lite + Gemini 3.8 Live / Flash TTS
   * Ferramenta de laptop para engenheiro de campo -> Gemma 4 E4B (ajustado para instruções, local via Ollama/llama.cpp)

2. Solução de problemas de prompt multimodal (foto de inspeção de embalagem)
   Prompt inicial  : "Descreva este rótulo de produto."
   Problema        : Retorna um parágrafo genérico em vez de campos estruturados.
   Prompt refinado : "Extraia o nome do produto, o peso líquido e a lista de alérgenos desta imagem
                      em formato JSON. Pense passo a passo se algum texto estiver parcialmente encoberto."
   Configuração de amostragem : Use somente controles compatíveis com o modelo selecionado; valide os campos JSON obrigatórios no aplicativo.
   Verificação de armazenamento : Conceda roles/storage.objectViewer ao Agent Platform Service Agent para URIs gs://.
```

Ao associar cada carga à modalidade e hospedagem adequadas, a empresa evita usar modelos avançados caros no chat de alto volume e oferece recursos offline aos engenheiros de campo com Gemma 4 E4B.

:::predict A campanha precisa de uma descrição de uma foto fornecida e de um novo clipe de vídeo baseado em um storyboard aprovado. Um único teste de compreensão de imagem pode qualificar as duas tarefas?
Teste a descrição da foto em relação aos detalhes visíveis. Avalie o vídeo gerado separadamente quanto a movimento, consistência e conformidade com o storyboard. Compreender uma imagem fornecida não demonstra capacidade de gerar vídeo.
:::

:::warning Erros comuns
- **Usar um modelo avançado de raciocínio para chat simples e de alto volume.** Gemini 4 Argon atende tarefas complexas jurídicas ou financeiras; Flash-Lite mantém o tráfego intenso rápido e econômico.
- **Implantar Gemma pré-treinado sem ajuste.** Variantes base não seguem instruções de conversa. Use uma variante instruction-tuned ou ajuste o modelo base.
- **Escrever prompts multimodais vagos.** Pedir apenas a descrição de uma imagem tende a gerar prosa. Informe campos necessários, formato JSON ou Markdown e etapas de raciocínio.
- **Manter temperature alta em tarefas de extração.** Em modelos que aceitam esse parâmetro, valores altos aumentam aleatoriedade e risco de alucinação. Confirme o suporte antes de ajustar.
- **Esquecer permissões do IAM no Cloud Storage para arquivos de mídia.** Solicitações multimodais `gs://` falham com HTTP 403 se o Service Agent do Agent Platform, e o chamador da Interactions API, não tiverem `roles/storage.objectViewer`.
:::

:::exam-lens Foco no exame
- Conheça as faixas Gemini no Agent Platform: modelos avançados e Pro, Flash e Flash-Lite, modelos Live e TTS e modelos de imagem. Saiba que os modelos Gemini 2.5 citados são históricos e foram descontinuados em 20 de outubro de 2026.
- Entenda Gemma como família leve de pesos abertos que funciona no Agent Platform, GKE ou dispositivos locais, incluindo CodeGemma, PaliGemma, ShieldGemma 2 e MedGemma.
- Reconheça Veo 3.1 e Gemini Omni 1.2 Flash para gerar e editar vídeo, inclusive com `generation_config.seed`; Lyria para música e Embeddings para busca semântica.
- Aplique boas práticas de prompt multimodal: instruções específicas, exemplos few-shot, divisão em tarefas menores, formato de saída e ajuste de temperature e top-P.
- Associe casos de negócios a modalidades, latência, custo, contexto e requisitos de pesos abertos ou API gerenciada.
:::

## Resumo

- Gemini oferece modelos multimodais gerenciados para raciocínio avançado, Flash-Lite rápido, voz em tempo real, TTS e geração e edição de imagens. Os exemplos Gemini 2.5 citados nesta aula foram descontinuados em 20 de outubro de 2026.
- Gemma oferece pesos abertos, de variantes compactas E2B e E4B a modelos de 27B e 31B para clusters de servidores, e variantes de código, visão, segurança, tradução e saúde.
- Veo 3.1 e Gemini Omni geram, estendem, editam e aumentam a resolução de vídeos. Lyria cria música e Embeddings alimenta a busca vetorial.
- Prompts multimodais eficazes combinam instruções claras, exemplos few-shot, etapas e formato explícito. Temperature baixa ajuda em tarefas que exigem respostas previsíveis.
- Associar cada equipe à família adequada otimiza custo, latência, governança e flexibilidade entre nuvem e dispositivos locais.
