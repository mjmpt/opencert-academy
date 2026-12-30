---
id: oci-l-4.1c
exam: oracle-1z0-1072-26
lang: pt-br
title: "Políticas de OCI IAM: sintaxe, verbos, tipos de recursos, herança e privilégio mínimo"
summary: "Como funcionam as instruções Allow exclusivamente aditivas do OCI IAM, incluindo verbos cumulativos, tipos de recursos agregados versus individuais, regras de anexo a compartimentos e políticas condicionais."
---

:::brief Auditoria de grupo de operações com privilégios excessivos
Uma auditoria interna sinalizou o grupo `AppOps` porque uma política de integração legada concedeu a eles `manage all-resources in tenancy`. Atualmente, um operador pode excluir buckets do Object Storage no compartimento `FinanceProd`, embora seu trabalho exija apenas visualizar instâncias Compute em `AppProd`, anexar ou desanexar Block Volumes em `AppProd` e visualizar configurações de VCN em `NetworkShared`. Você deve substituir a regra ampla por políticas de OCI IAM de privilégio mínimo.
:::

## Avaliação exclusivamente aditiva: por que o OCI IAM não tem instrução Deny

No OCI IAM, toda solicitação começa como **implicitamente negada**. O acesso é concedido exclusivamente por meio de instruções **Allow** dentro de documentos de política de IAM. Ao contrário do AWS IAM, **o OCI IAM não possui nenhuma instrução `Deny` explícita**. As políticas são estritamente **aditivas**: se um usuário pertencer a dois grupos e qualquer um dos grupos possuir uma instrução `Allow` cobrindo a ação e o compartimento solicitados, a solicitação terá sucesso.

Como não há palavra-chave `Deny` para substituir uma concessão excessivamente ampla, impor o privilégio mínimo na OCI depende de três mecanismos:

1. **Remover ou restringir instruções `Allow` amplas** em vez de tentar escrever uma regra de exceção.
2. **Restringir o escopo da cláusula `location`** para o compartimento mais baixo apropriado em vez de `in tenancy`.
3. **Adicionar condições `where`** para restringir operações, permissões, regiões, tags ou origens de rede na própria instrução `Allow`.

## Sintaxe, verbos e tipos de recursos de políticas de OCI IAM

Toda instrução de política da OCI segue uma gramática estruturada:

```text
Allow <subject> to <verb> <resource-type> in <location> [where <conditions>]
```

Cada cláusula controla uma parte específica da verificação de autorização:

- **`<subject>`**: Geralmente `group <name>` (ou `'DomainName'/'GroupName'` para um domínio de identidade não padrão) ou `dynamic-group <name>`. Palavras-chave especiais incluem `any-user`, `any-group` e `service <service_name>`.
- **`<verb>`**: Níveis de acesso cumulativos ordenados do mais restrito ao mais amplo.
- **`<resource-type>`**: Seja `all-resources`, uma **família agregada** (como `instance-family`, `virtual-network-family`, `volume-family`, `object-family`) ou um **tipo de recurso individual** (como `instances`, `vcns`, `subnets`, `volumes`, `buckets`, `objects`).
- **`<location>`**: `in tenancy` ou `in compartment <compartment_name>` (ou um caminho aninhado `in compartment Parent:Child`).
- **`where <conditions>`**: Filtro opcional usando `=`, `!=` ou `in (...)`, combinável com `all { ... }` ou `any { ... }`.

| Verbo | Recursos incluídos | Caso de uso de exemplo |
|---|---|---|
| `inspect` | Listar recursos sem ler metadados confidenciais ou conteúdo de recursos | Auditoria de inventário de recursos (`inspect vcns`) |
| `read` | Inclui `inspect` mais leitura de metadados completos e conteúdo real dos recursos | Leitura de dados de objetos ou metadados de instâncias (`read instances`) |
| `use` | Inclui `read` mais trabalho com recursos existentes (atualizar, iniciar/parar, anexar) sem criar ou excluir | Anexar Block Volumes existentes ou iniciar instâncias em uma sub-rede existente (`use volumes`) |
| `manage` | Inclui `use` mais todas as permissões, incluindo criação e exclusão de recursos | Propriedade completa do ciclo de vida por uma equipe de aplicativos (`manage instance-family`) |

Saber quando usar uma **família agregada** versus um **tipo de recurso individual** evita falhas silenciosas. Por exemplo, iniciar uma instância Compute exige `manage instance-family` (ou `manage instances` mais `read` em imagens), `use volume-family` (para volumes de inicialização e de bloco) e `use virtual-network-family` (para anexar uma VNIC a uma sub-rede). Usar apenas um tipo de recurso individual como `instances` permite listar ou gerenciar o objeto da instância, enquanto `instance-family` agrupa `instances`, `instance-images`, `volume-attachments`, `console-histories` e recursos de computação relacionados.

## Laboratório interativo: impor regras de privilégio mínimo do OCI IAM

Use o avaliador de políticas abaixo para corrigir o achado de auditoria de `app_ops_group`. Lembre-se de que o OCI IAM não possui nenhuma instrução `Deny` explícita: qualquer solicitação não coberta por uma regra `ALLOW` ativa cai em negação implícita. Desabilite a regra ampla legada e habilite apenas as regras `ALLOW` mínimas necessárias para que `app_ops_group` possa ler instâncias em `app-prod`, usar volumes em `app-prod` e inspecionar VCNs em `network-shared`, deixando os buckets de `finance-prod` negados.

```oca-lab
{
  "id": "oci-l-4-1c-iam-policy",
  "type": "policy",
  "title": "Avaliação aditiva de privilégio mínimo no OCI IAM",
  "prompt": "Desabilite a regra ampla legada de tenancy e habilite apenas as regras ALLOW com escopo definido para que app_ops_group possa ler instâncias de app-prod, usar volumes de app-prod, inspecionar VCNs de network-shared e não possa excluir buckets de finance-prod.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "rules": [
    {
      "id": "allow-tenancy-manage-all",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "*",
      "resource": "compartment:*",
      "enabled": true
    },
    {
      "id": "allow-app-read-instances",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "read:instances",
      "resource": "compartment:app-prod/instances",
      "enabled": false
    },
    {
      "id": "allow-app-use-volumes",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "use:volumes",
      "resource": "compartment:app-prod/volumes",
      "enabled": false
    },
    {
      "id": "allow-net-inspect-vcns",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "inspect:vcns",
      "resource": "compartment:network-shared/vcns",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_ops_group lê instâncias em app-prod",
      "subject": "app_ops_group",
      "action": "read:instances",
      "resource": "compartment:app-prod/instances",
      "expect": "ALLOW",
      "explain": "Habilite allow-app-read-instances para que os operadores possam visualizar metadados de instâncias em app-prod."
    },
    {
      "label": "app_ops_group anexa volumes em app-prod",
      "subject": "app_ops_group",
      "action": "use:volumes",
      "resource": "compartment:app-prod/volumes",
      "expect": "ALLOW",
      "explain": "Habilite allow-app-use-volumes para que os operadores possam anexar e usar volumes existentes sem excluí-los."
    },
    {
      "label": "app_ops_group inspeciona VCNs em network-shared",
      "subject": "app_ops_group",
      "action": "inspect:vcns",
      "resource": "compartment:network-shared/vcns",
      "expect": "ALLOW",
      "explain": "Habilite allow-net-inspect-vcns para visibilidade somente leitura do inventário de VCN."
    },
    {
      "label": "app_ops_group tenta excluir buckets em finance-prod",
      "subject": "app_ops_group",
      "action": "manage:buckets",
      "resource": "compartment:finance-prod/buckets",
      "expect": "DENY",
      "explain": "Desabilite allow-tenancy-manage-all. Como o OCI IAM não possui Deny explícito, remover o Allow amplo deixa finance-prod implicitamente negado."
    }
  ]
}
```

## Herança de políticas, regras de anexo e delegação

Onde você **anexa** uma política determina tanto quem pode editar a política quanto a quais compartimentos ela pode fazer referência:

1. **A herança flui para baixo**: Uma política anexada ao root compartment (`tenancy`) aplica-se a todos os compartimentos abaixo dele. Uma política anexada a `Engineering` aplica-se a `Engineering` e aos seus subcompartimentos (`AppProd`, `Sandbox`).
2. **Regra de escopo do anexo**: Uma política só pode fazer referência a `in compartment X` se a política estiver anexada a `X` ou a um ancestral de `X`. Você não pode anexar uma política a `AppProd` e escrever `in tenancy`, nem anexar uma política a `AppProd` e escrever `in compartment Finance`.
3. **Limite de delegação**: Se você anexar uma política para `AppProd` ao root compartment (`in compartment Engineering:AppProd`), apenas administradores de política no nível raiz poderão modificá-la. Se você anexar essa política diretamente a `AppProd`, um administrador de compartimento com `manage policies in compartment AppProd` poderá mantê-la localmente sem ganhar direitos sobre compartimentos irmãos.

:::predict Preveja antes de conferir: um administrador da tenancy concede a `NetworkAdmins` `manage policies in compartment SharedServices`. Um membro de `NetworkAdmins` pode anexar uma nova política a `SharedServices` que contenha `Allow group Auditors to inspect all-resources in tenancy`?
Não. A cláusula `in <location>` da política não pode fazer referência a um compartimento superior ao compartimento ao qual a política está anexada. Uma instrução que faz referência a `in tenancy` deve ser anexada ao root compartment (`tenancy`).
:::

## Políticas condicionais e verificação via CLI

Quando verbos e compartimentos ainda são amplos demais, adicione uma cláusula `where`. Por exemplo, para permitir que `AppOps` gerencie instâncias em `AppProd`, exceto excluir instâncias (`INSTANCE_DELETE`), ou restringir ações a uma região (`us-ashburn-1`), combine `request.permission` ou `request.region` dentro de `where`:

```text
Allow group AppOps to read instances in compartment Engineering:AppProd
Allow group AppOps to use volumes in compartment Engineering:AppProd
Allow group AppOps to inspect vcns in compartment SharedServices:CoreNetwork
Allow group AppDevs to manage instances in compartment Engineering:Sandbox where all {request.region='us-ashburn-1', request.permission!='INSTANCE_DELETE'}
```

Aplique e inspecione políticas a partir de uma sessão autorizada do CLI na home region com `oci iam policy`:

```bash
# Criar a política com escopo definido anexada ao compartimento Engineering
oci iam policy create \
  --compartment-id "$ENGINEERING_COMPARTMENT_OCID" \
  --name "AppOps-AppProd-Policy" \
  --description "Least-privilege compute and volume access for AppOps" \
  --statements '[
    "Allow group AppOps to read instances in compartment AppProd",
    "Allow group AppOps to use volumes in compartment AppProd"
  ]'

# Inspecionar políticas ativas no compartimento
oci iam policy list --compartment-id "$ENGINEERING_COMPARTMENT_OCID" --output table
```

Observe que, quando a política está anexada diretamente a `Engineering`, a instrução usa `in compartment AppProd` (ou `Engineering:AppProd`), o que é válido porque `AppProd` é filho de `Engineering`. Se um usuário ainda falhar em uma chamada de API depois que você criar uma política, verifique quatro itens em ordem: a associação de grupo do usuário e o prefixo do domínio de identidade, o caminho exato da hierarquia de compartimentos, se um recurso dependente (como uma sub-rede ou chave KMS) fica em um compartimento separado sem sua própria concessão de política e se uma condição `where` rejeitou a solicitação.

:::warning Solução de problemas de falhas de política e concessões amplas demais
- **Concessões ausentes entre compartimentos**: Conceder `manage instance-family in compartment AppProd` não permite que um usuário inicie uma instância em uma sub-rede em `CoreNetwork`. Adicione `use virtual-network-family in compartment CoreNetwork` (ou em `SharedServices`).
- **Modelo mental desatualizado do AWS IAM**: Esperar que uma regra explícita `Deny` substitua `Allow group AllStaff to manage all-resources in compartment Sandbox` falhará porque o OCI IAM não tem sintaxe `Deny`. Sempre divida grupos ou remova a instrução `Allow` ampla.
- **Compartimento de anexo incorreto**: Anexar uma política com `in compartment AppProd` a `AppStage` falha na validação porque `AppProd` é irmão, e não filho, de `AppStage`.
:::

:::exam-lens Foco da prova: avaliação de políticas de OCI IAM (oci-4.1)
Espere questões de cenário sobre: (1) **avaliação aditiva sem instrução Deny**; (2) a ordem cumulativa de verbos **`inspect` < `read` < `use` < `manage`**; (3) correspondência entre o **compartimento de anexo** e o alvo `in compartment` (igual ou ancestral); (4) **herança descendente** entre compartimentos aninhados; e (5) concessão de permissões nos compartimentos de Compute e Network ao iniciar uma instância em uma sub-rede de VCN compartilhada.
:::
