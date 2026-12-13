---
id: gail-l-1.3
exam: gcp-gail
lang: pt-br
title: "Camadas da IA generativa: das Cloud TPUs ao Gemini Enterprise"
summary: "Como o Google Cloud separa infraestrutura de IA, modelos de base, Gemini Enterprise Agent Platform, agentes autônomos e aplicações de negócios, e o que cada camada significa para decisões corporativas."
---

## Cenário

Um conglomerado industrial finaliza seu plano anual de investimentos em IA, mas quatro departamentos defendem prioridades diferentes. A equipe de pesquisa de machine learning quer clusters de aceleradores para treinar um grande modelo de recomendação. Engenharia de produtos quer fluxos personalizados de várias etapas que chamem APIs internas de ERP. Segurança exige uma trilha de auditoria e um plano de controle de acesso antes que qualquer bot toque nos registros da empresa. Recursos humanos só quer que funcionários pesquisem políticas no SharePoint, Jira e Confluence no próximo mês, sem escrever código. A liderança precisa de um mapa de arquitetura que separe infraestrutura, modelos, plataformas, agentes e aplicações, para que cada equipe compre ou desenvolva na camada certa.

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
Manufacturing Stack Allocation Map

Request 1: HR policy search across SharePoint, Jira, Confluence (timeline: 1 month)
  Layer  : Applications (Gemini Enterprise)
  Action : Enable prebuilt connectors, SSO, permissions-aware search, and Agent Gallery.
  Why    : Zero custom code required; governance enforced via Gemini Enterprise Admin.

Request 2: ERP order-exception workflow calling internal APIs
  Layer  : Agents + Platforms (Gemini Enterprise Agent Platform)
  Action : Build with ADK (or prototype in Agent Studio), deploy on Agent Runtime.
  Why    : Assigns SPIFFE Agent Identity, routes through Agent Gateway + Model Armor.

Request 3: Document summarization service using managed foundation models
  Layer  : Models + Platforms (MaaS + RAG Engine)
  Action : Call Gemini APIs with Cloud Observability traces and Gen AI evaluation.
  Why    : No VM or accelerator cluster management required.

Request 4: Multi-week training of massive ranking embeddings
  Layer  : Infrastructure (Cloud TPU via GKE or Agent Platform)
  Action : Use Cloud TPU slices with static tensor shapes (multiples of 128/8).
  Why    : Matrix-heavy workload with large batch sizes matches TPU HBM and MXU design.
```

Ao colocar RH na camada de aplicações e reservar Cloud TPUs para o modelo de classificação em larga escala, a empresa entrega resultados rápidos e concentra o tempo de engenharia onde o ajuste de hardware faz diferença.

## Erros comuns

- **Começar pela infraestrutura quando uma aplicação pronta basta.** Criar clusters de GPU ou TPU para pesquisa interna desperdiça meses se Gemini Enterprise já oferece conectores SaaS e acesso que respeita permissões.
- **Executar loops Python personalizados ou formas dinâmicas em Cloud TPU.** O XLA compila grafos para o primeiro lote e preenche dimensões desalinhadas a 128. Formas dinâmicas ou desvios de fluxo reduzem a eficiência da TPU.
- **Implantar agentes com contas de serviço compartilhadas.** Credenciais genéricas ocultam quem acessou os dados. Atribua identidade exclusiva a cada agente no IAM e encaminhe chamadas pelo Agent Gateway.
- **Tratar a seleção do modelo como a plataforma inteira.** APIs de modelos não oferecem RAG corporativo, memória de sessão, rastros de observabilidade e aplicação de políticas sem serviços do Agent Platform.
- **Ignorar a separação dos consoles administrativos.** Segurança de plataforma gerencia Agent Gateway e IAM no Agent Platform. Permissões do Workspace e conectores ficam no Gemini Enterprise Admin e no Google Workspace Admin Console.

## Foco no exame

- Conheça as cinco camadas: infraestrutura, modelos, plataformas, agentes e aplicações, e o valor de negócio de comprar ou construir em cada uma.
- Compare CPUs, GPUs e Cloud TPUs, incluindo ASICs, HBM, XLA, MXU 128x128 e treinamento matricial com lotes grandes. Saiba quais cargas combinam com cada opção.
- Reconheça os quatro pilares do Gemini Enterprise Agent Platform e os três caminhos para criar agentes: Agent Studio, Managed Agents API e ADK.
- Entenda como Agent Registry, Agent Identity, Agent Gateway, Model Armor e Cloud Observability governam agentes corporativos.
- Saiba que Gemini Enterprise é a camada de aplicação para usuários, com pesquisa na intranet, conectores SaaS, acesso por permissões, Agent Gallery e Gemini Notebook for business.

## Resumo

- O cenário de IA generativa tem cinco camadas: infraestrutura, modelos, plataformas, agentes e aplicações. Organizações podem adotar recursos no nível de abstração adequado.
- Cloud TPUs aceleram treinamento matricial em grande escala e embeddings enormes com ASICs, HBM e XLA. GPUs e CPUs atendem operações personalizadas e protótipos menores.
- Gemini Enterprise Agent Platform conecta modelos próprios, de parceiros e abertos a dados corporativos e governança por quatro pilares: Build, Scale, Govern e Optimize.
- Agentes podem ser criados com Agent Studio, Managed Agents API ou ADK e protegidos por Agent Identity, Agent Registry e Agent Gateway.
- Gemini Enterprise oferece pesquisa com permissões em ferramentas SaaS, agentes da Agent Gallery e Gemini Notebook for business.
