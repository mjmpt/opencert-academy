---
id: saa-l-3.1
exam: saa-c03
lang: pt-br
title: "Armazenamento de bloco e de arquivos de alto desempenho: EBS, instance store, EFS e FSx"
summary: "Associe o armazenamento de bloco e de arquivos às necessidades de desempenho: tipos de volume EBS, instance store, modos de throughput do EFS e a família FSx."
---

## Cenário

Uma empresa de análise de dados de negociação roda um banco PostgreSQL no EC2 que precisa de E/S de disco constante e com latência muito baixa. Seus trabalhos em lote gravam arquivos de log grandes de forma sequencial. Vinte servidores de aplicação em três AZs precisam de um diretório compartilhado para relatórios, e uma equipe Windows precisa de um compartilhamento de arquivos SMB com permissões do Active Directory. Uma única resposta de "disco rápido" não cobre as quatro necessidades, e você deve escolher um tipo de armazenamento para cada uma.

## O que você precisa saber

### Características que orientam a escolha

O desempenho do armazenamento tem várias dimensões: **IOPS** (operações por segundo, importante para leituras e gravações aleatórias pequenas, como em bancos de dados), **throughput** (MB/s, importante para transferências sequenciais grandes, como logs e análises), **latência** (tempo por operação) e **escalabilidade** (quão grande e com quantos clientes). O tipo de acesso também importa: bloco (um host, volume bruto), arquivo (compartilhado, com semântica POSIX ou SMB) e objeto (HTTP, tratado na próxima lição).

### Amazon EBS

Um volume EBS de AZ única replica dentro dessa AZ. Os volumes gp3 e io2 Multi-AZ compatíveis replicam dados de forma síncrona em uma AZ de espera. A réplica em espera só fica disponível para leitura ou gravação após o failover.

| Tipo | Mídia | Ponto forte | Uso |
|---|---|---|---|
| gp3 | SSD | Linha de base de 3.000 IOPS e 125 MiB/s, IOPS e throughput configuráveis independentemente do tamanho. Até 80.000 IOPS e 2.000 MiB/s em Regiões da AWS com tamanho e configuração adequados. O Outposts tem limites próprios. | Padrão para a maioria das cargas, volumes de inicialização |
| gp2 | SSD | IOPS ligado ao tamanho (créditos de rajada), mais antigo | Legado, migre para o gp3 |
| io2 Block Express | SSD | Até 256.000 IOPS e 4.000 MiB/s em instâncias Nitro compatíveis, conforme a configuração | Bancos de dados críticos com IOPS sustentado |
| io1 | SSD | IOPS provisionado, mais antigo | Legado |
| st1 | HDD | Baixo custo, otimizado para throughput | Big data, processamento de logs, sequencial |
| sc1 | HDD | HDD frio de menor custo | Acesso pouco frequente, grandes sequências |

Regras práticas: escolha o gp3, a menos que você consiga demonstrar a necessidade de mais IOPS do que o máximo do gp3 ou de Multi-Attach, caso em que escolha o io2. Escolha o st1 para cargas sequenciais de fluxo contínuo, e o sc1 somente para dados frios. Volumes HDD não podem ser volumes de inicialização. O desempenho também é limitado pela **instância**: uma instância EC2 tem os próprios limites de largura de banda e de IOPS do EBS, então um volume rápido em uma instância pequena é desperdiçado. Instâncias **otimizadas para EBS** oferecem largura de banda dedicada. Você pode alterar o tipo, o tamanho e o IOPS de um volume em uso (Elastic Volumes). O **Multi-Attach** nos io1 e io2 permite que várias instâncias Nitro na mesma AZ anexem um volume para aplicações em cluster. Os snapshots são incrementais, e o **Fast Snapshot Restore** elimina a latência do primeiro acesso ao criar volumes a partir de snapshots.

### Instance store do EC2

O instance store é um disco fisicamente conectado ao host. Ele oferece IOPS e throughput muito altos sem custo extra (SSD NVMe em instâncias otimizadas para armazenamento), mas os dados são **efêmeros**: são perdidos se a instância parar, entrar em hibernação ou se o hardware falhar. Use-o para caches, buffers, áreas temporárias de trabalho e armazenamentos de dados replicados, como Cassandra ou Kafka, em que a aplicação tolera a perda de um nó. Nunca o use como a única cópia de dados importantes.

### Amazon EFS

O Amazon EFS é um sistema de arquivos NFS gerenciado e elástico para Linux, compartilhado por milhares de clientes entre AZs. Ele cresce e diminui automaticamente. Escolhas principais:

- **Modos de throughput**: **Elastic** (escala o throughput automaticamente conforme a carga, o padrão recomendado para padrões irregulares ou imprevisíveis), **Provisioned** (você define o throughput independentemente do tamanho) e **Bursting** (o throughput escala com o tamanho dos dados armazenados).
- **Modo de desempenho**: General Purpose (menor latência, recomendado) e Max I/O para cargas altamente paralelas, em configurações mais antigas.
- **Classes de armazenamento**: Standard, Standard-IA, Archive e variantes One Zone, com gerenciamento de ciclo de vida para mover arquivos frios.
- Monte com o auxiliar de montagem `efs` sobre TLS, com alvos de montagem em cada AZ e grupos de segurança.

O EFS funciona com EC2, com contêineres no ECS e no EKS, e com o Lambda. Ele tem maior latência por operação que o EBS, então um motor de banco de dados no EFS normalmente é a escolha errada.

### Amazon FSx

O FSx oferece sistemas de arquivos totalmente gerenciados, construídos sobre tecnologias populares:

| Serviço | Protocolo e recurso | Escolha quando |
|---|---|---|
| FSx for Windows File Server | SMB, Active Directory, DFS, ACLs do Windows, Multi-AZ | Aplicações Windows, compartilhamentos de usuários, armazenamento compartilhado do SQL Server |
| FSx for Lustre | Sistema de arquivos paralelo, latência de submilissegundos, throughput de centenas de GB/s, integra com o S3 | HPC, aprendizado de máquina, renderização de mídia |
| FSx for NetApp ONTAP | NFS, SMB, iSCSI, snapshots, clonagem, tiering | Migração de cargas NetApp, multiprotocolo |
| FSx for OpenZFS | NFS, snapshots, clonagem, baixa latência | Migração de servidores de arquivos ZFS ou Linux |

### Como escolher

| Requisito | Escolha |
|---|---|
| Volume de inicialização, banco de dados geral | EBS gp3 |
| IOPS sustentado mais alto, banco de dados de missão crítica | EBS io2 |
| Throughput sequencial grande a baixo custo | EBS st1 |
| Área temporária muito rápida | Instance store |
| Sistema de arquivos Linux compartilhado entre AZs | EFS |
| SMB do Windows com AD | FSx for Windows File Server |
| Área de trabalho de HPC ligada ao S3 | FSx for Lustre |
| NFS, SMB e iSCSI combinados a partir da NetApp | FSx for ONTAP |

## Como funciona na prática

Para a empresa de análise:

1. Coloque os dados do PostgreSQL em um volume io2 dimensionado para o conjunto de trabalho, com 20.000 IOPS provisionados, em uma instância otimizada para EBS cujos limites de EBS estejam acima desse número. Coloque o WAL em um volume gp3 separado.
2. Coloque os logs em lote em um volume st1 anexado à instância de lote, já que as gravações são grandes e sequenciais.
3. Crie um sistema de arquivos EFS com throughput Elastic e alvos de montagem em três AZs. Monte-o nos 20 servidores para os relatórios compartilhados.
4. Crie um sistema de arquivos FSx for Windows File Server Multi-AZ, ingressado no Active Directory da empresa, para o compartilhamento SMB.
5. Use instance store nos nós de cache para resultados temporários de consultas, e reconstrua-os a partir do banco em caso de falha.

```bash
aws ec2 create-volume --availability-zone eu-west-1a --volume-type io2 --size 500 --iops 20000 --encrypted
aws ec2 modify-volume --volume-id vol-0abc1234 --volume-type gp3 --iops 6000 --throughput 250
sudo mount -t efs -o tls fs-0123456789abcdef0:/ /mnt/reports
```

Faça um benchmark com uma ferramenta como o `fio` que corresponda ao tamanho de bloco e à profundidade de fila da aplicação, e acompanhe as métricas do CloudWatch `VolumeQueueLength` e `BurstBalance` (gp2 e HDD) para ver a saturação.

## Armadilhas comuns

- **Comprar IOPS que a instância não consegue entregar.** Verifique os limites de EBS da instância.
- **Usar EFS para um banco transacional.** A latência por operação é alta demais.
- **Guardar dados importantes no instance store.** Eles desaparecem com a instância.
- **Usar HDD para E/S aleatória.** O st1 e o sc1 são feitos para throughput sequencial.
- **Continuar no gp2 por hábito.** O gp3 costuma ser mais barato e mais previsível.
- **Pensar em uma única AZ.** Um volume EBS de AZ única replica dentro dessa AZ. Os volumes gp3 e io2 Multi-AZ compatíveis replicam dados de forma síncrona em uma AZ de espera. A réplica em espera só fica disponível para leitura ou gravação após o failover. Para compartilhar arquivos simultaneamente entre AZs, avalie EFS ou FSx.

## Foco do exame

- Selecione o tipo de volume EBS a partir das necessidades de IOPS, throughput, latência e custo.
- Identifique quando o instance store, o EFS, o FSx for Windows ou o FSx for Lustre se encaixam.
- Conheça os limites do EBS anexado a uma única AZ e os limites de desempenho da instância.
- Escolha o modo de throughput do EFS para cargas irregulares (Elastic).
- Reconheça armazenamentos que podem escalar para atender necessidades futuras.

## Resumo

- O gp3 é o SSD padrão, o io2 atende IOPS alto e sustentado, o st1 e o sc1 atendem dados sequenciais e frios.
- O instance store é rápido, mas efêmero.
- O EFS é um sistema NFS elástico e compartilhado. O FSx cobre as necessidades de Windows, Lustre, ONTAP e OpenZFS.
- Os limites da instância restringem o desempenho do EBS.
- Para compartilhar arquivos simultaneamente entre AZs, avalie EFS ou FSx.
- Associe o armazenamento ao padrão de acesso e, depois, meça.
