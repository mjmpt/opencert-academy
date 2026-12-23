---
id: clf-l-3.6
exam: clf-c02
lang: pt-br
title: "Armazenamento na AWS: classes de armazenamento do S3, EBS, EFS, FSx e backups"
summary: "Armazenamento de objetos, de blocos e de arquivos, como as classes de armazenamento do S3 e as regras de ciclo de vida trocam custo por velocidade de acesso, e as opções de armazenamento híbrido e de backup."
---

## Cenário

Um escritório de advocacia está desativando a sala de servidores. Ele armazena contratos digitalizados que os advogados abrem com frequência no primeiro mês, raramente depois disso e quase nunca depois de um ano, mas o escritório precisa guardá-los por dez anos. O aplicativo de gestão documental vai rodar no EC2 e precisa de um disco rápido para o banco de dados. Os usuários Windows querem uma unidade compartilhada com as mesmas permissões de pasta que já têm. Dois escritórios filiais com links lentos querem acesso local aos arquivos recentes. O líder de TI recebe um chamado: "Um serviço de armazenamento por necessidade, um plano de custos para os contratos e um plano de backup que cubra tudo."

## O que você precisa saber

### Três tipos de armazenamento

| Tipo | Como os dados são armazenados | Serviços AWS | Acesso |
|---|---|---|---|
| **Objeto** | Objetos inteiros com metadados em um bucket plano | **Amazon S3** | API HTTP, de qualquer lugar com permissão |
| **Bloco** | Blocos de tamanho fixo em um volume, como um disco rígido | **Amazon EBS**, instance store | Anexado a uma instância EC2 |
| **Arquivo** | Arquivos e pastas em um sistema de arquivos compartilhado | **Amazon EFS**, **Amazon FSx** | Montado por muitos servidores via NFS ou SMB |

### Amazon S3

O **Amazon Simple Storage Service (Amazon S3)** armazena objetos em **buckets**. Cada objeto tem uma chave (seu nome), os dados e os metadados. O S3 escala sem limites que você precise planejar, e é projetado para durabilidade muito alta, armazenando os dados de forma redundante. É usado para backups, data lakes, sites estáticos, mídia e arquivos de aplicações. O acesso é controlado com políticas do IAM, políticas de bucket e configurações de Block Public Access.

### Classes de armazenamento do S3

| Classe | Melhor para | Observação |
|---|---|---|
| **S3 Standard** | Dados acessados com frequência | Sem taxa de recuperação |
| **S3 Intelligent-Tiering** | Padrões de acesso desconhecidos ou variáveis | Move os objetos entre camadas de acesso automaticamente |
| **S3 Standard-IA** | Dados acessados com pouca frequência que precisam ser lidos rapidamente | Preço de armazenamento menor, com taxa de recuperação |
| **S3 One Zone-IA** | Dados pouco acessados e que podem ser recriados | Armazenado em apenas uma Zona de Disponibilidade |
| **S3 Express One Zone** | Latência muito baixa para dados muito usados em uma AZ | Classe de alto desempenho |
| **S3 Glacier Instant Retrieval** | Dados de arquivo lidos cerca de uma vez por trimestre, com necessidade de resposta em milissegundos | Preço de arquivo, acesso imediato |
| **S3 Glacier Flexible Retrieval** | Arquivos lidos raramente, aceitável de minutos a horas | Custo baixo |
| **S3 Glacier Deep Archive** | Retenção de longo prazo, lida uma ou duas vezes por ano, aceitável de horas | Menor custo |

### Ciclo de vida do S3

As regras do **S3 Lifecycle** movem os objetos para classes mais baratas conforme envelhecem (**ações de transição**) e os excluem quando não são mais necessários (**ações de expiração**). As regras podem valer para um bucket inteiro, um prefixo ou objetos com uma tag. É assim que o plano de contratos funciona sem que ninguém mova arquivos à mão.

### Amazon EBS e instance store

O **Amazon Elastic Block Store (Amazon EBS)** oferece volumes de armazenamento em blocos para instâncias EC2. Um volume Single-AZ é anexado à instância EC2 na mesma Zona de Disponibilidade. O EBS Multi-AZ replica de forma síncrona volumes gp3 e io2 compatíveis para uma segunda zona na mesma Região. A réplica em espera atende leituras e gravações depois do failover. Ele mantém os dados quando a instância para. Os **snapshots** são backups de um volume em um ponto no tempo, armazenados pela AWS, que podem ser copiados para outras Regiões. Os tipos de volume diferem em desempenho e preço, desde SSD de uso geral até SSD com IOPS provisionados para bancos de dados exigentes.

O **instance store** é um disco temporário anexado fisicamente ao host. Seus dados são perdidos quando a instância para ou é encerrada. Use-o apenas para caches e dados temporários.

### Armazenamento de arquivos: Amazon EFS e Amazon FSx

- O **Amazon EFS** é um sistema de arquivos elástico e serverless para cargas de trabalho Linux via NFS. Muitas instâncias em várias Zonas de Disponibilidade podem montá-lo ao mesmo tempo, e ele cresce e diminui automaticamente.
- O **Amazon FSx** oferece sistemas de arquivos totalmente gerenciados baseados em sistemas de arquivos populares: **FSx for Windows File Server** (SMB, integração com o Active Directory, permissões do Windows), **FSx for Lustre** (computação de alto desempenho), **FSx for NetApp ONTAP** e **FSx for OpenZFS**.

### Armazenamento híbrido: AWS Storage Gateway

O **AWS Storage Gateway** dá às aplicações locais acesso ao armazenamento na nuvem. O **Amazon S3 File Gateway** apresenta buckets do S3 como um compartilhamento de arquivos NFS ou SMB no escritório, com um cache local para arquivos recentes. Outros tipos de gateway atendem volumes e backups em fita virtual.

### Backups: AWS Backup

O **AWS Backup** centraliza e automatiza backups de serviços como EBS, EFS, FSx, RDS, DynamoDB e S3. Um **plano de backup** define a programação, a retenção e as regras de cópia, e você atribui os recursos por tag. Os cofres de backup guardam os pontos de recuperação, e você pode copiá-los para outra Região ou conta.

## Como funciona na prática

O líder de TI escreve o plano de armazenamento.

```text
Necessidade                   Serviço                         Configuração
Contratos digitalizados       Bucket Amazon S3 contracts-prod Regra de ciclo de vida abaixo
Disco do banco do aplicativo  Volume Amazon EBS gp3           Criptografado, snapshots diários
Unidade compartilhada Windows FSx for Windows File Server     Ingressado no AD do escritório,
                                                              implantação Multi-AZ
Escritórios filiais           Amazon S3 File Gateway          Compartilhamento SMB, cache local
Backups                       AWS Backup                      Plano por tag backup=daily
```

### A regra de ciclo de vida dos contratos

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

Os novos arquivos digitalizados começam no S3 Standard enquanto os advogados os usam. Depois de 30 dias, passam para o Standard-IA, ainda legíveis em milissegundos. Depois de um ano, passam para o Glacier Deep Archive, a classe mais barata, na qual uma restauração leva horas. Depois de dez anos, expiram. O escritório avisa os advogados de que contratos com mais de um ano precisam de um pedido de restauração.

### O plano de backup

O plano do AWS Backup roda todos os dias às 01:00, mantém backups diários por 35 dias e backups mensais por sete anos, e copia os pontos de recuperação mensais para uma segunda Região. Todo volume EBS e o sistema de arquivos FSx têm a tag `backup=daily`, então novos recursos entram automaticamente.

## Armadilhas comuns

- **Usar instance store para dados que você precisa manter.** Eles são perdidos quando a instância para.
- **Esperar que um volume EBS seja anexado a muitas instâncias ou a outra AZ.** Use EFS ou FSx para arquivos compartilhados; use snapshots para mover um volume.
- **Escolher o EFS para compartilhamentos de arquivos Windows.** O EFS é NFS para Linux; os compartilhamentos SMB do Windows usam o FSx for Windows File Server.
- **Arquivar no Deep Archive dados que as pessoas precisam em minutos.** As restaurações levam horas; use o Glacier Instant Retrieval ou o Standard-IA.
- **Guardar a única cópia de dados importantes no One Zone-IA.** Ele fica em uma só AZ; use-o apenas para dados que você consegue recriar.

## Foco do exame

- Diferencie armazenamento de objetos, de blocos e de arquivos, e associe-os ao S3, EBS e EFS ou FSx.
- Escolha uma classe de armazenamento do S3 pela frequência de acesso e pelo tempo de recuperação.
- Explique como as regras de Lifecycle do S3 movem e expiram objetos.
- Saiba que o instance store é temporário e que o EBS persiste independentemente da instância.
- Reconheça o Storage Gateway para acesso híbrido e o AWS Backup para gestão central de backups.

## Resumo

- O S3 é armazenamento de objetos em buckets; o EBS é armazenamento em blocos para uma instância; EFS e FSx são sistemas de arquivos compartilhados.
- As classes do S3 vão do Standard, para acesso frequente, ao Glacier Deep Archive, para o menor custo.
- As regras de Lifecycle fazem a transição e a expiração de objetos automaticamente, por idade, prefixo ou tag.
- O FSx for Windows File Server serve compartilhamentos SMB com permissões do Windows; o EFS serve Linux via NFS.
- O Storage Gateway conecta sites locais ao armazenamento na nuvem; o AWS Backup centraliza os planos de backup.
