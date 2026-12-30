---
id: oci-l-4.2c
exam: oracle-1z0-1072-26
lang: pt-br
title: "Tagging na OCI, tag defaults, tags de rastreamento de custos e controle de acesso baseado em tags"
summary: "Como tags de formato livre diferem de tags definidas, como namespaces de tags e tag defaults automatizam a governança e como o controle de acesso baseado em tags restringe políticas de OCI IAM."
---

:::brief Solicitação de atribuição de custos e guarda de ambiente
O departamento financeiro não consegue separar os gastos em nuvem dentro de um compartimento `Apps` compartilhado porque os engenheiros inventaram nomes de chave inconsistentes, como `costcenter`, `Cost_Center` e `dept`, ao criar instâncias. Ao mesmo tempo, a equipe de segurança quer que as equipes de desenvolvimento gerenciem apenas recursos com a tag `dev`, impedindo que toquem em recursos `prod` dentro do mesmo compartimento compartilhado. Você precisa de tags de rastreamento de custos estruturadas, atribuição automática de criador em novos recursos e controle de acesso baseado em tags.
:::

## Tags de formato livre versus tags definidas e namespaces de tags

A OCI oferece suporte a dois modelos de marcação (tagging), e a escolha entre eles determina se você pode impor esquemas, rastrear custos e controlar o acesso de IAM:

- **Free-form tags (tags de formato livre)**: Strings simples de metadados `key: value` não verificadas anexadas diretamente a um recurso. Qualquer pessoa com permissão para criar ou atualizar o recurso pode aplicar ou editar free-form tags. Elas não exigem esquema, não podem restringir valores permitidos, **não podem ser usadas para rastreamento de custos** e **não podem ser referenciadas em políticas de IAM**.
- **Defined tags (tags definidas)**: Tags estruturadas governadas por um **tag namespace** e uma **definição de chave de tag**. Aplicadas no formato `<namespace>.<key>=<value>` (por exemplo, `Operations.Environment=dev`), as defined tags exigem permissão explícita de IAM (`use tag-namespaces`) para aplicar ou modificar, oferecem suporte a listas de valores predefinidas, podem ser marcadas como **tags de rastreamento de custos** (cost-tracking tags) e alimentam o **controle de acesso baseado em tags (TBAC)**.

| Capacidade | Free-form tags | Defined tags |
|---|---|---|
| Esquema e namespace de tag | Nenhum | Definidas dentro de um **tag namespace** em um compartimento |
| Validação de valor | Apenas texto livre | Texto livre ou lista predefinida de valores permitidos |
| Rastreamento de custos em Usage Reports | Não suportado | Suportado (habilite a flag de cost-tracking na chave de tag) |
| Variáveis de tag (`${iam.principal.name}`) | Não suportado | Suportado (inclusive via tag defaults) |
| Controle de acesso baseado em tags (TBAC) | Não suportado | Suportado em cláusulas `where` de políticas de IAM |
| Permissão de IAM dedicada para editar | Não (qualquer pessoa que gerencia o recurso pode editar) | Sim (`use tag-namespaces` / `manage tag-namespaces`) |

Um **tag namespace** atua como contêiner para definições de chaves de tag relacionadas e reside em um compartimento (comumente um compartimento de governança ou a raiz). Se um tag namespace não for mais desejado para novos recursos, você o **aposenta (retire)** primeiro. Namespaces aposentados não podem ser usados para aplicar novas tags, embora os recursos existentes já marcados mantenham seus metadados até serem removidos. Você pode **reativar** um namespace aposentado ou **excluí-lo** somente depois de aposentá-lo.

## Automatizando a governança com tag defaults e tags de rastreamento de custos

Depender dos engenheiros para lembrar das tags durante a implantação leva a recursos sem tags. **Tag defaults** resolvem isso aplicando automaticamente defined tags a todo novo recurso criado dentro de um compartimento (e herdando para baixo para seus compartimentos filhos).

Ao configurar um tag default em um compartimento, um administrador seleciona uma chave de tag definida e define:

- **Um valor padrão estático** (por exemplo, definindo automaticamente `Finance.CostCenter=CC-4100` em todo recurso criado dentro do compartimento `Analytics`), ou
- **Uma variável de tag** como `${iam.principal.name}` (registra o nome de usuário do IAM ou principal de instância/grupo dinâmico que criou o recurso), `${iam.principal.type}` ou `${oci.datetime}`, ou
- **Valor aplicado pelo usuário** (User-applied value), que força a pessoa ou o pipeline de automação que cria o recurso a fornecer um valor da lista permitida da tag definida antes que o provisionamento tenha sucesso.

Para habilitar o **cost-tracking**, ative a flag de cost-tracking na definição da chave de tag definida dentro de seu namespace (a OCI permite até 10 chaves de tag de cost-tracking ativas por tenancy). Uma vez ativa, essa chave de tag definida aparece como uma dimensão de filtro e agrupamento no OCI Cost Analysis e nos Usage Reports.

:::predict Preveja antes de conferir: você cria um tag default no compartimento `Apps` definindo `Operations.CreatedBy=${iam.principal.name}` e habilita o rastreamento de custos em `Operations.CostCenter`. O tag default adiciona retroativamente `Operations.CreatedBy` às instâncias Compute existentes iniciadas no mês passado?
Não. Tag defaults são aplicados apenas no **momento da criação** para recursos recém-criados no compartimento e em seus subcompartimentos. Os recursos existentes mantêm suas tags atuais até serem atualizados explicitamente (por exemplo, via marcação em massa ou scripts do CLI).
:::

## Controle de acesso baseado em tags (TBAC) em políticas de IAM

O controle de acesso baseado em tags permite escrever uma política de IAM reutilizável que concede ou restringe o acesso com base nas defined tags anexadas ao **recurso de destino**, ao **compartimento de destino** ou ao **principal (ou grupo) chamador**:

| Variável de condição | O que inspeciona | Exemplo de expressão `where` |
|---|---|---|
| `target.resource.tag.<ns>.<key>` | Defined tag no recurso de destino sendo acessado | `where target.resource.tag.Operations.Environment = 'dev'` |
| `target.resource.compartment.tag.<ns>.<key>` | Defined tag no compartimento que contém o recurso de destino | `where target.resource.compartment.tag.Compliance.Tier = 'pci'` |
| `request.principal.tag.<ns>.<key>` | Defined tag no usuário ou grupo dinâmico chamador | `where request.principal.tag.Operations.Team = 'payments'` |
| `request.principal.group.tag.<ns>.<key>` | Defined tag em um grupo de IAM ao qual o chamador pertence | `where request.principal.group.tag.Operations.Env = target.resource.tag.Operations.Environment` |

Observe o padrão de correspondência dinâmico na quarta linha: ao comparar `request.principal.group.tag` com `target.resource.tag`, uma única instrução de política pode autorizar dezenas de equipes de aplicativos a gerenciar apenas recursos que carregam a tag da própria equipe, sem multiplicar instruções de política à medida que novas equipes são integradas.

## Laboratório interativo: impor privilégio mínimo baseado em tags

Use o avaliador de políticas abaixo para definir o escopo de `app_devs` dentro do compartimento compartilhado `Apps`. Atualmente, `allow-devs-all-env` concede a `app_devs` acesso em todas as tags `Operations.Env`. Como o OCI IAM não possui regra `Deny` explícita, desabilite a regra ampla demais e habilite apenas as regras com escopo em `Operations.Env=dev`, mantendo os recursos `Operations.Env=prod` e a governança de `tag-namespaces` restritos.

```oca-lab
{
  "id": "oci-l-4-2c-tbac-policy",
  "type": "policy",
  "title": "Avaliação de controle de acesso baseado em tags (TBAC) da OCI",
  "prompt": "Desabilite allow-devs-all-env e habilite apenas as regras ALLOW com escopo definido para que app_devs possa gerenciar instâncias Operations.Env=dev e ler buckets Operations.Env=dev, enquanto recursos prod e tag-namespaces permanecem implicitamente negados.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "rules": [
    {
      "id": "allow-devs-all-env",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "*",
      "resource": "tag:Operations.Env=*",
      "enabled": true
    },
    {
      "id": "allow-dev-instances",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=dev:instances",
      "enabled": false
    },
    {
      "id": "allow-dev-buckets",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "read:buckets",
      "resource": "tag:Operations.Env=dev:buckets",
      "enabled": false
    },
    {
      "id": "allow-devs-tag-admin",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "manage:tag-namespaces",
      "resource": "tag:Operations.Env=admin:tag-namespaces",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_devs gerencia instâncias Compute com a tag Operations.Env=dev",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=dev:instances",
      "expect": "ALLOW",
      "explain": "Habilite allow-dev-instances para que os desenvolvedores possam gerenciar instâncias marcadas como dev."
    },
    {
      "label": "app_devs lê buckets do Object Storage com a tag Operations.Env=dev",
      "subject": "app_devs",
      "action": "read:buckets",
      "resource": "tag:Operations.Env=dev:buckets",
      "expect": "ALLOW",
      "explain": "Habilite allow-dev-buckets para acesso de leitura a buckets marcados como dev."
    },
    {
      "label": "app_devs tenta encerrar instâncias com a tag Operations.Env=prod",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=prod:instances",
      "expect": "DENY",
      "explain": "Desabilite allow-devs-all-env para que instâncias marcadas como prod caiam em negação implícita."
    },
    {
      "label": "app_devs tenta modificar definições do namespace de tag Operations",
      "subject": "app_devs",
      "action": "manage:tag-namespaces",
      "resource": "tag:Operations.Env=admin:tag-namespaces",
      "expect": "DENY",
      "explain": "Mantenha allow-devs-tag-admin desabilitada. Restringir tag-namespaces impede que usuários alterem a tag de recursos prod para dev."
    }
  ]
}
```

## Protegendo namespaces de tags e construindo TBAC com o OCI CLI

O TBAC é tão confiável quanto seu controle sobre **quem pode aplicar ou modificar tags**. Se um desenvolvedor com `manage instances` em `Apps` também possuir `use tag-namespaces` no namespace `Operations`, esse desenvolvedor poderia teoricamente atualizar a tag de uma instância `prod` para `Operations.Env=dev` (se já tivesse acesso de atualização) ou marcar novos recursos incorretamente para obter acesso. Portanto, separe a **governança de tags** (`manage tag-namespaces`, `use tag-namespaces`, `manage tag-defaults`) dos desenvolvedores de carga de trabalho, ou restrinja `use tag-namespaces` usando condições `where` para que os desenvolvedores possam aplicar apenas valores específicos.

Crie um tag namespace, uma chave de tag definida de rastreamento de custos com valores permitidos, um tag default e uma política TBAC usando o OCI CLI:

```bash
# 1. Criar um tag namespace no compartimento Governance
oci iam tag-namespace create \
  --compartment-id "$GOVERNANCE_COMPARTMENT_OCID" \
  --name "Operations" \
  --description "Governance and environment tags"

# 2. Criar uma chave de tag definida de cost-tracking com valores predefinidos
oci iam tag create \
  --tag-namespace-id "$OPS_NAMESPACE_OCID" \
  --name "Env" \
  --description "Workload lifecycle stage" \
  --is-cost-tracking true \
  --validator '{"validatorType":"ENUM","values":["dev","stage","prod"]}'

# 3. Definir um tag default em Apps para que novos recursos recebam dev por padrão se não especificado
oci iam tag-default create \
  --compartment-id "$APPS_COMPARTMENT_OCID" \
  --tag-definition-id "$ENV_TAG_DEF_OCID" \
  --value "dev" \
  --is-required false

# 4. Criar a política TBAC no compartimento Apps
oci iam policy create \
  --compartment-id "$APPS_COMPARTMENT_OCID" \
  --name "AppDevs-Dev-TBAC" \
  --description "Allow AppDevs to manage only dev-tagged compute instances" \
  --statements '[
    "Allow group AppDevs to manage instance-family in compartment Apps where target.resource.tag.Operations.Env='\''dev'\''",
    "Allow group AppDevs to read buckets in compartment Apps where target.resource.tag.Operations.Env='\''dev'\''"
  ]'
```

:::warning Configurações incorretas de tagging e TBAC
- **Tentar referenciar free-form tags em políticas**: Free-form tags são ignoradas pelas condições de política de IAM (`target.resource.tag` funciona estritamente em **defined tags** dentro de um namespace).
- **Conceder `manage all-resources` junto com TBAC**: Se `AppDevs` possuir `manage all-resources` em `Apps` (o que inclui `use tag-namespaces`), eles poderão editar tags e contornar os limites baseados em tags. Sempre defina o escopo das permissões para famílias específicas (`instance-family`, `buckets`) e mantenha `tag-namespaces` restrito.
- **Esperar que `manage` em recursos funcione sem `use tag-namespaces`**: Quando um compartimento impõe um tag default **obrigatório** (`User-applied value`), usuários que criam recursos nesse compartimento devem possuir `use tag-namespaces` no namespace usado pelo tag default.
:::

:::exam-lens Foco da prova: tagging, tag defaults e TBAC (oci-4.2)
Espere itens de prova diferenciando: (1) **defined tags** (exigem um tag namespace, oferecem suporte a listas predefinidas, cost-tracking de até 10 chaves ativas por tenancy, tag defaults e TBAC) de **free-form tags** (ad hoc, sem cost tracking, sem políticas de IAM); (2) **tag defaults** (aplicados automaticamente no momento da criação do recurso, suportam variáveis como `${iam.principal.name}`, herdam para compartimentos filhos); e (3) **variáveis TBAC** (`target.resource.tag.<ns>.<key>`, `request.principal.group.tag.<ns>.<key>`) combinadas com controle rigoroso das permissões de `tag-namespaces`.
:::
