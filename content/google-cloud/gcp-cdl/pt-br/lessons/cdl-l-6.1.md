---
id: cdl-l-6.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.1]
lang: pt-br
title: "Controlando custos de nuvem: de CapEx para OpEx, governança financeira, a hierarquia de recursos e controles de consumo"
summary: "Como a ida para a nuvem troca CapEx por OpEx e muda o TCO, quem deve gerenciar os custos de nuvem, como pessoas, processos e tecnologia mantêm os gastos sob controle, como a hierarquia de recursos ajuda e quais ferramentas controlam o consumo."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Resource Manager documentation)"
    checked: 2026-11-24
    expect: ["organization", "folders", "projects"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Cloud Billing documentation)"
    checked: 2026-12-12
    expect: ["threshold", "forecasted"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["quota"]
  - url: https://cloud.google.com/billing/docs/reports
    title: "View your Cloud Billing reports and cost trends (Cloud Billing documentation)"
    checked: 2026-11-24
    expect: ["reports"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs"]
  - url: https://cloud.google.com/blog/products/compute/introducing-dynamic-workload-scheduler
    title: "Introducing Dynamic Workload Scheduler (Google Cloud blog)"
    checked: 2026-11-24
    expect: ["Dynamic Workload Scheduler", "Flex Start"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief E-mail da diretoria: "Quem é o dono da conta da nuvem?"
Uma empresa de educação online recebeu uma fatura 40% acima do orçamento por falta de donos, VMs de teste ligadas no fim de semana e GPUs sem limite. O CFO pediu um plano de governança financeira com **pessoas, processos e tecnologia**.
:::

## Mudando de CapEx para OpEx e entendendo TCO

**CapEx** compra hardware antecipadamente; **OpEx** cobra pelo uso mensal. O **TCO** compara o ciclo de vida completo.

```oca-walkthrough
{
  "id": "cdl-6-1-resource-hierarchy-flow",
  "mode": "flow",
  "title": "Hierarquia de recursos e herança no Google Cloud",
  "caption": "Políticas, IAM e restrições organizacionais fluem para baixo desde a Organização até cada recurso cobrado.",
  "trademark": "Esquema ilustrativo da hierarquia para Google Cloud Digital Leader. Google Cloud e Resource Manager são marcas comerciais de Google LLC. OpenCert Academy não é afiliada ao Google.",
  "nodes": [
    { "id": "org", "label": "Nó Organização" },
    { "id": "folder", "label": "Pastas (Depto / Amb.)" },
    { "id": "proj", "label": "Projetos (Billing)" },
    { "id": "res", "label": "Recursos (VMs / BDs)" }
  ],
  "steps": [
    {
      "label": "1. Raiz da organização",
      "note": "Ligada ao domínio (example-edu.com). Defina regras globais uma vez, como regiões permitidas e bloqueio de buckets públicos.",
      "activeNodes": ["org"],
      "badge": "Raiz global"
    },
    {
      "label": "2. Pastas estruturais",
      "note": "Agrupe departamentos ou ambientes (production, non-prod, data-science). Pastas propagam IAM automaticamente.",
      "activeNodes": ["org", "folder"],
      "activeEdge": "org->folder",
      "badge": "Herança"
    },
    {
      "label": "3. Projetos isolam cobrança e APIs",
      "note": "Cotas, APIs e atribuição de custos pertencem a um projeto. Labels marcam dono e centro de custo.",
      "activeNodes": ["folder", "proj"],
      "activeEdge": "folder->proj",
      "badge": "Responsável e orçamento"
    },
    {
      "label": "4. Recursos individuais",
      "note": "VMs, buckets, datasets e GPUs residem em um único projeto e herdam todas as políticas acima.",
      "activeNodes": ["proj", "res"],
      "activeEdge": "proj->res",
      "badge": "Trilha de auditoria completa"
    }
  ]
}
```

## Hierarquia de recursos do Google Cloud

| Ferramenta | Função | Exemplo |
|---|---|---|
| **Quotas** | Limita uso máximo por projeto | Teto de GPUs no sandbox |
| **Orçamentos só alerta** | Alerta em uso real ou **previsto** | **50%, 90% e 100%** |
| **Spend cap budgets** | Limita serviços compatíveis no teto | Frear APIs compatíveis |
| **Cloud Billing reports** | Tendências por projeto, SKU e **label** | Achar picos de fim de semana |
| **Dynamic Workload Scheduler** | Agenda GPUs/TPUs (**Flex Start**, **Calendar**) | Treino ML previsível |
| **Spot VMs** | Capacidade ociosa barata e preemptível | Jobs batch tolerantes |

```text
Hierarquia: example-edu.com -> pastas: produção, não produção, ciência de dados
Labels:      labels owner e cost-center obrigatórias em cada projeto
Orçamentos:  50%, 90%, 100% real + 110% previsto -> notificar responsável + líder FinOps
Quotas:      quota de GPU reduzida em ciência de dados; limite rígido de CPU em não produção
Agendamento: parar VMs de não produção automaticamente às 20:00 e nos fins de semana
Computação:  Dynamic Workload Scheduler + Spot VMs para jobs de ML repetíveis
Visibilidade: relatórios do Cloud Billing por label + exportação para BigQuery para dashboards
```


## Comparando ferramentas de controle do consumo

Em um datacenter tradicional, uma organização compra servidores, rede e espaço antes de saber quanto cada aplicação vai usar. Essa compra é **CapEx**, ou investimento de capital. Na nuvem, muitos serviços são cobrados conforme o consumo, o que desloca parte do gasto para **OpEx**, ou despesa operacional. O modelo pode reduzir uma compra inicial, mas não garante economia por si só. Recursos esquecidos ou superdimensionados ainda geram fatura.

O **custo total de propriedade (TCO)** considera mais do que o preço mensal da infraestrutura. Inclua a equipe que administra hardware, eletricidade, instalações, manutenção, disponibilidade, licenças, migração e eventual saída. Uma solução gerenciada pode custar mais por unidade de recurso e menos quando o tempo de operação e o risco são considerados. A comparação deve usar um período e uma carga de trabalho coerentes.

## Incorporando FinOps a pessoas, processos e tecnologia

A hierarquia de recursos organiza políticas e responsabilidade: **Organização -> Pastas -> Projetos -> Recursos**. A organização pode representar o domínio corporativo. Pastas agrupam unidades de negócio ou ambientes, como produção e desenvolvimento. Projetos agrupam APIs, recursos e atribuição de cobrança. Uma VM, um bucket ou um dataset pertence a um projeto.

Políticas de IAM e restrições organizacionais podem ser herdadas ao longo dessa hierarquia. Uma regra definida no nível superior pode alcançar pastas e projetos descendentes. Isso ajuda a padronizar regiões permitidas ou restringir recursos públicos. Ainda assim, a equipe deve confirmar o escopo antes de aplicar uma política, pois uma regra ampla pode afetar serviços legítimos.

Projetos também facilitam a atribuição de custos e a separação de permissões. Labels como `owner` e `cost-center` ajudam a explicar quem responde por uma despesa. Não substituem o projeto e a hierarquia, mas melhoram relatórios por aplicação, departamento ou centro de custo.


Quotas limitam o consumo máximo de certos recursos em um projeto. Elas são úteis para impedir que um ambiente de teste crie mais GPUs ou CPUs do que o planejado. Orçamentos e alertas acompanham valores reais ou previstos e notificam responsáveis. Um orçamento padrão de alertas não interrompe automaticamente o consumo. Trate o aviso como sinal para investigar e agir.

Alguns serviços permitem configurar spend cap budgets que restringem uso quando um limite definido é alcançado. A disponibilidade depende do serviço. Quotas, agendamentos e automação também podem limitar consumo, mas cada um cobre uma parte diferente do problema. Cloud Billing reports ajudam a localizar tendências por projeto, serviço, SKU e label. Exporte dados de cobrança para BigQuery se precisar de análises próprias e dashboards no Looker.

Spot VMs usam capacidade sobressalente com desconto e podem ser interrompidas. São adequadas a tarefas tolerantes a interrupção, como jobs batch que podem ser repetidos ou builds de CI. Não use capacidade Spot para uma função que precisa permanecer disponível sem interrupção. Dynamic Workload Scheduler ajuda a programar acesso a GPUs e TPUs quando os horários de treinamento são previsíveis, incluindo modos Flex Start e Calendar conforme a oferta documentada.

## Como a hierarquia melhora segurança e clareza de custos

Pastas agrupam produção, ambientes de teste e ciência de dados. Uma política na organização pode limitar regiões ou restringir buckets públicos e ser herdada por descendentes. Projetos isolam APIs, cobrança e acesso de cada aplicação. Essa separação ajuda a equipe de segurança a aplicar limites coerentes e permite que finanças identifique a origem de um aumento. Antes de aplicar uma política no nível superior, teste seu efeito para não bloquear um workload autorizado.

FinOps alinha as equipes que controlam o uso e pagam pelos serviços. **Pessoas** incluem analistas financeiros, engenharia e responsáveis pelo produto. Todos precisam entender o efeito de uma decisão arquitetural no custo e no resultado entregue. Um painel simples e frequente ajuda a equipe a descobrir um aumento antes do fechamento da fatura.

**Processos** definem revisões periódicas, donos para projetos, aprovação de workloads caros e encerramento de ambientes temporários. Um calendário de desligamento para VMs de desenvolvimento evita pagar pelo tempo em que ninguém as usa. Uma rotina também pode procurar discos desconectados, IPs reservados sem uso e snapshots antigos. Mudanças precisam preservar retenção, auditoria e requisitos de recuperação.

**Tecnologia** fornece relatórios, labels, quotas e recomendações de dimensionamento. Configure alertas de orçamento para valores atuais e previstos, com responsáveis identificados. Use limites mais conservadores em sandboxes do que em produção. Uma recomendação automática de rightsizing deve ser avaliada contra a necessidade da aplicação, e não aplicada sem análise.

## Escolhendo preços para computação previsível e com picos

Cobrança on-demand oferece flexibilidade para experimentos e tráfego ainda desconhecido. Committed use discounts podem reduzir o preço quando há uma necessidade estável e uma equipe entende o compromisso de uso. Spot VMs são apropriadas para tarefas interrompíveis. O Dynamic Workload Scheduler organiza recursos aceleradores escassos conforme a janela disponível. Nenhuma opção é universalmente mais barata; compare o perfil, a tolerância à interrupção e o horizonte da carga.

Métricas de unidade ajudam a entender se o investimento acompanha o negócio. Se os custos crescerem 20% enquanto o número de alunos ativos dobrar, o custo por aluno pode ter caído. Uma API pode acompanhar custo por solicitação e um marketplace, custo por pedido. Compartilhe essa leitura com finanças, produto e engenharia para evitar cortes baseados apenas no total da fatura.

## Revendo economia por unidade em vez do total mensal

A equipe pode organizar pastas de produção, não produção e ciência de dados. Cada projeto recebe dono e centro de custo. Alertas em diferentes faixas informam o dono e a equipe FinOps. Quotas menores controlam GPUs de laboratório, e VMs de desenvolvimento param fora do expediente. Jobs de ML repetíveis podem usar Spot VMs ou agendamento quando a interrupção é aceitável.

No mês seguinte, um alerta intermediário permite que o responsável pause um experimento de baixo valor antes do fechamento. O relatório por label indica quanto custou cada departamento. A organização pode então ajustar a capacidade ou o processo com base em dados, sem impor um corte geral que prejudique serviços de clientes.

## Colocando o plano de FinOps em prática na empresa de educação

A organização pode agrupar produção, não produção e ciência de dados em pastas. Cada projeto recebe um responsável e uma label `cost-center`. Um alerta de gasto encaminha a notificação ao responsável e à pessoa de FinOps. Quotas reduzem a quantidade de GPUs no sandbox e controlam CPU nos ambientes de desenvolvimento. Um agendamento para VMs não produtivas encerra capacidade fora do expediente. Relatórios de Billing por label ajudam a verificar o efeito dessas medidas no ciclo seguinte.
:::predict Um orçamento só alerta de 10.000 USD desliga as VMs sozinho ao atingir o valor?
**Não.** Orçamentos só alerta **apenas notificam**. Use **quotas**, agendamentos ou **spend cap budgets** em serviços compatíveis.
:::

:::warning Nunca deixe projetos sem dono ou labels
Sem `owner` e `cost-center`, a fatura vira custo órfão inexplicável.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-6.1
Contraste **CapEx/OpEx/TCO**, **Organização -> Pasta -> Projeto -> Recurso**, **quotas**, **budgets**, **Billing reports**, **Dynamic Workload Scheduler** e **Spot VMs**.
:::
