---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: pt-br
title: "Desempenho do S3, armazenamento híbrido e movimentação de dados: Storage Gateway, DataSync e Transfer Family"
summary: "Separe acesso híbrido contínuo, transferências de parceiros e migração em lote, e valide o desempenho do Amazon S3 e a vazão de transferência."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices for optimizing Amazon S3 performance"
    checked: 2026-12-23
    expect: ["partitioned prefix", "503"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/upload-objects.html
    title: "Uploading S3 objects"
    checked: 2026-12-23
    expect: ["50 tb", "5 gb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits"
    checked: 2026-12-23
    expect: ["48.8 tib", "10,000"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html
    title: "Enabling and using S3 Transfer Acceleration"
    checked: 2026-12-23
    expect: ["use_accelerate_endpoint", "s3-accelerate.amazonaws.com"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-12-23
    expect: ["storage gateway", "file gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/choosing-task-mode.html
    title: "Choosing an AWS DataSync task mode"
    checked: 2026-12-23
    expect: ["enhanced mode", "basic mode"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-12-23
    expect: ["sftp", "as2"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/create-as2-transfer-server.html
    title: "Create a Transfer Family AS2 server"
    checked: 2026-12-23
    expect: ["vpc hosted", "amazon s3"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["new customers", "data transfer terminal"]
  - url: https://docs.aws.amazon.com/datatransferterminal/latest/userguide/what-is-dtt.html
    title: "What is AWS Data Transfer Terminal?"
    checked: 2026-12-23
    expect: ["reservation", "enterprise support"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Um estúdio tem quatro problemas de movimentação de dados
Um estúdio de cinema ainda edita imagens em um compartilhamento de arquivos local. Equipes remotas enviam clipes de outros continentes, um parceiro envia diariamente um pacote SFTP e a equipe de arquivo precisa transferir dez petabytes. O chamado de operações pede provas de conclusão em cada caminho. As imagens mais recentes precisam estar disponíveis aos jobs de renderização antes que a cópia completa do arquivo termine.
:::

## Identifique o que cada cliente tenta fazer

| Carga de trabalho | Candidato | O que o estúdio precisa verificar |
|---|---|---|
| Editores continuam usando um compartilhamento local com objetos apoiados na nuvem | S3 File Gateway | Comportamento do cache, conclusão do upload e acesso dos clientes locais aos arquivos |
| Equipes remotas enviam objetos grandes a um general purpose bucket compatível | S3 Transfer Acceleration e multipart upload | Tempo decorrido, taxa de conclusão e custo comparados com a rota padrão |
| Parceiro envia um pacote SFTP com o cliente existente | AWS Transfer Family | Acessibilidade do endpoint, mapeamento de identidade e chegada no local atribuído |
| Copiar um arquivo grande pela rede disponível | AWS DataSync | Vazão efetiva, quantidade de arquivos, permissões e resultados de verificação |
| A capacidade de rede não atende ao prazo planejado | Aumento da conectividade ou opção física de transferência elegível | Disponibilidade, taxa de ingestão medida, tempo de manuseio e verificação |

O S3 File Gateway expõe um compartilhamento por NFS ou SMB e usa armazenamento de objetos S3 com cache local. Planeje quem altera os arquivos nesse caminho e quando os consumidores da nuvem devem esperar um objeto completo. Um compartilhamento de gateway não faz gravações de objetos feitas diretamente no S3 equivalerem a edições simultâneas em um servidor de arquivos local. Para outras interfaces de armazenamento, Volume Gateway apresenta volumes de bloco iSCSI e Tape Gateway apresenta uma biblioteca de fitas virtuais. Selecione a interface realmente usada pelo sistema existente e ensaie o acesso a uma amostra de conteúdo restaurado.

O AWS Transfer Family lida com a conexão SFTP do parceiro. Confirme quais protocolo, tipo de endpoint, provedor de identidade e serviço de armazenamento são compatíveis. Por exemplo, um servidor AS2 usa armazenamento S3 e endpoint hospedado na VPC. O servidor SFTP do estúdio pode usar um destino S3 com identidade e diretório mapeado para o parceiro. Confira se o parceiro consegue enviar arquivos ao caminho atribuído e se a equipe de ingestão consegue encontrar os arquivos esperados completos. Teste um caminho de destino rejeitado com uma identidade descartável de treinamento e resolva suas permissões antes de cadastrar usuários de produção.

## Ajuste o desempenho do S3 ao padrão de solicitações

Use prefixes de chave que permitam aos workers ler grupos diferentes de objetos em paralelo. O S3 provisiona throughput conforme a demanda de solicitações cresce. A documentação do serviço fornece taxas de solicitação de base por prefixo particionado, incluindo pelo menos 3.500 solicitações por segundo relacionadas a gravação ou 11.000 solicitações GET ou HEAD por segundo. O tráfego novo pode crescer mais rápido que a escala inicial e retornar respostas HTTP 503 Slow Down. Aumente gradualmente a concorrência em um exercício representativo e monitore volume de dados, tempo de resposta e novas tentativas. Use retries com backoff e jitter para que vários clientes não voltem a sobrecarregar juntos.

Multipart upload permite carregar partes diferentes de um objeto grande de modo independente e paralelo. Se um upload for interrompido, tente novamente a parte com falha. A documentação atual da AWS indica um limite de 5 GB para um único PUT e um tamanho máximo de objeto multipart de 48,8 TiB na tabela de limites multipart. Confira o tamanho de parte e o número total de partes aceitos pelo cliente de transferência, e mantenha capacidade suficiente de disco ou memória para processar partes concorrentes. Considere uma regra de ciclo de vida do bucket para abortar uploads multipart incompletos após um período de retenção apropriado. Resultados de throughput válidos devem diferenciar um objeto concluído de partes parciais que ainda estão em andamento.

Solicitações GET por intervalo de bytes podem buscar somente os bytes necessários ao leitor. Se os dados estiverem estruturados para análise, avalie um mecanismo de consulta que leia o conjunto relevante, como Athena. Amazon S3 Select continua disponível para clientes que já o utilizam. A AWS não oferece mais o recurso a novos clientes. Quando os consumidores precisam de um sistema de arquivos compartilhado POSIX ou SMB, em vez de leituras de objetos, teste um serviço que ofereça suporte à semântica de arquivos necessária.

## Compare os caminhos de upload padrão e acelerado

O [guia AWS S3 Transfer Acceleration](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html) mostra como a configuração S3 `use_accelerate_endpoint` da AWS CLI seleciona o endpoint de aceleração. Adapte a abordagem de profiles separados para um sandbox em que Transfer Acceleration já esteja habilitado. Substitua o bucket ilustrativo e forneça uma amostra descartável. Os profiles precisam de credenciais de sandbox e devem selecionar a mesma Região do bucket. Os comandos de configuração alteram somente os dois profiles locais nomeados. Os comandos de cópia gravam dois objetos de treinamento.

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

Execute o teste no local remoto de onde as equipes informam que os uploads são lentos. Mantenha constante o arquivo de origem, bucket, cliente, link e configurações da CLI, exceto pela aceleração. Alterne a ordem de execução em várias tentativas, pois o tráfego em segundo plano pode mudar a velocidade observada. Verifique se os dois objetos de destino têm tamanho e integridade esperados. Transfer Acceleration tem custo e o benefício varia conforme o caminho. Registre os tempos de upload medidos e a estimativa de cobrança antes de adotar o profile acelerado.

## Dimensione a migração do arquivo pela vazão efetiva

DataSync pode mover dados em uma programação entre locais compatíveis. Verifique se a tarefa precisa de um agent e escolha um task mode compatível. Enhanced mode pode sobrepor listagem, preparação, transferência e verificação. Basic mode executa as etapas em sequência e tem quotas de quantidade de itens. Origens locais NFS, SMB ou HDFS precisam do agent apropriado para Enhanced mode. Comece com uma amostra de diretório semelhante à produção, com caminhos aninhados e muitos arquivos pequenos. Registre os resultados de transferência e verificação, estime a quantidade de objetos e reserve tempo para a execução incremental final após a cópia principal.

Suponha que o arquivo contenha dez petabytes decimais e o link do estúdio entregue 800 megabits por segundo efetivos ao serviço de migração. Divida os bytes totais multiplicados por oito pelos bits por segundo. A transferência levaria cerca de cem milhões de segundos, ou 3,17 anos de uso contínuo. Com 25 gigabits por segundo efetivos, somente o payload levaria cerca de 37 dias. Reserve mais tempo para listagens, overhead de arquivos pequenos, leituras da origem, jobs com falha, verificação de dados e diferenças geradas enquanto a produção continua. Priorize imagens ainda não renderizadas para que a próxima entrega não espere pelos arquivos antigos.

AWS Snowball Edge está limitado a clientes existentes segundo a alteração de disponibilidade da AWS. Um novo cliente pode avaliar uma conexão de maior throughput, uma oferta de migração de parceiro ou uma instalação disponível do AWS Data Transfer Terminal. Um terminal é um local reservável onde o cliente leva seus próprios dispositivos de armazenamento de dados e usa acesso de alta velocidade à AWS. Confira os requisitos atuais de acesso. A documentação da AWS limita a disponibilidade direta a clientes AWS Enterprise Support e orienta os demais a contatar o AWS Support. Para uma mudança pelo terminal, inclua o tempo de transporte e de preparação dos dados além do tempo de upload.

:::exam-lens Associe a interface, o padrão de transferência e o prazo
Storage Gateway atende ao acesso híbrido contínuo. DataSync transfere um conjunto de dados entre locais compatíveis. Transfer Family atende ao protocolo de transferência de um parceiro. Multipart upload e Transfer Acceleration melhoram o desempenho de uploads individuais. Use a taxa de transferência efetiva do aplicativo e a disponibilidade atual dos produtos para escolher o caminho de migração.
:::
