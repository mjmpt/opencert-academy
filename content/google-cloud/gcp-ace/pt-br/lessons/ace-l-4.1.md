---
id: ace-l-4.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.1]
lang: pt-br
title: "Fundamentos do IAM: principais, papéis, políticas e menor privilégio"
summary: "Conceda acesso com políticas de permissão: principais, papéis básicos, predefinidos e personalizados, herança e os comandos para ler e alterar políticas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy", "principal"]
  - url: https://cloud.google.com/iam/docs/roles-overview
    title: "Roles and permissions (Google Cloud)"
    checked: 2026-11-23
    expect: ["basic", "predefined", "custom"]
  - url: https://cloud.google.com/iam/docs/granting-changing-revoking-access
    title: "Grant, change and revoke access (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy"]
  - url: https://cloud.google.com/iam/docs/recommender-overview
    title: "IAM Recommender overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["recommender"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Um novo analista de dados precisa executar consultas em um projeto e ler arquivos de um bucket. O primeiro pedido do gerente é "só deixa ele como Editor". Uma auditoria no trimestre passado encontrou seis pessoas com Owner na produção e um prestador de serviço que ainda tinha acesso oito meses depois de sair. Você concede exatamente o que o analista precisa e define um padrão que evita os problemas apontados pela auditoria.
:::

## Principals, papéis IAM e herança

### O modelo do IAM

O Identity and Access Management responde a uma pergunta: **quem** pode fazer **o quê** em **qual recurso**. Uma **política de permissão** é anexada a um recurso (organização, pasta, projeto ou um recurso específico de um serviço, como um bucket) e contém **vinculações**. Uma vinculação associa um **papel** a uma lista de **principais**. Um **papel** é um conjunto de **permissões**, e uma permissão como `storage.objects.get` é o que a API verifica.

Os principais incluem:

| Principal | Observações |
|---|---|
| Conta Google (usuário) | A identidade Google de uma pessoa |
| Grupo do Google | Preferido para acesso humano |
| Conta de serviço | Uma identidade para cargas de trabalho (lição 4.2) |
| Domínio do Cloud Identity ou do Workspace | Todas as pessoas do domínio |
| Identidades de pools de identidade de workforce e de workload | Identidades externas por federação |
| `allUsers`, `allAuthenticatedUsers` | Qualquer pessoa, ou qualquer pessoa com uma conta Google. Raramente apropriado |

### Tipos de papel

| Tipo | Descrição | Orientação |
|---|---|---|
| **Básicos** (Owner, Editor, Viewer) | Papéis muito amplos que abrangem a maioria dos serviços | Evite em produção |
| **Predefinidos** | Papéis granulares mantidos pelo Google para um serviço, por exemplo `roles/storage.objectViewer` | Escolha padrão |
| **Personalizados** | Papéis que você define a partir de um conjunto escolhido de permissões, no nível do projeto ou da organização | Quando nenhum papel predefinido serve, aceitando a manutenção |

Os papéis predefinidos são atualizados pelo Google conforme os serviços evoluem. Os personalizados não são, então uma nova permissão necessária para um recurso precisa ser adicionada por você. Os papéis personalizados têm um estágio de lançamento e um limite de número de permissões.

### Herança

As políticas são **herdadas de cima para baixo**: um papel concedido em uma organização se aplica a todas as pastas, projetos e recursos abaixo dela. O acesso efetivo é a união das políticas do recurso até a organização. A forma de dar menos acesso é conceder em um nível mais baixo, e não tentar subtrair em um nível inferior. Use as **políticas de negação do IAM** (lição 4.1b) para bloquear permissões explicitamente.

### Ferramentas de menor privilégio

O **IAM Recommender** sugere remover papéis que um principal não usou nos últimos 90 dias, e mostra papéis de substituição que cobrem o uso observado. O **Policy Troubleshooter** explica por que um principal pode ou não executar uma ação. O **Policy Analyzer** responde "quem tem acesso a este recurso" e "o que este usuário consegue acessar". Os logs de auditoria Admin Activity registram cada alteração de política.

### Onde os papéis podem ser concedidos

As políticas de permissão do IAM podem ser anexadas à organização, à pasta, ao projeto e a muitos níveis de recursos individuais, como um bucket do Cloud Storage ou um tópico do Pub/Sub. As políticas são herdadas de cima para baixo: um papel concedido em uma pasta se aplica a todos os projetos dela. Conceda no nível mais baixo que atenda à necessidade, e prefira grupos a usuários individuais, para que entradas e saídas sejam tratadas em um só lugar.

## Conceder menor privilégio na hierarquia

Dê ao analista apenas o direito de consultar o BigQuery em um projeto e de ler um bucket. Use um grupo, para que o próximo analista entre no grupo em vez de exigir mudança na política:

```bash
gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.jobUser"

gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.dataViewer"

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="group:data-analysts@retail.example" --role="roles/storage.objectViewer"
```

`roles/bigquery.jobUser` permite que o grupo execute jobs de consulta, e `roles/bigquery.dataViewer` permite que ele leia os dados das tabelas. Nenhum dos dois permite alterar conjuntos de dados. Confira o que foi definido:

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" \
  --filter="bindings.members:group:data-analysts@retail.example" \
  --format="table(bindings.role)"
```

Descubra por que um usuário está negado. O Policy Troubleshooter está no console, e a CLI oferece a mesma verificação:

```bash
gcloud policy-troubleshoot iam //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 \
  --principal-email=ana@retail.example --permission=bigquery.jobs.create
```

Veja o conteúdo dos papéis antes de escolher:

```bash
gcloud iam roles describe roles/bigquery.dataViewer --format="value(includedPermissions)"
gcloud iam list-testable-permissions //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 --filter="name:bigquery.jobs"
```

Crie um papel personalizado só quando for necessário. Defina as permissões em YAML e crie o papel no projeto:

```bash
cat > analyst-role.yaml <<'EOF'
title: "Report Runner"
description: "Run queries and view results, no writes"
stage: GA
includedPermissions:
- bigquery.jobs.create
- bigquery.tables.getData
- bigquery.tables.get
- bigquery.datasets.get
EOF
gcloud iam roles create reportRunner --project=ecom-data-dev-4823 --file=analyst-role.yaml
```

Revogue o acesso quando alguém sair, removendo a pessoa do grupo, e revise os papéis com o Recommender:

```bash
gcloud recommender recommendations list --project=ecom-data-dev-4823 --location=global \
  --recommender=google.iam.policy.Recommender --format="table(name,primaryImpact.category,stateInfo.state)"
```

No Terraform, prefira `google_project_iam_member` (adiciona um membro) a `google_project_iam_binding` (substitui todos os membros do papel), e nunca use `google_project_iam_policy`, a menos que você gerencie a política inteira, porque ele pode bloquear o seu próprio acesso.

### Evitando os problemas da auditoria

| Problema apontado | Correção |
|---|---|
| Seis Owners em produção | Use papéis predefinidos por meio de grupos; mantenha uma ou duas contas Owner de emergência (break-glass) sob monitoramento |
| Ex-prestador de serviço ainda com acesso | Remova do grupo pelo ciclo de vida das identidades; use condições com expiração para acesso temporário |
| Concessões individuais em todos os lugares | Conceda a grupos e gerencie os membros no provedor de identidade |
| Papéis nunca revisados | Agende revisões com o Recommender e o Policy Analyzer |

Registre cada concessão com a referência de um chamado, para que as revisões futuras possam ver por que um grupo tem um papel e quem aprovou.

```oca-lab
{
  "id": "ace-l-4-1-iam-least-priv",
  "type": "policy",
  "title": "Auditoria de menor privilégio no Cloud IAM",
  "prompt": "Habilite apenas as associações mínimas para que o grupo CI leia objetos em staging e veja logs, bloqueando exclusão e setIamPolicy.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "rules": [
    {
      "id": "iam-obj-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-log-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "enabled": false
    },
    {
      "id": "iam-legacy-admin",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-deny-owner",
      "effect": "DENY",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Ler artefato no bucket staging",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "expect": "ALLOW",
      "explain": "Storage Object Viewer permite ler objetos em staging-artifacts."
    },
    {
      "label": "Ver entradas no Cloud Logging",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "expect": "ALLOW",
      "explain": "Habilite Logs Viewer (logging.logEntries.list) para diagnóstico."
    },
    {
      "label": "Excluir artefato em staging",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "expect": "DENY",
      "explain": "Remova a permissão legada ampla de exclusão."
    },
    {
      "label": "Modificar política IAM do projeto",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "expect": "DENY",
      "explain": "Nunca conceda setIamPolicy a grupos somente leitura."
    }
  ]
}
```

## Pontos de atenção operacionais

- **Conceder Editor para desbloquear alguém.** Ele abrange quase todos os serviços. Encontre o papel predefinido específico.
- **Conceder na organização quando a necessidade é um único projeto.** A herança espalha a concessão para tudo.
- **Presumir que uma concessão em um nível inferior pode reduzir o acesso.** As políticas de permissão apenas adicionam.
- **Usar `allAuthenticatedUsers`.** Isso significa qualquer pessoa com qualquer conta Google, e não a sua empresa.
- **Substituir uma vinculação de papel inteira.** O `set-iam-policy` e as vinculações do Terraform podem remover membros que você esqueceu.
- **Papéis personalizados com permissões desatualizadas.** Revise-os quando os serviços mudarem.

:::warning Papéis básicos (Owner, Editor, Viewer) são amplos demais para produção
Prefira **papéis predefinidos**, como `roles/storage.objectViewer` ou `roles/logging.logWriter`, limitados ao recurso ou projeto necessário. Reserve **papéis personalizados** para exceções restritas sem um papel predefinido adequado e conceda papéis IAM a **Google Groups**, em vez de e-mails de usuários individuais.
:::

:::predict Um desenvolvedor tem `roles/viewer` no nível da pasta e recebe `roles/storage.objectAdmin` em um bucket de desenvolvimento dentro de um projeto dessa pasta. Quais permissões efetivas ele tem nesse bucket?
As políticas IAM de permissão são **aditivas e herdadas para baixo na hierarquia**. Ele recebe a união de `roles/viewer` (herdado da pasta) e `roles/storage.objectAdmin` (concedido no bucket).
:::

:::exam-lens O que o exame testa
- Escolha o papel predefinido mais restrito que atenda a um requisito.
- Decida o nível certo na hierarquia para uma concessão.
- Explique a herança e a união das políticas.
- Use o Policy Troubleshooter e o Recommender para entender e reduzir o acesso.
- Escolha papéis personalizados apenas quando nenhum papel predefinido servir.
:::
