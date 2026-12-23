---
id: saa-l-3.2
exam: saa-c03
lang: pt-br
title: "Computação de alto desempenho: tipos de instância EC2, grupos de posicionamento e escalonamento elástico"
summary: "Selecione famílias, tamanhos e recursos de instâncias EC2 que se ajustem à carga de trabalho e projete computação elástica com o Auto Scaling."
---

## Cenário

Um laboratório de genômica roda três tipos de trabalho no EC2: uma análise em memória, com uso intenso de memória, de conjuntos de dados de 600 GB; uma simulação fortemente acoplada em 64 nós, que trocam mensagens o tempo todo; e um portal web que só fica movimentado no horário comercial. Cada trabalho roda hoje no mesmo tipo de instância de uso geral, e a simulação é lenta por causa da latência de rede entre os nós. Você deve escolher os tipos de instância e os recursos para cada um.

## O que você precisa saber

### Famílias de instâncias EC2

O nome de um tipo de instância codifica família, geração, atributos e tamanho, por exemplo `m7g.xlarge`: família `m`, geração 7, atributo `g` (processador Graviton), tamanho `xlarge`. As famílias são agrupadas por finalidade:

| Categoria | Famílias (exemplos) | Ponto forte | Uso |
|---|---|---|---|
| Uso geral | M, T | Equilíbrio entre CPU, memória e rede. A família T é de rajada, com créditos de CPU | Servidores web, bancos pequenos, desenvolvimento e testes |
| Otimizadas para computação | C | Muita CPU por memória | Processamento em lote, codificação de mídia, modelagem científica, servidores de jogos |
| Otimizadas para memória | R, X, z | Muita memória por vCPU | Bancos e caches em memória, análises grandes |
| Otimizadas para armazenamento | I, D, H | NVMe local rápido ou HDD denso, IOPS alto | NoSQL, data warehouses, sistemas de arquivos distribuídos |
| Computação acelerada | P, G, Inf, Trn, F | GPUs, AWS Inferentia e Trainium, FPGAs | Treinamento e inferência de aprendizado de máquina, gráficos |
| Computação de alto desempenho | Hpc | Ajustadas para HPC fortemente acoplado | Simulações, CFD |

Opções de processador: Intel, AMD e **AWS Graviton** (Arm), que muitas vezes oferece melhor relação preço e desempenho para cargas Linux que suportam Arm. Os sufixos de letra indicam recursos: `a` AMD, `g` Graviton, `i` Intel, `d` disco local, `n` rede aprimorada, `e` memória ou armazenamento extra.

O **Sistema Nitro** transfere a virtualização para hardware dedicado, dando desempenho próximo ao do bare metal, rede aprimorada e otimização para EBS. A **rede aprimorada** (ENA) e o **Elastic Fabric Adapter (EFA)** oferecem alta taxa de transferência e baixa latência, e o EFA suporta bypass do sistema operacional para MPI e aprendizado de máquina.

### Instâncias de rajada

As instâncias da família T acumulam créditos de CPU quando estão ociosas e os gastam sob carga. Elas servem bem a cargas irregulares e de média baixa, como o portal. Se os créditos acabam, o desempenho cai para a linha de base (ou, no modo ilimitado, você paga pelo excedente). Uma carga constantemente ocupada deve usar M ou C.

### Grupos de posicionamento

Os grupos de posicionamento influenciam onde as instâncias rodam no hardware:

| Estratégia | Efeito | Uso |
|---|---|---|
| Cluster | Agrupa as instâncias próximas em uma AZ, com rede de baixa latência e alta taxa de transferência | HPC fortemente acoplado, simulações |
| Spread | Cada instância em hardware distinto, até sete por AZ por grupo | Algumas instâncias críticas que não podem falhar juntas |
| Partition | Grupos de instâncias em partições com racks de hardware separados | Grandes armazenamentos distribuídos, como Hadoop, Cassandra, Kafka |

Para a simulação de 64 nós, um grupo de posicionamento em cluster com instâncias compatíveis com EFA em uma única AZ dá a menor latência. A contrapartida: todos os nós compartilham uma AZ e o hardware, então use-o para trabalhos que podem ser executados de novo.

### Ajustando recursos à demanda

Dimensione com base em medições, e não em palpites. Use as métricas do CloudWatch (CPU, memória pelo agente, rede), as recomendações do AWS Compute Optimizer e testes de carga. Um trabalho limitado pela memória não fica mais rápido com mais vCPUs. Um trabalho limitado pela CPU não se beneficia de instâncias otimizadas para memória.

### Escalonamento elástico

Os grupos do Auto Scaling, vistos antes, adicionam e removem capacidade. Para desempenho, escolha métricas que mostrem a saturação antes que os usuários a sintam: CPU média, número de requisições por alvo, E/S de rede ou métricas personalizadas, como profundidade da fila e latência. O **escalonamento preditivo** prepara a capacidade antes de picos cíclicos. Os **pools aquecidos** (warm pools) encurtam a inicialização. Os **grupos de instâncias mistas** diversificam entre tipos de instância e pools de capacidade, para aumentar a chance de encontrar capacidade. O AWS Auto Scaling (recurso de planos de escalonamento) pode coordenar o escalonamento de vários recursos, e o Application Auto Scaling cuida do ECS, do DynamoDB e de outros.

### Outros recursos de desempenho

- **Hibernação** salva a RAM no EBS e retoma rapidamente, útil para aplicações de inicialização lenta.
- Para um modelo que resume textos, teste instâncias **EC2 Inf2**. Elas usam chips AWS Inferentia2 para acelerar a inferência. Compare a latência com a mesma taxa de solicitações.
- **Dedicated Hosts e Dedicated Instances** atendem a necessidades de licenciamento e conformidade, não de desempenho.
- **Nitro Enclaves** isolam o processamento sensível.
- **Reservas de capacidade** garantem capacidade em uma AZ.

## Como funciona na prática

Corrigindo o laboratório de genômica:

1. Análise em memória: migre de `m6i.4xlarge` para uma instância `r7i.24xlarge`. Meça com o agente do CloudWatch: o uso de memória estava em 95%, enquanto a CPU estava em 20%, o que mostra um gargalo de memória. Confirme se os 768 GiB dão folga suficiente para os 600 GB de dados em memória.
2. Simulação: crie um grupo de posicionamento em cluster e lance 64 instâncias `hpc7a` ou `c7gn` com EFA em uma única AZ. Use o FSx for Lustre para os dados compartilhados.
3. Portal: use instâncias `t4g.medium` (Graviton, de rajada) em um grupo do Auto Scaling, com uma ação programada que eleve a capacidade mínima às 07:30 e rastreamento de alvo na CPU de 45%.
4. Revise as recomendações do Compute Optimizer todo mês.

```bash
aws ec2 create-placement-group --group-name sim-cluster --strategy cluster
aws ec2 run-instances --image-id ami-0abc1234 --instance-type hpc7a.96xlarge --count 64 \
  --placement GroupName=sim-cluster --network-interfaces DeviceIndex=0,InterfaceType=efa,SubnetId=subnet-0abc1234
```

Confira os detalhes da instância antes de lançar com:

```bash
aws ec2 describe-instance-types --instance-types r7i.24xlarge --query "InstanceTypes[].[VCpuInfo.DefaultVCpus,MemoryInfo.SizeInMiB]"
```

Meça o resultado após qualquer mudança de tipo de instância ou de política de escalonamento, usando o mesmo teste de carga de antes, para saber que o ganho é real.

## Armadilhas comuns

- **Escolher só pela quantidade de vCPUs.** Memória, rede e limites de armazenamento decidem muitos resultados.
- **Rodar cargas constantes em instâncias de rajada.** Os créditos acabam.
- **Posicionamento em cluster sem plano de nova tentativa.** Um erro de capacidade em uma AZ interrompe o lançamento. Lance todas as instâncias juntas e tenha um plano B.
- **Espalhar nós sensíveis à latência por AZs.** A latência e o custo entre AZs prejudicam trabalhos fortemente acoplados.
- **Ignorar o Graviton.** Muitas cargas Linux rodam mais baratas e mais rápidas nele, após uma recompilação ou uma mudança na imagem base.
- **Não coletar métricas de memória.** O EC2 não envia a memória ao CloudWatch por padrão. Instale o agente.

## Foco do exame

- Selecione a família de instância a partir do gargalo da carga: computação, memória, armazenamento ou aceleradores.
- Escolha um tipo de grupo de posicionamento para latência, isolamento de falhas ou grandes sistemas distribuídos.
- Use EFA e rede aprimorada para HPC e aprendizado de máquina.
- Decida quando instâncias de rajada se encaixam.
- Escolha métricas e políticas de escalonamento que correspondam aos padrões de demanda.

## Resumo

- As famílias de instâncias atendem às necessidades de computação, memória, armazenamento, aceleradores e HPC. O Graviton oferece relação preço e desempenho.
- As instâncias T de rajada atendem cargas irregulares e de média baixa.
- Os grupos de posicionamento cluster, spread e partition controlam a latência e os domínios de falha.
- Dimensione com base em métricas e no Compute Optimizer.
- O Auto Scaling com a métrica certa mantém o desempenho estável conforme a demanda muda.
- O EFA e o Nitro fornecem a rede para HPC e aprendizado de máquina.
