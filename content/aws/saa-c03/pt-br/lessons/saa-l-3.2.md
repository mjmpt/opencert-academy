---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: pt-br
title: "Computação de alto desempenho: tipos de instância EC2, placement groups e escala elástica"
summary: "Identifique o recurso limitante, compare tipos de instância EC2 e valide posicionamento e escala com desempenho medido."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três equipes relatam gargalos EC2 diferentes
Um laboratório de computação científica usa a mesma família de instâncias de uso geral em três jobs. Uma comparação em memória atinge um conjunto de trabalho de 600 GiB. Uma simulação de 64 nós passa boa parte do tempo trocando dados entre ranks. Um portal de status fica quieto à noite e recebe picos de tráfego durante o horário comercial. O chamado de capacidade pede uma instância candidata e uma comparação repetível para cada carga de trabalho.
:::

## Classifique o gargalo com uma execução representativa

Para a análise limitada por memória, acompanhe o uso máximo de memória, a atividade de swap e o tempo de execução. Uma entrada de 600 GiB pode crescer ou diminuir na memória. Meça o conjunto de trabalho real com o processo real. Depois da medição do aplicativo, reserve espaço para o sistema operacional, processos paralelos e crescimento. Mais vCPUs, por si só, não garantem que os dados caibam. Para a simulação, meça separadamente o tempo de computação e o tempo de espera por comunicação. Mais computação por nó pode deixar o cluster esperando pelo mesmo padrão de comunicação. Portanto, acompanhe a eficiência de escala ao adicionar ranks.

O portal tem outra restrição. Meça a latência p95 e a taxa de solicitações durante picos. Compare CPU alta intermitente com carga sustentada que possa esgotar CPU credits. Se a resposta lenta vier de uma reconexão a banco de dados ou de espera por uma API downstream, expandir a frota web pode aumentar a pressão sobre essa dependência. Registre uma solicitação concluída e o tempo gasto; depois decomponha as etapas lentas.

| Gargalo medido | Categoria de instância a avaliar | Verificação antes de um compromisso |
|---|---|---|
| Codificação ou análise intensiva de CPU | Compute optimized, como família C | Tempo com o mesmo tamanho de entrada e quantidade utilizável de vCPUs |
| Conjunto de trabalho grande em memória | Memory optimized, como R ou X | Memória residente, swap e espaço para o sistema operacional |
| Scratch local temporário de alto throughput | Storage optimized com instance store compatível | Recuperação do aplicativo quando os dados locais desaparecerem |
| Inferência limitada por GPU ou acelerador | Accelerated computing, como Inf2 para inferência compatível | Compatibilidade de modelo e runtime, throughput e latência |
| CPU média baixa com bursts curtos | Burstable performance, como uma família T compatível | Saldo de créditos, baseline e cobranças excedentes |
| Simulação paralela fortemente acoplada | EC2 com capacidade para HPC e suporte de rede adequado | Tempo de comunicação entre nós e disponibilidade de posicionamento |

Um tipo de instância EC2 reflete família, geração, atributos e tamanho. Compare as arquiteturas de CPU compatíveis antes de mover uma imagem. Não presuma que um binário ou dependência x86 será executado sem alterações em uma instância AWS Graviton baseada em Arm. Teste o build e o ambiente de runtime e, depois, compare cargas equivalentes. Por exemplo, a [página de instâncias AWS Inf2](https://aws.amazon.com/ec2/instance-types/inf2/) descreve AWS Inferentia2 para cargas de inferência, inclusive sumarização de texto. Meça a latência e o throughput de solicitações com os mesmos comprimentos de entrada e saída antes de concluir que um acelerador melhora o gargalo do serviço.

## Inspecione as capacidades documentadas das instâncias

O [exemplo 1 da AWS CLI describe-instance-types](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples) consulta um tipo de instância especificado. Esta adaptação somente leitura compara dois tamanhos R7i para o laboratório. Use um profile da AWS CLI com permissão para descrever tipos de instância EC2 e a Região prevista.

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

A saída de exemplo projeta capacidades documentadas pela AWS. Os resultados podem aparecer em outra ordem. A [especificação R7i](https://aws.amazon.com/ec2/instance-types/r7i/) lista memória em GiB. Multiplique por 1.024 para comparar com o valor da AWS CLI em MiB.

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

A opção de 256 GiB não comporta o conjunto de trabalho medido de 600 GiB. A opção de 768 GiB deixa 168 GiB para outros usos de memória no pico medido. Confira picos de memória sob concorrência de produção e compare o custo por execução concluída. A existência de uma especificação de instância não garante capacidade na AZ desejada. Verifique ofertas do tipo, quota e disponibilidade de capacidade no ambiente planejado. Use a mesma entrada e saída esperada nos dois casos de teste para não comparar quantidades diferentes de trabalho.

## Escolha o posicionamento para comunicação e limites de falha

Um cluster placement group pode ajudar nós fortemente acoplados que se comunicam com frequência. Ele posiciona as instâncias em um segmento de rede de alta largura de banda dentro de uma AZ. Elastic Fabric Adapter (EFA) oferece transporte de baixa latência para aplicativos e bibliotecas HPC compatíveis. Confira a compatibilidade da instância, da imagem e do aplicativo antes de selecioná-lo. Execute a mesma simulação de 64 nós com a configuração de rede planejada e compare o tempo de troca de mensagens e a conclusão geral. Considere deliberadamente a dependência de uma AZ. Preserve checkpoints fora do limite de falha do job e prepare capacidade alternativa para uma nova execução.

Compare o ganho de velocidade com a capacidade solicitada. Se a simulação levar 80 minutos em 32 nós e 50 minutos em 64 nós, dobrar os nós melhora o tempo decorrido por um fator de 1,6. Em uma comparação aproximada de capacidade de computação, a primeira execução usa 2.560 node-minutes e a segunda usa 3.200. Sob essas hipóteses, o resultado mais rápido pode cumprir um prazo mais apertado, mas consome mais capacidade. Inclua o início dos workers e o carregamento de dados na comparação operacional. Se uma terceira execução com EFA reduzir o tempo de espera por comunicação, registre essa redução separadamente das mudanças no processamento por nó.

Um spread placement group é útil para um conjunto pequeno de instâncias que o aplicativo quer em racks distintos. Para spread no nível de rack em uma Região, o limite atual é de sete instâncias em execução por AZ e por placement group. Um partition placement group separa racks entre partições para que um sistema de dados distribuído possa colocar cópias em domínios de falha distintos. Colocar duas réplicas de dados na mesma partição enfraqueceria essa escolha. Verifique o posicionamento do aplicativo e o comportamento da replicação, não somente a configuração do grupo. Use várias AZs quando o serviço precisar sobreviver especificamente à perda de uma AZ inteira.

## Teste a resposta do portal a um pico

Instâncias burstable usam CPU credits para operar acima do baseline. No modo Standard, um saldo de créditos esgotado limita o desempenho ao baseline. No modo Unlimited, uso sustentado acima do baseline pode gerar cobranças excedentes conforme o modelo de preços aplicável. Confira as métricas de créditos junto da latência do aplicativo e da carga diária de CPU. Uma frota com carga alta sustentada pode se adequar melhor a uma instância de uso geral ou compute optimized do que a um modelo burstable. Para decidir, meça as horas de trabalho útil por instância em um dia típico e compare métricas durante todo o ciclo de demanda.

Para um portal cujo pico em horário comercial é previsível, considere programar um aumento da capacidade disponível antes da abertura. Use target tracking com uma métrica que reflita a demanda enquanto a frota cresce. Verifique se as novas instâncias ficam saudáveis e se a latência cai antes do pico comercial. Revise recomendações do AWS Compute Optimizer como outro dado. Se o período observado não incluir um pico sazonal ou não tiver métricas de memória, rejeite uma redução de tamanho que não atenda à necessidade medida nesse pico.

No registro do release, capture o tipo de instância antigo e novo, arquitetura de CPU, versão do software, imagem, tamanho de entrada de teste e carga máxima. Repita as mesmas consultas do portal nas duas configurações durante a janela de mudança. Use a latência do aplicativo e uma solicitação concluída como critério de aceitação. Faça rollback para o launch template anterior se a mudança de arquitetura ou runtime quebrar uma dependência necessária ao portal.

:::exam-lens Diferencie especificação, posicionamento e elasticidade
Use o gargalo medido para selecionar a categoria de instância. Use posicionamento e uma interface de rede adequada para restrições de comunicação ou isolamento. Use capacidade elástica para demanda variável. Compare tipos candidatos na Região prevista e verifique desempenho do cliente ou job com os mesmos dados de teste após uma mudança.
:::
