---
id: gail-l-4.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-4.2
lang: pt-br
title: Proteção de cargas de trabalho de IA com SAIF, IAM, Security Command Center, Model Armor e Agent Identity
summary: Como o Secure AI Framework do Google e as ferramentas do Google Cloud protegem modelos, dados e agentes autônomos durante o ciclo de
  vida de machine learning.
origin: ai-draft
sources:
- url: https://safety.google/safety/saif/
  title: Google's Secure AI Framework (SAIF)
  checked: 2026-12-06
  expect:
  - Secure AI Framework
  - Six core elements of SAIF
- url: https://docs.cloud.google.com/iam/docs/overview
  title: IAM overview
  checked: 2026-12-06
  expect:
  - fine-grained authorization
  - Principal Access Boundary
- url: https://docs.cloud.google.com/security-command-center/docs/security-command-center-overview
  title: Security Command Center overview
  checked: 2026-12-06
  expect:
  - Vulnerability detection
  - Threat detection and mitigation
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/configure-model-armor
  title: Configure Model Armor on a gateway
  checked: 2026-12-06
  expect:
  - Agent Gateway
  - prompt injection
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/agent-identity-overview
  title: Agent Identity overview
  checked: 2026-12-06
  expect:
  - SPIFFE standard
  - audit logs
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
Uma instituição financeira prepara um agente interno de compras no Gemini Enterprise Agent Platform. A equipe do CISO barra o lançamento por três motivos. O agente compartilha uma conta de serviço de longa duração com outras cargas de trabalho. Envia prompts e respostas de ferramentas externas ao modelo sem inspeção. Também falta monitoramento centralizado de ameaças. A diretoria pede aos arquitetos que protejam todo o ciclo de vida de ML com o Secure AI Framework do Google e os controles do Google Cloud.
:::

## O que você precisa saber

### Segurança durante o ciclo de vida de ML e o Secure AI Framework (SAIF)

Há riscos desde a ingestão dos dados de treinamento e o ajuste do modelo até os prompts, as chamadas de ferramentas e o monitoramento em produção. O Secure AI Framework (SAIF) do Google orienta o desenvolvimento e a implantação de sistemas de IA seguros por padrão. Ele abrange segurança e privacidade, duas dimensões da IA responsável (Responsible AI).

Os seis elementos do SAIF podem ser aplicados em qualquer ordem.

1. **Estenda bases sólidas de segurança ao ecossistema de IA.** Aplique proteções comprovadas de acesso, infraestrutura e cadeia de suprimentos aos componentes de IA.
2. **Amplie detecção e resposta.** Inclua modelos e agentes de IA no monitoramento de ameaças da organização.
3. **Automatize as defesas.** Acompanhe ameaças que mudam rapidamente com inspeção automatizada e aplicação de políticas.
4. **Harmonize controles no nível da plataforma.** Aplique segurança consistente entre equipes e plataformas de nuvem, evitando correções isoladas em cada aplicativo.
5. **Adapte os controles.** Use ciclos de feedback rápidos para atualizar mitigações conforme modelos e ameaças mudam.
6. **Avalie os riscos no contexto do negócio.** Considere o fluxo de trabalho e a sensibilidade dos dados.

A aplicação do SAIF tem quatro etapas. Entenda o caso de uso e os dados de treinamento. Reúna especialistas em segurança, privacidade, risco e compliance. Explique aos envolvidos o ciclo de vida e as limitações dos modelos. Aplique os seis elementos. Consulte também o portal SAIF.Google e o relatório Risk Self-Assessment.

### Controle de acesso com IAM e Agent Identity criptográfica

O princípio do menor privilégio começa com Identity and Access Management (IAM), que administra autorização granular no Google Cloud, vinculando principais, como usuários ou cargas de trabalho, a funções em recursos. Políticas de permissão anexadas a organizações, pastas e projetos são herdadas pelos níveis inferiores da hierarquia de recursos. Além dessas políticas, IAM oferece políticas Deny, políticas Principal Access Boundary (PAB) que limitam estritamente os recursos que um principal pode alcançar, IAM Conditions para regras baseadas em atributos e Privileged Access Manager (PAM) para acesso privilegiado temporário e auditável. Evite funções básicas em produção e prefira funções predefinidas ou personalizadas.

Agentes autônomos exigem isolamento maior que contas de serviço tradicionais. Contas compartilhadas podem ser personificadas e usar chaves de longa duração. **Agent Identity**, compatível com Agent Runtime, Gemini Enterprise, Cloud Run e Google Kubernetes Engine, fornece a cada agente uma identidade exclusiva, atestada criptograficamente e baseada no padrão SPIFFE, com certificado X.509 provisionado automaticamente e válido por 24 horas.

- **Credenciais que não podem ser reproduzidas.** Agentes usam TLS mútuo (mTLS) com APIs do Google Cloud e Demonstrating Proof of Possession (DPoP) pelo Agent Gateway, sob uma política padrão de Context-Aware Access, o que impede roubo e reprodução de tokens.
- **Delegação com três identidades.** Agent Identity separa a identidade do usuário que iniciou a ação, a identidade SPIFFE do agente e uma identidade delegada, usando OAuth de três partes com escopo, mediado pelo Agent Identity auth manager. Os registros de auditoria identificam o agente e o usuário delegante.
- **Disciplina do ciclo de vida.** Excluir um agente não remove automaticamente vínculos IAM. Substituí-lo cria um novo ID de recurso e principal. Portanto, remova vínculos antigos e conceda novamente as funções após a substituição.

### Inspeção em tempo de execução com Model Armor e Agent Gateway

Em vez de programar verificações de segurança personalizadas em cada agente, configure **Model Armor** no **Agent Gateway** para aplicar proteções uniformes a todo o tráfego governado:

- **Proteção Client-to-Agent (entrada).** Intercepta prompts de usuários e respostas de agentes, nos fluxos `reasoningEngines.streamQuery` compatíveis com ADK, e emite decisões `ALLOW` ou `BLOCK`. Assim, interrompe injeção de prompt, tentativas de jailbreak e conteúdo prejudicial antes de chegarem ao modelo ou ao usuário.
- **Proteção Agent-to-Anywhere (saída).** Inspeciona comunicações entre o agente e LLMs externos, agentes de terceiros, payloads A2A v1 e servidores Model Context Protocol (MCP), incluindo `tools/call`, `prompts/get` e erros de execução de ferramentas MCP. Isso evita que dados sensíveis saiam e que erros maliciosos de ferramentas injetem prompts.
- **Remoção de dados sensíveis.** Combine modelos do Model Armor com modelos de desidentificação do Sensitive Data Protection em `INSPECT_AND_BLOCK`. A configuração remove itens como números de telefone e documentos nacionais quando apenas o detector do Sensitive Data Protection é acionado, e bloqueia payloads que violam vários detectores.

### Monitoramento contínuo da postura e de ameaças com Security Command Center

**Security Command Center** centraliza o gerenciamento de riscos na nuvem nos níveis de serviço Standard, Premium e Enterprise. Observação: o Google Cloud informa que o nível Enterprise será encerrado em 21 de maio de 2027, transferindo as organizações automaticamente para Premium. O serviço oferece cinco funções: detecção de vulnerabilidades, incluindo configurações incorretas, credenciais expostas e benchmarks de compliance como NIST, HIPAA, PCI-DSS e CIS; detecção e mitigação de ameaças; posturas e políticas para identificar desvios de postura e contas com permissões excessivas; estruturas de compliance e segurança de dados; e exportação de descobertas para BigQuery e Pub/Sub. Ativações no nível da organização integram o serviço ao Google Cloud Armor, Sensitive Data Protection e **Agent Anomaly Detection** (Preview), uma camada de supervisão e auditoria para agentes de IA implantados no Agent Runtime.

| Controle ou estrutura | Etapa do ciclo de vida | Proteção principal | Responsável principal |
|---|---|---|---|
| Secure AI Framework (SAIF) | Do design às operações | Seis elementos e autoavaliação de riscos | CISO e responsável pela governança de IA |
| IAM | Provisionamento e acesso em execução | Vínculos de funções, Deny, PAB, Conditions e PAM | Plataforma de nuvem e administrador IAM |
| Agent Identity | Execução de agentes e chamadas de ferramentas | ID SPIFFE por agente, X.509 de 24 horas, mTLS/DPoP | Segurança da plataforma e desenvolvedores de agentes |
| Model Armor no Agent Gateway | Tráfego de entrada e saída | Injeção de prompt, jailbreak e remoção de PII | Engenheiro de segurança de IA |
| Security Command Center | Monitoramento contínuo da nuvem | Desvio de postura, ameaças e Agent Anomaly Detection | SecOps e equipe de segurança da nuvem |

## Como funciona na prática

A equipe de compras documenta a arquitetura de segurança reconstruída em cada etapa de uma solicitação de compra feita por um funcionário.

```text
Fluxo de segurança do agente de compras

[Funcionário] -> (Identidade do usuário OAuth/OIDC)
   |
   v  Cliente para agente (entrada pelo Agent Gateway)
[Modelo de Model Armor: ingress-strict]
   -> Verifica prompt injection, jailbreaks e redação de dados confidenciais via Sensitive Data Protection
   -> Veredito: ALLOW -> encaminha para o Agent Runtime
   |
   v  Execução em tempo de execução (identidade do agente: spiffe://.../reasoningEngines/procure-v2)
[IAM + Principal Access Boundary]
   -> Agente restrito ao bucket aprovado do Cloud Storage e somente à API de compras
   -> OAuth de 3 partes pelo gerenciador de autenticação Agent Identity para aprovação delegada pelo usuário no ERP
   -> O log de auditoria registra a identidade do usuário E o ID SPIFFE do agente
   |
   v  Agente para qualquer destino (saída pelo Agent Gateway)
[Modelo de Model Armor: egress-mcp-guard]
   -> Inspeciona solicitações MCP tools/call e erros de execução de ferramentas para detectar injeções/vazamentos
   |
   v  Supervisão contínua
[Security Command Center]
   -> Monitora desvios de postura, associações com permissões excessivas e Agent Anomaly Detection
```

:::predict Um assistente de compras só precisa ler preços aprovados. Sua identidade de serviço também pode alterar dados de fornecedores. Uma instrução para evitar edições satisfaria a revisão de acesso?
Remova as permissões de gravação desnecessárias da identidade. Em um ambiente controlado, teste se as leituras de preço funcionam e as alterações são negadas. Registre os resultados em relação à função aprovada.
:::

:::warning Erros comuns
- **Compartilhar uma conta de serviço entre agentes de IA.** Contas compartilhadas favorecem permissões excessivas e ocultam qual agente executou uma ação. Use uma identidade SPIFFE por agente com Agent Identity.
- **Esquecer a limpeza do IAM ao substituir um agente.** Excluir e implantar outro agente cria um novo ID de recurso e principal. Os vínculos antigos permanecem inativos e o substituto não tem acesso até receber as permissões atualizadas.
- **Programar a lógica de filtragem dentro de cada agente.** Aplicar Model Armor no Agent Gateway uniformiza as políticas para tráfego de entrada e saída, sem duplicação de código.
- **Usar `INSPECT_ONLY` quando é necessário remover dados.** O Model Armor remove dados sensíveis no tráfego ativo apenas com `INSPECT_AND_BLOCK` e um modelo de desidentificação. `INSPECT_ONLY` remove os dados apenas dos registros.
- **Tratar a segurança de IA como uma única revisão pré-lançamento.** SAIF e Security Command Center destacam o monitoramento contínuo de desvios de postura, anomalias de agentes e novas técnicas de ataque.
:::

:::exam-lens Foco no exame
- Saiba o objetivo dos seis elementos do Secure AI Framework (SAIF) do Google e sua relação com Responsible AI.
- Diferencie componentes IAM, incluindo principais, funções, herança na hierarquia, Deny, PAB e PAM. Saiba por que Agent Identity melhora contas compartilhadas: SPIFFE, certificados X.509 de 24 horas, mTLS/DPoP, delegação de três identidades e auth manager.
- Entenda como Model Armor no Agent Gateway protege o tráfego de entrada Client-to-Agent e de saída Agent-to-Anywhere contra injeção de prompt, jailbreak e vazamento de dados sensíveis.
- Identifique o papel do Security Command Center na detecção de vulnerabilidades, mitigação de ameaças, monitoramento de desvio de postura, benchmarks de compliance e Agent Anomaly Detection.
:::

## Resumo

- Proteger IA generativa exige controles durante todo o ciclo de vida de ML, orientados conceitualmente pelos seis elementos do SAIF.
- IAM aplica autorização granular de menor privilégio na hierarquia de recursos com políticas allow, Deny, PAB e PAM.
- Agent Identity substitui contas de serviço compartilhadas por identidades SPIFFE por agente, certificados X.509 de curta duração, associação mTLS/DPoP e registros de auditoria com delegação do usuário.
- Model Armor no Agent Gateway inspeciona tráfego de entrada e saída contra injeção de prompt, jailbreak, conteúdo prejudicial e exposição de dados sensíveis.
- Security Command Center monitora continuamente vulnerabilidades, postura, compliance e anomalias de agentes na nuvem.
