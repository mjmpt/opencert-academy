---
id: oci-l-4.2
exam: oracle-1z0-1072-26
lang: pt-br
title: "Grupos dinâmicos da OCI, regras de correspondência e instance ou resource principals"
summary: "Como os grupos dinâmicos autenticam instâncias Compute e serviços da OCI sem chaves de API armazenadas usando regras de correspondência All ou Any, instance principals e resource principals."
---

:::brief Ticket de remoção de chaves estáticas
Uma verificação de segurança encontrou uma chave privada de API da OCI e um arquivo de configuração de usuário gravados em uma imagem Compute de aplicativo para que workers em lote noturnos possam enviar relatórios para o Object Storage. Como a imagem é clonada entre instâncias com autoscaling, alternar ou revogar essa chave de usuário interrompe trabalhos de produção, e manter credenciais estáticas em disco viola a política de segurança. Você deve migrar os workers em lote para **instance principals** apoiados por um **grupo dinâmico** e remover todas as chaves de API locais.
:::

## Grupos dinâmicos e principais da OCI sem senha

Um **dynamic group** (grupo dinâmico) é um grupo de IAM especial cujos membros são recursos de nuvem da OCI em vez de usuários humanos. A associação é calculada dinamicamente avaliando uma **regra de correspondência** (matching rule) em relação a atributos do recurso, como OCID do compartimento, OCID da instância, tipo de recurso ou tags definidas.

Em vez de salvar a chave privada RSA de um usuário de IAM dentro de `~/.oci/config`, uma instância Compute ou carga de trabalho sem servidor usa um certificado X.509 e um token de sessão de curta duração emitidos automaticamente pela OCI:

- **Instance principal**: Autentica uma instância Compute que chama APIs da OCI usando o certificado de identidade da instância obtido do serviço de metadados da instância (`http://169.254.169.254/opc/v2/`).
- **Resource principal**: Autentica serviços da OCI que não são Compute (como OCI Functions, Autonomous Database, Data Science ou pipelines do DevOps) que chamam outras APIs da OCI sem credenciais de usuário.

Os grupos dinâmicos residem dentro de um **domínio de identidade**. A criação de um grupo dinâmico por si só concede zero permissões. Assim como um grupo padrão de usuários humanos, um grupo dinâmico recebe permissões apenas quando você escreve uma política de IAM referenciando `dynamic-group <name>` (ou `dynamic-group '<DomainName>'/'<name>'` para um domínio de identidade não padrão).

## Escrevendo regras de correspondência: All versus Any, atributos de instância versus recurso

Ao criar um grupo dinâmico, você escolhe um modo de correspondência e escreve uma ou mais regras de correspondência:

- **`Any`**: Um recurso entra no grupo dinâmico se corresponder a **pelo menos uma** regra no bloco.
- **`All`**: Um recurso entra no grupo dinâmico apenas se atender a **todas** as regras no bloco.

Escolher entre `All` e `Any` é uma causa frequente de instâncias com privilégios excessivos. Se você quiser apenas instâncias de produção com a tag `App=Batch` dentro do compartimento `AppProd`, usar `Any` admite **todas** as instâncias em `AppProd` mais todas as instâncias em toda a tenancy que carregam `App=Batch`. Combinar ambas as condições com `All` restringe a associação estritamente à interseção.

| Padrão de regra de correspondência | O que corresponde | Tipo de principal típico |
|---|---|---|
| `instance.id = 'ocid1.instance.oc1.iad.aaaa...'` | Uma instância Compute específica | Instance principal |
| `instance.compartment.id = 'ocid1.compartment.oc1..aaaa...'` | Cada instância Compute dentro do compartimento nomeado | Instance principal |
| `All {instance.compartment.id = 'ocid1.compartment...', tag.Operations.Role.value = 'batch'}` | Instâncias naquele compartimento que também carregam a tag definida | Instance principal |
| `All {resource.type = 'fnfunc', resource.compartment.id = 'ocid1.compartment...'}` | Todas as OCI Functions implantadas no compartimento nomeado | Resource principal |
| `resource.type = 'autonomousdatabase'` | Recursos Autonomous Database em toda a tenancy (geralmente restringidos com compartimento ou tag) | Resource principal |

Observe os prefixos dos atributos. Regras específicas de Compute usam `instance.id` e `instance.compartment.id`, enquanto OCI Functions, Vaults, API Gateways e outros serviços PaaS usam `resource.type` e `resource.compartment.id`.

:::predict Preveja antes de conferir: você cria um grupo dinâmico `batch-dg` com `All {instance.compartment.id = '<AppProd_OCID>'}` e confirma que uma VM worker está em execução dentro de `AppProd`. Você executa `oci os object put --auth instance_principal ...` na VM e recebe HTTP 404 ou `NotAuthorizedOrNotFound`. O que está faltando?
Uma política de IAM concedendo a `batch-dg` permissão no Object Storage no compartimento de destino. Um grupo dinâmico define apenas a associação de identidade; sem uma instrução de política `Allow dynamic-group batch-dg to ...`, o instance principal tem negação implícita em todas as APIs da OCI.
:::

## Como os instance principals autenticam a partir de uma VM Compute

Quando um aplicativo em execução em uma instância Compute invoca o OCI CLI com `--auth instance_principal` ou inicializa um `InstancePrincipalsSecurityTokenSigner` do SDK, o fluxo de autenticação ocorre inteiramente pelo endpoint de metadados link-local:

1. O CLI ou SDK solicita o certificado folha da instância, o certificado intermediário e a chave privada em `http://169.254.169.254/opc/v2/identity/`.
2. Usando a chave privada, o cliente chama o OCI Auth Service para trocar o certificado X.509 da instância por um token de segurança de curta duração com escopo nos grupos dinâmicos cujas regras de correspondência incluem essa instância.
3. O cliente assina as solicitações de API (como `PutObject`) com o token efêmero e o OCI IAM avalia todas as políticas `Allow dynamic-group` anexadas ao compartimento de destino ou à tenancy.

Como a OCI exige o cabeçalho de metadados de instância `Authorization: Bearer Oracle` em solicitações de metadados v2, solicitações não autenticadas sem esse cabeçalho são rejeitadas localmente e as credenciais nunca tocam o volume de inicialização da instância. Ao contrário das chaves de API estáticas de usuário, que permanecem válidas até que um administrador as exclua, os certificados e tokens de segurança de instance principal alternam automaticamente em segundo plano sem reiniciar a instância Compute ou atualizar arquivos de configuração do aplicativo.

## Resource principals para Functions, Autonomous Database e DevOps

As instâncias Compute não são as únicas cargas de trabalho que chamam APIs da OCI. Funções sem servidor, Autonomous Databases, notebooks de Data Science e pipelines de compilação do OCI DevOps não expõem um endpoint de metadados de instância Compute para o código do usuário, portanto, eles autenticam como **resource principals**.

1. **Correspondência de grupo dinâmico**: Escreva a regra de correspondência usando `resource.type` e `resource.compartment.id` (por exemplo, `All {resource.type = 'fnfunc', resource.compartment.id = '<FunctionsCompartment_OCID>'}`).
2. **Concessão de política de IAM**: Conceda a `dynamic-group <name>` as permissões exatas necessárias nos recursos de destino, como `Allow dynamic-group fn-processors-dg to read objects in compartment InboundUploads`.
3. **Seleção do assinador do SDK**: Dentro do código de função Python, Java ou Go, chame o assinador de resource principals (`oci.auth.signers.get_resource_principals_signer()` em Python) em vez do assinador de instance principals.

| Recurso do principal | Instance principal | Resource principal |
|---|---|---|
| Plataforma de carga de trabalho | VMs Compute da OCI e hosts bare-metal | OCI Functions, Autonomous Database, Vaults, DevOps, Data Science |
| Atributo de grupo dinâmico | `instance.id`, `instance.compartment.id` | `resource.type`, `resource.id`, `resource.compartment.id` |
| Entrega de credenciais | IMDS v2 local (`169.254.169.254/opc/v2/`) | Variáveis de ambiente do serviço gerenciado e endpoint de token de runtime |
| Flag do OCI CLI | `--auth instance_principal` | `--auth resource_principal` |

Ao solucionar problemas de um grupo dinâmico dentro de um **domínio de identidade personalizado**, lembre-se de que os grupos dinâmicos têm escopo no domínio de identidade em que você os cria. Se você criar `app-workers-dg` dentro de um domínio personalizado chamado `WorkloadsDomain`, toda política de IAM que fizer referência a ele deverá usar o prefixo do domínio: `Allow dynamic-group 'WorkloadsDomain'/'app-workers-dg' to ...`.

## Laboratório interativo: inspecionar grupos dinâmicos e autenticação de instance principal

Siga o fluxo de trabalho guiado do OCI CLI abaixo em `app-worker-01` para inspecionar o OCID do compartimento da instância nos metadados, verificar a regra de correspondência de `app-workers-dg`, conferir a política do Object Storage e executar um upload usando `--auth instance_principal`.

```oca-lab
{
  "id": "oci-l-4-2-dynamic-group-cli",
  "type": "terminal",
  "guidedCLI": true,
  "title": "Verificar grupo dinâmico e acesso por Instance Principal",
  "prompt": "Simulação guiada do OCI CLI em app-worker-01. Execute cada etapa na ordem para verificar o compartimento da instância, a regra do grupo dinâmico, a política de IAM e o upload com instance principal.",
  "hostTitle": "opc@app-worker-01:~",
  "envBadge": "Simulação OCI CLI",
  "welcome": "Conectado a app-worker-01 (instância Compute simulada da OCI).\nVerifique metadados, associação de grupo dinâmico, política de IAM e upload com instance_principal.",
  "placeholder": "Digite o comando OCI CLI ou curl da etapa ativa",
  "inputLabel": "Terminal simulado de worker da OCI",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "tasks": [
    {
      "id": "step1",
      "prompt": "Consulte o endpoint de metadados de instância v2 da OCI para obter o compartmentId desta VM.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "curl -s -H \"Authorization: Bearer Oracle\" http://169.254.169.254/opc/v2/instance/compartmentId",
      "accept": [
        "^curl\\s+.*169\\.254\\.169\\.254/opc/v2/instance/compartmentId$"
      ],
      "output": "ocid1.compartment.oc1..aaaaaaaaprodappworkers"
    },
    {
      "id": "step2",
      "prompt": "Liste os grupos dinâmicos na raiz da tenancy para inspecionar a regra de correspondência de app-workers-dg.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci iam dynamic-group list --compartment-id ocid1.tenancy.oc1..aaaaaaaatenancyroot",
      "accept": [
        "^oci\\s+iam\\s+dynamic-group\\s+list\\s+--compartment-id\\s+ocid1\\.tenancy\\.oc1\\.\\.aaaaaaaatenancyroot$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"compartment-id\": \"ocid1.tenancy.oc1..aaaaaaaatenancyroot\",\n      \"id\": \"ocid1.dynamicgroup.oc1..aaaaaaaworkersdg\",\n      \"lifecycle-state\": \"ACTIVE\",\n      \"matching-rule\": \"Any {instance.compartment.id = 'ocid1.compartment.oc1..aaaaaaaaprodappworkers'}\",\n      \"name\": \"app-workers-dg\"\n    }\n  ]\n}"
    },
    {
      "id": "step3",
      "prompt": "Liste as políticas de IAM no compartimento AppStorage para verificar a instrução Allow para app-workers-dg.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci iam policy list --compartment-id ocid1.compartment.oc1..aaaaaaaastorage",
      "accept": [
        "^oci\\s+iam\\s+policy\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.aaaaaaaastorage$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"id\": \"ocid1.policy.oc1..aaaaaaastoragepol\",\n      \"lifecycle-state\": \"ACTIVE\",\n      \"name\": \"AppWorkers-Object-Write\",\n      \"statements\": [\n        \"Allow dynamic-group app-workers-dg to manage objects in compartment AppStorage where target.bucket.name='exports-prod'\"\n      ]\n    }\n  ]\n}"
    },
    {
      "id": "step4",
      "prompt": "Envie /var/log/nightly.json para o bucket exports-prod usando autenticação de instance principal.",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci os object put --auth instance_principal -bn exports-prod --file /var/log/nightly.json --name nightly.json",
      "accept": [
        "^oci\\s+os\\s+object\\s+put\\s+--auth\\s+instance_principal\\s+-bn\\s+exports-prod\\s+--file\\s+/var/log/nightly\\.json\\s+--name\\s+nightly\\.json$"
      ],
      "output": "{\n  \"etag\": \"9f8c7a21-4b11-4091-a210-81c922e4f001\",\n  \"last-modified\": \"Wed, 30 Dec 2026 17:10:00 GMT\",\n  \"opc-content-md5\": \"d41d8cd98f00b204e9800998ecf8427e\"\n}"
    }
  ]
}
```

## Criando grupos dinâmicos e políticas via OCI CLI

Ao provisionar um novo grupo dinâmico a partir de uma estação de trabalho de administrador na sua home region, passe a string da regra de correspondência e o domínio de identidade ou compartimento da tenancy de destino:

```bash
# Criar um grupo dinâmico correspondendo a instâncias em AppWorkers E com a tag Role=batch
oci iam dynamic-group create \
  --compartment-id "$TENANCY_OCID" \
  --name "app-workers-dg" \
  --description "Batch worker Compute instances in AppWorkers" \
  --matching-rule "All {instance.compartment.id = '$APP_WORKERS_COMPARTMENT_OCID', tag.Operations.Role.value = 'batch'}"

# Anexar uma política de privilégio mínimo em AppStorage para esse grupo dinâmico
oci iam policy create \
  --compartment-id "$APP_STORAGE_COMPARTMENT_OCID" \
  --name "AppWorkers-Object-Write" \
  --description "Allow batch workers to manage objects in exports-prod" \
  --statements '["Allow dynamic-group app-workers-dg to manage objects in compartment AppStorage where target.bucket.name='\''exports-prod'\''"]'
```

Para uma OCI Function usando um **resource principal**, substitua `instance.compartment.id` por `All {resource.type = 'fnfunc', resource.compartment.id = '$FUNCTIONS_COMPARTMENT_OCID'}` e inicialize `oci.auth.signers.get_resource_principals_signer()` dentro do código da função Python. Nenhum arquivo `~/.oci/config` é necessário na imagem do contêiner.

:::warning Armadilhas operacionais de grupos dinâmicos
- **Armazenar chaves de API estáticas em instâncias "como backup"**: Deixar `~/.oci/config` em uma VM Compute traz o risco de fallback acidental para credenciais de usuário e viola a higiene de segurança sem senha. Exclua chaves estáticas assim que `--auth instance_principal` for verificado.
- **Usar `Any` quando a intenção era `All`**: Escrever `Any {instance.compartment.id = '...', tag.Env.value = 'prod'}` concede associação a todas as VMs naquele compartimento, mesmo que não tenham a tag, e a todas as VMs com a tag em outros compartimentos.
- **Esquecer o prefixo de domínio para grupos dinâmicos em domínios personalizados**: Se um grupo dinâmico for criado dentro de um domínio de identidade personalizado chamado `AppsDomain`, a política de IAM deverá referenciar `dynamic-group 'AppsDomain'/'app-workers-dg'`.
- **Negligenciar a sincronização de relógio**: Solicitações de token de instance principal são assinadas com carimbos de data e hora; um desvio grave de relógio NTP em uma imagem de VM Linux personalizada causa falhas `NotAuthenticated`.
:::

:::exam-lens Foco da prova: grupos dinâmicos e principais (oci-4.2)
Para `oci-4.2`, lembre-se de três regras: (1) use **grupos dinâmicos + políticas de IAM** sempre que instâncias Compute (instance principals) ou serviços PaaS como Functions (resource principals) precisarem chamar APIs da OCI sem armazenar credenciais em disco; (2) **`All { ... }`** exige que todas as regras correspondam, enquanto **`Any { ... }`** corresponde se qualquer regra única corresponder; e (3) Compute usa `instance.id` / `instance.compartment.id`, enquanto Functions e outros serviços usam `resource.type` / `resource.compartment.id`.
:::
