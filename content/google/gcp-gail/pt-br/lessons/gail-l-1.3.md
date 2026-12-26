---
id: gail-l-1.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.3
lang: pt-br
title: 'Camadas da IA generativa: das Cloud TPUs ao Gemini Enterprise'
summary: Como o Google Cloud separa infraestrutura de IA, modelos de base, Gemini Enterprise Agent Platform, agentes autônomos e aplicações de
  negócios, e o que cada camada significa para decisões corporativas.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/tpu/docs/intro-to-tpu
  title: Introduction to Cloud TPU
  checked: 2026-12-06
  expect:
  - application-specific integrated circuits
  - on-chip high-bandwidth memory
  - 128x128 systolic array
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - enterprise-grade agents
  - Agent Development Kit
  - Agent Gateway
  - Agent Platform Memory Bank
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents
  title: Agents overview
  checked: 2026-12-06
  expect:
  - low-code development environment
  - Agent Runtime
  - Agent Registry
  - Cloud Observability
- url: https://docs.cloud.google.com/gemini/enterprise/docs
  title: What is Gemini Enterprise?
  checked: 2026-12-06
  expect:
  - intranet search, AI assistant
  - permissions-aware access
  - Agent Gallery
  - Gemini Notebook for business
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
Um conglomerado industrial finaliza seu plano anual de investimentos em IA, mas quatro departamentos defendem prioridades diferentes. A equipe de pesquisa de machine learning quer clusters de aceleradores para treinar um grande modelo de recomendação. Engenharia de produtos quer fluxos personalizados de várias etapas que chamem APIs internas de ERP. Segurança exige uma trilha de auditoria e um plano de controle de acesso antes que qualquer bot toque nos registros da empresa. Recursos humanos só quer que funcionários pesquisem políticas no SharePoint, Jira e Confluence no próximo mês, sem escrever código. A liderança precisa de um mapa de arquitetura que separe infraestrutura, modelos, plataformas, agentes e aplicações, para que cada equipe compre ou desenvolva na camada certa.
:::

## O que você precisa saber

### Camada 1: infraestrutura, com CPUs, GPUs e Cloud TPUs

Na base da pilha de IA generativa está a computação. No Google Cloud, organizações escolhem hardware de acordo com o tipo de cálculo, usando CPUs, GPUs e Cloud TPUs pelo Compute Engine, Google Kubernetes Engine (GKE) e Gemini Enterprise Agent Platform:

- **CPUs.** Adequadas a protótipos rápidos que exigem flexibilidade, modelos simples ou pequenos e lotes pequenos, operações personalizadas de C++ para TensorFlow e tarefas limitadas por E/S do host ou largura de banda da rede.
- **GPUs.** Indicadas a modelos médios ou grandes com lotes efetivos maiores, operações personalizadas de PyTorch ou JAX que também executam em CPUs, ou operações do TensorFlow indisponíveis em Cloud TPU.
- **Cloud TPUs.** Tensor Processing Units são circuitos integrados de aplicação específica (ASICs) desenvolvidos pelo Google para grandes operações matriciais. Incluem memória de alta largura de banda (HBM) no chip, escalam entre slices conectadas com poucas alterações no código e compilam grafos pelo compilador XLA em uma unidade matricial systolic array 128x128 (MXU). São eficazes em modelos dominados por operações matriciais sem operações personalizadas de PyTorch ou JAX no ciclo principal de treinamento, execuções de semanas ou meses, lotes grandes e embeddings enormes para classificação e recomendação.

Para líderes, a conclusão é simples: a maioria das equipes não precisa provisionar slices TPU diretamente, a menos que treine ou atenda modelos personalizados enormes. As camadas gerenciadas usam essa infraestrutura automaticamente.

### Camadas 2 e 3: modelos e Gemini Enterprise Agent Platform

Acima do hardware está a **camada de modelos**, que fornece recursos de base por meio dos modelos Google Gemini, Veo e Lyria, de modelos de parceiros selecionados, como Claude, Grok e Mistral, e de modelos com pesos abertos, como Llama, DeepSeek, Mistral e Qwen. Escolher nessa camada permite equilibrar profundidade de raciocínio, modalidade, latência e custo, sem projetar redes neurais do início.

A **camada de plataforma** é o Gemini Enterprise Agent Platform, que transforma modelos em software de produção. Organiza o ciclo de vida em quatro pilares:

- **Build.** Criação e grounding de sistemas com Model Garden, com mais de 200 modelos de base, RAG Engine, Vector Search, Agent Studio, Agent Garden e Agent Development Kit (ADK).
- **Scale.** Implantação em ambientes serverless gerenciados, como Agent Engine e Agent Runtime, com Agent Platform Sessions e Agent Platform Memory Bank para continuidade entre sessões.
- **Govern.** Segurança e compliance em cada interação com Agent Gateway, IAM, governança semântica e segurança de conteúdo.
- **Optimize.** Medição e depuração da qualidade em produção com avaliações offline e simuladas, monitoramento online, otimização de prompts, rastros e visualizações de topologia.

Investir na plataforma elimina tarefas de infraestrutura indiferenciadas, mantendo o controle dos dados corporativos, dos modelos e das regras de governança.

### Camada 4: agentes e governança corporativa

Um **agente** combina um modelo de raciocínio, ferramentas, memória e instruções para executar tarefas corporativas de várias etapas em sistemas externos, como resolver chamados, pesquisar clientes potenciais ou automatizar despesas. No Gemini Enterprise Agent Platform, organizações escolhem entre três formas de desenvolvimento, conforme a experiência técnica:

- **Agent Studio (low-code).** Ambiente visual para encontrar modelos, testar prompts e criar agentes de negócios sem escrever código.
- **Managed Agents API (código gerenciado).** API orientada por configuração e REST, com a Interactions API em tempo de execução, para agentes autônomos em sandbox gerenciado com skills e artefatos montados.
- **Agent Development Kit (ADK) (código personalizado).** Estrutura modular e independente de modelo para desenvolver orquestrações complexas de vários agentes. Equipes também podem começar com exemplos do Agent Garden ou agentes especializados do Google, como CodeMender para correções de segurança de código e Gemini Deep Research Agent.

A camada de agentes também traz governança corporativa para ambientes com vários agentes. Agentes implantados são registrados no Agent Registry, recebem uma Agent Identity exclusiva em formato SPIFFE e gerenciada no IAM, e encaminham o tráfego pelo Agent Gateway para inspeção do Model Armor. Agent Identity Auth Manager gerencia acesso delegado de ferramentas por OAuth 2.0. App Design Center fornece modelos de infraestrutura seguros e reutilizáveis. Cloud Observability, com Cloud Trace, Cloud Logging, Cloud Monitoring e Topology, e o serviço Gen AI evaluation acompanham latência, custo de tokens e rastros de raciocínio.

### Camada 5: aplicações, com Gemini Enterprise

No topo está a **camada de aplicações**, feita para profissionais que precisam de produtividade imediata, sem APIs ou SDKs. Gemini Enterprise oferece pesquisa na intranet, assistente de IA e plataforma de agentes, conectando dados organizacionais por conectores prontos para Confluence, Jira, Microsoft SharePoint e ServiceNow.

Gemini Enterprise oferece uma interface única de pesquisa multimodal, com SSO e acesso que respeita permissões, agentes prontos na Agent Gallery e assistentes RAG personalizáveis. Funcionários também usam Gemini Notebook for business para organizar notas, resumir fontes e preparar entregáveis. As edições são Business, Standard, Plus, Pay-as-you-go e Frontline. A administração ocorre em três locais: Agent Platform para políticas, gateway e observabilidade; Gemini Enterprise Admin para licenças, conectores e permissões; e Google Workspace Admin Console para políticas de domínio e auditoria do Workspace.

| Camada | Ofertas principais do Google Cloud | Usuário ou equipe | Decisão de negócio |
|---|---|---|---|
| Infraestrutura | Cloud TPUs, GPUs, CPUs, Compute Engine e GKE | Equipes de plataforma de ML e sistemas | Otimizar custo de computação, tamanho de lote e velocidade de treinamento |
| Modelos | Gemini, Veo, Lyria, Claude, Mistral, Llama e Qwen | Desenvolvedores de IA e cientistas de dados | Equilibrar modalidade, profundidade de raciocínio e preço por token |
| Plataformas | Gemini Enterprise Agent Platform, RAG Engine, Vector Search, Model Garden | Engenharia de aplicações e MLOps | Criar, escalar, governar e otimizar sistemas de IA personalizados |
| Agentes | Agent Studio, ADK, Managed Agents API, Agent Runtime, Agent Gateway | Desenvolvedores e criadores low-code | Automatizar tarefas com identidade, ferramentas e proteções |
| Aplicações | Gemini Enterprise, Agent Gallery, Gemini Notebook for business | Profissionais e administradores de negócios | Adotar rapidamente pesquisa, chat e agentes prontos |

## Como funciona na prática

O conglomerado industrial associa cada pedido à camada mais alta que atende à necessidade, evitando trabalho de infraestrutura personalizada desnecessário.

```text
Mapa de alocação da stack de manufatura

Solicitação 1: busca de políticas de RH em SharePoint, Jira, Confluence (prazo: 1 mês)
  Camada : Aplicações (Gemini Enterprise)
  Ação   : Habilite conectores pré-criados, SSO, busca com reconhecimento de permissões e Agent Gallery.
  Motivo : Não exige código personalizado; governança aplicada pelo Gemini Enterprise Admin.

Solicitação 2: fluxo de exceção de pedido no ERP que chama APIs internas
  Camada : Agents + Plataformas (Gemini Enterprise Agent Platform)
  Ação   : Desenvolva com ADK (ou faça protótipo no Agent Studio), implante no Agent Runtime.
  Motivo : Atribui SPIFFE Agent Identity e encaminha por Agent Gateway + Model Armor.

Solicitação 3: serviço de resumo de documentos com modelos de base gerenciados
  Camada : Modelos + Plataformas (MaaS + RAG Engine)
  Ação   : Chame APIs Gemini com traces de Cloud Observability e avaliação Gen AI.
  Motivo : Não exige gerenciamento de VM nem de cluster de aceleradores.

Solicitação 4: treinamento de várias semanas de embeddings massivos para ranking
  Camada : Infraestrutura (Cloud TPU via GKE ou Agent Platform)
  Ação   : Use fatias de Cloud TPU com formas de tensor estáticas (múltiplos de 128/8).
  Motivo : A carga dominada por matrizes e com lotes grandes corresponde ao projeto de HBM e MXU da TPU.
```

Ao colocar RH na camada de aplicações e reservar Cloud TPUs para o modelo de classificação em larga escala, a empresa entrega resultados rápidos e concentra o tempo de engenharia onde o ajuste de hardware faz diferença.

:::predict A fábrica já tem capacidade computacional e um modelo testado. A equipe ainda copia os resultados do console do modelo para um sistema de ordens de serviço. Que parte do plano de investimento trata do atraso?
Financie a conexão com o aplicativo e seu fluxo de aprovação. Cronometre uma ordem de serviço completa antes e depois do piloto. Inferência mais rápida, por si só, mantém a transferência manual.
:::

```oca-lab
{
  "id": "gail-1.3-review",
  "type": "branch",
  "title": "Localizar o atraso na fábrica",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A inferência leva dois segundos. Um supervisor gasta quatro minutos redigitando cada resultado. Qual teste trata do atraso?",
      "choices": [
        {
          "label": "Preencher uma ordem de serviço preliminar para revisão.",
          "verdict": "best",
          "outcome": "O supervisor pode conferir um registro preparado.",
          "explain": "O rascunho trata do tempo de transferência medido.",
          "next": "second"
        },
        {
          "label": "Comprar aceleradores mais rápidos.",
          "verdict": "avoid",
          "outcome": "A redigitação continua levando quatro minutos.",
          "explain": "A computação responde por apenas alguns segundos do processo."
        }
      ]
    },
    "second": {
      "prompt": "O rascunho economiza tempo, mas às vezes indica a máquina errada. O que deve impedir o envio?",
      "choices": [
        {
          "label": "Exigir correspondência com o registro de ativo selecionado.",
          "verdict": "best",
          "outcome": "Uma divergência interrompe o rascunho para correção.",
          "explain": "O identificador do ativo determina para onde o trabalho é encaminhado."
        },
        {
          "label": "Aceitar uma descrição convincente da máquina.",
          "verdict": "avoid",
          "outcome": "Um rascunho plausível pode chegar à equipe errada.",
          "explain": "Fluência não confirma a identidade do equipamento."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Começar pela infraestrutura quando uma aplicação pronta basta.** Criar clusters de GPU ou TPU para pesquisa interna desperdiça meses se Gemini Enterprise já oferece conectores SaaS e acesso que respeita permissões.
- **Executar loops Python personalizados ou formas dinâmicas em Cloud TPU.** O XLA compila grafos para o primeiro lote e preenche dimensões desalinhadas a 128. Formas dinâmicas ou desvios de fluxo reduzem a eficiência da TPU.
- **Implantar agentes com contas de serviço compartilhadas.** Credenciais genéricas ocultam quem acessou os dados. Atribua identidade exclusiva a cada agente no IAM e encaminhe chamadas pelo Agent Gateway.
- **Tratar a seleção do modelo como a plataforma inteira.** APIs de modelos não oferecem RAG corporativo, memória de sessão, rastros de observabilidade e aplicação de políticas sem serviços do Agent Platform.
- **Ignorar a separação dos consoles administrativos.** Segurança de plataforma gerencia Agent Gateway e IAM no Agent Platform. Permissões do Workspace e conectores ficam no Gemini Enterprise Admin e no Google Workspace Admin Console.
:::

:::exam-lens Foco no exame
- Conheça as cinco camadas: infraestrutura, modelos, plataformas, agentes e aplicações, e o valor de negócio de comprar ou construir em cada uma.
- Compare CPUs, GPUs e Cloud TPUs, incluindo ASICs, HBM, XLA, MXU 128x128 e treinamento matricial com lotes grandes. Saiba quais cargas combinam com cada opção.
- Reconheça os quatro pilares do Gemini Enterprise Agent Platform e os três caminhos para criar agentes: Agent Studio, Managed Agents API e ADK.
- Entenda como Agent Registry, Agent Identity, Agent Gateway, Model Armor e Cloud Observability governam agentes corporativos.
- Saiba que Gemini Enterprise é a camada de aplicação para usuários, com pesquisa na intranet, conectores SaaS, acesso por permissões, Agent Gallery e Gemini Notebook for business.
:::

## Resumo

- O cenário de IA generativa tem cinco camadas: infraestrutura, modelos, plataformas, agentes e aplicações. Organizações podem adotar recursos no nível de abstração adequado.
- Cloud TPUs aceleram treinamento matricial em grande escala e embeddings enormes com ASICs, HBM e XLA. GPUs e CPUs atendem operações personalizadas e protótipos menores.
- Gemini Enterprise Agent Platform conecta modelos próprios, de parceiros e abertos a dados corporativos e governança por quatro pilares: Build, Scale, Govern e Optimize.
- Agentes podem ser criados com Agent Studio, Managed Agents API ou ADK e protegidos por Agent Identity, Agent Registry e Agent Gateway.
- Gemini Enterprise oferece pesquisa com permissões em ferramentas SaaS, agentes da Agent Gallery e Gemini Notebook for business.
