---
id: ace-l-1.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.1]
lang: pt-br
title: "Hierarquia de recursos, projetos e políticas da organização"
summary: "Planeje a estrutura de organização, pastas e projetos, aplique proteções com a política da organização e entenda o que a herança significa para o acesso."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Google Cloud)"
    checked: 2026-11-23
    expect: ["resource hierarchy", "folders", "inherit"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Introduction to the Organization Policy Service (Google Cloud)"
    checked: 2026-11-23
    expect: ["constraints", "organization policy"]
  - url: https://cloud.google.com/resource-manager/docs/creating-managing-projects
    title: "Creating and managing projects (Google Cloud)"
    checked: 2026-11-23
    expect: ["project id", "project number"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Um varejista está migrando para o Google Cloud. Ele tem três departamentos (e-commerce, finanças e dados), e cada um precisa de um ambiente de desenvolvimento e um de produção. A área de segurança define três regras: nenhuma VM em produção pode ter IP externo, os recursos só podem ser criados em regiões da UE e todo engenheiro entra com uma identidade corporativa. Você é o primeiro engenheiro de nuvem do projeto e precisa transformar essas regras em uma estrutura e um conjunto de proteções antes que alguém crie uma VM.
:::

## Árvore de recursos e política de organização

### A hierarquia de recursos

Todo recurso do Google Cloud fica em uma árvore. No topo está o nó **organização**, que é vinculado a um domínio do Cloud Identity ou do Google Workspace. Abaixo dele ficam as **pastas** opcionais, que podem ser aninhadas. Abaixo delas ficam os **projetos**, e dentro dos projetos ficam os próprios recursos: VMs, buckets, conjuntos de dados, tópicos e assim por diante.

A árvore importa por dois motivos. Primeiro, **as políticas de permissão do IAM são herdadas**: um papel concedido em uma pasta se aplica a todos os projetos e recursos abaixo dela. Segundo, **as políticas da organização também são herdadas** do mesmo jeito. Você define uma regra uma vez em um nó alto, e ela vale em todos os níveis abaixo, a menos que um nó inferior seja explicitamente autorizado a substituí-la.

O projeto é a unidade à qual a maioria das coisas se vincula. Ele é o contêiner dos recursos, o lugar onde as APIs são ativadas, a unidade das cotas e, por padrão, a unidade vinculada a uma conta de faturamento. Um projeto tem três identificadores:

| Identificador | Quem define | Pode mudar? | Uso típico |
|---|---|---|---|
| Nome do projeto | Você | Sim | Rótulo legível no console |
| ID do projeto | Você (globalmente único) | Não, é permanente | Usado no gcloud, nas APIs e no Terraform |
| Número do projeto | Google | Não | Usado na conta de serviço do agente e em alguns nomes de membros do IAM |

O Google também descreve os projetos como o lugar em que você pode ver e excluir tudo como uma unidade só. Excluir um projeto inicia um encerramento e um período de recuperação, durante o qual o projeto ainda pode ser restaurado. Isso torna os projetos um limite claro para um ambiente, uma equipe ou uma aplicação.

### Como desenhar a estrutura

Não existe uma estrutura única correta, mas alguns padrões são comuns. Uma pasta por departamento, com subpastas `prod` e `dev`, mantém o acesso e as políticas fáceis de entender. Um projeto separado por ambiente e por aplicação evita um projeto compartilhado em que a cota ou a escolha de APIs de uma equipe afeta outra. Alguns projetos normalmente ficam fora das pastas das aplicações: um projeto de rede compartilhada (veja a lição 3.3), um projeto central de logs e um projeto central de monitoramento.

```
Organization: retail.example
  Folder: ecommerce
    Folder: prod        (project: ecom-web-prod-4821)
    Folder: dev         (project: ecom-web-dev-4822)
  Folder: finance
    Folder: prod
    Folder: dev
  Folder: shared-services
    Project: net-hub-prod
    Project: logging-central
```

Crie os componentes com o gcloud:

```bash
gcloud resource-manager folders create --display-name="ecommerce" --organization=ORG_ID
gcloud resource-manager folders create --display-name="prod" --folder=PARENT_FOLDER_ID
gcloud projects create ecom-web-prod-4821 --folder=PROD_FOLDER_ID --name="E-commerce web prod"
```

Se você não tem uma organização (uma conta Gmail gratuita não tem), os projetos ficam no topo, sem pai, e não há nada de que herdar. Políticas da organização e pastas exigem uma organização.

### Política da organização

O **Organization Policy Service** permite que um administrador defina **restrições** sobre como os recursos podem ser configurados. Uma restrição é uma regra como "nenhum IP externo em VMs". Uma política aplica uma restrição a um nó da hierarquia. A política da organização é separada do IAM: o IAM define quem pode fazer algo, e a política da organização define o que pode existir, independentemente de quem está pedindo. Um dono de projeto não consegue criar uma VM com IP externo se a restrição proibir isso.

Reconheça as restrições pelo propósito e pelo nome:

| Restrição | Efeito |
|---|---|
| `compute.vmExternalIpAccess` | Controla quais VMs podem ter IPs externos |
| `gcp.resourceLocations` | Limita os locais onde os recursos podem ser criados |
| `iam.disableServiceAccountKeyCreation` | Bloqueia a criação de chaves de conta de serviço gerenciadas pelo usuário |
| `compute.requireOsLogin` | Obriga o uso do OS Login nas VMs |
| `storage.uniformBucketLevelAccess` | Exige acesso uniforme no nível do bucket nos novos buckets |

As restrições são **booleanas** (ativa ou desativada) ou **de lista** (valores permitidos ou negados). Também existem restrições gerenciadas e personalizadas, mas no nível associate você precisa conhecer a ideia e os nomes mais comuns.

## Aplicar controles passo a passo

Aqui está o conjunto de regras do varejista, aplicado passo a passo.

1. Encontre o ID da sua organização e defina o projeto em que você está trabalhando:

```bash
gcloud organizations list
gcloud config set project ecom-web-prod-4821
```

2. Restrinja os locais de recursos à UE para toda a organização. O valor `in:eu-locations` é um grupo de valores mantido pelo Google:

```bash
cat > eu-only.yaml <<'EOF'
constraint: constraints/gcp.resourceLocations
listPolicy:
  allowedValues:
    - in:eu-locations
EOF
gcloud resource-manager org-policies set-policy eu-only.yaml --organization=ORG_ID
```

3. Negue IPs externos nas VMs de produção definindo a restrição de lista apenas nas pastas de produção:

```bash
cat > no-ext-ip.yaml <<'EOF'
constraint: constraints/compute.vmExternalIpAccess
listPolicy:
  allValues: DENY
EOF
gcloud resource-manager org-policies set-policy no-ext-ip.yaml --folder=PROD_FOLDER_ID
```

4. Verifique o que está em vigor em um projeto, incluindo o que ele herda:

```bash
gcloud resource-manager org-policies describe compute.vmExternalIpAccess --effective --project=ecom-web-prod-4821
```

O Terraform expressa a mesma intenção. O recurso `google_org_policy_policy` define uma restrição em um pai:

```hcl
resource "google_org_policy_policy" "no_external_ip" {
  name   = "folders/${var.prod_folder_id}/policies/compute.vmExternalIpAccess"
  parent = "folders/${var.prod_folder_id}"
  spec {
    rules {
      deny_all = "TRUE"
    }
  }
}
```

Depois dessas etapas, um desenvolvedor em um projeto de produção que executa `gcloud compute instances create` com um endereço externo recebe um erro de pré-condição não atendida que cita a restrição. Esse erro, e não uma negação do IAM, é a pista de que a política da organização está envolvida.

### Como ler uma pergunta sobre herança

A herança funciona de cima para baixo e se acumula. Se uma pasta concede `roles/viewer` a um grupo e o projeto concede `roles/editor` ao mesmo grupo, o grupo tem os dois papéis no projeto. Você não consegue remover uma permissão herdada em um nível inferior simplesmente omitindo-a. Você a restringe com uma **política de negação** (lição 4.1b) ou, para regras de configuração, com uma política da organização. Na política da organização, um filho pode herdar a política do pai, combiná-la com a dele ou substituí-la, dependendo de como a política foi escrita.

```oca-walkthrough
{
  "id": "ace-l-1-1-resource-hierarchy",
  "mode": "flow",
  "platform": "Google Cloud Resource Manager",
  "title": "Herança entre organização, pastas e projetos",
  "caption": "Como políticas IAM allow e restrições de política de organização fluem pela árvore de recursos.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "nodes": [
    {
      "id": "org",
      "label": "Organização",
      "sub": "retail.example"
    },
    {
      "id": "folder",
      "label": "Pasta",
      "sub": "ecommerce / prod"
    },
    {
      "id": "proj",
      "label": "Projeto",
      "sub": "ecom-web-prod-4821"
    },
    {
      "id": "res",
      "label": "Recursos",
      "sub": "VMs, Buckets, Datasets"
    }
  ],
  "steps": [
    {
      "label": "1. Controle na Organização",
      "note": "Restrições como gcp.resourceLocations=in:eu-locations na Organização valem para todas as pastas e projetos abaixo.",
      "activeNodes": [
        "org"
      ]
    },
    {
      "label": "2. Agrupamento em Pastas",
      "note": "Pastas prod aplicam compute.vmExternalIpAccess=DENY e agrupam papéis IAM por departamento.",
      "activeNodes": [
        "folder"
      ]
    },
    {
      "label": "3. Limite do Projeto",
      "note": "Projetos guardam APIs habilitadas, cotas e vínculo de faturamento. O Project ID é único e permanente.",
      "activeNodes": [
        "proj"
      ]
    },
    {
      "label": "4. Política efetiva",
      "note": "Cada VM ou bucket herda os papéis allow e políticas acima; confira com --effective.",
      "activeNodes": [
        "res"
      ]
    }
  ]
}
```

## Pontos de atenção operacionais

- **Tentar renomear o ID do projeto.** O ID é permanente. Se você escolheu um ruim, crie um novo projeto e migre. O nome do projeto pode ser editado a qualquer momento.
- **Resolver um problema de política com IAM.** Se a criação de uma VM falha por violação de restrição, adicionar papéis não vai ajudar. Você precisa de um administrador de política da organização para alterar a política ou de uma exceção baseada em tags.
- **Definir políticas projeto por projeto.** As políticas devem ficar na pasta ou na organização para que os novos projetos já estejam cobertos. Políticas por projeto são fáceis de esquecer.
- **Presumir que uma conta gratuita tem organização.** Pastas e políticas da organização só existem quando um domínio do Cloud Identity ou do Workspace foi verificado e o recurso de organização existe.
- **Conceder papéis a pessoas individualmente.** Use grupos, para que as pessoas entrem e saiam sem editar políticas. As políticas têm um limite de tamanho, e uma lista longa de usuários é difícil de auditar.
- **Esquecer o período de encerramento.** Um projeto excluído não desaparece imediatamente. Ele pode ser restaurado durante a janela de recuperação, o que é ao mesmo tempo uma rede de segurança e uma questão de conformidade.

:::exam-lens O que o exame testa
- Dado um requisito, decida se ele é resolvido pelo IAM (quem pode agir) ou pela política da organização (o que pode existir).
- Coloque uma proteção ou um papel no nó certo: organização para regras da empresa inteira, pasta para departamento ou ambiente, projeto para uma única carga de trabalho.
- Saiba quais identificadores de projeto são permanentes e quais podem mudar.
- Reconheça restrições comuns pelo propósito: IPs externos, locais de recursos, chaves de conta de serviço, OS Login.
- Explique como a herança afeta a política efetiva de um projeto.
:::
