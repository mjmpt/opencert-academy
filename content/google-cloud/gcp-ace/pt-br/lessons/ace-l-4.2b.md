---
id: ace-l-4.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.2]
lang: pt-br
title: "Personificação, Workload Identity Federation e autenticação sem chaves"
summary: "Substitua chaves de contas de serviço por personificação e Workload Identity Federation para CI/CD, outras nuvens e Pods do GKE."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/impersonating-service-accounts
    title: "Service account impersonation (Google Cloud)"
    checked: 2026-11-23
    expect: ["impersonat"]
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation (Google Cloud)"
    checked: 2026-11-23
    expect: ["workload identity federation"]
  - url: https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys
    title: "Best practices for managing service account keys (Google Cloud)"
    checked: 2026-11-23
    expect: ["key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Um pipeline do GitHub Actions faz implantações no Google Cloud usando uma chave de conta de serviço guardada como segredo do repositório. A chave tem dois anos e tem Editor na produção. Outra equipe roda um serviço na AWS que precisa ler um bucket do Cloud Storage, e um engenheiro de plataforma quer rodar o Terraform como uma conta de implantação sem nunca ter a chave dela. Você migra os três para autenticação sem chaves.
:::

## Impersonation e Workload Identity Federation

### Por que sem chaves

Uma chave é uma senha de longa duração para uma máquina. Quem tiver o arquivo é a conta de serviço, de qualquer lugar, sem segundo fator e muitas vezes sem expiração. As alternativas dão **credenciais de curta duração**, emitidas depois que a identidade é comprovada, e que expiram em minutos ou em uma hora. Credenciais que expiram são credenciais que não podem ser roubadas discretamente e reutilizadas meses depois.

### Personificação de conta de serviço

A **personificação** permite que um principal aja como uma conta de serviço ao pedir um token de acesso de curta duração para ela. O chamador precisa de `roles/iam.serviceAccountTokenCreator` na conta de serviço de destino (ou de permissões específicas, como `iam.serviceAccounts.getAccessToken`). Os logs de auditoria mostram tanto o chamador quanto a conta de serviço, o que ajuda na responsabilização. Esta é a forma recomendada para as pessoas executarem tarefas privilegiadas: a sua conta de usuário tem quase nenhuma permissão permanente, e você se personifica como uma conta de implantação apenas quando necessário.

Benefícios: nenhuma chave para vazar, a identidade da própria pessoa fica registrada, o acesso pode ser limitado por condições do IAM, e revogar o papel Token Creator remove o acesso de imediato. Um conceito relacionado são as **cadeias de delegação**, em que uma conta de serviço se personifica como outra, usadas com moderação.

### Workload Identity Federation

O **Workload Identity Federation** permite que cargas de trabalho fora do Google Cloud se autentiquem com credenciais do próprio provedor de identidade, e as troquem por tokens de curta duração do Google. Um **pool de identidades de workload** guarda as identidades externas, e um **provedor** dentro dele confia em uma fonte de identidade: AWS, Azure, um provedor OIDC (GitHub, GitLab, Kubernetes) ou um provedor SAML. O **mapeamento de atributos** copia as declarações do token externo para atributos do Google, e uma **condição de atributo** limita quais identidades externas são aceitas, como apenas um repositório e uma branch específicos do GitHub. A identidade federada então recebe papéis diretamente nos recursos ou se personifica como uma conta de serviço.

### Workload Identity Federation para GKE

Dentro do GKE, a mesma ideia permite que uma conta de serviço do Kubernetes represente um principal do IAM. Os Pods ganham acesso às APIs do Google sem arquivos de chave. Os papéis do IAM são concedidos a um identificador de principal que nomeia o projeto, o namespace e a conta de serviço do Kubernetes. Os clusters Autopilot já têm isso habilitado; nos clusters Standard, você o habilita no cluster e nos pools de nós.

### Workforce Identity Federation

Diferente dos anteriores, o **Workforce Identity Federation** permite que usuários humanos de um IdP externo, como o Microsoft Entra ID ou o Okta, entrem no Google Cloud sem contas Google. Mencioná-lo aqui mantém separados os dois nomes: a federação de workload é para máquinas, a de workforce é para pessoas.

### Verificando qual identidade uma carga usa

Quando uma carga de trabalho recebe "permission denied", primeiro confirme com qual identidade ela roda. No Compute Engine, os detalhes da instância mostram a conta de serviço associada; no Cloud Run, as configurações da revisão do serviço mostram a conta; no GKE com o Workload Identity Federation, verifique o mapeamento da conta de serviço do Kubernetes. Depois use o Policy Troubleshooter para esse principal e essa permissão. Muitos chamados de acesso surgem porque a carga usa uma identidade padrão em vez da pretendida.

## Trocar chaves estáticas por tokens curtos

Execute o Terraform como a conta de implantação, por personificação, sem chave:

```bash
gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --member="group:platform-engineers@retail.example" \
  --role="roles/iam.serviceAccountTokenCreator"

gcloud auth application-default login
export GOOGLE_IMPERSONATE_SERVICE_ACCOUNT=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
terraform plan
```

Ou por comando: `gcloud storage ls --impersonate-service-account=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com`.

Configure a federação para o GitHub Actions. Crie o pool e o provedor, restrinja-o a um único repositório e deixe essa identidade se personificar como a conta de implantação:

```bash
gcloud iam workload-identity-pools create github-pool --location=global --display-name="GitHub"

gcloud iam workload-identity-pools providers create-oidc github-provider \
  --location=global --workload-identity-pool=github-pool \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository=='retail/infra'"

gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --role="roles/iam.workloadIdentityUser" \
  --member="principalSet://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/attribute.repository/retail/infra"
```

O fluxo de trabalho então se autentica com o nome do provedor e da conta de serviço, sem nenhum segredo guardado:

```yaml
permissions:
  id-token: write
  contents: read
steps:
  - uses: google-github-actions/auth@v2
    with:
      workload_identity_provider: projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/providers/github-provider
      service_account: tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
```

Conceda a uma carga de trabalho da AWS acesso de leitura a um bucket criando um provedor AWS em um pool e uma vinculação que permite ao papel AWS correspondente se personificar como uma conta de serviço leitora. Gere o arquivo de configuração de credenciais para o cliente:

```bash
gcloud iam workload-identity-pools create-cred-config \
  projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/aws-pool/providers/aws-provider \
  --service-account=reader@ecom-data-dev-4823.iam.gserviceaccount.com \
  --aws --output-file=aws-wif-config.json
```

O arquivo não tem segredo algum, apenas instruções sobre como trocar a credencial da AWS. Para os Pods do GKE, conceda um papel diretamente à identidade do Kubernetes:

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --role="roles/storage.objectViewer" \
  --member="principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/ecom-web-prod-4821.svc.id.goog/subject/ns/shop/sa/catalog"
```

Por fim, exclua a chave antiga e bloqueie as novas com a política da organização da lição 4.2.

### Escolhendo o método

| Situação | Método |
|---|---|
| Pessoa precisa de mais direitos por pouco tempo | Personificação |
| CI/CD no GitHub, GitLab, Azure, AWS | Workload Identity Federation |
| Pod no GKE | Workload Identity Federation para GKE |
| Pessoas de outro IdP | Workforce Identity Federation |
| Ferramenta legada que só aceita chave | Último recurso, de curta duração e monitorada |

Registre no chamado a identidade que você encontrou e a permissão que faltava, para que a correção possa ser repetida em outros ambientes, como staging e produção.

Depois, feche o chamado com a correção.

```oca-lab
{
  "id": "ace-l-4-2b-keyless-auth",
  "type": "branch",
  "title": "Escolher autenticação sem chaves em vez de chaves de conta de serviço",
  "prompt": "Selecione o mecanismo recomendado de autenticação no Google Cloud para cada carga de trabalho.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Um pipeline GitHub Actions implanta serviços Cloud Run no Google Cloud. Como deve autenticar sem armazenar chaves JSON permanentes?",
      "choices": [
        {
          "label": "Workload Identity Federation (troca de tokens OIDC)",
          "next": "s2",
          "verdict": "best",
          "outcome": "Sem chaves estáticas",
          "explain": "O Workload Identity Federation troca tokens OIDC curtos do GitHub por credenciais temporárias."
        },
        {
          "label": "Baixar uma chave JSON de conta de serviço e colar em secrets",
          "verdict": "avoid",
          "outcome": "Risco de credencial permanente",
          "explain": "Chaves estáticas não expiram por padrão e aumentam o risco de vazamento."
        }
      ]
    },
    "s2": {
      "prompt": "Um desenvolvedor precisa executar temporariamente um terraform plan local com permissões de uma conta de deploy. Qual a opção mais segura?",
      "choices": [
        {
          "label": "Impersonation de conta de serviço (--impersonate-service-account)",
          "verdict": "best",
          "outcome": "Credenciais temporárias auditadas",
          "explain": "Conceda roles/iam.serviceAccountTokenCreator na conta alvo para impersonar sem baixar chaves."
        },
        {
          "label": "Compartilhar um arquivo JSON de chave via chat",
          "verdict": "avoid",
          "outcome": "Difícil de revogar",
          "explain": "Compartilhar chaves estáticas quebra a auditoria e facilita vazamentos."
        }
      ]
    }
  }
}
```

## Pontos de atenção operacionais

- **Federação sem condição de atributo.** Qualquer repositório no mesmo emissor poderia pedir tokens. Restrinja por repositório, branch ou assunto.
- **Conceder Token Creator a todos.** Isso equivale às permissões da conta de serviço. Conceda de forma restrita.
- **Confundir os papéis.** `serviceAccountUser` serve para associar ou executar como; `serviceAccountTokenCreator` serve para personificar.
- **Manter a chave antiga ativa depois da migração.** Exclua-a e confirme que ninguém a usa.
- **Usar o nome do pool no lugar do número do projeto.** Os identificadores de principal usam o número do projeto.
- **Tempo de vida longo para tokens federados.** Mantenha os padrões e sessões curtas.

:::warning Aplique iam.disableServiceAccountKeyCreation em toda a organização
Chaves JSON de contas de serviço gerenciadas pelo usuário não expiram por padrão e são uma fonte frequente de vazamento de credenciais quando são enviadas por engano ao Git ou compartilhadas em conversas. Aplique a restrição de política da organização `iam.disableServiceAccountKeyCreation` no nível da organização ou da pasta de produção e adote alternativas sem chaves.
:::

:::predict Um cluster Kubernetes existente que roda na AWS precisa ler datasets no Google BigQuery sem baixar uma chave JSON permanente do Google Cloud. Qual recurso do Google Cloud permite o acesso seguro entre nuvens?
Use **Workload Identity Federation**. Configure um Workload Identity Pool e um provider da AWS que confie no papel do AWS IAM; depois, associe esse principal federado a uma conta de serviço do Google Cloud com privilégio mínimo usando `roles/iam.workloadIdentityUser`.
:::

:::exam-lens O que o exame testa
- Substitua chaves de contas de serviço por personificação ou federação.
- Saiba o papel necessário para personificar e o papel para associar.
- Configure o Workload Identity Federation com uma condição de atributo.
- Escolha a federação de Workforce ou de Workload conforme quem ou o que se autentica.
- Use o Workload Identity Federation do GKE para os Pods.
:::
