---
id: cdl-l-4.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.1]
lang: pt-br
title: "Indo para a nuvem: termos de migração e fundamentos de computação"
summary: "Cargas de trabalho, descoberta e avaliação, as abordagens de migração de retire a reimagine, e os termos de computação (VMs, contêineres, microsserviços, serverless, Spot VMs, Kubernetes, escalonamento automático, balanceamento de carga, serviços gerenciados)."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/migration-to-gcp-getting-started
    title: "\"Migrate to Google Cloud: Get started (Cloud Architecture Center)\""
    checked: 2026-11-24
    expect: ["rehost", "replatform", "refactor"]
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Migration Center"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs", "preempt"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["load balancing"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["autoscaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Encerrando duas salas de servidores em vinte e quatro meses
Uma empresa industrial tem 220 servidores em duas salas antigas: ERP central, relatórios de chão de fábrica esquecidos, um portal monolítico de pedidos, máquinas de renderização em lote e um mainframe de folha. A empresa precisa sair das duas instalações em 24 meses. O primeiro chamado da liderança de migração pede: "Inventarie cada workload e escolha seu destino usando termos que finanças, TI e parceiros entendam."
:::

## Workloads, descoberta e as seis abordagens de migração

Planeje a migração por **workload**, isto é, uma aplicação junto com bancos, armazenamento, conexões de rede e responsáveis pelo negócio. Não planeje servidor por servidor sem entender as dependências. **Descoberta e avaliação** vêm primeiro: catalogue aplicações ativas, meça CPU, memória e armazenamento de verdade, mapeie dependências ocultas e estime o custo para operar na nuvem. O **Migration Center** pode ajudar a descobrir ativos, estimar capacidade e calcular custo total de propriedade (TCO) antes de mover a primeira VM.

| Abordagem | O que muda na aplicação | Velocidade | Benefício para o negócio |
|---|---|---|---|
| **Retire** | Desliga por completo, com dados arquivados | Imediata | Reduz custo e risco rapidamente |
| **Retain** | Mantém no local por algum tempo | N/A | Adia mudanças por conformidade ou dependência de mainframe |
| **Rehost** (lift and shift) | Move para VMs com poucas ou nenhuma mudança de código | Rápida | Sai do datacenter com pouco retrabalho |
| **Replatform** (move and improve) | Troca componentes por serviços gerenciados, como Cloud SQL | Média | Reduz trabalho de patching e backup |
| **Refactor** | Reestrutura em microsserviços e contêineres | Mais lenta | Melhora elasticidade e velocidade de release |
| **Reimagine** | Redesenha o processo com nuvem, dados e IA | Mais lenta | Cria novo valor de negócio |

Terminologia pode variar entre materiais. O Cloud Architecture Center chama replatform de "lift and optimize" e usa "move and improve" para refactoring; o guia Cloud Digital Leader associa "move and improve" a replatform. Combine termos com o parceiro antes de fechar escopo.

```oca-walkthrough
{
  "id": "cdl-4-1-migration-flow",
  "mode": "flow",
  "title": "Ciclo de vida de migração no Google Cloud",
  "caption": "Percorra as quatro fases recomendadas para mover cargas com segurança para fora de datacenters antigos.",
  "trademark": "Ciclo ilustrativo baseado no Google Cloud Architecture Center. Google Cloud e Migration Center são marcas comerciais de Google LLC. OpenCert Academy não é afiliada ao Google.",
  "nodes": [
    { "id": "assess", "label": "1. Avaliar" },
    { "id": "plan", "label": "2. Planejar" },
    { "id": "deploy", "label": "3. Implantar" },
    { "id": "optimize", "label": "4. Otimizar" }
  ],
  "steps": [
    {
      "label": "1. Avaliar com Migration Center",
      "note": "Descubra cargas, meça uso real, mapeie dependências ocultas e estime o TCO antes de mexer em produção.",
      "activeNodes": ["assess"],
      "badge": "Discovery"
    },
    {
      "label": "2. Planejar landing zone e ondas",
      "note": "Monte IAM, redes, orçamentos e guardrails de segurança. Agrupe ondas começando por pilotos de baixo risco.",
      "activeNodes": ["assess", "plan"],
      "activeEdge": "assess->plan",
      "badge": "Landing zone"
    },
    {
      "label": "3. Implantar por ondas",
      "note": "Execute cortes rehost, replatform ou refactor em janelas acordadas com rollback documentado.",
      "activeNodes": ["plan", "deploy"],
      "activeEdge": "plan->deploy",
      "badge": "Cutover"
    },
    {
      "label": "4. Otimizar custo e operação",
      "note": "Ajuste VMs, adote Spot VMs ou descontos por compromisso, modernize bancos e automatize SLOs.",
      "activeNodes": ["deploy", "optimize"],
      "activeEdge": "deploy->optimize",
      "badge": "FinOps & SRE"
    }
  ]
}
```

## Vocabulário essencial de computação para migrações modernas

- **Máquina virtual (VM)**: computador de software isolado, com sistema operacional convidado sobre hardware físico, por exemplo **Compute Engine**.
- **Contêiner e containerização**: pacote portátil da aplicação que compartilha o kernel do host e pode ser executado em laptop, datacenter ou nuvem.
- **Microsserviços**: divisão de uma aplicação monolítica em serviços menores, implantáveis de forma independente e integrados por APIs.
- **Computação serverless**: executa código ou contêiner sem a equipe administrar servidores ou clusters. O serviço pode escalar automaticamente, muitas vezes até zero, e cobrar pelo uso, como **Cloud Run**.
- **Spot VMs**: capacidade Compute Engine sobressalente com desconto que o Google pode interromper. Adequadas a jobs batch recuperáveis e testes sem estado; inadequadas a bancos que precisam ficar disponíveis continuamente.
- **Kubernetes**: plataforma de orquestração de contêineres de código aberto, oferecida no **Google Kubernetes Engine (GKE)**.
- **Autoscaling**: adiciona ou remove instâncias conforme CPU ou carga de solicitações, por exemplo em managed instance groups.
- **Load balancing**: distribui tráfego entre backends saudáveis por meio do **Cloud Load Balancing**.
- **Serviços gerenciados**: ofertas em que o Google opera tarefas como patches, replicação e backups, por exemplo **Cloud SQL** e **BigQuery**.

## Plano de destino após quatro semanas com Migration Center

```text
Workload                   Users   Disposition   Target architecture
-------------------------  ------  ------------  ----------------------------------------
Shop-floor reports (old)   0       Retire        Decommission; archive to Cloud Storage
Mainframe payroll          HR      Retain        Keep on premises; reassess Year 2
Vendor-certified ERP       600     Rehost        Compute Engine VMs (certified OS image)
ERP relational database    ERP     Replatform    Cloud SQL (managed patching & backups)
Monolithic order portal    2,000   Refactor      Microservices containers on GKE
Manual quote spreadsheets  Sales   Reimagine     Cloud Run web app + Gemini drafting
Nightly batch renders      Eng     Rehost        Spot VMs inside managed instance group
```

Sequenciar as ondas ajuda a construir confiança. Rehosts de baixo risco validam IAM, VPC e alertas de faturamento. Depois vêm bancos gerenciados e, por fim, iniciativas de refactor e reimagine com maior valor e esforço.

## Criando uma landing zone de nuvem antes da primeira onda

Antes da primeira migração de produção, a equipe de plataforma estabelece uma **landing zone do Google Cloud** na hierarquia de recursos. Essa base aplica quatro pilares compartilhados:

- **Identidade e IAM**: SSO federado a grupos corporativos, MFA/2SV obrigatório e nenhum vínculo Owner básico permanente para tarefas diárias.
- **Rede e conectividade**: blocos CIDR VPC sem sobreposição, Private Google Access, Cloud VPN ou Interconnect para o local e regras de entrada deny-by-default.
- **Billing e FinOps**: contas de cobrança associadas, alertas de orçamento em 50%, 90% e 100%, labels `owner` e `cost-center`, e exportação de cobrança ao BigQuery.
- **Logs e postura**: Cloud Audit Logs centralizado em projeto de arquivo e Organization Policies para limitar regiões e bloquear buckets públicos.

## Equilibrando velocidade e dívida técnica entre ondas

Durante a migração, a empresa pode pagar ao mesmo tempo o aluguel do datacenter antigo e as cobranças da nuvem. Retirar aplicações sem uso e rehostear primeiro servidores presos a um fornecedor reduz risco antes de vencer o contrato da instalação. Logo após a saída, reserve um sprint de otimização para ajustar VMs superdimensionadas, mover batch recuperável para **Spot VMs** e transferir aplicações adequadas para **Cloud SQL**, **GKE** ou **Cloud Run**.

## Medindo prontidão e critérios de rollback por onda

Trate cada onda como um chamado de mudança com critérios de aprovação e parada. Faça testes de dependências, restaure backup na região de destino, atualize dashboards e verifique a saúde do load balancer. Defina um gatilho de **rollback** que indique quando DNS ou roteamento voltam ao local se latência ou erros ultrapassarem os limites. Ensaios com workloads não críticos ajudam a tornar as janelas de corte previsíveis.

## Treinando pessoas e governando parceiros durante a migração

Um plano do Migration Center pode parar se as equipes não souberem operar as ferramentas novas. Agende treinamento por função junto com as ondas, para que operações conheça IAM, firewalls VPC, Cloud Monitoring e painéis FinOps antes de receber workloads de produção. Defina limites de responsabilidade do parceiro em cada statement of work: quem confirma o corte, atende durante hypercare, entrega runbooks e conduz a revisão de segurança depois da saída. Mantenha o conhecimento essencial dentro da organização.

## Acompanhando valor de negócio depois de sair do datacenter

Meça resultados que a liderança acompanha: porcentagem de racks antigos retirados no prazo, velocidade de recuperação de incidentes, frequência mensal de deploy e custo de infraestrutura por unidade após rightsizing. Celebre cada sala desativada com dados de custo e confiabilidade, e registre aprendizados depois de cada onda. Isso confirma se os benefícios da nuvem se concretizaram e ajuda as próximas mudanças a ocorrerem com menos risco.

:::predict Um engenheiro propõe colocar o banco de produção principal do ERP em Spot VMs para economizar 70% do custo mensal. Por que a revisão de arquitetura rejeita o plano?
**Spot VMs podem ser interrompidas a qualquer momento** quando o Google precisa recuperar capacidade. Um banco que exige disponibilidade contínua deve usar VMs padrão, possivelmente com desconto por compromisso, ou **Cloud SQL** gerenciado. Reserve Spot VMs para processamento em lote interrompível e tolerante a falhas.
:::

:::warning Pular a descoberta revela dependências ocultas só durante o corte
Desativar um servidor "quieto" sem mapear quem o chama pode causar falha na segunda-feira. Faça descoberta e mapeamento de dependências com **Migration Center** antes de definir as ondas.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-4.1
Diferencie **retire, retain, rehost, replatform, refactor e reimagine**. Explique descoberta e avaliação com **Migration Center**, e defina **VMs, contêineres, microsserviços, serverless, Spot VMs, Kubernetes, autoscaling, load balancing e serviços gerenciados** em linguagem de negócio.
:::
