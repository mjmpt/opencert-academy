---
id: saa-l-4.1
exam: saa-c03
lang: pt-br
title: "Armazenamento com custo otimizado: classes de armazenamento do S3, políticas de ciclo de vida e EBS dimensionado"
summary: "Como reduzir custos de armazenamento na AWS associando as classes do S3 aos padrões de acesso, automatizando transições com regras de ciclo de vida, escolhendo os tipos de volume EBS e controlando o crescimento de backups e snapshots."
---

## Cenário

A conta da AWS de uma empresa de mídia mostra que o armazenamento agora custa mais que a computação. Ela mantém 900 TB de vídeos no S3 Standard, embora as análises mostrem que 80% dos objetos não são lidos há mais de seis meses. Cada instância EC2 usa volumes io1 "porque são rápidos", a maioria com menos de 10% do IOPS provisionado, e os snapshots noturnos do EBS foram mantidos para sempre. O diretor financeiro pede ao arquiteto um plano para cortar os gastos com armazenamento sem perder dados e sem quebrar o fluxo de edição.

## O que você precisa saber

### Classes de armazenamento do S3

O Amazon S3 oferece classes de armazenamento com preços diferentes para armazenamento, recuperação e duração mínima. Escolher a classe certa para cada padrão de acesso é a maior economia de armazenamento.

| Classe | Acesso típico | Observações |
|---|---|---|
| S3 Standard | Frequente | Baixa latência, sem taxa de recuperação |
| S3 Intelligent-Tiering | Desconhecido ou variável | Move os objetos entre níveis de acesso automaticamente, por uma pequena taxa de monitoramento; sem taxas de recuperação |
| S3 Standard-IA | Pouco frequente, mas rápido quando necessário | Preço de armazenamento menor, taxa de recuperação, duração mínima de armazenamento e cobrança por tamanho de objeto |
| S3 One Zone-IA | Pouco frequente, dados que podem ser recriados | Armazenado em uma única Zona de Disponibilidade; custo menor, menos resiliência |
| S3 Glacier Instant Retrieval | Raro, mas precisa de acesso em milissegundos | Preço de arquivo com leituras instantâneas |
| S3 Glacier Flexible Retrieval | Arquivo; de minutos a horas | Custo de armazenamento menor; opções de recuperação com velocidades diferentes |
| S3 Glacier Deep Archive | Arquivo de longo prazo; horas | Menor custo de armazenamento |
| S3 Express One Zone | Latência muito baixa, uma única AZ | Classe de desempenho, não de economia |

As classes de acesso infrequente e de arquivo cobram pela recuperação e têm **durações mínimas de armazenamento**. Mover objetos pequenos ou de vida curta para elas pode custar mais do que mantê-los no Standard. O Intelligent-Tiering serve a dados cujo padrão de acesso você não consegue prever.

### Políticas de ciclo de vida

As regras de **ciclo de vida do S3** aplicam ações aos objetos automaticamente, por idade, prefixo ou tag:

- **Ações de transição** movem os objetos para uma classe mais barata após um número de dias.
- **Ações de expiração** excluem objetos, versões antigas ou uploads em várias partes incompletos.

Com o **versionamento** ativado, as versões antigas continuam acumulando custo. Acrescente regras para expirar as **versões não atuais** após um prazo definido. Também exclua os **uploads em várias partes incompletos**, que não aparecem nas listagens normais, mas continuam sendo cobrados. O **S3 Storage Lens** e a **Storage Class Analysis** mostram os padrões de acesso e ajudam a decidir quando fazer a transição.

### Armazenamento de bloco: tipos de volume EBS

| Tipo | Uso | Observações de custo |
|---|---|---|
| gp3 (SSD de uso geral) | A maioria das cargas | Desempenho de linha de base incluído; IOPS e throughput podem ser aumentados independentemente do tamanho |
| gp2 | Uso geral mais antigo | Desempenho ligado ao tamanho; o gp3 costuma ser mais barato |
| io2 / io1 (SSD de IOPS provisionado) | Bancos de dados que precisam de IOPS alto e constante | Você paga pelo IOPS provisionado, usado ou não |
| st1 (HDD otimizado para throughput) | Cargas sequenciais grandes, como logs | Baixo custo por GB |
| sc1 (HDD frio) | Dados raramente acessados | Menor custo de EBS |

Dimensionar corretamente significa escolher o tipo e o tamanho que atendam às necessidades medidas. Métricas do CloudWatch, como `VolumeReadOps`, `VolumeWriteOps` e throughput, mostram o uso real. Migrar de io1 para gp3, quando as necessidades de IOPS são moderadas, costuma cortar o custo de forma acentuada. Os **Elastic Volumes** permitem mudar o tipo e o tamanho sem desanexar o volume.

### Armazenamento de arquivos

O **Amazon EFS** oferece as classes de armazenamento Standard e Infrequent Access (e Archive), com gerenciamento de ciclo de vida que move arquivos não acessados por um período definido. O **Amazon FSx** oferece sistemas de arquivos gerenciados (Windows File Server, Lustre, NetApp ONTAP, OpenZFS) com opções de custo próprias, como deduplicação de dados e pools de capacidade.

### Custos de backup e snapshots

Os snapshots do EBS são incrementais, mas manter todos os snapshots diários para sempre se acumula. Use o **Amazon Data Lifecycle Manager** ou planos do **AWS Backup** para definir a retenção, e mova os snapshots de longo prazo para o nível **EBS Snapshots Archive**, quando o tempo de restauração permitir. Exclua os snapshots de volumes já apagados e as AMIs que você não usa mais.

## Como funciona na prática

Plano da empresa de mídia:

```text
1. Analisar: ativar Storage Class Analysis e Storage Lens nos buckets de vídeo
   -> 80% dos objetos sem leitura em 180 dias; a edição usa os 60 dias mais recentes
2. Regra de ciclo de vida no prefixo raw/:
   - Dia 60: transição para S3 Standard-IA
   - Dia 180: transição para S3 Glacier Flexible Retrieval
   - Versões não atuais: expirar após 30 dias
   - Uploads em várias partes incompletos: abortar após 7 dias
3. Buckets de padrão desconhecido (recursos de marketing): S3 Intelligent-Tiering
4. EBS: revisar o IOPS no CloudWatch; converter volumes io1 com menos de 3.000 IOPS para gp3
5. Snapshots: plano do AWS Backup com retenção diária de 35 dias, cópias mensais arquivadas
6. Medir: comparar os gastos com armazenamento no Cost Explorer após um e três meses
```

Um trecho de configuração de ciclo de vida:

```text
{
  "Rules": [{
    "ID": "raw-video-tiering",
    "Filter": { "Prefix": "raw/" },
    "Status": "Enabled",
    "Transitions": [
      { "Days": 60,  "StorageClass": "STANDARD_IA" },
      { "Days": 180, "StorageClass": "GLACIER" }
    ],
    "NoncurrentVersionExpiration": { "NoncurrentDays": 30 },
    "AbortIncompleteMultipartUpload": { "DaysAfterInitiation": 7 }
  }]
}
```

Alterando o tipo de um volume com a AWS CLI:

```text
aws ec2 modify-volume --volume-id vol-0abc123 --volume-type gp3 --iops 3000 --throughput 125
```

Antes de arquivar, confirme com os editores a rapidez com que eles precisam recuperar as imagens antigas. As recuperações do Glacier Flexible Retrieval levam de minutos a horas. Se os editores precisarem de acesso instantâneo de vez em quando, o Glacier Instant Retrieval é a opção melhor, apesar do preço de armazenamento maior.

### Pensando no custo total

A classe de armazenamento mais barata nem sempre é a escolha mais barata. Some o preço de armazenamento, as taxas de recuperação, os custos de requisições, as durações mínimas e as taxas de exclusão antecipada, e compare com o padrão de acesso esperado. Uma classe pouco usada que é lida intensamente durante uma auditoria anual pode custar mais do que o Standard-IA. Modele alguns cenários na AWS Pricing Calculator antes de mudar grandes conjuntos de dados.

## Armadilhas comuns

- **Mover objetos pequenos para as classes IA ou Glacier.** O tamanho mínimo do objeto e as cobranças por objeto podem superar a economia.
- **Esquecer as versões não atuais** em buckets versionados. Elas aumentam a conta em silêncio.
- **Ignorar os uploads em várias partes incompletos.**
- **Pagar por IOPS provisionado que não é usado.** Meça e depois dimensione para gp3.
- **Manter snapshots para sempre** sem política de retenção.
- **Arquivar dados que são necessários com rapidez** e depois pagar por recuperações expressas.

## Foco do exame

- Escolha a classe de armazenamento do S3 para um padrão de acesso e uma necessidade de durabilidade.
- Projete regras de ciclo de vida para transições, expiração, versões não atuais e uploads em várias partes.
- Selecione os tipos de volume EBS e dimensione-os com métricas.
- Controle os custos de backup e de snapshots com políticas de retenção e níveis de arquivo.

## Resumo

- Associe as classes do S3 aos padrões de acesso; use o Intelligent-Tiering quando não tiver certeza.
- As regras de ciclo de vida automatizam transições e exclusões, inclusive de versões antigas.
- O gp3 é o tipo de EBS padrão com bom custo-benefício; pague pelo IOPS provisionado somente quando precisar.
- Defina retenção para snapshots e backups e arquive as cópias de longo prazo.
- Compare o custo total, incluindo as cobranças de recuperação e de duração mínima.
