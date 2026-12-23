---
id: ace-l-1.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.1]
lang: pt-br
title: "Ativação de APIs, cotas, a CLI gcloud e o primeiro acesso"
summary: "Prepare um novo projeto para o trabalho: ative APIs, verifique cotas, use configurações do gcloud e conceda os primeiros papéis a grupos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/service-usage/docs/enable-disable
    title: "Enabling and disabling services (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud services enable"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["quota"]
  - url: https://cloud.google.com/sdk/gcloud/reference/config/configurations/create
    title: "gcloud config configurations create (Google Cloud)"
    checked: 2026-11-23
    expect: ["configurations"]
  - url: https://cloud.google.com/shell/docs
    title: "Cloud Shell documentation (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud shell"]
  - url: https://docs.cloud.google.com/iam/docs/conditions-overview
    title: "Overview of IAM Conditions"
    checked: 2026-12-23
    expect: ["legacy basic roles"]
  - url: https://docs.cloud.google.com/sdk/gcloud/reference/projects/add-iam-policy-binding
    title: "gcloud projects add-iam-policy-binding reference"
    checked: 2026-12-23
    expect: ["--condition"]
  - url: https://docs.cloud.google.com/sdk/gcloud/reference/compute/regions/describe
    title: "gcloud compute regions describe reference"
    checked: 2026-12-23
    expect: ["regions describe"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
O projeto `ecom-web-dev-4822` já existe. Um desenvolvedor tenta criar um cluster GKE e recebe um erro dizendo que a API do Kubernetes Engine nunca foi usada no projeto. Depois, o mesmo desenvolvedor encontra um erro de cota ao criar uma segunda VM grande em `europe-west4`. Por fim, três prestadores de serviço precisam de acesso de leitura por duas semanas. Você precisa explicar cada problema, corrigi-lo e definir um padrão de trabalho para a equipe.
:::

## APIs, cotas e configuração inicial da CLI

### As APIs são ativadas por projeto

Quase todo produto do Google Cloud é exposto como uma API, como `compute.googleapis.com` ou `container.googleapis.com`. Um projeto precisa ter a API **ativada** antes que você possa usá-la. Ativar uma API não custa nada por si só, mas ela é necessária antes que os recursos possam ser criados e cobrados. Permissões do IAM sozinhas não resolvem: uma pessoa com o papel de Owner ainda recebe um erro `SERVICE_DISABLED` enquanto a API não estiver ativada.

```bash
gcloud services list --available --filter="name:compute"
gcloud services enable compute.googleapis.com container.googleapis.com
gcloud services list --enabled
```

Ativar exige a permissão `serviceusage.services.enable`, que está contida no papel Service Usage Admin. Em ambientes com controles rígidos, uma equipe de plataforma ativa as APIs para você por meio do Terraform, com `google_project_service`. Desativar uma API da qual outros serviços dependem falha, a menos que você passe `--force`, e isso pode excluir recursos, então leia o aviso.

### Cotas e limites

As cotas limitam quanto de um recurso um projeto pode usar, para proteger você de uso descontrolado e o Google de surpresas de capacidade. Existem cotas de taxa (requisições por minuto) e cotas de alocação (por exemplo, CPUs em uma região). Uma cota é por projeto e, com frequência, por região. Os aumentos de cota são solicitados na página **Quotas and system limits** do console ou pela API Cloud Quotas, e um **ajustador de cota** pode aumentar alguns limites automaticamente conforme o uso cresce. Uma cota é diferente de um **limite do sistema**, que é uma fronteira técnica rígida e não pode ser aumentada.

Quando uma operação falha com `QUOTA_EXCEEDED` ou com a mensagem "Quota 'CPUS' exceeded", o correto é verificar qual cota, em qual região, e então solicitar um aumento ou colocar a carga de trabalho em outra região. Excluir recursos não utilizados também libera cota.

### A CLI gcloud e o Cloud Shell

O `gcloud` é a ferramenta de linha de comando para a maioria dos serviços. Ele guarda as configurações em **configurações**: conjuntos nomeados de propriedades, como conta, projeto, região e zona padrão. Se você trabalha com vários projetos, crie uma configuração para cada projeto, para não executar um comando no projeto errado.

```bash
gcloud config configurations create dev-4822
gcloud config set account dev.lead@retail.example
gcloud config set project ecom-web-dev-4822
gcloud config set compute/region europe-west4
gcloud config set compute/zone europe-west4-a
gcloud config configurations list
gcloud config configurations activate dev-4822
```

O **Cloud Shell** é um shell no navegador com o gcloud, o Terraform e outras ferramentas já instalados e autenticados como você. Ele tem um diretório pessoal persistente, então os scripts que você guarda lá continuam disponíveis entre sessões. É útil para trabalhos rápidos a partir de qualquer máquina. Para automação, use uma conta de serviço e a CLI instalada no seu sistema de CI.

### Primeiro acesso

Conceda papéis predefinidos a **grupos** na **pasta** ou no **projeto** onde o trabalho acontece. Um grupo de prestadores pode ter `roles/compute.viewer` no projeto de desenvolvimento. O acesso por tempo limitado usa uma **condição** do IAM com uma data de expiração (lição 4.1b), então o acesso termina sem que ninguém precise lembrar de removê-lo.

## Preparar um projeto com gcloud

Esta é a rotina de configuração de um novo projeto, executada uma vez pelo engenheiro de plataforma.

```bash
# 1. Target the project
gcloud config set project ecom-web-dev-4822

# 2. Enable the APIs the team needs
gcloud services enable \
  compute.googleapis.com \
  container.googleapis.com \
  run.googleapis.com \
  logging.googleapis.com \
  monitoring.googleapis.com

# 3. Give the developer group edit access to compute only, and the contractors read access
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:developers@retail.example" --role="roles/compute.admin"
contractor_until="$(date -u -d '+14 days' +'%Y-%m-%dT%H:%M:%SZ')"
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:contractors@retail.example" --role="roles/compute.viewer" \
  --condition="expression=request.time < timestamp(\"${contractor_until}\"),title=contractor-2-weeks"

# 4. Inspect the member, role, and expiry.
gcloud projects get-iam-policy ecom-web-dev-4822 --flatten='bindings[]' \
  --format='table(bindings.role,bindings.members,bindings.condition.expression)'
```

Neste exemplo no Cloud Shell, os prestadores precisam consultar recursos do Compute Engine no projeto de desenvolvimento. Use o papel predefinido `roles/compute.viewer`. O IAM Conditions não aceita o papel básico legado Viewer. Calcule uma vez a data de expiração aprovada em UTC e reutilize esse valor se precisar repetir a alteração. Inspecione a condição junto com o papel e o membro. Uma concessão sem condição continua valendo separadamente.

O problema de cota é tratado separadamente. Liste a cota regional com `gcloud compute regions describe europe-west4`, leia o campo `quotas`, encontre `CPUS` no limite e então solicite um aumento no console ou mova a VM para `europe-west1`. Mover é mais rápido quando a solicitação é urgente e a latência permite.

A mesma configuração de APIs em Terraform mantém o processo reproduzível:

```hcl
resource "google_project_service" "apis" {
  for_each = toset(["compute.googleapis.com", "container.googleapis.com", "run.googleapis.com"])
  project  = "ecom-web-dev-4822"
  service  = each.key
  disable_on_destroy = false
}
```

### Comparação rápida

| Mensagem de problema | Causa | Correção |
|---|---|---|
| API has not been used in project | API não ativada | `gcloud services enable` |
| Permission denied on resource | Papel do IAM ausente | Conceder um papel a um grupo |
| Constraint violated | Política da organização | Alterar a política ou o desenho |
| Quota exceeded | Limite do projeto ou da região | Solicitar aumento ou mudar de região |

### Uma rotina curta de diagnóstico

Quando uma implantação falha em um novo projeto, siga sempre a mesma ordem. Primeiro, leia o erro exato e observe se ele cita uma API, uma permissão, uma restrição ou uma cota. Segundo, verifique `gcloud config list` para confirmar que você está na conta e no projeto pretendidos, porque a causa mais comum de um recurso "sumido" é um comando executado no projeto errado. Terceiro, execute `gcloud services list --enabled` e compare com os produtos de que você precisa. Quarto, teste sua identidade com `gcloud auth list` e com o Policy Troubleshooter do console, que informa por que um principal tem ou não tem uma permissão em um recurso. Só depois dessas etapas você deve pedir um papel ou um aumento de cota. Essa rotina economiza tempo porque cada etapa descarta uma classe inteira de causas, e produz as evidências de que um administrador precisa antes de aprovar uma mudança.

```oca-lab
{
  "id": "ace-l-1-1b-gcloud-setup",
  "type": "terminal",
  "title": "Habilitar APIs e inspecionar cotas do projeto com gcloud",
  "prompt": "Confirme o projeto ativo do gcloud, habilite o Compute Engine na simulação e verifique por que ecom-web-dev-4822 não consegue iniciar outra VM em europe-west4.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "promptText": "cloud-eng$",
  "hostTitle": "Laboratório gcloud do projeto",
  "envBadge": "Simulação gcloud CLI",
  "welcome": "Ambiente Cloud Shell simulado para ecom-web-dev-4822. Use Hint para ver os comandos suportados.",
  "helpText": "Hint mostra os comandos disponíveis de gcloud config, services e compute regions. Este console usa respostas simuladas.",
  "commands": {
    "gcloud config get-value project": "ecom-web-dev-4822",
    "gcloud services enable compute.googleapis.com": "Operation \"operations/acf.p2-4822\" finished successfully.",
    "gcloud services list --enabled": "NAME                              TITLE\ncompute.googleapis.com            Compute Engine API\nlogging.googleapis.com            Cloud Logging API\nmonitoring.googleapis.com         Cloud Monitoring API",
    "gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --flatten=\"quotas[]\" --format=\"table(quotas.metric,quotas.usage,quotas.limit)\"": "METRIC            USAGE  LIMIT\nCPUS              32.0   32.0\nDISKS_TOTAL_GB    96.0   2048.0\nIN_USE_ADDRESSES  0.0    8.0",
    "gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --format=\"value(quotas.metric)\"": "CPUS;DISKS_TOTAL_GB;IN_USE_ADDRESSES"
  },
  "tasks": [
    {
      "id": "proj",
      "prompt": "Confirme o Project ID ativo no gcloud.",
      "hint": "gcloud config get-value project",
      "accept": [
        "^gcloud config get-value project$"
      ],
      "success": "Projeto ativo confirmado: ecom-web-dev-4822."
    },
    {
      "id": "enable",
      "prompt": "Habilite a Compute Engine API no projeto ativo.",
      "hint": "gcloud services enable compute.googleapis.com",
      "accept": [
        "^gcloud services enable compute\\.googleapis\\.com$"
      ],
      "success": "Compute Engine API habilitada com sucesso."
    },
    {
      "id": "list",
      "prompt": "Liste todas as APIs habilitadas no projeto.",
      "hint": "gcloud services list --enabled",
      "accept": [
        "^gcloud services list --enabled$"
      ],
      "success": "APIs de compute, logging e monitoring confirmadas."
    },
    {
      "id": "quota",
      "prompt": "Inspecione o uso e o limite das cotas em europe-west4. Identifique a métrica que explica a falha ao iniciar a VM.",
      "hint": "gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --flatten=\"quotas[]\" --format=\"table(quotas.metric,quotas.usage,quotas.limit)\"",
      "accept": [
        "^gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --flatten=\"quotas\\[\\]\" --format=\"table\\(quotas\\.metric,quotas\\.usage,quotas\\.limit\\)\"$"
      ],
      "success": "O uso de CPUS está em 32 e o limite é 32. Compare os requisitos da VM com a cota esgotada antes de solicitar um aumento.",
      "diagnostics": [
        {
          "match": "^gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --format=\"value\\(quotas\\.metric\\)\"$",
          "why": "O comando mostra apenas os nomes. Compare o uso com o limite de cada cota regional."
        }
      ]
    }
  ]
}
```

## Pontos de atenção operacionais

- **Tratar "permission denied" e "API not enabled" como a mesma coisa.** Eles parecem parecidos com pressa. Leia primeiro o código do erro.
- **Usar a configuração errada.** Executar o `gcloud` contra um projeto de produção porque a configuração padrão nunca foi trocada é uma queda clássica de serviço. Dê nomes às configurações a partir dos projetos e confira com `gcloud config list`.
- **Pedir aumento de cota sem verificar o orçamento.** Uma cota maior permite mais gasto. Associe os pedidos a um alerta de orçamento (lição 1.2).
- **Ativar todas as APIs.** Cada API ativada amplia a superfície de ataque e o escopo de auditoria. Ative apenas o que você usa e use `disable_on_destroy` com cuidado no Terraform.
- **Compartilhar uma credencial de usuário baixada em um servidor de build.** Use uma conta de serviço vinculada à carga de trabalho (lição 4.2).
- **Conceder Owner para desbloquear uma tarefa.** Owner e Editor são papéis básicos amplos. Use um papel predefinido restrito à tarefa.

:::warning Não confunda ativação de API com permissões do IAM
Ativar `compute.googleapis.com` disponibiliza a API no projeto, mas usuários e contas de serviço ainda precisam dos papéis IAM adequados para chamar seus métodos. Por outro lado, ter `roles/compute.instanceAdmin.v1` resulta em um erro claro de serviço desativado até que a API seja ativada.
:::

:::predict Um colega recebe um erro `QUOTA_EXCEEDED` ao iniciar 16 VMs em `europe-west1`. Aumentar o papel IAM para Project Owner não resolve. Por quê?
As cotas limitam o consumo de recursos independentemente das permissões IAM. Verifique **IAM e administrador > Cotas e limites do sistema** (ou execute `gcloud compute regions describe europe-west1`) para descobrir qual métrica regional ou global atingiu o limite. Depois, solicite o aumento da cota ou distribua as cargas por outra região ou zona.
:::

:::exam-lens O que o exame testa
- Identifique um erro causado por uma API desativada, e não pelo IAM.
- Saiba ativar APIs pela CLI e onde ver a lista das ativadas.
- Decida entre solicitar um aumento de cota e mudar de região.
- Use configurações do gcloud para gerenciar vários projetos com segurança.
- Escolha concessões baseadas em grupos e com prazo para acessos de curto prazo.
:::
