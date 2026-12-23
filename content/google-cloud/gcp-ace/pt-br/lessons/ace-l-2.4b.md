---
id: ace-l-2.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.4]
lang: pt-br
title: "Infraestrutura como código com Terraform e Infrastructure Manager"
summary: "Descreva a infraestrutura em Terraform, execute plan e apply com segurança usando estado remoto, e saiba como se encaixam o Infrastructure Manager e o Config Connector."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/terraform/get-started-with-terraform
    title: "Get started with Terraform on Google Cloud (Google Cloud)"
    checked: 2026-11-23
    expect: ["terraform"]
  - url: https://cloud.google.com/infrastructure-manager/docs/overview
    title: "Infrastructure Manager overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["infrastructure manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Três ambientes foram criados à mão e se desencontraram: o staging tem uma regra de firewall que a produção não tem, e isso escondeu um bug até o lançamento. Pedem a você que defina a rede, uma VM e um bucket como código, que revise as mudanças em pull requests e que aplique a mesma definição nos três ambientes, com tamanhos diferentes.
:::

## Fluxos Terraform e Infrastructure Manager

### Por que infraestrutura como código

A **infraestrutura como código (IaC)** mantém o estado desejado dos recursos em arquivos sob controle de versão. Revisões, histórico, repetibilidade e a capacidade de reconstruir um ambiente decorrem disso. O Google Cloud oferece várias abordagens.

| Ferramenta | Observações |
|---|---|
| Terraform | Muito usado, declarativo, provedor `hashicorp/google`; funciona em várias nuvens |
| Infrastructure Manager | Serviço gerenciado pelo Google que executa configurações do Terraform para você, mantém o estado e as revisões |
| Config Connector | Gerencia recursos do Google Cloud como objetos Kubernetes |
| Deployment Manager | Serviço antigo do Google, não é mais o caminho recomendado |
| Scripts gcloud | Imperativos, rápidos, mas sem estado nem detecção de drift |

### O fluxo de trabalho do Terraform

O Terraform lê arquivos `.tf` que declaram **recursos**, compara-os com um arquivo de **estado** que registra o que existe e calcula um plano.

1. `terraform init` baixa os provedores e configura o backend.
2. `terraform plan` mostra o que mudaria. Leia-o como um diff: `+` para criar, `~` para atualizar no lugar, `-/+` para substituir.
3. `terraform apply` faz as mudanças, normalmente depois de uma aprovação.
4. `terraform destroy` remove tudo o que a configuração gerencia.

O **estado** deve ser armazenado remotamente e com bloqueio, não em um notebook. Um bucket do Cloud Storage é o backend comum, com o versionamento de objetos ativado. O estado pode conter valores sensíveis, então restrinja o acesso ao bucket. As **variáveis** parametrizam os ambientes, as **saídas** expõem valores como um endereço IP, e os **módulos** empacotam padrões reutilizáveis.

O Terraform se autentica com ADC. Nos pipelines, use Workload Identity Federation ou personificação, para não ter arquivos de chave.

### Infrastructure Manager

O **Infrastructure Manager** pega uma configuração do Terraform de um bucket do Cloud Storage ou de um repositório Git, executa-a com uma conta de serviço que você especifica e registra o **deployment** com revisões e estado. Ele oferece uma forma nativa do Google Cloud de aplicar o Terraform sem executar o seu próprio runner, e suporta visualizações prévias.

## Planejar, aplicar e revisar drift

Uma pequena configuração para um ambiente:

```hcl
terraform {
  required_providers {
    google = { source = "hashicorp/google", version = "~> 6.0" }
  }
  backend "gcs" {
    bucket = "retail-tfstate-prod"
    prefix = "network"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

variable "project_id" {
  type = string
}

variable "region" {
  type    = string
  default = "europe-west4"
}

variable "machine_type" {
  type    = string
  default = "e2-small"
}

resource "google_compute_network" "vpc" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "app" {
  name                     = "app"
  ip_cidr_range            = "10.20.0.0/20"
  network                  = google_compute_network.vpc.id
  private_ip_google_access = true
}

resource "google_compute_instance" "web" {
  name         = "web-1"
  machine_type = var.machine_type
  zone         = "${var.region}-a"
  boot_disk { initialize_params { image = "debian-cloud/debian-12" } }
  network_interface { subnetwork = google_compute_subnetwork.app.id }
}

resource "google_storage_bucket" "assets" {
  name                        = "${var.project_id}-assets"
  location                    = "EU"
  uniform_bucket_level_access = true
}

output "web_internal_ip" { value = google_compute_instance.web.network_interface[0].network_ip }
```

Execute para cada ambiente com um arquivo de variáveis:

```bash
terraform init
terraform plan  -var-file=envs/prod.tfvars -out=prod.plan
terraform apply prod.plan
```

Crie o bucket de estado primeiro, fora desta configuração, com versionamento:

```bash
gcloud storage buckets create gs://retail-tfstate-prod --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-tfstate-prod --versioning
```

Para começar a gerenciar um recurso que já existe, importe-o e depois confirme que `terraform plan` não mostra nenhuma mudança:

```bash
terraform import google_compute_instance.web projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1
```

Execute o mesmo código pelo Infrastructure Manager a partir de um repositório Git:

```bash
gcloud infra-manager deployments apply projects/ecom-web-prod-4821/locations/europe-west4/deployments/network \
  --service-account=projects/ecom-web-prod-4821/serviceAccounts/tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --git-source-repo=https://github.com/retail/infra.git --git-source-directory=network --git-source-ref=main \
  --input-values=project_id=ecom-web-prod-4821
```

O drift é encontrado quando o `plan` mostra uma mudança que ninguém fez no código. Decida se você reverte a alteração manual aplicando a configuração, ou se a aceita editando o código.

### Hábitos de revisão

Execute `terraform fmt` e `terraform validate` no CI, publique o plano em cada pull request, exija aprovação antes do apply e use um estado separado por ambiente. Trate qualquer substituição `-/+` de um recurso com estado, como um banco de dados, como um sinal de parada que precisa de verificação humana.

### Estruturando o código para vários ambientes

Dois padrões dominam. No primeiro, um diretório de configuração é aplicado com arquivos de variáveis diferentes e backends separados (`envs/dev.tfvars`, `envs/prod.tfvars`). É simples e mantém o código em um só lugar. No segundo, um **módulo** compartilhado guarda o padrão, e cada ambiente tem uma pequena configuração raiz que chama o módulo com as suas próprias entradas e o seu próprio estado. Isso exige um pouco mais de estrutura, mas dá a cada ambiente um plano independente e um raio de impacto próprio, o que é melhor quando a produção precisa mudar em um cronograma diferente do de desenvolvimento.

Versione módulos e provedores. Fixe o provedor em uma faixa de versão principal, faça commit do arquivo `.terraform.lock.hcl` e promova uma mudança de módulo por dev, staging e produção, nessa ordem. Quando um plano em produção for diferente do que foi revisado no staging, descubra o motivo antes de aprovar.

### Verificações de política e segurança

Adicione verificações automatizadas ao pipeline. O `terraform validate` pega problemas de sintaxe, um linter pode impor nomes e rótulos, e ferramentas de policy-as-code podem rejeitar um plano que abre um firewall para `0.0.0.0/0` ou cria um bucket sem acesso uniforme. A política da organização (lição 1.1) oferece a barreira do lado da nuvem, mesmo que uma verificação falhe. Para o risco de destruição, defina `lifecycle { prevent_destroy = true }` em bancos de dados e buckets de estado, e use as configurações de proteção contra exclusão que os próprios recursos oferecem, como `deletion_protection` no Cloud SQL e nas instâncias de VM.

### Usando os módulos fornecidos pelo Google

O Google publica os módulos do **Cloud Foundation Toolkit**, por exemplo para projetos, VPCs e GKE. Eles codificam configurações recomendadas e poupam a escrita de tudo do zero. Leia as entradas e os padrões de um módulo antes de usá-lo, já que um padrão pode não coincidir com a sua política. Quando você precisa de apenas um recurso, um bloco de recurso simples é mais claro do que um módulo.

## Pontos de atenção operacionais

- **Manter o estado em um notebook.** Use um backend remoto, com bloqueio e acesso restrito.
- **Editar recursos no console depois que o Terraform os criou.** Isso cria drift.
- **Um estado único enorme para tudo.** Um erro afeta todos os ambientes. Separe por ambiente e por camada.
- **Guardar segredos em variáveis ou arquivos.** Referencie o Secret Manager e mantenha o estado bem protegido.
- **Aplicar sem ler o plano.** A substituição de um banco de dados ou de um disco pode destruir dados.
- **Usar credenciais de proprietário amplas no pipeline.** Dê ao implantador apenas os papéis de que ele precisa.

:::warning Proteja o estado do Terraform como credenciais de produção
Arquivos de estado do Terraform podem conter metadados sensíveis, IDs de recursos e até segredos gerados. Armazene o estado remotamente em um **bucket do Cloud Storage com versionamento e criptografia**, acesso IAM restrito e bloqueio de estado ativado. Nunca o mantenha em uma pasta local do laptop nem em um repositório Git público.
:::

:::predict Dois engenheiros executam `terraform apply` ao mesmo tempo usando um arquivo de estado local, criando sub-redes duplicadas e divergência no estado. Qual recurso do Google Cloud evita isso em fluxos de equipe?
Use um **backend remoto do GCS** (ou a execução gerenciada do **Infrastructure Manager**) com bloqueio ativado, para que aplicações simultâneas sejam serializadas e todos planejem a partir de uma única fonte de verdade.
:::

:::exam-lens O que o exame testa
- Explique o fluxo init, plan, apply e o papel do estado.
- Escolha Terraform ou Infrastructure Manager para um provisionamento repetível, e não scripts ad hoc.
- Leia um plano em busca de substituições e drift.
- Mantenha o estado remoto e as credenciais sem chaves.
- Reconheça o Config Connector como a opção no estilo Kubernetes.
:::
