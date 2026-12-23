---
id: ace-l-1.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.2]
lang: pt-br
title: "Contas de faturamento e vinculação de projetos"
summary: "Entenda as contas de faturamento, os perfis de pagamento, os papéis necessários para vincular projetos e como os custos são associados aos projetos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/billing/docs/concepts
    title: "Billing concepts (Google Cloud)"
    checked: 2026-11-23
    expect: ["billing account", "payments profile"]
  - url: https://cloud.google.com/billing/docs/how-to/modify-project
    title: "Enable, disable, or change billing for a project (Google Cloud)"
    checked: 2026-11-23
    expect: ["billing account"]
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Google Cloud)"
    checked: 2026-11-23
    expect: ["resource hierarchy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
As finanças perguntam por que um projeto novo não consegue criar nenhuma VM: o console diz que o faturamento não está ativado. Na mesma reunião, eles querem saber qual departamento causou o pico do mês passado e quem tem permissão para mover projetos entre as duas contas de faturamento da empresa. Você precisa explicar como as contas de faturamento se relacionam com os projetos e quem pode alterar essa relação.
:::

## Tipos de conta de faturamento e vínculos

### Conta de faturamento e perfil de pagamento

Uma **conta do Cloud Billing** guarda o meio de pagamento e recebe as cobranças dos projetos vinculados a ela. Ela é um recurso próprio, não um projeto. Ela está ligada a um **perfil de pagamento**, que armazena o nome legal, o endereço e os instrumentos de pagamento. Um mesmo perfil de pagamento pode atender a várias contas de faturamento, e uma conta de faturamento pode pagar por muitos projetos.

Para a maioria das pessoas existem dois tipos de conta de faturamento. Uma conta **self-serve** paga por cartão ou débito direto e é cobrada automaticamente. Uma conta **faturada** é paga por fatura e é configurada pela área comercial. O exame não pede com muita frequência que você escolha um tipo em um cenário; ele pergunta como os papéis e os vínculos funcionam.

### Um projeto, uma conta de faturamento

Um projeto está vinculado a **no máximo uma** conta de faturamento por vez, e uma conta de faturamento pode ter muitos projetos. Sem vínculo (ou com uma conta encerrada), o projeto ainda pode existir, mas os serviços pagos param de funcionar. Os recursos do nível gratuito e o crédito de teste gratuito também exigem que o vínculo esteja ativo. Se a conta de faturamento for encerrada ou suspensa, os projetos vinculados a ela deixam de usar recursos pagos, e um recurso pode ser desligado após um período de carência.

Você pode alterar o vínculo a qualquer momento, mas quem faz isso precisa de direitos nos dois lados: permissão para alterar o faturamento no projeto e permissão para vincular projetos na conta de faturamento.

### Papéis de faturamento

| Papel | Escopo | Permite |
|---|---|---|
| Billing Account Administrator (`roles/billing.admin`) | Conta de faturamento | Gerenciar tudo, inclusive o IAM da conta |
| Billing Account User (`roles/billing.user`) | Conta de faturamento | Vincular projetos à conta |
| Billing Account Viewer (`roles/billing.viewer`) | Conta de faturamento | Ver custos e uso |
| Project Billing Manager (`roles/billing.projectManager`) | Projeto ou organização | Vincular e desvincular a conta de faturamento do projeto |
| Billing Account Creator (`roles/billing.creator`) | Organização | Criar contas de faturamento |

O fato-chave para o exame: para associar um projeto a uma conta de faturamento, você precisa de um papel com a permissão certa no projeto (como Project Billing Manager ou Owner) **e** de Billing Account User ou Administrator na conta de faturamento. Ser apenas Project Owner não basta, porque o dono do projeto pode não ser a pessoa autorizada a usar o meio de pagamento da empresa.

### Atribuição de custos

As cobranças são registradas no projeto que usou o serviço e na conta de faturamento que pagou. Os relatórios podem então ser agrupados por projeto, serviço, SKU, local e **rótulos**. Os rótulos são pares chave-valor definidos nos recursos, e eles entram nos dados de faturamento, o que permite dividir os custos entre equipes dentro de um único projeto ou entre vários.

## Vincular e auditar o faturamento do projeto

Resolva a reunião com as finanças em quatro etapas.

1. Veja qual conta de faturamento um projeto usa:

```bash
gcloud billing projects describe ecom-web-dev-4822
```

A saída mostra `billingAccountName` e `billingEnabled`. Se `billingEnabled` for false, o projeto não tem faturamento ativo.

2. Liste as contas de faturamento que você pode ver:

```bash
gcloud billing accounts list
```

3. Vincule o projeto:

```bash
gcloud billing projects link ecom-web-dev-4822 --billing-account=0X0X0X-0X0X0X-0X0X0X
```

Uma pessoa sem o papel Billing Account User nessa conta recebe um erro de permissão citando `billing.resourceAssociations.create`. Conceder o papel na conta de faturamento resolve:

```bash
gcloud billing accounts add-iam-policy-binding 0X0X0X-0X0X0X-0X0X0X \
  --member="group:platform-team@retail.example" --role="roles/billing.user"
```

4. Confira o custo por projeto nos relatórios do console de Faturamento ou nos dados exportados (lição 1.2b).

No Terraform, um projeto e o seu vínculo são declarados juntos:

```hcl
resource "google_project" "dev" {
  name            = "E-commerce web dev"
  project_id      = "ecom-web-dev-4822"
  folder_id       = var.dev_folder_id
  billing_account = var.billing_account_id
}
```

### Desenhando em torno do faturamento

Algumas organizações usam uma única conta de faturamento para a empresa inteira, porque os relatórios de custo ficam consolidados e os descontos por uso comprometido são compartilhados. Outras usam uma conta por unidade de negócio quando as faturas precisam ser separadas ou pagas por entidades legais diferentes. As duas abordagens são válidas. O que importa para a administração é decidir quem fica com Billing Account User, e conceder esse papel a um grupo controlado, e não a todo criador de projetos.

Ao migrar um projeto entre contas de faturamento, os recursos existentes continuam funcionando sem interrupção, e as cobranças passam para a nova conta a partir do momento do vínculo. O custo histórico permanece na conta antiga.

### Uma verificação de permissão passo a passo

Suponha que Dana seja Project Owner de `ecom-web-dev-4822` e queira movê-lo da conta de faturamento `retail-trial` para `retail-main`. Ela executa o comando de vínculo e recebe um erro de permissão. O erro está correto. Ser Owner no projeto dá a ela o direito de desvincular o projeto de `retail-trial`, mas nada em `retail-main` permite que ela vincule projetos a essa conta. O administrador da plataforma concede ao grupo dela `roles/billing.user` apenas em `retail-main`, e não na organização inteira, e o comando então funciona. Se Dana tivesse perdido o vínculo antigo sem ter um novo, o projeto ficaria sem faturamento e as VMs parariam após o período de carência. A sequência segura é sempre: obter o papel na conta de destino, vincular à conta de destino e depois confirmar com `gcloud billing projects describe` que `billingEnabled` está como true.

As subcontas, usadas por revendedores, existem, mas estão fora do escopo deste exame. O que você deve lembrar é a forma: organização, conta de faturamento, projetos, com papéis de faturamento concedidos na conta de faturamento e papéis de projeto concedidos no projeto.

## Pontos de atenção operacionais

- **Presumir que o Project Owner pode configurar o faturamento.** Sem um papel de faturamento na conta, o vínculo falha.
- **Conceder Billing Account Administrator de forma ampla.** Esse papel também controla o IAM da conta. Dê a maioria das pessoas Billing Account User ou Viewer.
- **Vincular um projeto de teste a uma conta da empresa por engano.** Revise a conta do projeto antes de criar recursos caros.
- **Esperar que o crédito de teste gratuito cubra tudo.** Ele tem data de validade e escopo de serviços. Leia os termos do crédito no console de faturamento.
- **Encerrar uma conta de faturamento com projetos ainda vinculados.** Esses projetos perdem o acesso a serviços pagos. Mova-os antes.
- **Não usar rótulos.** Sem rótulos, um único projeto compartilhado por várias equipes não pode ser dividido nos relatórios de custo.

:::predict A área financeira divide uma conta de faturamento em duas subcontas para separar unidades de negócio, mantendo o mesmo payments profile principal. Mover um projeto existente entre contas de faturamento apaga as VMs em execução?
Não. Vincular o projeto a uma nova conta ativa do Cloud Billing muda para onde os custos de uso futuro são lançados, sem parar as VMs em execução nem excluir o armazenamento. Desativar o faturamento por completo, ou deixar o projeto sem uma conta ativa, suspende os serviços faturáveis e pode levar ao desligamento.
:::

:::exam-lens O que o exame testa
- Cite os papéis necessários para vincular um projeto a uma conta de faturamento e explique por que duas permissões estão envolvidas.
- Explique que um projeto se vincula a uma conta de faturamento por vez.
- Diagnostique "billing is not enabled" como um vínculo ausente ou inativo.
- Escolha o papel de faturamento com o menor privilégio para as equipes de finanças, plataforma e auditoria.
- Use rótulos e a estrutura de projetos para atribuir custos.
:::
