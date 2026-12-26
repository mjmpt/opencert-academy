---
id: cdl-l-5.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: pt-br
title: "O Google como parte da sua equipe de segurança: defesa em profundidade, inteligência de ameaças e segurança de IA"
summary: "Como o Google Cloud protege cada camada de IA, o que Google Threat Intelligence, Security Command Center e Google Security Operations acrescentam, o valor da infraestrutura segura desde a concepção e ferramentas como Gemini in Google Security Operations, AI Protection e Model Armor."
origin: ai-draft
sources:
  - url: https://cloud.google.com/security/products/threat-intelligence
    title: "Google Threat Intelligence (Google Cloud)"
    checked: 2026-11-24
    expect: ["Mandiant", "VirusTotal"]
  - url: https://cloud.google.com/security-command-center/docs/security-command-center-overview
    title: "Security Command Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Security Command Center"]
  - url: https://cloud.google.com/chronicle/docs/secops/secops-overview
    title: "Google Security Operations overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Google Security Operations"]
  - url: https://cloud.google.com/security-command-center/docs/model-armor-overview
    title: "Model Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Model Armor", "prompt injection"]
  - url: https://cloud.google.com/docs/security/infrastructure/design
    title: "Google infrastructure security design overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["infrastructure", "Titan"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três engenheiros de segurança protegendo uma startup de saúde com IA
Com apenas três profissionais cuidando de dados clínicos e de um chatbot Gemini, o CISO pergunta quais camadas e plataformas do Google Cloud multiplicam a capacidade da equipe.
:::

## Defesa em profundidade na infraestrutura e na pilha de IA do Google

O Google combina datacenters próprios e chips **Titan** com defesa nas cinco camadas da pilha de IA (**infraestrutura, dados, modelos, plataforma e agentes**).

```oca-walkthrough
{
  "id": "cdl-5-2-defense-in-depth-flow",
  "mode": "flow",
  "title": "Camadas de defesa em profundidade e proteção IA no Google Cloud",
  "caption": "Veja como ameaças enfrentam controles independentes desde o hardware Titan até SCC, Model Armor e detecção correlacionada no SecOps.",
  "trademark": "Arquitetura ilustrativa de segurança para Google Cloud Digital Leader. Google Cloud, Titan, Security Command Center, Model Armor e Google Security Operations são marcas comerciais de Google LLC. OpenCert Academy não é afiliada ao Google.",
  "nodes": [
    { "id": "infra", "label": "Hardware Titan e Infra" },
    { "id": "posture", "label": "Security Command Center" },
    { "id": "ai", "label": "Model Armor e AI Prot." },
    { "id": "secops", "label": "Google SecOps + Gemini" }
  ],
  "steps": [
    {
      "label": "1. Base segura por design",
      "note": "Datacenters próprios, rede dedicada e chips Titan validam inicialização criptográfica automaticamente sob cada VM.",
      "activeNodes": ["infra"],
      "badge": "Inherited base"
    },
    {
      "label": "2. Postura proativa (SCC)",
      "note": "Security Command Center detecta buckets públicos e IAM amplo continuamente e prioriza correções.",
      "activeNodes": ["infra", "posture"],
      "activeEdge": "infra->posture",
      "badge": "Posture (SCC)"
    },
    {
      "label": "3. Guardrails de IA",
      "note": "AI Protection inventaria ativos de IA e Model Armor bloqueia injeção de prompt e vazamentos de PII.",
      "activeNodes": ["posture", "ai"],
      "activeEdge": "posture->ai",
      "badge": "AI safety"
    },
    {
      "label": "4. Detecção e resposta",
      "note": "Google SecOps correlaciona logs com Google Threat Intelligence; Gemini acelera buscas e resumos de casos.",
      "activeNodes": ["ai", "secops"],
      "activeEdge": "ai->secops",
      "badge": "SIEM / SOAR"
    }
  ]
}
```

- **Google Threat Intelligence**: une **visibilidade Google**, **Mandiant** e **VirusTotal**.
- **Security Command Center (SCC)**: postura e más configurações.
- **Google Security Operations**: SIEM + SOAR unificado.
- **Gemini in Google SecOps**, **AI Protection** e **Model Armor**: aceleram triagem e protegem prompts/saídas de IA.

```text
Segunda-feira  SCC sinaliza um novo bucket de teste público em minutos; responsável corrige no mesmo dia
Terça-feira  Prompt de equipe de ataque pede ao bot de pacientes outros registros; Model Armor bloqueia
Sexta-feira  Google SecOps reduz 4,000 alertas brutos a 12 casos correlacionados;
         Gemini resume cada caso para que os 3 engenheiros revisem antes do almoço
```


## Google Threat Intelligence, SCC, SecOps e ferramentas de segurança de IA

Defesa em profundidade combina controles independentes para que uma falha não dependa de uma única barreira. O Google opera datacenters, redes e serviços de infraestrutura. A base inclui processos de segurança e componentes de hardware, como chips Titan. O cliente ainda define identidades, permissões, configurações de rede, dados e políticas das aplicações que implanta.

Na camada de postura, **Security Command Center (SCC)** ajuda a identificar riscos e configurações incorretas em recursos de nuvem. Um bucket de teste público, uma permissão ampla ou um recurso sem proteção pode exigir investigação. SCC oferece visibilidade e priorização, mas uma equipe precisa atribuir o achado, corrigir a causa e confirmar a resolução.

Na camada de detecção e resposta, **Google Security Operations** oferece recursos de SIEM e SOAR para coletar e correlacionar sinais, investigar casos e coordenar ações de resposta. Isso complementa SCC: postura descreve riscos de configuração e ativos; SecOps investiga ameaças por meio de eventos e sinais. Integrações com fontes de inteligência podem ajudar a contextualizar indicadores observados.

## Dentro da base de hardware e operações segura por design do Google

Google opera datacenters, hardware e rede com controles de infraestrutura. Chips Titan apoiam funções de segurança de hardware em serviços compatíveis. O modelo de responsabilidade compartilhada continua valendo: o cliente configura identidades, permissões e dados das aplicações. Uma base administrada pelo fornecedor pode reduzir trabalho físico, mas não corrige um bucket aberto ou um papel IAM amplo criado pelo cliente.
## Como Mandiant, VirusTotal e Google se combinam na Threat Intelligence

**Google Threat Intelligence** combina visibilidade e pesquisa do Google com experiência da Mandiant e dados da VirusTotal. A inteligência ajuda analistas a entender indicadores, campanhas e contexto de ameaças. Ela informa uma investigação, mas não decide automaticamente que todo arquivo ou endereço relacionado é malicioso em qualquer ambiente.

Uma equipe pequena pode usar SCC para revisar a postura dos projetos e Google SecOps para investigar alertas que cruzam logs de várias fontes. Gemini in Google SecOps pode apoiar buscas, resumos e triagem. Um analista deve conferir as evidências originais, especialmente antes de bloquear um sistema crítico ou encerrar um caso.

## Protegendo IA generativa e fluxos de agentes de ponta a ponta

Sistemas de IA introduzem riscos em várias etapas. Dados de treinamento podem conter informação inadequada ou sensível. Um modelo pode responder com conteúdo inesperado. Um agente com ferramentas pode fazer chamadas a APIs e afetar sistemas reais. A proteção precisa considerar infraestrutura, dados, modelos, plataforma e agentes.

**AI Protection** ajuda a descobrir e governar ativos de IA em ambientes compatíveis. **Model Armor** pode inspecionar prompts e respostas em busca de ameaças como prompt injection e vazamento de dados, conforme os recursos configurados. Nenhum filtro prova que uma aplicação é segura para qualquer situação. Defina quais dados podem entrar no modelo, quais ferramentas o agente pode chamar e quais ações exigem confirmação humana.

Separe identidades e permissões por aplicação. Um chatbot de saúde que responde perguntas sobre políticas não deve herdar permissão ampla para ler prontuários. Se o agente chama uma API, o proxy e o backend devem verificar a identidade e limitar as operações. Registre as ações com contexto suficiente para investigar, sem armazenar dados clínicos além do necessário.

## Medindo o retorno da consolidação de plataformas de segurança

Consolidar ferramentas pode reduzir troca de contexto e alertas duplicados, mas a compra de uma plataforma não substitui operação. Compare o tempo de detecção, o tempo até triagem, a quantidade de casos repetidos, os sistemas cobertos e o custo de manutenção. Uma métrica de redução de alertas só tem valor se ameaças relevantes continuarem visíveis.

Para uma equipe de três pessoas, automação pode enriquecer um alerta, agrupar eventos conhecidos e sugerir evidências relacionadas. Uma pessoa deve revisar ações irreversíveis, validar a origem de um achado e registrar por que tomou uma decisão. Faça exercícios com casos simulados antes de deixar uma automação bloquear contas ou interromper serviços.

## Roteiro de adoção prático para equipes enxutas

Comece inventariando projetos, dados e workloads de IA. Ative visibilidade de postura para localizar buckets públicos e permissões desnecessárias. Direcione logs de fontes prioritárias para investigação e estabeleça quem recebe cada alerta. Em seguida, defina controles de acesso para o chatbot, estabeleça regras de tratamento de dados e teste proteções de prompts com cenários representativos.

A equipe deve validar a integração de cada camada em uma janela controlada. Um alerta do SCC precisa ter responsável e prazo de correção. Um caso do SecOps precisa preservar evidências e indicar o serviço afetado. Um bloqueio do Model Armor precisa ser revisado para separar ataque real de solicitação legítima. Depois de uma semana de operação, compare os resultados com a linha de base e ajuste os controles sem ocultar sinais importantes.


## Uma semana depois de implantar o plano de saúde em camadas

Na segunda-feira, SCC informa que um bucket de teste ficou público. A pessoa responsável verifica se havia dados reais, remove a exposição e registra a causa. Na terça, a equipe testa o chatbot com uma solicitação que tenta obter registros de outro paciente. Model Armor pode bloquear conteúdo suspeito, enquanto a equipe confirma que os controles de identidade também impedem acesso ao dado. Na sexta, Google SecOps agrupa alertas relacionados. Gemini ajuda a preparar um resumo, mas os analistas conferem eventos e decidem se devem abrir um incidente.

Esse fluxo dá contexto à ferramenta. Um alerta não é automaticamente um incidente confirmado, e um resumo gerado por IA não substitui a evidência. Defina quem pode conter uma conta, quem comunica o responsável pelos dados e como restaurar um serviço após a contenção. Faça uma revisão posterior para descobrir se houve atraso ou falta de contexto.

:::predict Qual é a diferença entre Security Command Center e Google Security Operations?
**SCC** encontra **riscos e más configurações de postura** na nuvem; **Google SecOps** entrega **SIEM/SOAR** para detectar e responder a ameaças em logs de várias fontes.
:::

:::warning IA acelera analistas sem substituir decisões humanas
Revise sempre ações críticas de contenção e escalamento.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-5.2
Memorize **Google, Mandiant e VirusTotal**, hardware **Titan**, **SCC**, **Google SecOps**, **Gemini in SecOps**, **AI Protection** e **Model Armor**.
:::
