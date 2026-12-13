---
id: gail-l-2.4
exam: gcp-gail
lang: pt-br
title: "Criar aplicativos e agentes de IA com Gemini Enterprise Agent Platform"
summary: "Como usar Model Garden, Agent Studio, Agent Search, RAG Engine, Agent Development Kit e Agent Runtime na Gemini Enterprise Agent Platform."
---

## Cenário

Após testar um assistente interno pré-criado, uma organização de engenharia precisa desenvolver dois recursos de IA para sua plataforma de seguros: um assistente de triagem de sinistros que consulta manuais de apólices e verifica os fatos, e um sistema multiagente de análise de riscos que delega pesquisa, consultas a bancos de dados e resumos a subagentes especializados. Metade da equipe prefere uma tela visual para ajustar prompts rapidamente. Os engenheiros de backend querem código Python e Go, pipelines de CI/CD, controle de contêineres e conformidade com VPC Service Controls. Como arquiteto da plataforma, você precisa mostrar como as ferramentas de desenvolvimento da **Gemini Enterprise Agent Platform** trabalham juntas, desde a seleção do modelo até a execução em produção.

## O que você precisa saber

### Model Garden e Agent Studio: selecionar modelos e prototipar prompts

Todo desenvolvimento personalizado na **Gemini Enterprise Agent Platform** começa pela seleção do modelo e pela elaboração das instruções:

- **Model Garden** é o catálogo central para descobrir, testar, personalizar e implantar modelos do Google, de parceiros e de comunidades open source. Organiza modelos em **Foundation models** (personalizáveis pelo Agent Studio, API ou SDK), **Fine-tunable models** (ajustados por notebooks ou pipelines) e **Task-specific solutions** (em geral, modelos pré-criados e prontos para uso). As equipes filtram por tarefa, coleção, provedor ou recurso, consultam indicadores de análise de segurança e aplicam políticas da organização para limitar implantações a modelos aprovados.
- **Agent Studio** centraliza a descoberta de modelos, o refinamento de instruções do sistema e a otimização de prompts antes do desenvolvimento de código de produção. Oferece uma **Interactive canvas view** com design visual e prévia de código em painéis lado a lado, refinamento de prompts em linguagem natural, comparação lado a lado, **summarized history minimap**, comandos de barra para prompts longos, níveis de raciocínio ajustáveis, controles de saída estruturada, filtros de segurança personalizáveis e opções diretas de grounding (**Google Search**, **Google Maps**, **RAG Engine**, **Agent Search** ou **Elasticsearch**). É possível prototipar com modelos como **Gemini 3.7 Flash**, **Nano Banana 2** para geração de imagens com baixa latência e **Veo 3.1** para vídeo.

### Opções de grounding e RAG: Agent Search, RAG Engine e APIs de componentes

Quando a pesquisa pronta na intranet não basta, a Agent Platform oferece opções que vão da recuperação gerenciada a APIs RAG combináveis:

- **Recuperação pré-criada com Agent Search.** O **Agent Search**, pela **Agent Search on Gemini Enterprise Agent Platform Builder API**, fornece um mecanismo de pesquisa gerenciado pelo Google sobre os repositórios de dados. No **Agent Studio**, o desenvolvedor seleciona **Agent Search** para vincular um prompt diretamente ao caminho de um datastore com pouca configuração.
- **Estrutura de contexto gerenciada com RAG Engine.** O **RAG Engine** conecta dados empresariais privados a LLMs como uma estrutura gerenciada de dados para aplicativos com contexto, reduzindo alucinações e melhorando a precisão. No **Agent Studio**, o desenvolvedor seleciona **RAG Engine**, escolhe um corpus e ajusta parâmetros como **Top-K Similarity**, cujo padrão é `20`.
- **APIs RAG combináveis.** Para controlar cada etapa do ciclo RAG, as equipes podem combinar serviços: a **Grounding generation API** conecta modelos a provedores de recuperação; o **Document layout parser** combina Document AI e Gemini para entender documentos; o **Gemini Enterprise Agent Platform Vector Search** oferece armazenamento vetorial ajustado automaticamente e busca por similaridade; e a **Check grounding API** compara a saída RAG gerada aos fatos recuperados antes de retornar respostas.

### Orquestração multiagente personalizada com ADK

Quando o fluxo exige chamadas de ferramentas, delegação ou regras de negócio determinísticas em vez de um único prompt, os desenvolvedores usam o **Agent Development Kit (ADK)**. Esse framework open source, modular e independente de modelo está disponível em **Python**, **TypeScript**, **Go** e **Java**, aproximando o desenvolvimento de agentes de IA do desenvolvimento de software convencional.

Principais recursos do ADK:

- **Orquestração flexível.** Combine pipelines previsíveis com **workflow agents** e **dynamic routing** coordenado pelo agente para se adaptar às condições.
- **Arquiteturas multiagente nativas.** Componha equipes de agentes especializados que colaboram e delegam subtarefas.
- **Ecossistema de ferramentas e avaliação.** Integre aplicativos externos e código personalizado. Antes da implantação local ou global no **Agent Runtime**, **Cloud Run** ou **Google Kubernetes Engine**, teste as trajetórias de execução com ferramentas de avaliação integradas ou de parceiros.

### Implantar, escalar e governar com Agent Runtime

Agentes prontos precisam de execução gerenciada, estado de sessão, memória e segurança empresarial. O **Agent Runtime**, anteriormente chamado de `ReasoningEngine` em APIs antigas e exposto no Agent Platform SDK v2.0.1 do pacote `google-cloud-agentplatform` por `client.runtimes`, `client.sessions`, `client.sandboxes` e `client.memory_banks`, oferece um ambiente gerenciado que abstrai a infraestrutura subjacente.

Os desenvolvedores podem implantar qualquer agente em contêiner que siga o contrato do runtime, a partir de uma imagem do Artifact Registry, Dockerfile ou scripts de dependências em tempo de compilação. Há três níveis documentados de suporte a frameworks:

| Nível de suporte | Ferramentas e frameworks compatíveis | Caminho de implantação |
|---|---|---|
| **Full integration** | **Agent Development Kit (ADK)** | Integração nativa entre ADK, Agent Runtime e Google Cloud pelas CLIs `adk` (Python) e `adkgo` (Go) |
| **Agent Platform SDK integration** | **LangChain**, **LangGraph**, **AG2**, **LlamaIndex** | Templates gerenciados no Agent Platform SDK e na documentação |
| **Custom template** | **CrewAI** e frameworks personalizados | Adaptar um template de contêiner personalizado ao contrato do Agent Runtime |

O Agent Runtime oferece conformidade com **VPC-SC**, autenticação **IAM**, chamadas de função e o protocolo aberto **Agent2Agent (A2A)**, em Preview, para interoperabilidade entre agentes de frameworks diferentes. Para entrega em produção, a **Agents CLI** unificada oferece templates ReAct, RAG e multiagente, um playground interativo, infraestrutura **Terraform** automatizada, pipelines de CI/CD com **Cloud Build** e observabilidade integrada por **Cloud Trace** e **Cloud Logging**. A plataforma também inclui **Agent Platform Sessions**, **Agent Platform Memory Bank**, **Skill Registry**, **Agent Garden**, **Managed Agents API** e **Agent Gateway** para administrar estado, Skills reutilizáveis e governança de tráfego em escala.

## Como funciona na prática

O arquiteto associa os dois projetos de seguros à pilha de desenvolvimento e execução da Agent Platform:

```text
INSURANCE CUSTOM AI BUILD ARCHITECTURE

Project A: Claims-Triage Assistant (Rapid Prompt + Verified RAG)
  1. Model selection: vet Gemini 3.7 Flash in Model Garden under org policy.
  2. Prototyping: refine system instructions and side-by-side variants in Agent Studio.
  3. Grounding: ingest policy manuals with Document layout parser into RAG Engine
     (Top-K Similarity = 20) and verify claims with Check grounding API.

Project B: Multi-Agent Underwriting System (Custom Code + Managed Scale)
  1. Orchestration: write specialized research, DB lookup, and summary agents in ADK (Python).
  2. Data tools: connect AlloyDB/Cloud SQL and Vector Search; enable A2A interoperability.
  3. Deployment: scaffold with Agents CLI (Terraform + Cloud Build CI/CD), deploy to
     Agent Runtime with VPC-SC, IAM, Sessions, Memory Bank, and Cloud Trace telemetry.
```

As duas equipes usam a mesma plataforma governada e escolhem a abstração adequada: prompts visuais e verificação RAG rigorosa para triagem de sinistros, e desenvolvimento de software multiagente para análise de riscos.

## Erros comuns

- **Usar prompts sem verificação rigorosa de fatos.** Para sinistros ou respostas sobre apólices, combine **RAG Engine** ou **Agent Search** com a **Check grounding API**, que verifica as afirmações nos trechos recuperados.
- **Reconstruir a infraestrutura de agentes em VMs.** **Agent Runtime** cuida de escalabilidade, compilação de contêineres, **VPC-SC**, **IAM**, sessões e bancos de memória, permitindo que a equipe se concentre na lógica dos agentes.
- **Achar que ADK obriga a usar uma única linguagem ou framework.** ADK aceita Python, TypeScript, Go e Java. **Agent Runtime** também oferece templates SDK para LangChain, LangGraph, AG2 e LlamaIndex e contêineres personalizados para CrewAI ou frameworks próprios.
- **Ignorar Agent Studio antes de escrever a orquestração completa.** A tela com dois painéis, a comparação de prompts e as opções de grounding do **Agent Studio** ajudam a detectar falhas nas instruções e nos filtros de segurança antes do investimento em código.
- **Esquecer as ferramentas do ciclo de vida de produção.** Implantar é só o primeiro passo. Use **Agents CLI**, Terraform, Cloud Build, Cloud Trace e os rastreamentos de observabilidade da Agent Platform para manter os agentes testáveis e auditáveis.

## Foco no exame

- Conheça os papéis das ferramentas da **Agent Platform**: **Model Garden** (descoberta e análise de modelos, políticas da organização), **Agent Studio** (tela visual, refinamento de prompts e grounding), **Agent Search** (pesquisa RAG gerenciada), **RAG Engine** (contexto gerenciado com corpora e Top-K Similarity), **ADK** (framework multiagente open source e multilíngue) e **Agent Runtime** (execução gerenciada em contêineres).
- Entenda as APIs RAG combináveis: **Grounding generation API**, **Document layout parser**, **Vector Search** e **Check grounding API**.
- Reconheça os níveis de suporte a frameworks do **Agent Runtime**: **Full integration** para ADK, **SDK integration** para LangChain, LangGraph, AG2 e LlamaIndex e **Custom template** para CrewAI e outros; também saiba sobre interoperabilidade **A2A** e automação da **Agents CLI** com Terraform, Cloud Build e Cloud Trace.
- Associe requisitos de negócio às ferramentas: escolha **Agent Studio** com **Agent Search** ou **RAG Engine** para grounding rápido e com pouco código; escolha **ADK** e **Agent Runtime** para fluxos multiagente personalizados.

## Resumo

- A **Gemini Enterprise Agent Platform** oferece uma pilha de desenvolvimento completa com **Model Garden**, **Agent Studio**, serviços RAG e de pesquisa, **ADK** e **Agent Runtime**.
- **Model Garden** centraliza modelos Google, de parceiros e open source, com análise de segurança e políticas organizacionais. **Agent Studio** acelera o design visual e a comparação de prompts.
- Conforme o nível de personalização RAG, escolha **Agent Search**, **RAG Engine** ou APIs combináveis (**Grounding generation API**, **Document layout parser**, **Vector Search**, **Check grounding API**).
- **Agent Development Kit (ADK)** aplica práticas de desenvolvimento de software a fluxos multiagente em Python, TypeScript, Go e Java.
- **Agent Runtime** e **Agents CLI** implantam, protegem (**VPC-SC**, **IAM**), conectam (**A2A**) e monitoram agentes em contêineres sem exigir código de infraestrutura repetitivo.
