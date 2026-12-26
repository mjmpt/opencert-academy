---
id: gail-l-1.1b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.1
lang: pt-br
title: Ciclo de vida de ML e escolha de um modelo de base
summary: Como o Google Cloud organiza o ciclo de vida de machine learning no Gemini Enterprise Agent Platform e como líderes selecionam modelos
  por modalidade, contexto, segurança, disponibilidade, custo e objetivo de negócios.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-13
  expect:
  - Build, scale, govern, and optimize
  - Agent Engine
  - Observability overview
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models
  title: Overview of models on Agent Platform
  checked: 2026-12-13
  expect:
  - Google first-party models
  - open-weights models
  - Model as a Service
  - Standard Pay-as-you-go
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
  title: Google models
  checked: 2026-12-13
  expect:
  - 1 million token context
  - most cost-efficient model
  - complex reasoning and coding
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
  title: Overview of Model Garden
  checked: 2026-12-13
  expect:
  - consistent deployment pattern
  - Active vulnerability scanning
  - Model Garden organization
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - generally available (GA) models
  - shorter availability periods
  - 45 days to migrate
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
Uma empresa global de logística realiza uma revisão de arquitetura e orçamento no meio do ano. Quatro unidades de negócios propuseram projetos separados de IA generativa: um fluxo para extrair dados de milhares de PDFs de faturas por hora, um assistente jurídico para revisar contratos de fornecedores com centenas de páginas, um chatbot para rastrear pedidos de clientes e uma equipe de pesquisa que testa modelos com pesos abertos. Cada unidade escolheu um modelo sem verificar cronogramas de descontinuação, varredura de segurança, opções de serviço ou custo por token. A vice-presidente de engenharia pede uma estrutura única que relacione cada projeto ao ciclo de vida de machine learning e defina critérios claros para escolher o modelo de base certo no Google Cloud.
:::

## O que você precisa saber

### Etapas do ciclo de vida de ML no Gemini Enterprise Agent Platform

A IA confiável em produção segue cinco etapas de machine learning: ingestão e preparação de dados, treinamento, implantação e gerenciamento de modelos. No Gemini Enterprise Agent Platform, as etapas se distribuem por quatro pilares: criar, escalar, governar e otimizar.

- **Ingestão e preparação de dados.** As equipes conectam registros e preparam contexto com RAG Engine, que liga dados privados a LLMs, e Vector Search, que armazena e recupera embeddings. Também preparam dados para ajuste em notebooks como Colab Enterprise.
- **Treinamento e personalização de modelos.** No Model Garden, as equipes encontram modelos de base, modelos ajustáveis e soluções específicas. Também executam supervised tuning, preference tuning, reinforcement learning fine-tuning e ajuste de embeddings do Gemini.
- **Implantação de modelos.** Conforme o modelo, as equipes usam APIs gerenciadas sem administrar infraestrutura por meio de Model as a Service (MaaS), implantam modelos abertos do Model Garden em endpoints com um padrão de implantação consistente ou implantam fluxos completos de agentes no Agent Engine.
- **Gerenciamento de modelos.** Em produção, as equipes avaliam respostas pelo serviço Gen AI evaluation, com rubricas adaptativas e avaliações offline ou simuladas; monitoram integridade, latência e rastros no Cloud Observability; aplicam políticas pelo Agent Gateway e IAM; e acompanham descontinuações para atualizar antes do vencimento dos endpoints.

### Descoberta, acesso e segurança dos modelos no Model Garden

Model Garden é a biblioteca central de IA e ML do Gemini Enterprise Agent Platform para descobrir, personalizar e implantar modelos do Google, parceiros e comunidades abertas. O catálogo organiza modelos em três categorias: modelos de base, personalizáveis pelo Agent Studio, pela API do Agent Platform ou por SDK; modelos ajustáveis por notebooks ou pipelines; e soluções específicas, prontas para uso.

O Model Garden reúne três famílias de modelos: modelos próprios do Google, como Gemini, Gemma, Veo e Lyria; modelos de parceiros de fornecedores de IA, como Anthropic Claude, Grok e Mistral AI; e modelos com pesos abertos, como DeepSeek, Llama e Qwen. As equipes filtram o catálogo por tarefa, coleção, provedor ou recurso antes de escolher APIs MaaS ou um endpoint personalizado.

Na governança corporativa, o Model Garden verifica vulnerabilidades e compara contêineres de serviço e ajuste fornecidos pelo Google. Modelos de parceiros em destaque passam por verificações de autenticidade dos checkpoints. Modelos do HuggingFace Hub são verificados quanto a malware, arquivos pickle, camadas Keras Lambda e segredos. Modelos inseguros são bloqueados, e os suspeitos são sinalizados para análise manual. Administradores também podem definir uma política organizacional do Model Garden no nível da organização, pasta ou projeto, limitando as implantações aos modelos aprovados.

### Critérios para escolher um modelo de base

A escolha do modelo equilibra critérios dos guias do Agent Platform:

- **Modalidade e recursos.** Combine entradas e saídas com a tarefa. Modelos Gemini trabalham com texto, imagens, vídeo, áudio e código, além de recursos especializados como modelos de raciocínio, Computer Use para interação com interfaces e detecção de caixas delimitadoras. Modelos de imagem como Gemini Nano Banana 2.1 e Gemini 3 Pro Image criam e editam recursos visuais; Veo 3.1 e Gemini Omni 1.2 Flash geram vídeo; e modelos Lyria geram música e trechos de áudio.
- **Janela de contexto.** Documentos longos exigem janelas de contexto grandes. Gemini 4 Argon oferece geração de saída longa de até 1 milhão de tokens, que não é um limite de contexto de entrada. Google documenta contexto de entrada de 1 milhão de tokens para Gemini 4 Hydrogen e Gemini 3.1 Pro Preview. Gemini 2.5 Pro foi descontinuado em 20 de outubro de 2026. Confirme os limites atuais antes de dimensionar uma carga de trabalho. Modelos abertos menores, como Gemma 3, oferecem contexto de 128 mil tokens.
- **Segurança e governança.** Confirme se o modelo pode ser controlado por uma política organizacional do Model Garden, submetido à varredura de segurança e encaminhado pelo Agent Gateway, IAM e filtros de segurança integrados.
- **Disponibilidade e confiabilidade.** Cargas de produção precisam de ciclos de vida estáveis. Modelos Gemini geralmente disponíveis (GA) na faixa padrão continuam disponíveis por pelo menos 12 meses após o lançamento inicial. Modelos com períodos de disponibilidade menores oferecem pelo menos 45 dias para migração depois do anúncio da data de descontinuação. Modelos Preview não têm garantias de descontinuação de GA e não devem sustentar SLAs de produção sem plano de migração.
- **Custo e desempenho.** Tarefas de alto volume e baixa latência se beneficiam de modelos menores, como Gemini 3.1 Flash-Lite, o modelo mais econômico do Google para tráfego de LLM de baixa latência. Gemini 2.5 Flash-Lite é um exemplo histórico. Gemini 3.5 Flash oferece codificação próxima ao Pro e execução paralela de agentes pelo preço Flash. Trabalho complexo em finanças, direito ou ciência pode justificar Gemini 4 Argon ou Gemini 4 Carbon. As opções de consumo incluem Standard Pay-as-you-go, Priority Pay-as-you-go e Flex Pay-as-you-go. Modelos abertos no Model Garden também geram cobranças de computação para ajuste, previsões em endpoints e Colab Enterprise.
- **Personalização.** Quando o design de prompts não basta, verifique se o modelo candidato aceita supervised fine-tuning, preference tuning ou reinforcement learning fine-tuning, ou se disponibiliza pesos abertos para ajuste em notebooks personalizados.

### Casos de uso de negócios: criar, resumir, descobrir e automatizar

As decisões sobre modelos de base seguem quatro padrões de valor do guia:

- **Criar.** Gerar texto de marketing, código de software, imagens de produtos, como Gemini Nano Banana 2.1 e Gemini 3 Pro Image, vídeos promocionais, como Veo 3.1 e Gemini Omni 1.2 Flash, e faixas de áudio, como Lyria 3.
- **Resumir.** Condensar documentos financeiros extensos, contratos jurídicos ou transcrições de atendimento usando modelos Gemini com contexto longo, sem dividir os documentos manualmente.
- **Descobrir.** Conectar modelos a documentos corporativos por meio de RAG Engine e Vector Search para que funcionários e clientes encontrem respostas fundamentadas em catálogos internos.
- **Automatizar.** Usar modelos orientados a raciocínio, recursos de Computer Use e implantação gerenciada no Agent Engine para executar fluxos de agentes com várias etapas em sistemas de negócios.

| Faixa ou opção de modelo | Exemplos de modelos | Pontos fortes típicos | Principal concessão |
|---|---|---|---|
| Raciocínio avançado e Pro | Gemini 4 Argon, Gemini 4 Carbon | Raciocínio profundo em várias etapas e programação; Argon permite até 1 milhão de tokens de saída, enquanto Gemini 4 Hydrogen tem contexto de entrada de 1 milhão de tokens | Custo e latência por token maiores que nas faixas Flash-Lite |
| Modelo de uso geral Flash | Gemini 3.8 Flash, Gemini 3.5 Flash | Programação com horizonte longo, agentes autônomos, controle do orçamento de raciocínio | Menos especializado em pesquisa avançada e profunda que Argon |
| Flash-Lite de alto volume | Gemini 3.1 Flash-Lite, Gemini 3.5 Flash-Lite | Menor custo e latência para tráfego de alto volume | Menos capacidade para raciocínio profundo em tarefas complexas |
| Modelos de parceiros e abertos | Claude, Grok, Mistral AI, Gemma, Llama, DeepSeek, Qwen | Diversidade de fornecedores, personalização de pesos abertos e serviço portátil | Modelos abertos exigem custo de computação no endpoint e análise de segurança |

## Como funciona na prática

Na revisão do orçamento, a empresa usa uma planilha para associar cada projeto à faixa de modelo, forma de acesso e plano de ciclo de vida adequados.

```text
Planilha de seleção de modelos de logística (Gemini Enterprise Agent Platform)

1. Extração de faturas em alto volume (10.000 PDFs/hora, saída JSON estrita)
   Critérios  : entrada PDF multimodal, menor custo por solicitação, estabilidade GA
   Escolha     : Gemini 3.1 Flash-Lite via MaaS (Standard ou Flex Pay-as-you-go)
   Ciclo de vida : trilha GA de 12 meses (lançado em 7 de maio de 2026; aposentado em 7 de maio de 2027 ou depois)

2. Análise de contratos jurídicos de fornecedores (PDFs de 300 páginas, raciocínio complexo sobre cláusulas)
   Critérios  : janela de contexto de entrada de 1M tokens, raciocínio profundo em várias etapas, qualidade das citações
   Escolha     : Gemini 4 Hydrogen via MaaS + RAG Engine
   Ciclo de vida : acompanhe o cronograma de aposentadoria; confirme o caminho de migração antes das datas de 2026/2027

3. Chatbot de rastreamento de remessas para clientes (respostas de voz e texto com baixa latência)
   Critérios  : resposta rápida, uso de ferramentas, avaliação online e observabilidade
   Escolha     : Gemini 3.8 Flash implantado com Agent Engine + serviço de avaliação Gen AI
   Ciclo de vida : acompanhe métricas online e traces em Cloud Observability

4. Piloto de pesquisa com pesos abertos (experimento em domínio personalizado)
   Critérios  : controle no nível dos pesos, limite estrito de governança
   Escolha     : modelo aberto do Model Garden com allowlist de política organizacional
   Governança : verifique o estado da varredura de container/checkpoint; reserve orçamento de computação de VM para o endpoint
```

O exemplo de migração do modelo de voz nativo é histórico. Consulte a tabela atual do ciclo de vida para escolher o substituto e confirme o status GA antes da implantação.

Ao direcionar extração de alto volume para Flash-Lite e reservar modelos avançados para contratos complexos, a empresa controla os gastos. Cada aplicação de produção também usa uma versão GA com suporte e segurança aprovada.

:::predict Um modelo pequeno custa metade por solicitação, mas encaminha o dobro de registros de remessa para revisão manual. Que comparação deve fazer parte da decisão orçamentária?
Calcule o custo do fluxo completo usando a mesma amostra de remessas. Inclua tempo de revisão, correções e prazos não cumpridos, depois compare o custo por registro processado corretamente no nível de serviço exigido.
:::

```oca-lab
{
  "id": "gail-1.1b-review",
  "type": "branch",
  "title": "Escolher um piloto de remessas",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Os dois modelos passam no teste em inglês. Metade do volume planejado é em espanhol. Como a equipe deve decidir?",
      "choices": [
        {
          "label": "Teste os dois em remessas representativas em espanhol.",
          "verdict": "best",
          "outcome": "A estimativa de revisão abrange os dois idiomas.",
          "explain": "A amostra em inglês não demonstra a precisão em espanhol.",
          "next": "second"
        },
        {
          "label": "Dobre o tamanho da amostra em inglês.",
          "verdict": "avoid",
          "outcome": "O trabalho em espanhol continua sem medição.",
          "explain": "Mais exemplos de um grupo não eliminam a lacuna de cobertura."
        }
      ]
    },
    "second": {
      "prompt": "Um modelo não atinge a precisão exigida em formulários manuscritos. Esses formulários podem ser encaminhados separadamente. O que pode entrar em produção?",
      "choices": [
        {
          "label": "Aprove todos os formulários com base na média geral.",
          "verdict": "avoid",
          "outcome": "Os formulários manuscritos ainda ficam abaixo da meta.",
          "explain": "Uma amostra grande de formulários impressos pode ocultar o desempenho ruim em escrita manual."
        },
        {
          "label": "Faça um piloto com formatos validados e encaminhe formulários manuscritos para revisão.",
          "verdict": "best",
          "outcome": "O piloto tem um limite definido.",
          "explain": "O encaminhamento separado mantém a falha conhecida fora do processamento automático."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Usar um modelo avançado em todas as cargas de trabalho.** Direcionar tarefas simples de classificação ou extração em alto volume a modelos de raciocínio de primeira linha aumenta custos e latência sem necessidade.
- **Implantar modelos Preview em produção sem alternativa.** Modelos Preview não têm garantias de descontinuação de GA. Aplicações de produção precisam de modelos GA com pelo menos 12 meses de disponibilidade ou de um plano de migração testado.
- **Ignorar as datas de descontinuação de modelos GA antigos.** Gemini 2.5 Pro, Gemini 2.5 Flash e Gemini 2.5 Flash-Lite foram descontinuados em 20 de outubro de 2026. Trate-os como exemplos históricos e consulte a tabela do ciclo de vida antes de escolher um substituto.
- **Achar que executar modelos abertos no Cloud é gratuito.** Modelos com pesos abertos não têm margem de preço de uma API proprietária, mas há custos de computação para treinamento personalizado, VMs de serviço de endpoint e Colab Enterprise.
- **Ignorar as políticas organizacionais do Model Garden.** Sem listas de permissões organizacionais, equipes podem implantar checkpoints de terceiros que violem padrões de segurança.
:::

:::exam-lens Foco no exame
- Conheça as cinco etapas do ciclo de vida de ML: ingestão de dados, preparação de dados, treinamento, implantação e gerenciamento de modelos. Saiba como o Agent Platform organiza o trabalho em criar, escalar, governar e otimizar.
- Entenda o papel do Model Garden como catálogo unificado de modelos próprios do Google, de parceiros e com pesos abertos, além das varreduras de segurança de contêineres e checkpoints e das políticas organizacionais.
- Relacione requisitos de negócio aos critérios de seleção: modalidade, janela de contexto, como 1 milhão de tokens, segurança, disponibilidade GA versus prazo menor versus Preview, faixas de custo e desempenho e personalização.
- Diferencie APIs gerenciadas MaaS, sem gerenciamento de infraestrutura, de endpoints implantados pelo cliente no Model Garden.
- Relacione os objetivos de negócios aos quatro padrões de valor de IA generativa: criar, resumir, descobrir e automatizar.
:::

## Resumo

- Gemini Enterprise Agent Platform reúne descoberta, ajuste, implantação, governança, avaliação e observabilidade de modelos ao longo do ciclo de vida de ML.
- Model Garden oferece modelos do Google, de parceiros e com pesos abertos, com padrões de implantação consistentes, varredura de vulnerabilidades e controles de política organizacional.
- Equilibre modalidade, contexto, segurança, disponibilidade, custo e necessidade de ajuste ao escolher um modelo.
- Modelos GA oferecem disponibilidade mínima de 12 meses ou períodos menores com pelo menos 45 dias de aviso para migração antes da descontinuação.
- Associar cargas de trabalho a criar, resumir, descobrir e automatizar evita pagar por raciocínio avançado em tarefas simples de alto volume.
