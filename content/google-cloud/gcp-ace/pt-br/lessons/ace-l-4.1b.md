---
id: ace-l-4.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.1]
lang: pt-br
title: "Condições do IAM, políticas de negação, auditoria e controles no nível da organização"
summary: "Adicione condições e limites de tempo, bloqueie permissões com políticas de negação, audite as alterações de acesso e use a política da organização e os VPC Service Controls como barreiras extras."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/conditions-overview
    title: "IAM Conditions overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["condition"]
  - url: https://cloud.google.com/iam/docs/deny-overview
    title: "Deny policies (Google Cloud)"
    checked: 2026-11-23
    expect: ["deny"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["admin activity"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Introduction to the Organization Policy Service (Google Cloud)"
    checked: 2026-11-23
    expect: ["constraints"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Um consultor precisa de acesso aos logs de produção por exatamente duas semanas. A equipe de segurança quer garantir que ninguém, nem mesmo um Owner de projeto, consiga excluir o bucket central de auditoria. Um grupo de suporte deve conseguir reiniciar apenas as VMs que têm o rótulo `tier=web`. Depois de uma concessão equivocada no mês passado, você também precisa de uma forma de ver todas as alterações de IAM dos últimos 30 dias. Você usa condições, políticas de negação e logs de auditoria.
:::

## Condições IAM, políticas deny e auditoria

### Condições do IAM

Uma **condição do IAM** é uma expressão anexada a uma vinculação de papel. O papel se aplica apenas quando a condição é avaliada como verdadeira. As expressões usam a Common Expression Language (CEL) e podem verificar:

| Atributo | Exemplo de uso |
|---|---|
| `request.time` | Acesso que começa ou expira em uma data, ou só em horário comercial |
| `resource.name` | Limitar a recursos com um prefixo de nome |
| `resource.type` | Limitar a um tipo de recurso |
| `resource.service` | Limitar a um serviço |
| Tags de recursos | Limitar a recursos que têm uma determinada tag (`resource.matchTag`) |

As condições são suportadas por muitos, mas não por todos os serviços e tipos de papel. Os papéis básicos não oferecem condições em todos os recursos. A versão da política precisa ser 3 para carregar condições, o que os comandos do gcloud definem automaticamente quando você adiciona vinculações condicionais.

### Tags e rótulos

Os **rótulos** são metadados de chave-valor usados para filtragem e relatórios de custo. Eles **não** são uma fronteira de segurança e não podem ser usados em condições do IAM. As **tags** são recursos separados, anexados à hierarquia da organização, da pasta ou do projeto. As tags participam das condições do IAM e das políticas da organização, o que as torna a ferramenta certa para "apenas VMs marcadas como web". Escolha tags para controle de acesso, e rótulos para custo e organização.

### Políticas de negação

Uma **política de negação do IAM** lista permissões que os principais não podem usar, independentemente do que as políticas de permissão digam. A negação é avaliada **antes** da permissão, então uma negação vence. Você pode limitar uma regra de negação com condições e adicionar **exceções** para principais nomeados. As políticas de negação são anexadas a organizações, pastas e projetos e são gerenciadas com `gcloud iam policies`. Use-as como barreiras: bloquear a exclusão de buckets de auditoria, bloquear a desativação de serviços de segurança ou bloquear a criação de recursos expostos ao público, exceto para um grupo de emergência (break-glass). As políticas de limite de acesso de principais acrescentam outra camada, limitando quais recursos um conjunto de principais pode acessar.

### Avaliando o acesso

Para uma requisição, o IAM verifica, nesta ordem: a política da organização (para regras de configuração), as políticas de negação, os limites de acesso de principais e as políticas de permissão, incluindo as condições. O acesso só é concedido se nenhuma negação corresponder e uma permissão corresponder. A regra mental é **negação primeiro, depois permissão**.

### Auditando o IAM

Os **logs de auditoria Admin Activity** registram cada alteração de política (`SetIamPolicy`) com quem fez, a hora e a política antiga e a nova. Os logs Data Access, se ativados, registram leituras de dados do IAM. Use alertas baseados em logs para alterações sensíveis, como novas concessões de Owner ou criação de chaves de conta de serviço. O **Policy Analyzer** pesquisa quem tem acesso a quê, incluindo o acesso herdado e a associação a grupos. O **Security Command Center** pode sinalizar um IAM permissivo demais.

### Revisando o acesso com regularidade

As condições e as políticas de negação são poderosas, então revise-as como qualquer outro acesso. As ferramentas de Policy Intelligence, como o IAM Recommender, sugerem remover papéis que os principais não usaram, e o Policy Troubleshooter explica por que um principal tem ou não uma permissão. Agende uma revisão trimestral dos papéis de alto privilégio e de cada política de negação, e registre as mudanças no log de alterações.

## Aplicar controles temporais e negação explícita

Conceda ao consultor acesso de visualização aos logs por duas semanas. A condição faz a vinculação expirar automaticamente:

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="user:consultant@partner.example" --role="roles/logging.viewer" \
  --condition='expression=request.time < timestamp("2026-12-07T00:00:00Z"),title=consultant-until-dec7,description=Temporary access for audit support'
```

Limite o grupo de suporte a VMs com a tag `tier=web`. Primeiro, a chave e o valor da tag existem na organização, depois a vinculação usa uma condição:

```bash
gcloud resource-manager tags keys create tier --parent=organizations/ORG_ID
gcloud resource-manager tags values create web --parent=ORG_ID/tier

gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="group:support@retail.example" --role="roles/compute.instanceAdmin.v1" \
  --condition='expression=resource.matchTag("ORG_ID/tier","web"),title=web-vms-only'
```

Crie uma política de negação que impeça todos, exceto o grupo de segurança, de excluir buckets cujo nome começa com `retail-audit-`:

```bash
cat > deny-audit.json <<'EOF'
{
  "displayName": "Protect audit buckets",
  "rules": [{
    "denyRule": {
      "deniedPrincipals": ["principalSet://goog/public:all"],
      "exceptionPrincipals": ["principalSet://goog/group/security-admins@retail.example"],
      "deniedPermissions": ["storage.googleapis.com/buckets.delete"],
      "denialCondition": {
        "expression": "resource.matchTag('ORG_ID/protect','audit')",
        "title": "audit buckets"
      }
    }
  }]
}
EOF
gcloud iam policies create protect-audit --attachment-point=cloudresourcemanager.googleapis.com/organizations/ORG_ID \
  --kind=denypolicies --policy-file=deny-audit.json
```

As strings exatas de principal e de permissão seguem a documentação das políticas de negação, então confira a referência de permissões do IAM para o nome correto da permissão antes de aplicar.

Revise todas as alterações de IAM dos últimos 30 dias:

```bash
gcloud logging read 'protoPayload.methodName="SetIamPolicy" AND timestamp>="2026-10-24T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=50 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

Pergunte ao Policy Analyzer quem pode excluir o bucket de auditoria:

```bash
gcloud asset analyze-iam-policy --organization=ORG_ID \
  --full-resource-name=//storage.googleapis.com/projects/_/buckets/retail-audit-archive \
  --permissions=storage.buckets.delete
```

### Organizando os controles em camadas

| Camada | Pergunta que responde |
|---|---|
| Política de permissão com condições | Quem pode fazer o quê, quando e em quais recursos |
| Política de negação | O que é proibido, aconteça o que acontecer |
| Política da organização | Quais configurações podem existir |
| VPC Service Controls | De qual perímetro os dados podem sair |
| Logs de auditoria | O que realmente aconteceu |

Os VPC Service Controls (tema do curso PCA) criam um **perímetro** em volta de serviços como BigQuery e Cloud Storage, para que os dados não possam ser copiados para projetos fora dele, mesmo por usuários com um IAM válido.

```oca-lab
{
  "id": "ace-l-4-1b-iam-deny",
  "type": "policy",
  "title": "Avaliação de precedência em políticas IAM Deny",
  "prompt": "Garanta que a exclusão do bucket prod-ledger seja bloqueada por Deny explícito mesmo com papel Allow amplo, mantendo leituras permitidas.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "rules": [
    {
      "id": "allow-proj-editor",
      "effect": "ALLOW",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "enabled": true
    },
    {
      "id": "deny-prod-delete",
      "effect": "DENY",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "enabled": false
    },
    {
      "id": "allow-read-ledger",
      "effect": "ALLOW",
      "subject": "group:platform-ops",
      "action": "storage.objects.get",
      "resource": "bucket/prod-ledger",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Excluir bucket prod-ledger",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "expect": "DENY",
      "explain": "Habilite a política Deny explícita: Deny sempre prevalece sobre Allow."
    },
    {
      "label": "Ler objetos em prod-ledger",
      "subject": "group:platform-ops",
      "action": "storage.objects.get",
      "resource": "bucket/prod-ledger",
      "expect": "ALLOW",
      "explain": "Deny direcionado bloqueia exclusão sem interromper leituras."
    }
  ]
}
```

## Pontos de atenção operacionais

- **Usar rótulos em condições do IAM.** Eles não são suportados. Use tags.
- **Esquecer que a negação substitui a permissão.** Uma exceção precisa ser listada explicitamente.
- **Condições em serviços sem suporte.** A vinculação vai falhar ou não se aplicar como você espera. Confira os tipos de recurso suportados.
- **Acesso temporário sem expiração.** Ele vira permanente por descuido. Use `request.time`.
- **Nenhum alerta sobre `SetIamPolicy`.** Concessões perigosas passam despercebidas.
- **Trancar-se para fora com uma negação ampla.** Mantenha uma exceção de emergência e teste com um escopo pequeno.

:::warning Uma política explícita de negação sempre prevalece sobre qualquer permissão Allow
Mesmo que um usuário herde `roles/owner` ou `roles/editor` de uma pasta ou organização, uma **política IAM Deny** correspondente bloqueia a permissão negada sem exceção. Defina o escopo das políticas de negação com cuidado, usando **IAM Conditions** ou **exceções de principal**, para que contas de emergência break-glass mantenham acesso de recuperação.
:::

:::predict Um prestador precisa de `roles/compute.instanceAdmin.v1` em um projeto estritamente durante uma janela de migração de fim de semana. O acesso deve expirar automaticamente na segunda-feira às 09:00 UTC, sem limpeza manual. Qual recurso do IAM aplica esse prazo?
Associe o papel IAM a uma **IAM Condition** com uma expressão temporal (`request.time < timestamp("2027-01-01T09:00:00Z")`) para que o acesso expire automaticamente no horário configurado.
:::

:::exam-lens O que o exame testa
- Adicione uma condição limitada por tempo ou por recurso a uma vinculação de papel.
- Explique negação primeiro e depois permissão, e quando as políticas de negação são a ferramenta certa.
- Distinga tags (segurança) de rótulos (organização e custo).
- Audite as alterações de IAM pelos logs Admin Activity e pelo Policy Analyzer.
- Coloque a política da organização e os perímetros por cima do IAM.
:::
