---
id: dva3-l-3.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.1
- dva3-3.3
lang: pt-br
title: 'Preparando artefatos de implantação: empacotamento, AWS SAM e modelos do CloudFormation'
summary: Crie pacotes Lambda em zip e em imagem de contêiner, descreva a infraestrutura com AWS SAM e CloudFormation, use parâmetros, saídas e funções intrínsecas, e gerencie dependências e configuração por ambiente.
sources:
- url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/describe-stacks.html
  title: "AWS CLI describe-stacks command reference"
  checked: 2026-12-23
  expect: ["describe-stacks", "OutputValue"]
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-zip.html
  title: Deploying Lambda functions as .zip file archives
  checked: 2026-12-13
  expect:
  - deployment package
  - zip
- url: https://docs.aws.amazon.com/lambda/latest/dg/images-create.html
  title: Create a Lambda function using a container image
  checked: 2026-12-13
  expect:
  - container image
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/what-is-sam.html
  title: What is the AWS Serverless Application Model (AWS SAM)?
  checked: 2026-12-13
  expect:
  - serverless application model
  - transform
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/sam-cli-command-reference-sam-build.html
  title: sam build
  checked: 2026-12-13
  expect:
  - sam build
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/template-anatomy.html
  title: CloudFormation template sections
  checked: 2026-12-13
  expect:
  - parameters
  - outputs
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/intrinsic-function-reference.html
  title: Intrinsic function reference (CloudFormation)
  checked: 2026-12-13
  expect:
  - fn::getatt
  - ref
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
  title: What is Amazon Elastic Container Registry?
  checked: 2026-12-13
  expect:
  - repository
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Build and manage container images for deployment
  - Use API Gateway features and resources
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-comparison.html
  title: Comparison of DVA-C02 and DVA-C03
  checked: 2026-12-13
  expect:
  - Amazon API Gateway stages and custom domains
  - Amazon API Gateway stages and custom domains
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-tag-mutability.html
  title: Image tag mutability (Amazon ECR)
  checked: 2026-12-13
  expect:
  - tag mutability
  - Image tag mutability

---

:::brief O deploy falha porque o template aponta para código não empacotado
Uma equipe publica um serviço de pedidos como três funções Lambda, uma API no API Gateway e uma tabela no DynamoDB. Hoje, um desenvolvedor compacta o código em um notebook e envia o arquivo pelo console. Semana passada, uma implantação falhou em produção porque o notebook tinha uma versão mais nova de uma biblioteca do que a testada, e ninguém conseguia dizer qual código estava rodando. O chamado de mudança pede um artefato repetível: o mesmo pacote gerado uma única vez, armazenado com uma versão e implantado por um modelo em dev, test e prod, mudando apenas as configurações. Esta lição trata de como preparar esse artefato e o modelo que o implanta.
:::

## Empacotar artefatos com templates AWS SAM e CloudFormation

### O que é um artefato

Um **artefato** é a saída de um build que uma implantação consome: um arquivo `.zip` do Lambda, uma imagem de contêiner no Amazon ECR, um JAR para o Elastic Beanstalk, um pacote de site estático, além do modelo que descreve a infraestrutura. Um bom artefato é **imutável** (nunca é gerado de novo para o próximo ambiente), **versionado** (um hash de commit ou número de build no nome ou na tag) e **autocontido** (dependências incluídas, sem download em tempo de execução).

### Pacotes de implantação do Lambda

O Lambda aceita dois tipos de pacote:

- **Arquivo zip**: seu código mais as dependências. Você pode enviá-lo diretamente ou pelo Amazon S3, para pacotes maiores. Dependências compartilhadas podem ir para **layers do Lambda**, que são arquivos zip versionados montados em `/opt` e reutilizados entre funções. Compile as dependências para o sistema operacional e a arquitetura do runtime do Lambda (`x86_64` ou `arm64`): uma biblioteca nativa compilada em um Mac não roda no Lambda.
- **Imagem de contêiner**: pode ter um tamanho bem maior que um pacote zip, fica armazenada no Amazon ECR e é construída a partir de uma imagem base da AWS ou de qualquer imagem que implemente a API de runtime do Lambda. Use-a quando você já constrói contêineres, precisa de dependências grandes ou quer as mesmas ferramentas de imagem usadas no resto da empresa. Não é possível usar layers com uma função de imagem de contêiner: adicione o conteúdo à imagem.

### Amazon ECR

O Amazon ECR é um registro de contêineres gerenciado. Os repositórios guardam imagens por tag e por digest. Configurações úteis: **imutabilidade de tags** (uma tag como `1.4.2` não pode ser sobrescrita), **verificação de imagens** para vulnerabilidades conhecidas, **políticas de ciclo de vida** para apagar imagens antigas sem tag, e políticas de repositório para downloads entre contas. Implante por digest ou por uma tag imutável, nunca por `latest`, para saber exatamente o que está rodando.

### Noções básicas do AWS CloudFormation

Um **modelo** do CloudFormation (JSON ou YAML) declara recursos, e uma **stack** é uma instância implantada dele. Seções do modelo que você usa como desenvolvedor:

- `Parameters`: entradas como `Stage` ou `MemorySize`, com tipos, valores permitidos e padrões.
- `Mappings`: tabelas de consulta, por exemplo IDs de AMI por Região.
- `Conditions`: criar um recurso somente em prod, por exemplo.
- `Resources`: a única seção obrigatória.
- `Outputs`: valores para exibir ou exportar, como a URL da API. `Export` torna uma saída importável por outras stacks com `Fn::ImportValue`.

**Funções intrínsecas** conectam recursos: `Ref` devolve o valor de um parâmetro ou o identificador principal de um recurso, `Fn::GetAtt` devolve um atributo (como o ARN do stream de uma tabela), `Fn::Sub` monta strings com variáveis, `Fn::Join`, `Fn::If` para condições, `Fn::FindInMap` para mapeamentos.

### AWS SAM

O **AWS Serverless Application Model** é uma extensão do CloudFormation para aplicações serverless. Um modelo com `Transform: AWS::Serverless-2016-10-31` pode usar tipos de recurso curtos, como `AWS::Serverless::Function`, `AWS::Serverless::Api` e `AWS::Serverless::SimpleTable`, que o SAM expande em recursos completos do CloudFormation (função, perfil, permissões, mapeamentos de origem de eventos). A **SAM CLI** faz o build, testa localmente e implanta:

- `sam build` resolve as dependências de cada função (a partir de `requirements.txt`, `package.json` e assim por diante) no runtime correto, opcionalmente dentro de um contêiner que combina com o Lambda (`--use-container`).
- `sam package` (ou `sam deploy`, que empacota automaticamente) envia os artefatos para o S3 ou o ECR e reescreve o modelo para apontar para eles.
- `sam deploy` cria um change set e implanta a stack. O `samconfig.toml` guarda as configurações de cada ambiente.

### Configuração por ambiente

O mesmo artefato passa pelos ambientes, então tudo que muda precisa vir de fora do pacote: parâmetros do modelo, variáveis de ambiente definidas pelo modelo, valores do Parameter Store ou do AppConfig, aliases do Lambda (`dev`, `prod`) e estágios do API Gateway. Um build que coloca URLs de `prod` dentro do código não é reutilizável.

### Opções de empacotamento comparadas

| Opção | Melhor para | Cuidados |
|---|---|---|
| Zip do Lambda | A maioria das funções, inicialização a frio rápida para pacotes pequenos | Limites de tamanho do pacote, build para a arquitetura certa |
| Layer do Lambda | Bibliotecas compartilhadas entre funções | Fixação de versão, não serve para funções de imagem de contêiner |
| Imagem de contêiner no ECR | Dependências grandes, ferramentas Docker já existentes | O tamanho da imagem afeta o download, use uma imagem base da AWS ou a API de runtime |
| Source bundle do Elastic Beanstalk | Aplicações web em plataformas EC2 gerenciadas | A versão da plataforma precisa coincidir |
| Tarefa do ECS com imagem do ECR | Contêineres de longa duração | Revisão da definição de tarefa por release |

### Imagens de contêiner, configuração e estágios de API

A DVA-C03 inclui explicitamente o gerenciamento de imagens de contêiner para implantação. Crie a imagem com base em um Dockerfile revisado, inclua somente as dependências de execução e deixe as ferramentas de compilação fora da imagem final quando uma compilação em vários estágios for adequada. Envie a imagem para um repositório do Amazon ECR. Use uma tag de versão que identifique a compilação, registre o digest da imagem como referência imutável e configure a mutabilidade das tags e as regras de ciclo de vida do repositório de acordo com o processo de lançamento. Uma tag mutável como `latest` pode atender a um canal de desenvolvimento móvel. A implantação de produção deve identificar a imagem exata que passou pelos testes.

Mantenha os valores específicos de cada ambiente fora do artefato. O AWS AppConfig pode distribuir a configuração do aplicativo. O Systems Manager Parameter Store ou o Secrets Manager podem armazenar valores que exigem acesso protegido. Os estágios do API Gateway fornecem URLs de invocação específicas para cada estágio de uma REST API. As variáveis de estágio podem selecionar o alias Lambda ou a configuração de integração correspondente. Um domínio personalizado pode mapear um caminho público para um estágio da API. Essas configurações permitem que uma definição de API atenda dev e prod com endpoints e configurações separados. Antes do lançamento, confirme se cada estágio aponta para o alias, o mapeamento de domínio e os recursos de conta esperados.

```oca-lab
{
  "id": "dva3-l-3-1-cfn-output-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "artifact.yaml",
  "title": "Mostrar o nome do bucket nas saídas da pilha do CloudFormation",
  "prompt": "Atualize artifact.yaml para que ArtifactsBucket use Type: AWS::S3::Bucket e Outputs exponha BucketName usando !Ref ArtifactsBucket.",
  "trademark": "Simulação no navegador baseada na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nDescription: Build artifact bucket\nResources:\n  ArtifactsBucket:\n    Type: TODO\nOutputs:\n  BucketName:\n    Value: TODO\n",
  "hint": "Defina Type: AWS::S3::Bucket e Value: !Ref ArtifactsBucket",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua cada marcador TODO pelo tipo de recurso ou referência intrínseca válida do CloudFormation."
    }
  ],
  "tests": [
    {
      "name": "Declara recurso AWS::S3::Bucket",
      "mustMatch": "^ {4}Type: +(?:AWS::S3::Bucket|\"AWS::S3::Bucket\"|\\x27AWS::S3::Bucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "Recurso de bucket S3 declarado corretamente.",
      "failMsg": "Defina Type: AWS::S3::Bucket em ArtifactsBucket."
    },
    {
      "name": "Retorna BucketName com !Ref ArtifactsBucket",
      "mustMatch": "^ {4}Value: +!Ref +(?:ArtifactsBucket|\"ArtifactsBucket\"|\\x27ArtifactsBucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "A saída resolve dinamicamente o nome do bucket criado.",
      "failMsg": "Defina Value: !Ref ArtifactsBucket em Outputs.BucketName."
    }
  ]
}
```

Após a implantação da pilha, abra a guia **Outputs** no console do CloudFormation ou execute o comando de leitura da AWS CLI abaixo. Substitua `artifact-store-dev` e a região pelos dados da sua pilha.

```bash
aws cloudformation describe-stacks \
  --stack-name artifact-store-dev --region us-east-1 \
  --query 'Stacks[0].Outputs[?OutputKey==`BucketName`].OutputValue | [0]' \
  --output text
```

Um exemplo de resultado é `artifact-store-dev-artifactsbucket-ht4tvjc7w9`. Se a consulta de uma pilha existente não retornar o nome do bucket, inspecione a lista completa de `Outputs` e confirme se o modelo implantado usa a chave exata `BucketName`.

## Gerenciar parâmetros, outputs e caminhos repetíveis de artefatos

A equipe adiciona um modelo do SAM ao repositório:

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Transform: AWS::Serverless-2016-10-31
Parameters:
  Stage:
    Type: String
    AllowedValues: [dev, test, prod]
Globals:
  Function:
    Runtime: python3.13
    Architectures: [arm64]
    Timeout: 10
    Environment:
      Variables:
        TABLE_NAME: !Ref OrdersTable
        STAGE: !Ref Stage
Resources:
  OrdersTable:
    Type: AWS::Serverless::SimpleTable
  CreateOrderFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: src/create_order/
      Handler: app.handler
      AutoPublishAlias: live
      Policies:
        - DynamoDBCrudPolicy:
            TableName: !Ref OrdersTable
      Events:
        Create:
          Type: Api
          Properties:
            Path: /orders
            Method: post
Outputs:
  ApiUrl:
    Value: !Sub "https://${ServerlessRestApi}.execute-api.${AWS::Region}.amazonaws.com/Prod/orders"
```

As etapas de build e de implantação, executadas pelo pipeline e não por um notebook:

```bash
sam build --use-container          # dependencies built in a Lambda-like container
sam deploy --stack-name orders-dev \
  --parameter-overrides Stage=dev \
  --resolve-s3 --capabilities CAPABILITY_IAM --no-confirm-changeset
```

O `sam build` grava as funções geradas em `.aws-sam/build`. O `sam deploy` envia o zip de cada função para um bucket do S3 com um hash de conteúdo na chave, reescreve o `CodeUri` para essa localização no S3 e implanta a stack. A mesma saída do build é implantada em test e em prod com `Stage=test` e `Stage=prod`. O `AutoPublishAlias: live` publica uma nova versão do Lambda a cada mudança e aponta o alias `live` para ela, o que as próximas lições usam para a troca gradual de tráfego.

Para a função de relatórios, que precisa de uma biblioteca de dados grande, a equipe usa uma imagem de contêiner:

```bash
aws ecr create-repository --repository-name orders-report \
  --image-tag-mutability IMMUTABLE --image-scanning-configuration scanOnPush=true
docker build -t orders-report:1.4.2 .
docker tag orders-report:1.4.2 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
```

No modelo do SAM, essa função usa `PackageType: Image` com um `ImageUri` apontando para a tag imutável.

:::predict Qual é o objetivo do `sam package` (ou envio de artefatos para o S3) antes de implantar uma stack CloudFormation?
Ele envia o código local para o S3 e reescreve o template com as URIs do S3 para implantação repetível.
:::

:::warning Evitar fixar IDs de conta ou caminhos locais dentro de templates
- **Gerar o artefato de novo para cada ambiente.** Você testa um build e publica outro. Gere uma vez e promova o mesmo artefato.
- **Dependências nativas compiladas na plataforma errada.** Use `sam build --use-container` ou faça o build na mesma arquitetura da função (`arm64` ou `x86_64`).
- **Valores de ambiente fixos no código.** Use parâmetros, variáveis de ambiente definidas no modelo ou o Parameter Store.
- **Implantar imagens `latest`.** Você perde o controle do que está rodando, e o rollback vira adivinhação. Use tags imutáveis ou digests.
- **Esquecer `CAPABILITY_IAM` ou `CAPABILITY_NAMED_IAM`.** Um modelo que cria perfis do IAM falha na implantação sem essa confirmação.
- **Layers em funções de imagem de contêiner.** Não são suportadas. Coloque os arquivos na imagem.
:::

:::exam-lens Sequenciar corretamente sam build, package e deploy
- Escolha entre pacote zip, layer e imagem de contêiner para uma função Lambda.
- Leia e escreva modelos do SAM e do CloudFormation: parâmetros, saídas, `Ref`, `Fn::GetAtt`, `Fn::Sub`, exports.
- Saiba o que fazem `sam build`, `sam package` e `sam deploy` e onde os artefatos são armazenados.
- Mantenha a configuração específica de cada ambiente fora do artefato.
- Use as configurações do ECR (tags imutáveis, verificação, ciclo de vida) para gerenciar artefatos de contêiner.

Pontos principais:

- Um artefato é gerado uma vez, versionado, imutável e promovido pelos ambientes.
- O Lambda aceita pacotes zip (com layers opcionais) ou imagens de contêiner do ECR.
- Modelos do CloudFormation declaram recursos; parâmetros, condições e saídas os tornam reutilizáveis.
- O SAM simplifica modelos serverless, e a SAM CLI faz o build, empacota e implanta.
- As configurações do ambiente vêm de parâmetros, variáveis, Parameter Store, aliases e estágios, não do código.
- Tags imutáveis e verificação no ECR tornam os artefatos de contêiner rastreáveis e mais seguros.
:::
