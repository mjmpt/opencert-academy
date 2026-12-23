---
id: saa-l-3.1b
exam: saa-c03
lang: pt-br
title: "Desempenho do S3, armazenamento híbrido e movimentação de dados: Storage Gateway, DataSync e Transfer Family"
summary: "Obtenha o melhor desempenho do Amazon S3 e conecte ambientes locais com AWS Storage Gateway, DataSync e Transfer Family."
---

## Cenário

Um estúdio de cinema mantém as filmagens brutas no local e faz a renderização na AWS. Os editores precisam abrir arquivos de um compartilhamento local apoiado por armazenamento em nuvem, os envios das equipes remotas em outros continentes são lentos, e um parceiro entrega lotes diários por SFTP em um servidor que o estúdio não quer mais manter com patches. Dez petabytes de imagens de arquivo também precisam ir para o S3 nos próximos meses. Você deve escolher os serviços para cada fluxo.

## O que você precisa saber

### Como o S3 escala

O Amazon S3 armazena objetos (de até 48,8 TiB cada com upload multipart) em buckets. Ele escala as taxas de requisição por **prefixo**: a parte da chave que vem antes do nome do objeto. Uma aplicação pode atingir milhares de requisições por segundo por prefixo, e pode se distribuir por vários prefixos para aumentar o total, então um data lake com muitos prefixos pode chegar a taxas agregadas muito altas. O S3 tem consistência forte para leituras após escritas e listagens. Você não precisa mais de prefixos de chave aleatórios para desempenho, mas um particionamento sensato (por data ou por cliente) ainda ajuda no acesso paralelo.

Técnicas de desempenho:

- **Upload em várias partes** (multipart upload) divide objetos grandes (recomendado acima de 100 MB, obrigatório acima de 5 GB) e envia as partes em paralelo, com nova tentativa apenas das partes que falharam.
- **Leituras por intervalo de bytes** (byte-range fetches) baixam partes de um objeto em paralelo, ou somente o cabeçalho necessário.
- **S3 Transfer Acceleration** roteia os uploads pelo ponto de presença do CloudFront mais próximo e depois pela rede backbone da AWS, o que ajuda transferências de longa distância para um bucket. Tem cobrança e é ativado por bucket.
- **Paralelismo e clientes baseados no AWS CRT** usam várias conexões para saturar a rede.
- O Athena pode consultar os dados necessários. O S3 Select continua disponível para clientes que já o usam.
- **CloudFront** armazena objetos em cache perto dos leitores.
- **S3 Express One Zone** é uma classe de alto desempenho em uma única AZ, para cargas sensíveis à latência, com acesso de um dígito em milissegundos, usando buckets de diretório.
- **Mountpoint for Amazon S3** apresenta um bucket como um sistema de arquivos local para cargas com muitas leituras no Linux.

### Armazenamento híbrido com o AWS Storage Gateway

O Storage Gateway conecta aplicações locais ao armazenamento em nuvem por meio de um appliance local (máquina virtual ou appliance de hardware) ou no EC2. Tipos de gateway:

| Gateway | Apresenta | Apoiado por | Uso |
|---|---|---|---|
| S3 File Gateway | Compartilhamentos NFS ou SMB | Objetos do S3, com cache local | Compartilhamentos de arquivos, backups, ingestão para data lake |
| Volume Gateway | Volumes iSCSI | Volumes em cache ou armazenados, com snapshots do EBS no S3 | Backups de armazenamento de bloco, DR |
| Tape Gateway | Biblioteca de fitas virtual | S3 e Glacier | Substituir o backup em fita física |

O cache local mantém os dados usados recentemente no local, para baixa latência. Use o Storage Gateway quando as aplicações continuam rodando no local e precisam de uma conexão contínua com o armazenamento da AWS.

### AWS DataSync

O DataSync é um serviço gerenciado de transferência de dados para mover grandes volumes entre armazenamentos locais (NFS, SMB, HDFS, armazenamentos de objetos), outras nuvens e armazenamentos da AWS (S3, EFS, FSx). Um **agente** de software na origem lê os dados, e o DataSync cuida do agendamento, do paralelismo, da criptografia em trânsito, da verificação de integridade e do controle de largura de banda. Ele é mais rápido que ferramentas de cópia improvisadas, e serve tanto para migrações pontuais quanto para replicação recorrente. Também pode transferir entre serviços de armazenamento da AWS.

### AWS Transfer Family

O Transfer Family oferece endpoints gerenciados de **SFTP, FTPS, FTP e AS2** que armazenam os dados no S3 ou no EFS. Os parceiros continuam usando seus clientes atuais, e o estúdio elimina o servidor. A autenticação pode usar usuários gerenciados pelo serviço, o Active Directory ou um provedor de identidade personalizado por meio do API Gateway e do Lambda. Ele suporta endpoints de VPC e endereços IP fixos com Elastic IPs.

### AWS Snow Family

O AWS Snowball Edge está disponível apenas para clientes existentes. Compare a vazão de um enlace com maior capacidade com uma opção física disponível. Para usar o AWS Data Transfer Terminal, confirme os requisitos de acesso e leve seus próprios dispositivos de armazenamento.

### Como escolher

| Necessidade | Serviço |
|---|---|
| Compartilhamento local apoiado por armazenamento em nuvem, com cache | Storage Gateway (S3 File Gateway) |
| Cópia em massa pontual ou agendada para S3, EFS ou FSx | DataSync |
| Parceiros que usam SFTP ou FTP | Transfer Family |
| Petabytes com rede fraca | Transferência física com acesso confirmado ou enlace de maior capacidade |
| Uploads mais rápidos, de longa distância, para um bucket | S3 Transfer Acceleration |
| Acesso em tempo real de aplicações com baixa latência | S3 Express One Zone, EBS ou FSx |

## Como funciona na prática

Para o estúdio:

1. Implante uma VM do S3 File Gateway no local, com um disco de cache de 2 TB. Os editores montam o compartilhamento SMB. Os arquivos aparecem como objetos no S3 para a fazenda de renderização.
2. Ative o Transfer Acceleration no bucket de uploads, e faça as equipes remotas usarem o endpoint acelerado com upload em várias partes.
3. Crie um servidor SFTP do Transfer Family com um endpoint de VPC, um Elastic IP e um usuário gerenciado pelo serviço, mapeado para uma pasta no S3 para o parceiro.
4. Meça a vazão do DataSync por um enlace candidato. Priorize as entregas urgentes e compare as opções para a transferência de todo o arquivo.

```bash
aws s3 cp footage.mov s3://studio-uploads/ --endpoint-url https://studio-uploads.s3-accelerate.amazonaws.com
aws datasync create-task --source-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0src \
  --destination-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0dst \
  --name archive-to-s3 --options VerifyMode=ONLY_FILES_TRANSFERRED,BytesPerSecond=-1
```

A vazão da conexão e o prazo real determinam se é preciso usar uma opção de transferência física disponível.

## Armadilhas comuns

- **Uploads de arquivos grandes com uma única thread.** Use upload em várias partes e paralelismo.
- **Ativar o Transfer Acceleration para clientes na mesma Região.** Ele só ajuda em longas distâncias, e custa mais.
- **Usar o Storage Gateway para uma migração pontual.** Meça a vazão do DataSync por um enlace candidato. Priorize as entregas urgentes e compare as opções para a transferência de todo o arquivo.
- **Tratar o S3 como um sistema de arquivos com bloqueio POSIX.** Use EFS ou FSx quando necessário.
- **Manter um servidor SFTP autogerenciado.** O Transfer Family elimina os patches e escala sozinho.
- **Ignorar a conta da rede.** O tamanho do conjunto de dados dividido pela largura de banda real determina se uma transferência física é necessária.

## Foco do exame

- Escolha Storage Gateway, DataSync, Transfer Family ou Transfer Acceleration para o cenário.
- Aplique técnicas de desempenho do S3: upload em várias partes, requisições paralelas, leituras por intervalo de bytes, prefixos.
- Escolha soluções de armazenamento híbrido para uso de arquivo, de bloco e de fita.
- Determine o armazenamento que escala para o futuro com o S3.
- Calcule o tempo de transferência para decidir entre transferência por rede e transferência física.

## Resumo

- O S3 escala por prefixo e paralelismo. O upload em várias partes e o Transfer Acceleration aceleram uploads grandes e distantes.
- O Storage Gateway mantém o acesso local ao armazenamento em nuvem, com cache local.
- O DataSync move grandes conjuntos de dados com paralelismo, verificações de integridade e agendamento.
- O Transfer Family oferece SFTP, FTPS, FTP e AS2 gerenciados, para o S3 ou o EFS.
- A vazão da conexão e o prazo real determinam se é preciso usar uma opção de transferência física disponível.
- Sempre calcule a largura de banda em relação ao tamanho dos dados.
