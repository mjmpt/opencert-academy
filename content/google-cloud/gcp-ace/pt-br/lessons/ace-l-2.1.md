---
id: ace-l-2.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: pt-br
title: "Compute Engine: tipos de máquina, discos, imagens e VMs spot"
summary: "Planeje e crie VMs do Compute Engine: escolha uma família de máquinas, o disco de inicialização, as configurações de rede, a conta de serviço e o modelo de provisionamento."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances/create-start-instance
    title: "Create and start a Compute Engine instance (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud compute instances create"]
  - url: https://cloud.google.com/compute/docs/machine-resource
    title: "Compute Engine machine families and types (Google Cloud)"
    checked: 2026-11-23
    expect: ["machine"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Google Cloud)"
    checked: 2026-11-23
    expect: ["spot"]
  - url: https://cloud.google.com/compute/docs/disks
    title: "Compute Engine disks (Google Cloud)"
    checked: 2026-11-23
    expect: ["persistent disk", "hyperdisk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Uma equipe de finanças precisa de uma VM Linux para um lote noturno de conciliação que leva cerca de três horas, pode ser reiniciado se for interrompido e lê um conjunto de dados de 300 GB. Uma segunda equipe precisa de uma VM pequena e sempre ligada para uma ferramenta web interna, que deve manter o seu IP privado. Você deve escolher os tipos de máquina, os discos e as opções de provisionamento para cada uma e criá-las pela linha de comando.
:::

## Fundamentos do Compute Engine e opções de VM

### O Compute Engine em um parágrafo

O **Compute Engine** oferece máquinas virtuais sobre a infraestrutura do Google. Uma VM é criada em uma **zona** (por exemplo, `europe-west4-a`) dentro de uma **região**. Ela tem um tipo de máquina que define vCPU e memória, um disco de inicialização, discos extras opcionais, uma ou mais interfaces de rede em uma sub-rede da VPC e uma conta de serviço associada. Você paga enquanto a VM está em execução (VMs paradas não pagam pela computação, mas os discos e os endereços reservados continuam sendo cobrados).

### Famílias e tipos de máquina

Os tipos de máquina são agrupados por finalidade:

| Família | Uso típico | Observações |
|---|---|---|
| Uso geral (E2, N2, N4, C3 e outras) | Servidores web, bancos de dados pequenos, desenvolvimento e testes | E2 é otimizada para custo; a série N equilibra preço e desempenho |
| Otimizadas para computação (C2, H3) | Computação de alto desempenho, servidores de jogos | Alto desempenho por núcleo |
| Otimizadas para memória (série M) | Grandes bancos de dados em memória | Proporção muito alta de memória por vCPU |
| Otimizadas para armazenamento (Z3) | Cargas com grande SSD local | Armazenamento local rápido |
| Otimizadas para aceleradores (séries A e G) | Cargas com GPU e treinamento | GPUs conectadas |

Dentro de uma família, você escolhe um tipo **predefinido**, como `e2-standard-4`, ou um **tipo de máquina personalizado** que define vCPU e memória separadamente, quando nenhum tamanho predefinido serve. Os tipos de máquina podem ser alterados: pare a VM, troque o tipo e inicie-a de novo. Você não pode mudar a família de qualquer VM a qualquer momento, então confira a nota de compatibilidade no planejamento.

### Discos de inicialização e outros discos

Uma VM inicia a partir de um **disco de inicialização** criado a partir de uma **imagem**. Existem imagens públicas para Debian, Ubuntu, Rocky, Windows Server e outras, agrupadas por **família de imagens** (por exemplo, `debian-12`), que sempre aponta para a imagem mais nova da família. As imagens personalizadas guardam a sua própria configuração.

Os tipos de disco são escolhidos por desempenho e custo: os tipos **Persistent Disk** (balanced, SSD, standard) e os tipos **Hyperdisk** (para desempenho mais alto e ajustável). O **Local SSD** é fisicamente conectado ao servidor, é muito rápido, e seus dados são perdidos quando a VM é parada ou excluída, então nunca o use como única cópia. Os discos persistentes regionais replicam de forma síncrona entre duas zonas de uma região e suportam failover.

### Modelos de provisionamento: padrão e spot

Uma VM **padrão** roda até você pará-la. Uma **VM Spot** usa capacidade ociosa com um grande desconto, mas o Compute Engine pode **interromper preventivamente** (parar ou excluir) a VM a qualquer momento, com pouco aviso. Não há tempo máximo de execução. Use Spot para trabalhos em lote tolerantes a falhas, como a conciliação noturna, se ela puder criar pontos de controle ou ser reiniciada. Nunca use para uma única instância de um serviço que precisa permanecer no ar.

Você também pode escolher uma **ação de término** para VMs Spot (parar ou excluir), para que uma VM interrompida possa ser reiniciada depois, e pode definir uma **política de manutenção** para VMs padrão: migração ao vivo ou término.

### Rede e identidade na criação

Na criação, você escolhe a rede e a sub-rede, se a VM recebe um **IP externo** e a **conta de serviço** que ela usa para chamar as APIs do Google. Prefira uma conta de serviço gerenciada pelo usuário, com apenas os papéis que a carga de trabalho precisa, em vez da conta de serviço padrão do Compute Engine, que historicamente tem um papel de Editor amplo. Para VMs sem IP externo, o acesso de saída passa pelo Cloud NAT (lição 2.3b) e o acesso administrativo pelo encaminhamento TCP do IAP.

## Provisionar uma VM ajustada

Crie a VM sempre ligada da ferramenta web com um IP interno reservado e sem endereço externo:

```bash
gcloud compute addresses create web-tool-ip --region=europe-west4 \
  --subnet=app-subnet --addresses=10.20.0.10

gcloud compute instances create web-tool \
  --zone=europe-west4-a \
  --machine-type=e2-medium \
  --subnet=app-subnet \
  --private-network-ip=10.20.0.10 \
  --no-address \
  --image-family=debian-12 --image-project=debian-cloud \
  --boot-disk-size=20GB --boot-disk-type=pd-balanced \
  --service-account=web-tool-sa@ecom-web-dev-4822.iam.gserviceaccount.com \
  --scopes=cloud-platform \
  --labels=team=finance,env=dev
```

Crie a VM de lote como uma VM Spot, com um disco de dados SSD maior que sobrevive à exclusão da VM:

```bash
gcloud compute disks create recon-data --size=300GB --type=pd-ssd --zone=europe-west4-a

gcloud compute instances create recon-batch \
  --zone=europe-west4-a \
  --machine-type=n2-standard-8 \
  --provisioning-model=SPOT \
  --instance-termination-action=STOP \
  --disk=name=recon-data,mode=rw,auto-delete=no \
  --image-family=debian-12 --image-project=debian-cloud
```

`auto-delete=no` mantém o disco se a VM for excluída, o que importa quando a interrupção preventiva exclui a VM. Para um script de inicialização que monta e processa os dados a cada início, passe `--metadata-from-file=startup-script=run-batch.sh`.

As mesmas duas VMs no Terraform:

```hcl
resource "google_compute_instance" "recon" {
  name         = "recon-batch"
  machine_type = "n2-standard-8"
  zone         = "europe-west4-a"
  scheduling {
    provisioning_model          = "SPOT"
    preemptible                 = true
    automatic_restart           = false
    instance_termination_action = "STOP"
  }
  boot_disk {
    initialize_params { image = "debian-cloud/debian-12" }
  }
  network_interface { subnetwork = "app-subnet" }
}
```

### Escolhendo rapidamente

| Situação | Escolha |
|---|---|
| Ferramenta web constante e pequena | VM padrão E2 ou N2, disco balanced |
| Lote que pode ser interrompido | VM Spot, com projeto preparado para reinício |
| Precisa de uma proporção de CPU para memória fora do padrão | Tipo de máquina personalizado |
| Precisa sobreviver à perda de uma zona | Disco persistente regional ou um grupo de instâncias gerenciado entre zonas |
| Precisa de armazenamento temporário muito rápido | Local SSD, com uma cópia em outro lugar |

## Pontos de atenção operacionais

- **Colocar um serviço crítico único em uma VM Spot.** Ela pode ser interrompida e não há tempo máximo de execução. Use VMs padrão, ou um grupo, para serviços.
- **Deixar a conta de serviço padrão com escopos amplos.** Crie uma conta dedicada e use o escopo `cloud-platform`, deixando os papéis do IAM fazerem a limitação real.
- **Guardar a única cópia dos dados no Local SSD.** Ela não sobrevive a uma parada. Trate-o como espaço temporário.
- **Escolher uma zona sem verificar a capacidade.** Uma zona pode não ter um tipo de máquina. Teste em outra zona ou reserve capacidade.
- **Esquecer que VMs paradas continuam gerando custo com discos e endereços estáticos.** Exclua o que não precisa.
- **Achar que as imagens avançam sozinhas.** Uma família de imagens avança para a versão mais nova. Fixe um nome de imagem específico quando precisar de builds repetíveis.

:::warning VMs Spot podem ser preemptadas com pouco aviso
As VMs Spot têm descontos expressivos em relação às VMs on-demand padrão e são adequadas para jobs em lote sem estado, executores de CI e pools de workers tolerantes a falhas. Não execute um banco de dados de nó único nem um serviço singleton com estado em uma VM Spot, pois o Google Cloud pode encerrá-la quando precisar da capacidade em outro lugar.
:::

:::predict Uma equipe precisa de 8 vCPUs e 64 GB de RAM em uma única VM do Compute Engine para um cache de análise em memória, mas nenhum tamanho padrão `e2-standard` corresponde exatamente a essa proporção. Qual opção evita pagar por núcleos não utilizados?
Use um **tipo de máquina personalizado** (por exemplo, E2 ou N2 custom) para definir proporções exatas de vCPU e memória de acordo com a carga, reduzindo desperdício sem exigir mudanças na aplicação.
:::

:::exam-lens O que o exame testa
- Associe uma carga de trabalho a uma família de máquinas e decida entre tipos predefinidos e personalizados.
- Escolha entre provisionamento padrão e Spot conforme a tolerância da carga de trabalho a interrupções.
- Escolha os tipos de disco por necessidade de desempenho e durabilidade, e reconheça que o Local SSD é efêmero.
- Crie uma VM com a rede certa, os rótulos e uma conta de serviço dedicada pela CLI.
- Saiba que uma VM não precisa de IP externo quando usa acesso privado e Cloud NAT.
:::
