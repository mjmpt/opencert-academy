---
id: ace-l-1.1b
exam: gcp-ace
lang: pt-br
title: "Ativação de APIs, cotas, a CLI gcloud e o primeiro acesso"
summary: "Prepare um novo projeto para o trabalho: ative APIs, verifique cotas, use configurações do gcloud e conceda os primeiros papéis a grupos."
---

## Cenário

O projeto `ecom-web-dev-4822` já existe. Um desenvolvedor tenta criar um cluster GKE e recebe um erro dizendo que a API do Kubernetes Engine nunca foi usada no projeto. Depois, o mesmo desenvolvedor encontra um erro de cota ao criar uma segunda VM grande em `europe-west4`. Por fim, três prestadores de serviço precisam de acesso de leitura por duas semanas. Você precisa explicar cada problema, corrigi-lo e definir um padrão de trabalho para a equipe.

## O que você precisa saber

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

Conceda papéis predefinidos a **grupos** na **pasta** ou no **projeto** onde o trabalho acontece. Um grupo de prestadores pode ter `roles/viewer` no projeto de desenvolvimento. O acesso por tempo limitado usa uma **condição** do IAM com uma data de expiração (lição 4.1b), então o acesso termina sem que ninguém precise lembrar de removê-lo.

## Como funciona na prática

Esta é a rotina de configuração de um novo projeto, executada uma vez pelo engenheiro de plataforma.

```bash
# 1. Aponte para o projeto
gcloud config set project ecom-web-dev-4822

# 2. Ative as APIs de que a equipe precisa
gcloud services enable \
  compute.googleapis.com \
  container.googleapis.com \
  run.googleapis.com \
  logging.googleapis.com \
  monitoring.googleapis.com

# 3. Dê ao grupo de desenvolvedores acesso de edição apenas ao compute, e aos prestadores acesso de leitura
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:developers@retail.example" --role="roles/compute.admin"
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:contractors@retail.example" --role="roles/viewer" \
  --condition='expression=request.time < timestamp("2026-12-15T00:00:00Z"),title=contractor-2-weeks'

# 4. Confira o que está configurado
gcloud projects get-iam-policy ecom-web-dev-4822 --format="table(bindings.role,bindings.members)"
```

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

## Armadilhas comuns

- **Tratar "permission denied" e "API not enabled" como a mesma coisa.** Eles parecem parecidos com pressa. Leia primeiro o código do erro.
- **Usar a configuração errada.** Executar o `gcloud` contra um projeto de produção porque a configuração padrão nunca foi trocada é uma queda clássica de serviço. Dê nomes às configurações a partir dos projetos e confira com `gcloud config list`.
- **Pedir aumento de cota sem verificar o orçamento.** Uma cota maior permite mais gasto. Associe os pedidos a um alerta de orçamento (lição 1.2).
- **Ativar todas as APIs.** Cada API ativada amplia a superfície de ataque e o escopo de auditoria. Ative apenas o que você usa e use `disable_on_destroy` com cuidado no Terraform.
- **Compartilhar uma credencial de usuário baixada em um servidor de build.** Use uma conta de serviço vinculada à carga de trabalho (lição 4.2).
- **Conceder Owner para desbloquear uma tarefa.** Owner e Editor são papéis básicos amplos. Use um papel predefinido restrito à tarefa.

## Foco do exame

- Identifique um erro causado por uma API desativada, e não pelo IAM.
- Saiba ativar APIs pela CLI e onde ver a lista das ativadas.
- Decida entre solicitar um aumento de cota e mudar de região.
- Use configurações do gcloud para gerenciar vários projetos com segurança.
- Escolha concessões baseadas em grupos e com prazo para acessos de curto prazo.

## Resumo

- As APIs são ativadas por projeto e são necessárias antes que os recursos sejam criados.
- As cotas são por projeto e, com frequência, por região, e podem ser aumentadas sob solicitação, ao contrário dos limites do sistema.
- As configurações do gcloud guardam conta, projeto e local padrão, então use uma por ambiente.
- O Cloud Shell é um shell já autenticado para administração rápida.
- Conceda papéis a grupos e dê ao acesso temporário uma condição com data de expiração.
- Trate a configuração como código com Terraform para que cada projeto seja construído da mesma forma.
