---
id: dva3-l-1.3e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-2.1
lang: pt-br
title: 'Outros armazenamentos de dados: objetos no S3, bancos relacionais e busca'
summary: Como usar o Amazon S3 pelo código (URLs pré-assinadas, upload em partes, versionamento, ciclo de vida), conexões com RDS e Aurora, o OpenSearch para busca, e como escolher um armazenamento pelo padrão de acesso.
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - presigned
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
  title: Amazon S3 multipart upload limits (Amazon S3)
  checked: 2026-12-23
  expect:
  - 48.8 TiB
  - maximum object size
- url: https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html
  title: GetObject byte ranges (Amazon S3 API Reference)
  checked: 2026-12-23
  expect:
  - specified byte range
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
  title: Querying data in place with Amazon S3 Select (Amazon S3)
  checked: 2026-12-23
  expect:
  - no longer available to new customers
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-13
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/versioning-workflows.html
  title: Versioning workflows (Amazon S3)
  checked: 2026-12-13
  expect:
  - versioning
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
  title: Amazon RDS Proxy
  checked: 2026-12-13
  expect:
  - connection pool
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
  title: What is Amazon OpenSearch Service?
  checked: 2026-12-13
  expect:
  - opensearch
---

:::brief Uploads binários inflam a janela de backup do banco relacional
Um portal de documentos permite que os usuários enviem contratos de até 2 GB, compartilhem um link de download válido por uma hora, mantenham versões antigas, movam arquivos com mais de um ano para um armazenamento mais barato e pesquisem dentro do texto dos documentos. Os metadados são relacionais, com junções entre clientes, contratos e faturas. Cada necessidade aponta para um armazenamento de dados diferente. A prova de desenvolvedor espera que você escolha o armazenamento pelo **padrão de acesso** e escreva o código que o usa.
:::

## Escolher entre S3, bancos relacionais e mecanismos de busca

### Escolher um armazenamento pelo padrão de acesso

| Padrão de acesso | Serviço | Por quê |
|---|---|---|
| Consultas de chave-valor ou de documentos em qualquer escala, com latência de um dígito em milissegundos | DynamoDB | Gerenciado, escala horizontalmente |
| Arquivos grandes, imagens, backups, logs, sites estáticos | S3 | Armazenamento de objetos, muito durável |
| Junções, transações entre muitas tabelas, relatórios em SQL | RDS ou Aurora | Motor relacional |
| Busca de texto completo, correspondência aproximada, análise de logs | OpenSearch Service | Índice invertido, consultas de busca |
| Leituras de dados quentes em menos de um milissegundo | ElastiCache ou DAX | Em memória |
| Compartilhamento de arquivos em rede para muitas instâncias | Amazon EFS | Sistema de arquivos POSIX |

### Amazon S3 pelo código

O S3 guarda **objetos** (dados mais metadados) em **buckets**, endereçados por uma **chave**. Não existem pastas de verdade, apenas chaves que contêm `/`. A consistência de leitura após gravação é forte para todas as operações.

- **URLs pré-assinadas** (presigned URLs): uma URL que carrega uma assinatura feita com as credenciais de quem assinou, para que alguém sem credenciais da AWS possa fazer `GET` ou `PUT` de um objeto por tempo limitado. A URL vale pelo menor entre a sua expiração configurada e a duração das credenciais que a assinaram. Se você assinar com credenciais temporárias de um papel, a URL deixa de funcionar quando essas credenciais expiram. Uma URL pré-assinada é a forma padrão de deixar o navegador **enviar diretamente para o S3**, para que arquivos grandes não passem pela sua API ou pela função Lambda (que têm limites de payload).
- **Upload em partes** (multipart upload): divide um objeto grande em partes enviadas em paralelo e repetidas de forma independente, depois as junta. Use para arquivos grandes (recomendado a partir de cerca de 100 MB, obrigatório acima de 5 GB para um `PUT` único). Os gerenciadores de transferência do SDK fazem isso automaticamente (`upload_file` no boto3, `aws s3 cp` na CLI). Uploads incompletos continuam custando armazenamento até serem abortados, então adicione uma regra de ciclo de vida para **abortar uploads em partes incompletos**. O tamanho máximo de um objeto carregado com multipart upload é de 48,8 TiB.
- **Versionamento**: quando ativado em um bucket, cada sobrescrita ou exclusão mantém a versão antiga. Uma exclusão adiciona um **marcador de exclusão** (delete marker) e a versão anterior pode ser restaurada. O versionamento protege contra exclusão e sobrescrita acidentais, e é exigido para replicação.
- **Regras de ciclo de vida**: fazem a **transição** automática de objetos para classes de armazenamento mais baratas (por exemplo S3 Standard-IA, classes Glacier) depois de N dias, **expiram** objetos, expiram versões antigas não atuais e abortam uploads incompletos.
- **Notificações de eventos**: o S3 pode enviar eventos (objeto criado, removido) para Lambda, SQS, SNS ou EventBridge, que inicia o processamento quando um arquivo chega.
- **Criptografia** fica ativa por padrão (SSE-S3). O SSE-KMS dá controle de chave e trilha de auditoria (veja as lições de segurança).
- **Leia só o que precisa**: o cabeçalho `Range` lê parte de um objeto. GetObject lê um intervalo de bytes por solicitação. O S3 Select filtra registros em um objeto compatível e continua disponível para clientes que já o utilizam.

### Bancos relacionais: RDS e Aurora

O Amazon RDS executa motores relacionais gerenciados (PostgreSQL, MySQL, MariaDB, Oracle, SQL Server, Db2). O **Amazon Aurora** é um motor compatível com MySQL e PostgreSQL, construído pela AWS, com armazenamento compartilhado em três zonas de disponibilidade, até 15 réplicas de leitura e failover rápido. Os dois oferecem backups, aplicação de patches e alta disponibilidade **Multi-AZ**. As **réplicas de leitura** escalam as leituras (com replicação assíncrona, então as leituras podem estar um pouco desatualizadas). O desenvolvedor cuida de:

- **Conexões**: um cliente usa um endpoint DNS, usuário e senha (ou autenticação de banco com IAM, ou um segredo do Secrets Manager). Mantenha a senha fora do código.
- **Pool de conexões**: cada ambiente Lambda abre a sua própria conexão, e centenas de ambientes simultâneos podem esgotar o limite de conexões do banco. O **Amazon RDS Proxy** mantém um pool de conexões e multiplexa seus clientes sobre ele. Ele também pode exigir autenticação IAM e reduzir o tempo de failover.
- **Mudanças de esquema e migrações** pertencem ao seu pipeline de implantação, e não ao código de inicialização da aplicação.
- **Aurora Serverless** e a **RDS Data API** permitem executar SQL por HTTPS sem gerenciar conexões, útil a partir do Lambda.

### Amazon OpenSearch Service

O Amazon OpenSearch Service é um mecanismo gerenciado de busca e análise (o projeto de código aberto OpenSearch). Você envia documentos JSON para um **índice** e consulta com buscas de texto completo, aproximadas, filtradas e agregadas. Ele serve para caixas de busca, análise de logs e métricas, e observabilidade. **Não** é um banco de dados primário: use-o como armazenamento derivado, mantido sincronizado a partir do sistema de registro, por exemplo com uma função Lambda que lê o DynamoDB Streams e indexa cada mudança. O acesso é restrito por requisições assinadas com IAM, controle de acesso refinado e posicionamento na VPC.

### Ciclo de vida dos dados

Planeje o ciclo de vida dos dados em cada armazenamento: **TTL** do DynamoDB para expirar itens, regras de **ciclo de vida** do S3 para transição e expiração de objetos, **backups automatizados** do RDS com período de retenção e snapshots, e rotação de índices no OpenSearch ou o **index state management** para apagar índices antigos.

**Ler de uma réplica logo depois de uma gravação.** O atraso de replicação pode mostrar dados antigos. Leia do escritor quando precisar da sua própria gravação.

## Guardar objetos grandes no S3 e metadados no banco de dados

O fluxo do portal:

1. O navegador pede à API uma URL de upload. A API devolve um `PUT` pré-assinado.
2. O navegador envia o arquivo de 2 GB diretamente para o S3.
3. O S3 emite um evento `ObjectCreated` que inicia uma função Lambda para extrair o texto, indexá-lo no OpenSearch e gravar os metadados no Aurora.
4. Um link de compartilhamento é outra URL pré-assinada, desta vez um `GET` válido por uma hora.

Crie as URLs pré-assinadas com o boto3:

```python
import boto3
from botocore.config import Config

s3 = boto3.client("s3", config=Config(signature_version="s3v4"))

upload_url = s3.generate_presigned_url(
    "put_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf",
            "ContentType": "application/pdf"},
    ExpiresIn=900,                      # 15 minutes
)

share_url = s3.generate_presigned_url(
    "get_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf"},
    ExpiresIn=3600,                     # one hour
)
```

Com a CLI v2, um link rápido de download pré-assinado:

```bash
aws s3 presign s3://contracts-prod/u42/contract-7.pdf --expires-in 3600
```

Ative o versionamento e uma política de ciclo de vida que move os arquivos antigos e faz a limpeza:

```bash
aws s3api put-bucket-versioning --bucket contracts-prod \
  --versioning-configuration Status=Enabled

aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod \
  --lifecycle-configuration '{
    "Rules": [{
      "ID": "age-out",
      "Status": "Enabled",
      "Filter": {"Prefix": ""},
      "Transitions": [{"Days": 365, "StorageClass": "GLACIER"}],
      "NoncurrentVersionExpiration": {"NoncurrentDays": 90},
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }]
  }'
```

Conecte-se ao Aurora a partir do Lambda pelo RDS Proxy, usando um segredo em vez de uma senha fixa no código (veja a lição sobre segredos). Crie a conexão fora do handler para reutilizá-la, e deixe o proxy absorver a contagem de conexões.

Por fim, mantenha o índice de busca sincronizado: uma função no stream da tabela ou no evento do S3 chama a API `_bulk` ou a API de indexação do OpenSearch com uma requisição assinada com SigV4. Se o índice for perdido, reconstrua-o a partir do sistema de registro.

:::predict Por que usar URL pré-assinada do S3 para uploads em vez de enviar arquivos grandes por API Gateway e Lambda?
URLs pré-assinadas permitem upload direto para o S3 com permissões temporárias restritas, evitando limites de tamanho e custo extra.
:::

:::warning Evitar armazenar blobs grandes diretamente em tabelas transacionais
- **Enviar uploads grandes pelo API Gateway ou pelo Lambda.** Os limites de payload e o custo fazem isso falhar. Use URLs pré-assinadas ou upload em partes a partir do cliente.
- **URL pré-assinada assinada com credenciais de curta duração.** O link morre quando a sessão do papel termina, antes do `ExpiresIn`.
- **Bucket público para compartilhamento.** Use URLs pré-assinadas ou URLs assinadas do CloudFront. Mantenha o Block Public Access ativado.
- **Nunca abortar uploads em partes.** Partes órfãs custam dinheiro. Adicione a regra de ciclo de vida.
- **Uma frota de Lambda conectando direto no RDS.** Esgotamento de conexões em escala. Use o RDS Proxy.
- **Usar o OpenSearch como armazenamento primário.** Ele guarda dados derivados. Mantenha a fonte da verdade em outro lugar.
:::

:::exam-lens Selecionar o armazenamento AWS certo para cada padrão de acesso
- Associe o padrão de acesso ao armazenamento, incluindo o OpenSearch para busca e o Aurora ou RDS para necessidades relacionais.
- Use URLs pré-assinadas, upload em partes, versionamento e regras de ciclo de vida corretamente em cenários de S3.
- Reconheça o RDS Proxy como a resposta para o esgotamento de conexões do Lambda.
- Saiba que réplicas de leitura servem para escalar leituras e que o Multi-AZ serve para disponibilidade.
- Planeje o ciclo de vida dos dados: TTL, regras de ciclo de vida, retenção de backups.

Pontos principais:

- Escolha o armazenamento pelo padrão de acesso: DynamoDB, S3, RDS ou Aurora, OpenSearch, caches em memória.
- Recursos do S3 para desenvolvedores: URLs pré-assinadas, upload em partes, versionamento, ciclo de vida, eventos.
- O RDS Proxy agrupa conexões para clientes serverless. Réplicas escalam leituras, e o Multi-AZ dá failover.
- O OpenSearch é um mecanismo de busca alimentado a partir da fonte da verdade.
- Todo armazenamento precisa de um plano de retenção e de ciclo de vida.
:::
