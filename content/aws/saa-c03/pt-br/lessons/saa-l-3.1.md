---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: pt-br
title: "Armazenamento de blocos e arquivos de alto desempenho: EBS, instance store, EFS e FSx"
summary: "Separe requisitos de IOPS, taxa de transferência, latência, compartilhamento e falha antes de escolher armazenamento de blocos ou arquivos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A equipe tem quatro solicitações de armazenamento distintas
Uma empresa de análise executa um banco PostgreSQL no EC2. Suas pequenas gravações aleatórias exigem latência estável no pico. Trabalhos em lote precisam de vazão para grandes arquivos sequenciais. Servidores Linux em várias AZs precisam montar simultaneamente um diretório de relatórios. Uma equipe Windows precisa de acesso SMB controlado por Active Directory. A compra chama os quatro de armazenamento rápido. O ticket de mudança exige uma meta separada de desempenho e acesso para cada um.
:::

## Defina a unidade de desempenho e o modelo de compartilhamento

IOPS conta operações por segundo. Taxa de transferência (throughput) mede bytes por segundo. Latência mede quanto tempo uma operação leva. Se uma aplicação emite 18.000 operações por segundo com tamanho médio de 16 KiB, a largura de banda fica em torno de 281 MiB/s nessa carga simplificada. Verifique os dois números porque atingir um limite pode reduzir as operações concluídas. Com outro tamanho de solicitação, a mesma contagem move mais ou menos dados. Meça a proporção de leitura/gravação, profundidade de fila e latência por percentil.

Um dispositivo de bloco apresenta um volume ao sistema operacional. Um serviço de arquivos expõe um conjunto compartilhado de caminhos via protocolo como NFS ou SMB. Decida se processos em máquinas diferentes precisam de leitura e gravação simultâneas em um diretório. Anexar um volume de bloco é operação distinta e não cria semântica de arquivos compartilhados. Mesmo um sistema em cluster com bloco compartilhado precisa de coordenação apropriada.

| Carga de trabalho | Candidato | O que a equipe deve testar |
|---|---|---|
| Disco de boot EC2 ou bloco geral | EBS gp3 | Limites de IOPS e vazão do volume e da instância |
| E/S transacional sustentada com latência rígida | EBS io2 Block Express em instância compatível | Latência de gravação e vazão na profundidade de fila testada |
| Grandes arquivos sequenciais no EBS | EBS st1 se o perfil couber | Desempenho na execução inteira, incluindo saldo de burst |
| Dados temporários regeneráveis | EC2 instance store | Tempo de reconstrução e comportamento se o nó sumir |
| Acesso simultâneo a diretório Linux entre AZs | Regional Amazon EFS | Montagem NFS, latência de operação e modo de vazão |
| Usuários Windows com identidades de diretório | Amazon FSx for Windows File Server | Caminho SMB, permissões do Active Directory e disponibilidade |
| Computação distribuída com Lustre e S3 | Amazon FSx for Lustre | Vazão em processamento paralelo e persistência de saída |

## Compare as configurações do EBS com os limites reais da instância

A [referência do EBS gp3](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html) lista 3.000 IOPS de linha de base e 125 MiB/s de vazão. Os máximos atuais da Região AWS chegam a 80.000 IOPS e 2.000 MiB/s com tamanho de volume suficiente e proporções exigidas. AWS Outposts tem limites separados. Elevar o desempenho provisionado é separado de aumentar o disco lógico, sujeito a esses limites. Por exemplo, a 500 IOPS por GiB, o teto completo de 80.000 IOPS requer pelo menos 160 GiB.

A AWS documenta que todos os volumes io2, inclusive anteriores, usam a arquitetura Block Express. Em instâncias Nitro compatíveis, io2 pode suportar até 256.000 IOPS e 4.000 MiB/s sob as condições documentadas. A [tabela de tipos de volume EBS](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html) também distingue limites antigos de gp2 e io1. Use os tetos de banda e IOPS da instância no projeto. Adicionar mais desempenho ao volume não faz uma instância menor superar seus limites de EBS.

Um volume de AZ única armazena dados com redundância em sua AZ. Onde compatível, volumes Multi-AZ gp3 e io2 replicam de forma síncrona para uma AZ em espera separada. A réplica em espera não serve leituras nem gravações até o failover. Provisione e ensaie o caminho de recuperação da aplicação e instância na AZ em espera. Meça a latência de gravação da cópia entre AZs e use snapshots para perda lógica.

## Inspecione a configuração do EBS usada no teste

Os [exemplos describe-volumes da AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples) mostram como selecionar volumes e projetar campos. Esta versão somente leitura usa o ID do volume para inspecionar IOPS provisionados, vazão e zona de conexão. Substitua o ID ilustrativo e a Região por um recurso do ambiente isolado.

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

Esta configuração simulada gp3 ilustra um provisionamento propositalmente insuficiente: se a aplicação precisa de 18.000 IOPS e cerca de 281 MiB/s, a carga excede ambos os valores provisionados.

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

Antes de pagar por io2, compare um gp3 bem dimensionado com io2 usando o mesmo teste representativo. Verifique latência e taxa de operações em um volume descartável com a proporção real de leitura/gravação. Registre latência por percentil, contagem, banda e tipo de instância EC2, e teste com os outros volumes ativos para observar disputa no nível da instância.

Para um lote que transmite grandes blocos, registre a vazão de toda a entrada em vez do melhor minuto. Ler 1.024 GiB em uma hora exige cerca de 291 MiB/s em média apenas para leitura. Se leitura e gravação compartilharem o caminho, some o volume gravado e reserve tempo para a aplicação. Compare o resultado após aquecer o cache e com dados grandes o suficiente para expor armazenamento mais lento.

## Verifique o caminho de arquivos e o comportamento de falha

Para o diretório Linux, coloque um destino de montagem do Regional Amazon EFS em cada AZ com clientes. Escolha vazão Elastic quando a atividade varia, ou avalie Provisioned ou Bursting quando couber no modelo operacional. Monte de duas sub-redes distintas e verifique leitura e gravação com a identidade da aplicação. Para clientes Windows com Active Directory, teste o acesso SMB previsto com FSx for Windows File Server.

Registre o tempo para abrir um relatório e ler seu conteúdo. Uma transferência grande mede vazão, enquanto listar e abrir muitos relatórios pequenos também exercita operações de metadados.

Instance store é um dispositivo de bloco temporário conectado ao host. Um espaço temporário pode usá-lo quando a aplicação reconstrói saídas a partir de entradas duráveis. Uma cópia agendada ao final da execução não basta se o nó desaparecer antes e o estado intermediário for necessário: use checkpoints duráveis. Para um trabalho distribuído que precisa de sistema paralelo de alta vazão ligado ao S3, avalie FSx for Lustre com o número previsto de clientes.

:::exam-lens Ajuste requisitos de E/S e acesso ao tipo de armazenamento
Verifique IOPS, vazão e latência independentemente no volume e na instância. Use armazenamento de blocos para dispositivo de bloco e EFS ou FSx adequado quando clientes precisam de acesso simultâneo a arquivos compartilhados. Verifique a resiliência de AZ separadamente do acesso simultâneo e recuperação pontual.
:::
