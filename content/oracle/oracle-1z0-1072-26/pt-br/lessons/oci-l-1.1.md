---
id: oci-l-1.1
exam: oracle-1z0-1072-26
lang: pt-br
title: "Escolhendo shapes, hosts e modelos de capacidade no OCI Compute"
summary: "Selecione entre máquinas virtuais, servidores bare metal, dedicated virtual machine hosts, shapes flexíveis e capacidade on-demand, preemptible ou reservada na Oracle Cloud Infrastructure."
---

:::brief Chamado de capacidade na segunda-feira de manhã
Uma equipe de análise de saúde tem três solicitações de computação separadas na fila para a mesma região. Uma camada de API precisa de 6 OCPUs e 48 GB de memória por nó, um banco de dados clínico regulado exige isolamento de hardware físico single-tenant para VMs e um analisador de lotes noturno precisa de capacidade de computação de curta duração capaz de tolerar encerramento repentino. Tratar todas as três cargas de trabalho como VMs on-demand genéricas viola regras de conformidade ou deixa recursos subutilizados.
:::

## Máquinas virtuais, bare metal e hosts dedicados

O Oracle Cloud Infrastructure (OCI) Compute executa cargas de trabalho em dois modelos principais de instância: instâncias **bare metal** e **máquinas virtuais (VMs)**. Uma instância bare metal entrega à sua tenancy um servidor físico inteiro, sem camada de hypervisor gerenciada pela Oracle. Você obtém acesso direto a todos os núcleos físicos de CPU, memória e armazenamento NVMe local (em shapes DenseIO), o que atende computação de alto desempenho, bancos de dados grandes ou cargas de trabalho que exigem executar seu próprio hypervisor ou proíbem compartilhamento de hardware multi-tenant.

Uma **máquina virtual** executa em hosts físicos multi-tenant gerenciados pelo hypervisor da Oracle. As VMs isolam tenancies logicamente na fronteira do hypervisor, permitindo provisionamento rápido e dimensionamento flexível. A maioria das camadas web, microsserviços e servidores de aplicação corporativos executa em VMs porque escalam rapidamente e não exigem um servidor físico inteiro.

Quando regras de conformidade ou licenciamento de software proíbem compartilhar um host físico com outras tenancies da OCI, mas você ainda quer várias VMs menores em vez de um único servidor bare metal grande, use um **Dedicated Virtual Machine Host (DVMH)**. Um dedicated virtual machine host aloca um servidor físico single-tenant inteiro para sua tenancy, e a OCI executa o hypervisor para que você possa posicionar várias instâncias VM nesse host dedicado.

| Modelo de computação | Hypervisor gerenciado pela Oracle | Isolamento físico | Caso de uso típico |
|---|---|---|---|
| **Standard VM** | Sim | Host multi-tenant | Aplicações web, APIs, camadas corporativas gerais |
| **Bare Metal (BM)** | Não | Servidor físico single-tenant | HPC, cargas não virtualizadas, hypervisors próprios |
| **Dedicated VM Host (DVMH)** | Sim | Servidor físico single-tenant | VMs reguladas, licenciamento BYOL por núcleo que exige isolamento físico |

:::exam-lens Escolhendo entre BM e DVMH
Em cenários da prova 1Z0-1072-26, observe com atenção se a equipe precisa de **zero sobrecarga de hypervisor** ou de **várias VMs isoladas em hardware privado**. Acesso direto ao hardware sem hypervisor da Oracle aponta para um shape **bare metal**. Executar instâncias VM separadas em um servidor físico single-tenant por regras regulatórias ou de licenciamento aponta para um **Dedicated Virtual Machine Host**.
:::

## Shapes flexíveis e arquiteturas de processador

Na OCI, um **shape** define o número de CPUs, a quantidade de memória, a largura de banda de rede e o máximo de VNICs ou anexos de armazenamento alocados a uma instância. Shapes fixos legados agrupam proporções fixas de CPU e memória, enquanto **shapes flexíveis** (`*.Flex`) permitem escolher o número exato de OCPUs e memória (em GB) de forma independente dentro dos limites suportados pelo shape.

Saber como a OCI define uma **OCPU** entre arquiteturas de processador evita erros de dimensionamento:

- **Processadores x86 (AMD e Intel)**: Cada OCPU representa um núcleo físico com duas threads de hardware, portanto **1 OCPU equivale a 2 vCPUs** (`VM.Standard.E4.Flex`, `VM.Standard.E5.Flex`, `VM.Standard3.Flex`, `VM.Optimized3.Flex`).
- **Processadores Arm (Ampere Altra)**: Cada OCPU representa um núcleo físico com uma única thread e sem multithreading simultâneo, portanto **1 OCPU equivale a 1 vCPU** (`VM.Standard.A1.Flex`).
- **Famílias de shapes**: Shapes Standard (`Standard`) equilibram computação, memória e rede para cargas gerais; shapes Dense I/O (`DenseIO`) incluem SSDs NVMe anexados localmente para bancos de dados de alto IOPS e sistemas de arquivos em cluster; shapes GPU (`GPU`) aceleram treinamento de IA e renderização; shapes HPC (`HPC`) atendem trabalhos paralelos fortemente acoplados com rede de cluster.

Shapes flexíveis também suportam redimensionamento vertical sem reconstruir a instância do zero. Você pode alterar a contagem de OCPUs ou a alocação de memória de uma VM flexível (ou alternar entre shapes compatíveis dentro da mesma família de processador) parando a instância, editando sua configuração de shape e iniciando-a novamente. Tenha em mente que a largura de banda de rede escala proporcionalmente ao número de OCPUs alocadas em shapes flexíveis, portanto reduzir OCPUs também reduz o throughput máximo da NIC.

:::warning Mudanças de família de processador durante o redimensionamento
Alterar uma instância de um shape flexível AMD como `VM.Standard.E4.Flex` para um shape Arm como `VM.Standard.A1.Flex` não é um redimensionamento in-place. Binários do sistema operacional e drivers compilados para x86_64 não conseguem inicializar em Arm64. Planeje movimentações entre arquiteturas como novas implantações a partir de imagens compatíveis com a arquitetura.
:::

## Tipos de capacidade: on-demand, preemptible e reservada

Depois de escolher um shape, você decide como a OCI provisiona e garante a capacidade física subjacente. A OCI oferece três tipos principais de capacidade para cargas de computação padrão:

1. **Capacidade on-demand**: O modelo padrão. Você paga pela capacidade de computação em execução por segundo, sem compromisso de longo prazo. A capacidade vem do pool regional compartilhado no availability domain escolhido. Se um availability domain ficar com pouca folga em um shape especializado durante pico regional de demanda, uma solicitação de inicialização ou scale-out on-demand pode falhar com erro de falta de capacidade de host.
2. **Preemptible instances**: Executam em capacidade ociosa da OCI com tarifa menor que instâncias on-demand, com a contrapartida de que a OCI pode recuperar a capacidade sempre que precisar dela em outro lugar. Antes de encerrar uma preemptible instance, a OCI emite um evento `instancepreemptionaction` pelo serviço **OCI Events** **2 minutos** antes do início do encerramento. Cargas de trabalho em preemptible instances devem lidar com interrupção repentina, como workers em lote stateless, runners de CI ou jobs de renderização com checkpoint.
3. **Capacity reservations**: Garantem capacidade de computação antecipadamente dentro de um **availability domain** específico para um shape específico (ou até cinco configurações de instância por reserva). Quando uma aplicação ou runbook de recuperação de desastres não pode tolerar erro de falta de capacidade durante failover ou pico programado de tráfego, iniciar instâncias contra uma capacity reservation existente consome do seu pool garantido.

Entender o que não pode ser combinado com capacity reservations e preemptible instances é cobrado com frequência na prova:

| Recurso ou restrição | On-demand | Preemptible | Capacity reservation |
|---|---|---|---|
| **Garantia de capacidade** | Melhor esforço a partir do pool | Nenhuma (recuperável) | Garantida no AD escolhido |
| **Aviso de interrupção** | Apenas manutenção planejada | Aviso de 2 minutos via Events | Apenas manutenção planejada |
| **Compatível com DVMH** | Sim | Não | Não |
| **Compatível com bare metal** | Sim | Não | Sim |
| **Compatível com VMs burstable** | Sim | Não | Não |
| **Cobrança por capacidade não usada** | Não | Não | Sim (cobrada enquanto reservada) |

Preemptible instances não podem executar em shapes bare metal, instâncias burstable ou dedicated virtual machine hosts, e não podem usar capacity reservations. Da mesma forma, capacity reservations aplicam-se a shapes VM e bare metal em um availability domain específico, não a preemptible instances ou dedicated virtual machine hosts.

:::predict Preveja antes de conferir: você cria uma capacity reservation para 10 instâncias `VM.Standard.E5.Flex` no AD-1, inicia 6 instâncias contra ela e depois para 2 dessas instâncias sem encerrá-las. Quantos slots não utilizados permanecem disponíveis na reserva para novas inicializações?
Apenas **4** slots permanecem não utilizados. Na OCI, uma instância **parada** (stopped) iniciada contra uma capacity reservation continua mantendo sua capacidade reservada para garantir que possa iniciar novamente. A capacidade retorna ao pool disponível da reserva apenas quando a instância é **encerrada** (terminated).
:::

## Inspecionando shapes e reservas com a OCI CLI

Administradores verificam shapes disponíveis e inspecionam capacity reservations diretamente pela OCI CLI antes de automatizar implantações. Os comandos abaixo listam os shapes de VM disponíveis em um compartimento e inspecionam as contagens usada e disponível de uma capacity reservation existente.

```bash
# Listar shapes de computação disponíveis em um compartimento e availability domain
oci compute shape list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --availability-domain "Uocm:PHX-AD-1" \
  --output table

# Criar uma compute capacity reservation em um availability domain específico
oci compute capacity-reservation create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --availability-domain "Uocm:PHX-AD-1" \
  --display-name "prod-api-ad1-res" \
  --instance-reservation-configs '[{"instanceShape":"VM.Standard.E5.Flex","reservedCount":6,"instanceShapeConfig":{"ocpus":4,"memoryInGBs":32}}]'

# Inspecionar capacidade usada vs disponível em uma reserva existente
oci compute capacity-reservation get \
  --capacity-reservation-id ocid1.capacityreservation.oc1.phx.exampleuniqueID
```

Observe o parâmetro `--availability-domain` em `capacity-reservation create`. Como capacity reservations reservam hardware físico dentro de um único availability domain, você não pode compartilhar uma única capacity reservation entre AD-1 e AD-2. Arquiteturas de alta disponibilidade que abrangem vários availability domains criam reservas separadas em cada availability domain de destino.

## Resolvendo o chamado da segunda-feira

Voltando às três solicitações da equipe de análise de saúde, cada carga de trabalho mapeia para uma escolha distinta de computação em vez de um único modelo padrão:

- **Camada de API (6 OCPUs, 48 GB de RAM)**: Implante um shape de VM flexível como `VM.Standard.E5.Flex` ou `VM.Standard.E4.Flex`. Se a camada de API escalar horizontalmente durante horários conhecidos de relatórios clínicos ou fizer failover entre ADs, combine-a com uma capacity reservation com escopo de AD em cada availability domain de destino.
- **Banco de dados clínico regulado**: Posicione as VMs do banco de dados em um **Dedicated Virtual Machine Host** se a política exigir servidores físicos single-tenant mantendo o ciclo de vida de VM gerenciado pela OCI, ou escolha um shape **Bare Metal** se o software de banco de dados exigir acesso direto ao hardware físico sem camada de hypervisor.
- **Analisador de lotes noturno**: Configure **preemptible instances** para nós worker stateless e anexe uma regra do OCI Events monitorando `instancepreemptionaction` para que os workers drenem tarefas atuais e gravem checkpoints dentro da janela de aviso de 2 minutos.

Alinhar flexibilidade de shape, isolamento físico e garantias de capacidade a cada carga de trabalho mantém a computação previsível durante picos regionais de demanda e evita compromissos de hardware ocioso onde as cargas toleram interrupção.
