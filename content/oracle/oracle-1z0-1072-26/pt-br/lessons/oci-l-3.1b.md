---
id: oci-l-3.1b
exam: oracle-1z0-1072-26
lang: pt-br
title: "Tiers de desempenho do Block Volume, auto-tuning e redimensionamento online"
summary: "Escale os tiers de desempenho VPU do Block Volume de Lower Cost até Ultra High Performance, habilite auto-tuning por desempenho e por volume desanexado e expanda volumes online."
---

:::brief Solicitação de mudança: latência em análise de fim de trimestre e alerta de espaço em disco
Um banco de dados de relatórios PostgreSQL executa em um block volume de 1 TB configurado no tier padrão Balanced. Durante execuções em lote de fechamento mensal, a profundidade da fila de disco dispara e a latência das consultas triplica, enquanto a utilização de armazenamento atinge 91 por cento. Entre as janelas em lote, o volume de relatórios fica ocioso na maior parte do tempo, e vários volumes de homologação permanecem desanexados por três semanas a cada mês. Sua janela de mudança permite apenas atualizações online: sem reinicializações de instância e sem indisponibilidade.
:::

## Tiers elásticos de desempenho e Volume Performance Units

O OCI Block Volume desacopla a capacidade de armazenamento do desempenho usando **Volume Performance Units (VPUs)** por GB. Em vez de provisionar classes de disco separadas ou migrar dados entre pools de armazenamento, você ajusta `--vpus-per-gb` dinamicamente em um block volume ou boot volume existente sem desanexá-lo nem reiniciar a instância.

| Tier de desempenho | VPUs por GB | IOPS por GB | IOPS máx. por volume | Throughput por GB | Throughput máx. por volume | Carga de trabalho típica |
|---|---|---|---|---|---|---|
| Lower Cost | 0 | 2 | 3.000 | 240 KB/s | 480 MB/s | Streaming sequencial, logs, arquivos desanexados |
| Balanced (padrão) | 10 | 60 | 25.000 | 480 KB/s | 480 MB/s | Discos de boot de SO padrão e aplicações gerais |
| Higher Performance | 20 | 75 | 50.000 | 600 KB/s | 680 MB/s | Cargas transacionais de alta E/S e bancos web movimentados |
| Ultra High Performance | 30 a 120 (passos de 10) | Até 225 (em 120 VPU) | Até 300.000 (150.000 PV) | Até 1.800 KB/s (em 120 VPU) | 2.680 MB/s | Bancos de dados críticos que exigem o máximo de IOPS |

Regras principais de escalonamento para verificar durante o planejamento de capacidade:

- **Balanced (10 VPUs/GB)** é o padrão para block volumes e boot volumes recém-criados.
- **Lower Cost (0 VPUs/GB)** não tem cobrança adicional de VPU e entrega até 3.000 IOPS por volume, sendo adequado para leituras ou gravações sequenciais grandes, embora não possua o SLA de desempenho de IOPS do Block Volume.
- **Ultra High Performance (30 a 120 VPUs/GB)** incrementa em passos de 10 VPUs/GB. Atingir o máximo de IOPS e throughput acima de Higher Performance exige **anexos iSCSI com multipath habilitado** em shapes de computação suportados; anexos paravirtualizados têm limite menor (até 150.000 IOPS).
- **Limite de rede do shape de computação**: Um shape de computação pequeno com largura de banda de rede limitada gargala um volume de VPU alto antes que o volume atinja seu teto teórico. Sempre verifique a largura de banda máxima de armazenamento em bloco do shape da instância junto com as VPUs do volume.

:::predict Preveja antes de conferir: um block volume de 200 GB está configurado como Balanced (10 VPUs/GB). Quais são seus IOPS máximos e throughput esperados antes dos limites do shape de computação?
A 60 IOPS/GB e 480 KB/s/GB, um volume Balanced de 200 GB entrega 12.000 IOPS e 96.000 KB/s (cerca de 93,75 MB/s). Ambos os números ficam bem abaixo dos tetos por volume do tier Balanced de 25.000 IOPS e 480 MB/s.
:::

## Auto-tuning baseado em desempenho e por volume desanexado

Alterações manuais de VPU funcionam bem para janelas de manutenção previsíveis, mas muitas cargas de trabalho sofrem picos não planejados ou ficam desanexadas entre ciclos de teste. O OCI Block Volume oferece duas **políticas de auto-tuning** que ajustam as VPUs automaticamente.

1. **Detached Volume Auto-Tuning (`DETACHED_VOLUME`)**: Quando um volume é desanexado de todas as instâncias, a OCI reduz automaticamente seu nível de desempenho para **0 VPUs/GB (Lower Cost)** para que você pare de pagar por tiers de desempenho ociosos. Quando você reanexa o volume, a OCI restaura automaticamente o volume para a configuração de VPU padrão definida.
2. **Performance-Based Auto-Tuning (`PERFORMANCE_BASED`)**: A OCI monitora a demanda real de IOPS e throughput no volume. Quando a demanda da carga de trabalho se aproxima do teto atual do volume, a OCI aumenta automaticamente as VPUs/GB em passos de 10 até um **limite máximo de VPU por GB** (`maxVpusPerGB`, de 20 até 120) que você especificar. Quando a demanda sustentada cai novamente, a OCI reduz a configuração de VPU de volta em direção ao tier de linha de base.

Para habilitar ambas as políticas em uma única atualização pela CLI mantendo uma linha de base de 10 VPUs/GB:

```bash
oci bv volume update \
  --volume-id ocid1.volume.oc1.iad.examplepg01 \
  --vpus-per-gb 10 \
  --autotune-policies '[{"autotune-type":"PERFORMANCE_BASED","maxVpusPerGB":50},{"autotune-type":"DETACHED_VOLUME"}]'
```

Use `oci bv boot-volume update --boot-volume-id <ocid>` com os mesmos parâmetros `--vpus-per-gb` e `--autotune-policies` ao ajustar um boot volume do sistema operacional. O auto-tuning para níveis Ultra High Performance acima de 20 VPUs/GB exige anexos iSCSI com suporte a multipath para que o SO convidado consiga consumir o maior volume de IOPS quando a OCI escalar para cima.

Ao dimensionar políticas de auto-tuning, verifique a largura de banda de rede do shape da instância e a contagem de vCPUs junto com o teto do volume. Um shape de computação pequeno com limite de rede de armazenamento de 1 Gbps ou 2 Gbps satura sua NIC de host antes que um volume Ultra High Performance consiga entregar 300.000 IOPS. Além disso, o auto-tuning para volume desanexado reduz custos durante pausas de teste de várias semanas sem forçar administradores a controlar trocas manuais de tier em planilhas, porque a OCI restaura a configuração base de VPU automaticamente na próxima operação de anexo.

## Laboratório prático: inspecionar um volume e ajustar o tier de desempenho VPU

Pratique a verificação do estado atual de um block volume e a elevação do tier de desempenho de Balanced (10 VPUs/GB) para Higher Performance (20 VPUs/GB) usando a simulação de OCI CLI abaixo.

```oca-lab
{
  "id": "oci-l-3-1b-vpu-terminal",
  "type": "terminal",
  "title": "Inspecionar e ajustar o desempenho VPU do Block Volume",
  "prompt": "Inspecione o block volume ocid1.volume.oc1.iad.exampleapp01, eleve seu tier de desempenho para Higher Performance (20 VPUs/GB) e verifique a configuração atualizada.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "hostTitle": "operator@oci-lab: ~ (simulação local)",
  "envBadge": "OCI CLI / Simulação de Block Volume",
  "promptText": "[operator@oci-lab ~]$",
  "cwd": "/home/operator",
  "welcome": "Simulação local da OCI CLI para inspeção de Block Volume e ajuste de VPU. Nenhum comando sai do seu navegador.",
  "helpText": "Use Dica para exibir o comando esperado para a tarefa ativa, ou execute clear para limpar a tela.",
  "commands": {
    "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 10\n  }\n}"
  },
  "tasks": [
    {
      "id": "inspect-volume",
      "prompt": "Execute uma verificação somente leitura no volume ocid1.volume.oc1.iad.exampleapp01 para confirmar seu tamanho atual e a configuração vpus-per-gb.",
      "hint": "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+get\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "output": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 10\n  }\n}",
      "success": "Confirmado que o volume pg-reporting-data tem 1024 GB em 10 VPUs/GB (Balanced).",
      "diagnostics": [
        {
          "match": "^oci\\s+bv\\s+volume\\s+list\\b",
          "why": "Use oci bv volume get com --volume-id ocid1.volume.oc1.iad.exampleapp01."
        },
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b",
          "why": "Execute oci bv volume get primeiro antes de aplicar a alteração de VPU."
        }
      ]
    },
    {
      "id": "update-vpu",
      "prompt": "Atualize ocid1.volume.oc1.iad.exampleapp01 para Higher Performance (20 VPUs/GB).",
      "hint": "oci bv volume update --volume-id ocid1.volume.oc1.iad.exampleapp01 --vpus-per-gb 20",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+update\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01\\s+--vpus-per-gb\\s+20(\\s+.*)?$",
        "^oci\\s+bv\\s+volume\\s+update\\s+--vpus-per-gb\\s+20\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "afterCommands": {
        "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}"
      },
      "output": "{\n  \"data\": {\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}",
      "success": "Tier do volume atualizado para 20 VPUs/GB (Higher Performance) online sem indisponibilidade.",
      "diagnostics": [
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b.*--vpus-per-gb\\s+(0|10)\\b",
          "why": "Higher Performance exige --vpus-per-gb 20, não 0 ou 10."
        },
        {
          "match": "^oci\\s+bv\\s+volume\\s+update\\b.*--vpus-per-gb\\s+(30|40|50|120)\\b",
          "why": "Valores de 30 a 120 selecionam Ultra High Performance. Use 20 para Higher Performance."
        }
      ]
    },
    {
      "id": "verify-update",
      "prompt": "Execute oci bv volume get novamente para confirmar o valor persistido de vpus-per-gb no plano de controle.",
      "hint": "oci bv volume get --volume-id ocid1.volume.oc1.iad.exampleapp01",
      "accept": [
        "^oci\\s+bv\\s+volume\\s+get\\s+--volume-id\\s+ocid1\\.volume\\.oc1\\.iad\\.exampleapp01(\\s+.*)?$"
      ],
      "output": "{\n  \"data\": {\n    \"availability-domain\": \"Uocm:US-ASHBURN-AD-1\",\n    \"display-name\": \"pg-reporting-data\",\n    \"id\": \"ocid1.volume.oc1.iad.exampleapp01\",\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"size-in-gbs\": 1024,\n    \"vpus-per-gb\": 20\n  }\n}",
      "success": "Confirmado que vpus-per-gb agora é 20 enquanto o volume permanece AVAILABLE."
    }
  ]
}
```

## Redimensionamento online de volume e expansão no SO convidado

Quando o volume de uma aplicação fica com pouco espaço em disco, a OCI permite **redimensionamento online** tanto de block volumes quanto de boot volumes até **32 TB**, aumentando o tamanho em incrementos de **1 GB** enquanto o volume permanece anexado e montado. Você só pode **aumentar** o tamanho do volume; reduzir um volume existente não é suportado. Para diminuir a capacidade, crie um novo volume menor e copie os dados no nível do sistema de arquivos.

O redimensionamento online é um procedimento em duas fases:

1. **Expansão no plano de controle**: Redimensione o volume na Console, API ou CLI da OCI (`oci bv volume update --size-in-gbs <novo_tamanho>`). Aguarde o estado do volume retornar para `AVAILABLE` e exibir o novo tamanho.
2. **Nova varredura no SO convidado e extensão do sistema de arquivos**: Aumentar a alocação do disco em nuvem não expande automaticamente partições ou sistemas de arquivos dentro do Linux ou Windows. Dentro do SO convidado, faça uma nova varredura do dispositivo de bloco (ou execute os comandos de rescan fornecidos pela OCI para discos iSCSI ou paravirtualizados), estenda a partição se particionado (`growpart`) e cresça o sistema de arquivos (`resize2fs` para ext4, `xfs_growfs` para XFS ou `oci-growfs` em imagens Oracle Linux). Em instâncias Windows Server, abra o Disk Management ou execute `diskpart` (`rescan` seguido de `extend`) para reivindicar o espaço não alocado no volume expandido.

Para boot volumes que precisam de mais espaço no sistema de arquivos raiz, siga exatamente a mesma sequência usando `oci bv boot-volume update --boot-volume-id <ocid> --size-in-gbs <novo_tamanho>` antes de executar `oci-growfs` dentro do convidado. Lembre que boot volumes também exigem um tamanho mínimo explícito igual ou maior que o tamanho da imagem de origem, e qualquer redimensionamento offline ou online preserva os dados existentes intactos.

```bash
# Fase 1: Expandir o block volume no plano de controle da OCI
oci bv volume update \
  --volume-id ocid1.volume.oc1.iad.exampleapp01 \
  --size-in-gbs 2048

# Fase 2: Dentro do convidado Oracle Linux (nova varredura do dispositivo SCSI/PV e expansão da partição + XFS/ext4)
sudo dd iflag=direct if=/dev/oracleoci/oraclevdb of=/dev/null count=1
echo 1 | sudo tee /sys/class/block/sdb/device/rescan
sudo /usr/libexec/oci-growfs -y
```

:::warning Erros comuns em redimensionamento online e desempenho
- **Esquecer a etapa de rescan no SO e expansão do sistema de arquivos**: `df -h` continua exibindo a capacidade antiga mesmo depois que a OCI relata 2048 GB até que o SO convidado faça uma nova varredura no disco e expanda a partição e o sistema de arquivos.
- **Tentar reduzir um block volume**: A OCI rejeita qualquer `--size-in-gbs` menor que o tamanho provisionado atual.
- **Elevar VPUs além dos limites de Ultra High Performance em anexos paravirtualizados**: Anexos paravirtualizados não suportam multipath I/O e ficam limitados abaixo dos tetos do iSCSI UHP. Alterne para iSCSI com multipath antes de contar com 30 a 120 VPUs/GB.
- **Ignorar restrições de réplica ou backup durante o redimensionamento**: Se um volume faz parte de replicação entre regiões, revise o comportamento de replicação antes de redimensionar, porque volumes de origem redimensionados propagam alterações de capacidade para réplicas apenas em estados suportados.
:::

:::exam-lens Escolhendo tiers VPU e auto-tuning na 1Z0-1072-26
Para cenários de prova, associe o sintoma da carga de trabalho ao controle do OCI Block Volume:
- **Logs sequenciais ou economia de custo quando desanexado**: 0 VPUs/GB (Lower Cost) ou auto-tuning `DETACHED_VOLUME`.
- **Cargas gerais**: 10 VPUs/GB (Balanced, padrão).
- **E/S aleatória alta e previsível**: 20 VPUs/GB (Higher Performance) ou 30 a 120 VPUs/GB (Ultra High Performance) com iSCSI multipath.
- **Picos imprevisíveis**: Auto-tuning `PERFORMANCE_BASED` com um teto `maxVpusPerGB` para que as VPUs subam durante rajadas e retornem à linha de base depois.
- **Pouco espaço em disco sem indisponibilidade**: Redimensionamento online via `oci bv volume update --size-in-gbs` seguido de nova varredura no SO convidado e extensão do sistema de arquivos.
:::
