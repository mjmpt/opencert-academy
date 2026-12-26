---
id: gail-l-2.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.1
lang: pt-br
title: 'Pontos fortes do Google Cloud em IA generativa: governança, abertura, infraestrutura e acesso low-code'
summary: Como Gemini Enterprise Agent Platform, Model Garden, Cloud TPU, AI Hypercomputer e ferramentas low-code apoiam a adoção corporativa de
  IA.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
  title: Overview of Model Garden
  checked: 2026-12-06
  expect:
  - Model security scanning
  - Control access to specific models
- url: https://docs.cloud.google.com/tpu/docs/intro-to-tpu
  title: Introduction to Cloud TPU
  checked: 2026-12-06
  expect:
  - Tensor Processing Units
  - high-bandwidth memory
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Low-code canvas
  - Agent Gateway
  - Partner models
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/responsible-ai
  title: Responsible AI
  checked: 2026-12-06
  expect:
  - built-in content filtering
  - safety attribute scoring
- url: https://docs.cloud.google.com/docs/ai-ml
  title: AI and ML
  checked: 2026-12-06
  expect:
  - AI Hypercomputer
  - Colab Enterprise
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
Em uma reunião trimestral do comitê de estratégia de nuvem, uma seguradora global quer transformar experimentos isolados de IA generativa em um padrão corporativo. Três grupos têm demandas distintas. A responsável pela segurança teme que equipes de produto baixem pesos abertos não avaliados de repositórios públicos sem revisão. O diretor de finanças e infraestrutura quer escala previsível para grandes tarefas de treinamento e serviço, sem depender de um único fornecedor de modelos. Analistas de operações perguntam por que toda solicitação pequena precisa esperar meses por um ciclo de desenvolvimento em Python. Como responsável pela estratégia de nuvem, você precisa explicar como o Google Cloud oferece prontidão corporativa, abertura de modelos, infraestrutura de IA especializada e acesso ampliado em uma plataforma.
:::

## O que você precisa saber

### Prontidão corporativa: segurança, governança e IA responsável

A adoção corporativa fica estagnada quando as equipes não conseguem provar que modelos e agentes seguem as regras da empresa. **Gemini Enterprise Agent Platform**, aqui chamado de **Agent Platform**, foi criado para desenvolver, escalar, governar e otimizar agentes corporativos fundamentados nos dados da empresa. A governança faz parte da plataforma:

- **Controle de acesso e tráfego.** **Identity & IAM** gerencia acesso e permissões de agentes pelo Google Cloud IAM. **Agent Gateway** centraliza o roteamento, a proteção e o monitoramento do tráfego de agentes. Organizações podem compartilhar agentes entre projetos e usar **Agent Registry** para registrar e governar servidores Model Context Protocol (MCP), ferramentas e agentes de IA.
- **Políticas e proteções de conteúdo.** A governança semântica permite definir políticas para o comportamento seguro e conforme dos agentes. A segurança de conteúdo monitora e filtra entradas e saídas. **Model Garden** oferece uma **Model Garden organization policy** no nível da organização, pasta ou projeto, para permitir modelos aprovados e negar os demais.
- **Varredura de segurança dos modelos.** O Google testa e compara seus contêineres de serviço e ajuste e verifica ativamente vulnerabilidades nos artefatos. Modelos de parceiros em destaque passam por verificação de autenticidade dos checkpoints. Modelos do HuggingFace Hub são verificados pelo HuggingFace e por um scanner terceirizado quanto a malware, arquivos pickle, camadas Keras Lambda e segredos. Modelos inseguros são bloqueados no Model Garden. Modelos suspeitos ou que permitam execução remota de código são sinalizados para análise antes da implantação.
- **Ferramentas integradas de IA responsável.** APIs generativas do Agent Platform são desenvolvidas considerando os princípios de IA do Google (AI Principles). Vertex AI Studio inclui filtragem de conteúdo; APIs generativas também oferecem pontuação de atributos de segurança. Assim, equipes podem testar filtros e definir limites de confiança adequados ao risco. O Google Cloud também monitora abusos e exige conformidade com a Acceptable Use Policy (AUP) e a Generative AI Prohibited Use Policy.

### Abordagem aberta com Model Garden

Empresas raramente precisam de um único modelo para todas as tarefas. Agentes de atendimento que exigem raciocínio profundo, resumos rápidos, geração de vídeo e classificadores privados de baixo custo têm requisitos diferentes. **Model Garden** oferece uma biblioteca de modelos de IA e ML do Google, parceiros e comunidades abertas em um só local, com padrão de implantação consistente e integração com ajuste, avaliação e serviço de modelos.

O Model Garden organiza os recursos em três categorias:

- **Modelos de base.** Modelos grandes, pré-treinados para várias tarefas, que podem ser ajustados no **Agent Studio**, pela Agent Platform API ou pelo Agent Platform SDK.
- **Modelos ajustáveis.** Modelos que equipes de ciência de dados ajustam usando notebooks ou pipelines próprios.
- **Soluções específicas para tarefas.** Modelos prontos para uso que muitas vezes aceitam personalização com dados da empresa.

Pelo Agent Platform, organizações escolhem modelos do Google, como **Gemini 3.1 Pro** e **Gemini 3 Flash**, **Veo 3.1** para vídeo e **Lyria 3** para música e áudio; modelos de **parceiros** oferecidos como APIs gerenciadas, como **Claude**, **Grok** e **Mistral**; e **modelos abertos**, como **Llama**, **DeepSeek**, **Mistral** e **Qwen**. As opções de serviço incluem contêineres Hex-LLM em Cloud TPU, vLLM em Cloud GPU e contêineres de deep learning HuggingFace para inferência PyTorch. Isso permite trocar modelos ou hardware sem reconstruir o fluxo de plataforma.

### Infraestrutura otimizada para IA: Cloud TPU e AI Hypercomputer

A qualidade do modelo e a latência do serviço dependem do hardware. **AI Hypercomputer** é uma arquitetura de supercomputador do Google Cloud que usa codesign em nível de sistema para melhorar eficiência e produtividade no treinamento, ajuste e serviço de IA. No nível de silício, o Google cria **Tensor Processing Units (TPUs)**, circuitos integrados de aplicação específica (ASICs) feitos para acelerar machine learning.

TPUs executam grandes operações matriciais e incluem **memória de alta largura de banda (HBM)** no chip para modelos e lotes maiores. Podem ser conectadas em grupos chamados slices para escalar cargas com poucas ou nenhuma alteração no código. O compilador de álgebra linear acelerada (**XLA**) traduz o código executado em TPU em código de máquina para a unidade matricial systolic array 128x128 (MXU). Cloud TPU pode ser usado pelo Compute Engine, Google Kubernetes Engine ou diretamente no Gemini Enterprise Agent Platform para treinamento e previsões online.

A escolha entre CPU, GPU e TPU depende da carga:

| Hardware | Cargas adequadas | Evite quando |
|---|---|---|
| CPUs | Prototipagem flexível, modelos simples ou pequenos, lotes pequenos, cargas limitadas por E/S e operações C++ personalizadas do TensorFlow | Treinamento matricial grande ou serviço de alto volume |
| GPUs | Modelos médios ou grandes com lotes maiores, operações PyTorch ou JAX personalizadas que também executam em CPU, operações TensorFlow sem suporte em TPU | Treinamento matricial maciço por semanas, em que slices TPU escalam melhor |
| TPUs | Modelos dominados por operações matriciais, treinamento por semanas ou meses, modelos grandes com lotes grandes e embeddings enormes para classificação e recomendação | Muitos desvios de fluxo, operações elemento a elemento, alta precisão, formas dinâmicas ou operações personalizadas no ciclo principal de treinamento |

### Ferramentas low-code e no-code para as equipes

O Google Cloud diminui a dependência de especialistas em ML, difíceis de contratar, com ferramentas acessíveis para analistas, equipes de aplicações e áreas de negócios, além dos SDKs para desenvolvedores:

- **Opções no-code e pré-criadas.** **Gemini Enterprise** oferece pesquisa na intranet, assistente de IA e plataforma de agentes prontos para uso. **Agent Search** busca dados da empresa com qualidade Google. **Agent Garden** oferece agentes prontos, e **Task-specific solutions** no Model Garden exigem pouca configuração.
- **Criação low-code.** **Agent Studio** oferece uma tela low-code para desenhar fluxos complexos de raciocínio com vários agentes, refinar prompts e testar modelos visualmente.
- **APIs pré-treinadas e notebooks gerenciados.** Equipes usam serviços como **Document AI**, **Cloud Translation**, **Speech-to-Text**, **Text-to-Speech**, **Cloud Vision** e **Cloud Natural Language API**, ou colaboram em notebooks **Colab Enterprise** e **Agent Platform Workbench**, com segurança e compliance do Google Cloud.

## Como funciona na prática

Para responder ao comitê, a responsável pela estratégia associa cada requisito a um recurso do Google Cloud e define uma política de adoção em quatro etapas para o próximo trimestre:

```text
PADRÃO DE PLATAFORMA DE IA DA SEGURADORA (LANÇAMENTO TRIMESTRAL)

1. Governança e acesso
   * Aplique a política organizacional do Model Garden: permita somente modelos Gemini e Llama avaliados.
   * Encaminhe todo o tráfego de agent pelo Agent Gateway com controles de acesso IAM.
   * Habilite filtros de segurança integrados e teste os limites de atributos de segurança antes do lançamento.

2. Seleção de modelo e hardware
   * Use Model Garden para comparar Gemini 3.1 Pro, modelos de parceiros e pesos abertos.
   * Execute treinamento de modelos grandes e dominados por matrizes em fatias de Cloud TPU via Agent Platform.
   * Use GPUs para cargas com operações PyTorch personalizadas fora da cobertura de TPU.

3. Capacitação da equipe
   * Analistas de negócios: Gemini Enterprise e Agent Search para consultas internas de políticas.
   * Criadores de produtos: canvas low-code do Agent Studio e padrões pré-criados do Agent Garden.
   * Engenheiros de ML: Colab Enterprise, Agent Platform Pipelines e ADK.
```

Com uma política organizacional do Model Garden, Agent Gateway e computação adequada ao hardware, segurança controla a origem dos modelos enquanto equipes de produto e operações entregam fluxos em dias, sem esperar por código de infraestrutura personalizado.

:::predict A seguradora pode trocar de modelo no protótipo. O segundo provedor ainda não documentou onde os registros de sinistro serão processados. A portabilidade basta para aprovar a mudança?
Mantenha os registros de sinistro fora do teste até que o local de processamento e os controles de acesso atendam aos requisitos da seguradora. Use registros sintéticos para testar a portabilidade enquanto a análise de governança prossegue.
:::

```oca-lab
{
  "id": "gail-2.1-review",
  "type": "branch",
  "title": "Avaliar a mudança de provedor",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A alternativa passa nos testes funcionais com sinistros sintéticos. Que evidência ainda é necessária?",
      "choices": [
        {
          "label": "Revise os locais de processamento e as responsabilidades de acesso.",
          "verdict": "best",
          "outcome": "O revisor pode comparar os controles com a política.",
          "explain": "Testes funcionais não estabelecem onde os registros são tratados.",
          "next": "second"
        },
        {
          "label": "Conte os modelos compatíveis.",
          "verdict": "avoid",
          "outcome": "A questão de residência dos dados continua em aberto.",
          "explain": "O tamanho do catálogo descreve opções, não o local de processamento."
        }
      ]
    },
    "second": {
      "prompt": "A política permite uma região. O fallback proposto usa outra região. O que o responsável precisa demonstrar?",
      "choices": [
        {
          "label": "Registre somente o endpoint normal.",
          "verdict": "avoid",
          "outcome": "O fallback continua sem verificação.",
          "explain": "A localização primária não descreve o comportamento de recuperação."
        },
        {
          "label": "Teste se o failover permanece dentro do limite aprovado ou para com segurança.",
          "verdict": "best",
          "outcome": "O teste cobre o caminho de falha.",
          "explain": "O limite também se aplica durante uma interrupção."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Achar que uma abordagem aberta elimina controles.** Oferecer modelos do Google, parceiros e modelos abertos não obriga a organização a permitir qualquer checkpoint. Use políticas organizacionais e indicadores de varredura para restringir implantações.
- **Colocar todas as cargas em Cloud TPU.** TPUs são eficazes em matrizes densas e formas fixas, mas cargas com desvios frequentes, formas dinâmicas ou operações personalizadas no ciclo de treinamento funcionam pior. Considere GPUs ou CPUs.
- **Confiar nos filtros padrão sem testar.** Filtros e pontuações de segurança ajudam a reduzir conteúdo nocivo, mas ainda são necessários testes para o caso de uso, supervisão humana em decisões de alto impacto e sanitização se Markdown ou HTML forem exibidos no navegador.
- **Exigir código personalizado de todas as equipes.** Obrigar equipes a escrever pipelines Python para extração de documentos ou perguntas internas cria um gargalo. APIs pré-criadas, Agent Search e a tela low-code do Agent Studio aceleram o trabalho de quem não é especialista.
- **Ignorar alertas de varredura em modelos de terceiros.** Modelos HuggingFace inseguros são bloqueados pelo Model Garden. Modelos suspeitos ou capazes de execução remota ainda podem ser implantados e exigem revisão de segurança completa.
:::

:::exam-lens Foco no exame
- Saiba como **Gemini Enterprise Agent Platform** oferece prontidão corporativa por IAM, Agent Gateway, governança semântica, segurança de conteúdo, políticas organizacionais do Model Garden, varredura de contêineres e checkpoints e filtros de IA responsável.
- Entenda a abertura do **Model Garden**: modelos Google, parceiros e abertos, implantados por um padrão consistente.
- Conheça **AI Hypercomputer** e **Cloud TPU**, com ASICs, HBM, XLA, MXU 128x128 e slices, e saiba quando escolher CPU, GPU ou TPU.
- Associe ferramentas low-code e no-code, como **Agent Studio**, **Agent Search**, **Agent Garden**, **Gemini Enterprise** e APIs de IA pré-treinadas, ao acesso ampliado à IA na organização.
:::

## Resumo

- Google Cloud combina governança corporativa, ecossistema aberto de modelos, infraestrutura especializada e ferramentas low-code em uma pilha integrada.
- **Agent Platform** oferece Identity & IAM, Agent Gateway, governança semântica, segurança de conteúdo e controles de IA responsável para apoiar implantações em conformidade.
- **Model Garden** centraliza modelos do Google, parceiros e modelos abertos, com varredura de vulnerabilidades e políticas organizacionais.
- **AI Hypercomputer** e **Cloud TPU** aceleram treinamento e serviço de cargas matriciais grandes, enquanto CPUs e GPUs atendem outras necessidades.
- **Agent Studio**, **Agent Garden**, **Agent Search**, **Gemini Enterprise** e APIs pré-treinadas levam IA generativa a equipes de produto, operações e análise sem exigir conhecimento profundo de ML em toda tarefa.
