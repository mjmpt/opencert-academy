---
id: cdl-l-3.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: pt-br
title: "Escolhendo a IA do Google Cloud: considerações estratégicas, APIs pré-treinadas, Gemini e AI Hypercomputer"
summary: "Como ponderar velocidade, esforço, diferenciação, habilidades e flexibilidade ao escolher uma abordagem de IA, qual API pré-treinada ou modelo serve a um caso de uso e o que o AI Hypercomputer oferece."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["gemini enterprise agent platform"]
  - url: https://cloud.google.com/vision/docs/features-list
    title: "Cloud Vision API features (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["label", "text"]
  - url: https://cloud.google.com/translate/docs/overview
    title: "Cloud Translation overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["translation"]
  - url: https://cloud.google.com/speech-to-text/docs
    title: "Speech-to-Text documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["Speech-to-Text"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["TPU"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["AI Hypercomputer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Quatro ideias de IA e um time pequeno de ML
Uma transportadora quer transcrever e traduzir ligações, ler etiquetas danificadas, lançar um chatbot de rastreamento e prever fretes com dados próprios. Você precisa definir o que comprar pronto, o que fundamentar com **Gemini** e onde investir em treino customizado.
:::

## Fatores estratégicos, APIs pré-treinadas e AI Hypercomputer

Ao escolher uma abordagem de IA no Google Cloud, pondere cinco critérios de negócio:

- **Velocidade de implementação**: quão rápido o resultado precisa entrar no ar (APIs prontas funcionam em dias; treino customizado leva meses).
- **Esforço de desenvolvimento**: carga para construir, testar, monitorar e retreinar modelos.
- **Potencial de diferenciação de negócio**: se dados próprios criam vantagem real frente aos concorrentes (ler etiquetas é commodity; precificar rotas próprias gera margem).
- **Experiência técnica**: alinhar a solução a analistas SQL, desenvolvedores ou engenheiros ML especializados.
- **Escolha e flexibilidade**: liberdade para alternar entre modelos Google, parceiros e open source.

| Abordagem | Velocidade | Esforço | Diferenciação | Habilidades |
|---|---|---|---|---|
| **API pré-treinada** | Mais rápida | Mais baixo | Baixa (comum) | Desenvolvedores |
| **Gemini + grounding** | Rápida | Baixo a médio | Média | Desenvolvedores + prompts |
| **AutoML / BigQuery ML** | Média | Médio | Alta | Analistas / ML leve |
| **Treino customizado** | Mais lenta | Mais alto | Mais alta | Engenheiros ML |

As **APIs pré-treinadas** entregam valor imediato sem treino próprio: **Vision API** (OCR, rótulos, objetos, logotipos), **Cloud Translation API** (tradução multilíngue), **Speech-to-Text API** (transcrição de áudio) e **Agent Platform API** (acesso programático unificado à plataforma Gemini Enterprise Agent Platform). O **Gemini** é a família multimodal fundacional do Google; usando **grounding**, responde com dados internos atuais sem retreinar pesos.

Quando você precisa treinar ou servir modelos grandes, o **AI Hypercomputer** une três camadas: **hardware otimizado** (GPUs modernas e **TPUs** próprias do Google), **software e orquestração abertos** (PyTorch, JAX, TensorFlow e GKE) e **consumo flexível** (sob demanda, descontos por compromisso, **Spot VMs** e **Dynamic Workload Scheduler** para reservar aceleradores escasos).

Evolua em escada apenas quando avaliações mostrarem necessidade: **prompts**, **grounding (RAG)**, **tuning** e, por último, **treino customizado**. Acompanhe **custo por 1.000 chamadas**, valide pilotos curtos e revise trimestralmente novos modelos no ecossistema.

## Como decidir entre comprar pronto, fundamentar ou treinar

No projeto da transportadora, tentar treinar modelos próprios para todas as quatro demandas atrasaria entregas em vários trimestres e esgotaria o pequeno time de ML. Uma abordagem pragmática usa cinco critérios para separar o que é **commodity** do que realmente gera **vantagem competitiva**:

- **Velocidade de entrega**: tarefas comuns (ler etiquetas ou transcrever áudio) entram em produção em semanas usando **Vision API** ou **Speech-to-Text**. Construir algo equivalente do zero levaria meses sem superar a qualidade do provedor.
- **Esforço de manutenção**: toda vez que um modelo próprio vai para produção, a equipe assume coleta contínua de exemplos, avaliação de deriva, retreinos e infraestrutura de GPU. APIs pré-treinadas transferem essa operação para o Google Cloud.
- **Diferenciação de negócio**: prever preços ideais de frete usando dados históricos exclusivos de rotas, combustível e demanda gera margem direta que nenhum concorrente possui. É exatamente aí que vale investir tempo de engenharia de ML.
- **Perfil do time**: desenvolvedores web integram APIs REST e **Gemini** com facilidade; analistas de dados criam modelos tabulares diretamente em SQL com **BigQuery ML**; engenheiros especialistas assumem o treino customizado quando necessário.
- **Flexibilidade futura**: a **Gemini Enterprise Agent Platform** oferece escolha entre modelos Gemini, modelos de parceiros e alternativas abertas, evitando ficar preso a uma única arquitetura.

## Entendendo o papel das APIs pré-treinadas e do Gemini

Cada API pré-treinada resolve uma modalidade consolidada com uma única chamada segura:

- **Cloud Vision API**: executa OCR em etiquetas danificadas, detecta objetos, lê códigos e identifica logotipos em imagens de entrega.
- **Cloud Translation API**: traduz automaticamente ocorrências, mensagens de motoristas e tickets de suporte entre dezenas de idiomas.
- **Speech-to-Text API**: converte ligações da central de atendimento em texto pesquisável para auditoria, controle de qualidade e resumos automáticos.
- **Gemini com grounding (RAG)**: quando o chatbot de rastreamento precisa responder perguntas usando tabelas vivas de pedidos e manuais internos atualizados, o **grounding** injeta os trechos relevantes no momento da consulta. Assim, o modelo responde com precisão atualizada sem exigir retreino caro dos pesos.

## Por dentro do AI Hypercomputer para cargas exigentes

Quando um diferencial estratégico (como otimização dinâmica de rotas ou treinamento de modelos multimodais proprietários) exige grande escala computacional, o **AI Hypercomputer** integra três pilares que trabalham juntos:

1. **Hardware otimizado para IA**: combina GPUs de última geração e **Cloud TPUs** projetadas pelo Google para acelerar multiplicações matriciais em larga escala, interligadas por redes de baixíssima latência.
2. **Software e orquestração abertos**: suporta frameworks amplamente adotados como PyTorch, JAX e TensorFlow rodando sobre **GKE** e ferramentas gerenciadas, preservando a portabilidade do código científico.
3. **Modelos flexíveis de consumo**: permite equilibrar custo e disponibilidade escolhendo capacidade sob demanda para testes rápidos, descontos por compromisso para cargas estáveis, **Spot VMs** interrumpíveis para jobs tolerantes a reinício e **Dynamic Workload Scheduler** para reservar aceleradores escassos em janelas previsíveis.

## A escada evolutiva de custo e complexidade

Antes de aprovar orçamento para treino customizado, exija evidência de um piloto curto em cada degrau anterior:

- **Degrau 1 (Prompts)**: teste instruções claras e exemplos bem estruturados diretamente no **Gemini**.
- **Degrau 2 (Grounding / RAG)**: conecte documentos e bancos atualizados para reduzir alucinações e trazer conhecimento interno.
- **Degrau 3 (Tuning)**: ajuste o comportamento e o tom do modelo com um conjunto curado de exemplos aprovados apenas se prompts e grounding não bastarem.
- **Degrau 4 (Treino customizado)**: reserve GPUs/TPUs e engenheiros dedicados apenas para problemas proprietários onde a precisão extra paga claramente o investimento contínuo.

Revisar o custo por 1.000 chamadas e a acurácia real a cada trimestre mantém o portfólio de IA ágil, sustentável e diretamente ligado ao retorno financeiro da transportadora.

```oca-lab
{
  "id": "cdl-3-2-ai-choice-branch",
  "type": "branch",
  "title": "Árvore de decisão: escolha a oferta de IA do Google Cloud",
  "prompt": "Associe um problema real à abordagem mais rápida e econômica que entrega a diferenciação necessária.",
  "trademark": "Exercício ilustrativo de seleção de IA para Google Cloud Digital Leader. Google Cloud, Gemini, Vision API, Cloud Translation API, Speech-to-Text, BigQuery ML e AI Hypercomputer são marcas comerciais de Google LLC. OpenCert Academy não é afiliada ao Google.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "É uma tarefa comum não diferenciadora (OCR, tradução, transcrição)?",
      "choices": [
        {
          "label": "Sim: visão, tradução ou transcrição padrão",
          "outcome": "API pré-treinada (Vision, Translation ou Speech-to-Text)",
          "verdict": "best",
          "explain": "Compre pronto. APIs pré-treinadas entregam em dias sem treino ML."
        },
        {
          "label": "Não: exige conhecimento próprio ou predição exclusiva",
          "next": "a2"
        },
        {
          "label": "Treinar um modelo de OCR próprio para etiquetas impressas comuns antes de testar a Vision API",
          "outcome": "Treinamento adicional antes de verificar o requisito",
          "verdict": "avoid",
          "explain": "Teste primeiro a Vision API com etiquetas representativas. Rotular os dados e manter um modelo próprio aumenta o trabalho. Avalie o treinamento personalizado se o teste ficar abaixo da precisão exigida."
        }
      ]
    },
    "a2": {
      "prompt": "O que a aplicação precisa gerar?",
      "choices": [
        {
          "label": "Respostas de chat ou resumos baseados em docs/BD ao vivo",
          "outcome": "Gemini via Agent Platform com grounding",
          "verdict": "best",
          "explain": "Grounding conecta o Gemini a dados atuais com menos esforço que treinar um modelo novo."
        },
        {
          "label": "Predições numéricas em tabelas estruturadas do warehouse",
          "outcome": "BigQuery ML ou AutoML",
          "verdict": "best",
          "explain": "Comece com BigQuery ML (SQL) ou AutoML antes do treino customizado."
        },
        {
          "label": "Modelo proprietário especializado com GPUs/TPUs",
          "outcome": "Treino customizado no Agent Platform + AI Hypercomputer",
          "verdict": "best",
          "explain": "Reserve treino customizado para diferenciais estratégicos."
        }
      ]
    }
  }
}
```

```text
Proposal                   Differentiates?  Recommended Google Cloud path                 Timeline
-------------------------  ---------------  --------------------------------------------  ---------
Driver call transcripts    No               Speech-to-Text + Cloud Translation API        2 weeks
Damaged parcel labels      No               Vision API (OCR text detection)               2 weeks
Shipment update chatbot    Moderately       Gemini on Agent Platform + live DB grounding  1 month
Custom route pricing ML    Yes (core edge)  Custom model on Agent Platform + Spot GPUs    1 quarter
```

:::predict Um time sem engenheiros ML quer treinar OCR do zero para ler etiquetas. O que recomendar?
Use a **Cloud Vision API pré-treinada**, economizando meses em uma tarefa já resolvida.
:::

:::warning Comece com prompts e grounding antes de ajustar pesos
Evolua para tuning ou treino customizado apenas quando avaliações provarem que opções mais simples não bastam.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-3.2
Associe **Vision, Translation, Speech-to-Text, Gemini/Agent Platform, BigQuery ML** e os três pilares do **AI Hypercomputer**.
:::
