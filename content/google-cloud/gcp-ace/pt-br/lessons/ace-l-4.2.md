---
id: ace-l-4.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.2]
lang: pt-br
title: "Contas de serviço: tipos, papéis e como associá-las às cargas de trabalho"
summary: "Crie e use contas de serviço corretamente: contas gerenciadas pelo usuário e contas padrão, associação a VMs, Cloud Run e GKE, e concessão de papéis com menor privilégio."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/service-account-overview
    title: "Service accounts overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["service account"]
  - url: https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys
    title: "Best practices for managing service account keys (Google Cloud)"
    checked: 2026-11-23
    expect: ["key"]
  - url: https://cloud.google.com/iam/docs/roles-overview
    title: "Roles and permissions (Google Cloud)"
    checked: 2026-11-23
    expect: ["basic", "predefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Um job noturno em uma VM exporta dados para o Cloud Storage, e funciona porque a VM usa a conta de serviço padrão do Compute Engine, que tem o papel de Editor no projeto. Uma varredura sinalizou a conta como superprivilegiada, e o notebook de um desenvolvedor contém uma chave JSON baixada dela. Você substitui a configuração por uma conta de serviço dedicada, com papéis mínimos e sem chaves.
:::

## Tipos de contas de serviço e vinculação

### O que é uma conta de serviço

Uma **conta de serviço** é uma identidade para uma aplicação ou carga de trabalho, não para uma pessoa. Ela tem um e-mail como `export-job@PROJECT_ID.iam.gserviceaccount.com`. Duas coisas importam: a conta de serviço é um **principal** (você lhe concede papéis em recursos), e é um **recurso** (você concede a pessoas papéis sobre ela, como a permissão para executar cargas de trabalho como ela ou para se personificar).

Tipos:

| Tipo | Descrição |
|---|---|
| Gerenciada pelo usuário | Criada por você. A melhor prática para cargas de trabalho |
| Padrão | Criada automaticamente para alguns serviços (Compute Engine, App Engine). Costuma ter Editor por padrão, dependendo das configurações da política da organização |
| Gerenciada pelo Google (agentes de serviço) | Usada pelos serviços do Google para agir em seu nome, com nomes como `service-PROJECT_NUMBER@...`. Gerenciada pelo Google |

### Associando uma conta de serviço

As cargas de trabalho no Google Cloud recebem credenciais por **associação**: uma VM, um serviço do Cloud Run, uma Cloud Run function, um pool de nós do GKE ou um Pod (com o Workload Identity Federation for GKE) roda como uma conta de serviço, e as bibliotecas de cliente obtêm tokens de curta duração do **servidor de metadados**, sem arquivo de chave. Para associar uma conta de serviço a um recurso, quem o cria precisa do papel **Service Account User** (`roles/iam.serviceAccountUser`) sobre essa conta. Essa permissão de "agir como" impede que pessoas usem contas de serviço poderosas que não deveriam usar.

### Chaves

Uma **chave de conta de serviço** é uma credencial baixável que funciona em qualquer lugar e não expira por padrão. As chaves vazam para repositórios e notebooks, e são uma causa principal de violações na nuvem. Prefira a associação, a **personificação** ou o **Workload Identity Federation** (lição 4.2b). A política da organização `iam.disableServiceAccountKeyCreation` bloqueia a criação de chaves, e `iam.serviceAccountKeyExpiryHours` pode limitar a validade delas. Se uma chave for inevitável, faça a rotação, guarde-a no Secret Manager e monitore o uso.

### Concedendo papéis

Os papéis são concedidos a uma conta de serviço como a qualquer principal, no recurso mais restrito. Para o job de exportação: `roles/storage.objectCreator` em um único bucket. Conceder papéis **sobre** a conta de serviço a outras pessoas controla quem pode usá-la:

| Papel sobre a conta de serviço | Permite |
|---|---|
| `roles/iam.serviceAccountUser` | Associar a conta a recursos e executar como ela |
| `roles/iam.serviceAccountTokenCreator` | Criar tokens, personificar a conta |
| `roles/iam.serviceAccountAdmin` | Gerenciar a própria conta de serviço |
| `roles/iam.serviceAccountKeyAdmin` | Gerenciar chaves |

Desative em vez de excluir quando não tiver certeza: uma conta desativada para de funcionar e pode ser reativada, enquanto uma conta excluída só pode ser restaurada por um curto período.

### Nomeação e responsabilidade

Dê a cada conta de serviço um nome e uma descrição claros, que digam qual carga de trabalho a usa e quem é o responsável, por exemplo "runtime da orders-api, responsável: equipe de pagamentos". Use uma conta de serviço por carga de trabalho, em vez de compartilhar uma entre muitos serviços, para que as permissões fiquem restritas e os logs de auditoria mostrem qual carga agiu. Desative as contas de serviço que não são mais usadas antes de excluí-las, o que permite verificar antes se algo vai quebrar.

## Associar identidades dedicadas ao compute

Crie uma conta dedicada para o job de exportação e dê a ela um único papel restrito:

```bash
gcloud iam service-accounts create export-job \
  --display-name="Nightly export job" --project=ecom-data-dev-4823

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="serviceAccount:export-job@ecom-data-dev-4823.iam.gserviceaccount.com" \
  --role="roles/storage.objectCreator"
```

Permita que o engenheiro que cria VMs associe esta conta, e nada além disso:

```bash
gcloud iam service-accounts add-iam-policy-binding \
  export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --member="group:data-engineers@retail.example" --role="roles/iam.serviceAccountUser"
```

Associe-a à VM. Substitua a conta padrão e o escopo amplo:

```bash
gcloud compute instances set-service-account export-vm --zone=europe-west4-a \
  --service-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --scopes=cloud-platform
```

A VM precisa estar parada antes que você altere a conta de serviço. Encontre e remova as concessões excessivas da conta padrão, depois liste as chaves de uma conta de serviço e exclua as desnecessárias:

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" --filter="bindings.members:*compute@developer.gserviceaccount.com" \
  --format="table(bindings.role)"
gcloud iam service-accounts keys list --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
gcloud iam service-accounts keys delete KEY_ID --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
```

Bloqueie a criação de chaves em toda a organização, com uma exceção para um projeto nomeado, se for realmente necessário:

```bash
gcloud resource-manager org-policies enable-enforce iam.disableServiceAccountKeyCreation --organization=ORG_ID
```

A forma com Terraform:

```hcl
resource "google_service_account" "export" {
  account_id   = "export-job"
  display_name = "Nightly export job"
}

resource "google_storage_bucket_iam_member" "export_writer" {
  bucket = "retail-exports-dev"
  role   = "roles/storage.objectCreator"
  member = "serviceAccount:${google_service_account.export.email}"
}
```

Use o IAM Recommender para contas de serviço para encontrar as que não são usadas. A métrica `iam.googleapis.com/serviceAccount/authn_events_count` e o Activity Analyzer mostram quando uma conta se autenticou pela última vez, o que embasa a desativação das obsoletas.

### Escolhendo como uma carga de trabalho recebe credenciais

| Onde a carga roda | Método preferido |
|---|---|
| VM, Cloud Run, functions, nó do GKE | Conta de serviço gerenciada pelo usuário, associada |
| Pod do GKE | Workload Identity Federation for GKE |
| Sistema de CI fora do Google Cloud | Workload Identity Federation |
| Teste de desenvolvedor | Personificação, ou credenciais de usuário |
| Qualquer outro caso sem alternativa | Chave no Secret Manager, vida curta, monitorada |

Mantenha essa informação de responsabilidade na descrição da conta de serviço e no inventário da equipe, e revise-a sempre que uma equipe ou uma carga de trabalho mudar.

Os responsáveis devem confirmar isso uma vez por ano.

## Pontos de atenção operacionais

- **Manter a conta de serviço padrão do Compute Engine com Editor.** Substitua-a por uma dedicada.
- **Usar uma conta de serviço para muitas cargas de trabalho.** Um comprometimento então alcança tudo. Use uma por carga de trabalho.
- **Conceder `serviceAccountUser` no nível do projeto.** Qualquer pessoa passa a executar como qualquer conta do projeto. Conceda em contas específicas.
- **Enviar um arquivo de chave para um repositório.** Faça a rotação imediatamente, remova-o do histórico e migre para autenticação sem chaves.
- **Excluir uma conta de serviço ainda em uso.** As cargas de trabalho falham. Desative primeiro e observe.
- **Tratar os agentes de serviço como se fossem seus para editar.** O Google os gerencia, e remover os papéis deles quebra os serviços.

:::warning Nunca dependa da conta de serviço padrão do Compute Engine em produção
Historicamente, as contas de serviço padrão do Compute Engine e do App Engine recebiam automaticamente o papel **Editor (`roles/editor`)**, amplo demais, a menos que uma política da organização desativasse esse comportamento. Sempre crie uma **conta de serviço dedicada e gerenciada pelo usuário** para cada carga de trabalho e conceda somente os papéis predefinidos necessários à aplicação.
:::

:::predict Uma VM web precisa ler arquivos de um único bucket do Cloud Storage (`gs://app-static-eu`) e gravar logs. Qual é a configuração de identidade mais simples e adequada?
Crie uma conta de serviço dedicada, por exemplo, `web-reader@PROJECT.iam.gserviceaccount.com`, associe-a à VM e conceda `roles/storage.objectViewer` **somente nesse bucket**, além de `roles/logging.logWriter` no projeto.
:::

:::exam-lens O que o exame testa
- Crie uma conta de serviço e conceda papéis com escopo restrito.
- Associe contas de serviço a VMs, Cloud Run e GKE, e saiba os papéis necessários para associar.
- Explique por que as chaves são arriscadas e o que as substitui.
- Diferencie contas padrão, gerenciadas pelo usuário e de agentes de serviço.
- Use a política da organização para bloquear a criação de chaves.
:::
