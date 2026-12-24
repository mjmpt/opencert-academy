---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: pt-br
title: "Formas de implantar e operar na AWS: console, CLI, SDKs, CloudFormation e conectividade"
summary: "Como pessoas e programas acessam APIs da AWS, por que IaC supera cliques avulsos, modelos de implantação e opções de conexão de sites."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Prioridades da sprint: ambientes repetíveis e conectividade do armazém
Uma empresa de logística construiu seu primeiro ambiente na AWS clicando pelo console. Seis meses depois, ninguém sabe dizer por que existe uma terceira sub-rede, e reconstruir o ambiente de teste depois de um erro levou duas semanas. Os armazéns também precisam de uma conexão privada e estável com a AWS para o sistema de estoque, que hoje roda pela internet pública e cai nos horários de pico. O líder da equipe recebe dois chamados na mesma sprint: "Tornar os ambientes repetíveis" e "Decidir como os armazéns se conectam à AWS".
:::

## O que você precisa saber

### Formas de acessar a AWS

Todas as formas de trabalhar com a AWS terminam no mesmo lugar: chamadas às APIs da AWS. As ferramentas diferem em quem as usa e em quão repetível é o resultado.

| Método | O que é | Melhor para |
|---|---|---|
| **AWS Management Console** | Interface web no navegador | Aprendizado, tarefas pontuais, painéis, verificações visuais |
| **Aplicativo móvel do AWS Console** | Aplicativo para celular | Verificar alarmes e recursos em movimento |
| **AWS CLI** | Ferramenta de linha de comando para Windows, macOS e Linux | Scripts e comandos repetíveis a partir de um terminal |
| **AWS CloudShell** | Shell no navegador com a CLI já autenticada | Comandos rápidos sem instalar nada |
| **SDKs da AWS** | Bibliotecas para Python, Java, JavaScript, .NET, Go e outras | Aplicações que chamam a AWS a partir do código |
| **Infraestrutura como código** | Modelos ou código que descrevem os recursos | Ambientes repetíveis sob controle de versão |

### Operações pontuais ou processos repetíveis

A prova pede que você diferencie esses casos. Uma tarefa pontual, como olhar a fatura ou verificar um alarme, cabe no console. Qualquer coisa que você vai fazer de novo, como montar um ambiente ou aplicar um patch em 50 servidores, deve ser escrita como script ou descrita como código. Processos repetíveis reduzem erros humanos, tornam as mudanças revisáveis e permitem reconstruir rapidamente.

### Infraestrutura como código com o AWS CloudFormation

O **AWS CloudFormation** permite criar um **modelo** (template), em YAML ou JSON, que descreve os recursos da AWS que você quer. O CloudFormation os cria como uma **pilha** (stack), na ordem certa, e resolve as dependências. Atualizar o modelo e a pilha altera os recursos; apagar a pilha os remove. O mesmo modelo constrói teste e produção de forma idêntica, e as mudanças passam por revisão de código. Os **change sets** mostram o que uma atualização vai alterar antes de você aplicá-la. O **AWS Cloud Development Kit (AWS CDK)** permite que desenvolvedores escrevam a mesma infraestrutura em uma linguagem de programação, e ele gera modelos do CloudFormation.

### Modelos de implantação

O whitepaper de visão geral da AWS descreve três modelos de implantação em nuvem:

| Modelo | O que significa | Exemplo |
|---|---|---|
| **Nuvem** | Todas as partes da aplicação rodam na nuvem | Um aplicativo novo de startup construído só com serviços da AWS |
| **Híbrido** | Recursos da nuvem conectados a sistemas locais já existentes | Armazéns no local, aplicação de estoque na AWS |
| **Local (nuvem privada)** | Recursos no seu próprio datacenter, usando virtualização e ferramentas de gestão | Uma nuvem privada para um regulador que proíbe a nuvem pública |

Híbrido é o modelo mais comum em empresas estabelecidas, porque poucas migram tudo de uma vez. Não misture esses modelos com os modelos de serviço IaaS, PaaS e SaaS, que descrevem quanto o provedor gerencia.

### Opções de conectividade

| Opção | O que é | Quando escolher |
|---|---|---|
| **AWS Site-to-Site VPN** | Túneis IPsec criptografados pela internet entre a sua rede e a AWS | Rápida de configurar, custo menor, o desempenho depende da internet |
| **AWS Direct Connect** | Conexão de rede privada dedicada entre o seu site ou um data center de colocation e a AWS | Largura de banda e latência consistentes, grandes volumes de dados, tráfego fora da internet pública |
| **AWS Client VPN** | VPN gerenciada para usuários individuais em notebooks | Equipe trabalhando remotamente que precisa de recursos privados |

Muitas empresas combinam as opções: o Direct Connect como caminho principal e a Site-to-Site VPN como backup. O Direct Connect leva mais tempo para ser configurado, porque é preciso provisionar uma conexão física.



## Exercício: ler identidade e inventário com escopo limitado no AWS CloudShell

O AWS CloudShell é um shell gerenciado no navegador, iniciado a partir do AWS Management Console autenticado. A sessão fornece credenciais ao AWS CLI; o operador não precisa copiar chaves de longa duração para o terminal. CloudShell é sensível à Região: o seletor e a variável `AWS_REGION` definem contexto, enquanto `--region` na chamada substitui o padrão para aquele comando. O contexto selecionado não prova que a função ativa pode acessar a conta ou recurso esperado.

A solicitação começa com `sts get-caller-identity`. A fixture deve mostrar a conta `111122223333` e uma função `TrainingReadOnly`. Se qualquer valor divergir, pare. Não tente outro perfil, Região ou função para forçar a correspondência. Só depois consulte instâncias com a tag `Environment=training` em `eu-west-1`. O resultado local contém uma instância parada em `eu-west-1a`; o comando retorna apenas ID, estado e AZ. Estado parado não significa custo zero: volumes EBS e outros recursos retidos ainda podem gerar cobranças.

Uma resposta vazia para a tag `production` ou outra Região é uma verificação negativa intencional. Relate que não houve correspondência; não remova o filtro para ampliar a leitura. A simulação local não abre conexão com a AWS nem demonstra permissões reais. Em uma conta de treinamento, use a função somente leitura aprovada. O armazenamento persistente do CloudShell é específico da Região; arquivos temporários não devem ser tratados como evidência durável e credenciais nunca devem ser gravadas no material da aula.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "Inspecionar uma conta de treinamento em modo somente leitura no AWS CloudShell",
  "prompt": "Primeiro confirme a conta e a função de treinamento. Só então inspecione instâncias com a tag training em eu-west-1. Pare se a identidade não corresponder.",
  "trademark": "Fixture local ilustrativa da AWS CLI baseada na documentação da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "Verificação somente leitura no AWS CloudShell",
  "envBadge": "Fixture local da AWS CLI",
  "welcome": "Sandbox de treinamento: conta esperada 111122223333 e função TrainingReadOnly. A fixture é executada localmente e não envia solicitações à AWS.",
  "helpText": "A tarefa 1 verifica identidade. A tarefa 2 consulta o inventário e exibe a saída da fixture somente depois que o comando exato e limitado for aceito. O comando com tag production é uma verificação negativa opcional, não uma tarefa obrigatória.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Tarefa 1: execute a consulta exata de identidade. Confirme que a conta é 111122223333 e que o ARN contém assumed-role/TrainingReadOnly/. Pare se qualquer verificação falhar.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "A identidade corresponde à conta de treinamento e à função somente leitura. A tarefa de inventário agora está disponível.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "Execute e confira a verificação de identidade STS antes de solicitar qualquer inventário EC2."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "Mantenha a consulta exata de Account e Arn e a saída JSON para verificar os dois campos de identidade."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Tarefa 2: após confirmar a identidade, liste apenas as instâncias com tag training em eu-west-1 e retorne os três campos solicitados.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "A leitura limitada exata retornou uma instância de treinamento parada em eu-west-1a. Operações describe leem estado; não iniciam nem alteram instâncias.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "Este chamado está limitado a eu-west-1. A resposta vazia de eu-west-2 é uma verificação negativa intencional, não a conclusão da tarefa."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "Esta verificação negativa opcional da tag production retorna uma lista vazia. Ela não é necessária para o inventário de treinamento."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "Mantenha a Região exata, o filtro Environment=training, a consulta dos três campos e a saída JSON indicados na tarefa."
        }
      ]
    }
  ]
}
```

## Laboratório interativo: completar um modelo YAML declarativo do CloudFormation

Este exercício adapta o [exemplo oficial de sub-rede IPv4 do CloudFormation](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples). O modelo define a VPC e sua sub-rede no mesmo arquivo. Vincule `AppSubnetA` ao ID lógico `Vpc` e use `10.20.1.0/24` dentro do intervalo `10.20.0.0/16`. A validação acontece localmente e não envia solicitações de implantação à AWS.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "Completar e validar uma VPC e uma sub-rede no CloudFormation",
  "prompt": "Complete network.yaml para que Resources contenha um recurso Vpc e um recurso AppSubnetA. A sub-rede deve usar Type AWS::EC2::Subnet, um bloco Properties, VpcId: !Ref Vpc, CidrBlock 10.20.1.0/24 e AvailabilityZone eu-west-1a. Não use comentários no lugar de propriedades YAML.",
  "trademark": "Exercício simulado de infraestrutura como código no AWS CloudFormation. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Dentro de Resources > AppSubnetA, use Type: AWS::EC2::Subnet e indente Properties com VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24, AvailabilityZone: eu-west-1a.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua cada marcador no mapeamento YAML real."
    }
  ],
  "tests": [
    {
      "name": "Declara AppSubnetA como sub-rede EC2 em Resources",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA é um mapeamento de recurso real com o tipo exigido.",
      "failMsg": "Coloque AppSubnetA sob Resources e defina Type como AWS::EC2::Subnet."
    },
    {
      "name": "Declara Vpc como VPC EC2 com o CIDR exigido",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "O recurso Vpc declarado tem o tipo e o intervalo pai esperados.",
      "failMsg": "Em Resources, declare Vpc como AWS::EC2::VPC com CidrBlock 10.20.0.0/16 antes de referenciá-lo."
    },
    {
      "name": "Coloca as propriedades exigidas em AppSubnetA.Properties",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "Os três valores estão aninhados no mapeamento Properties da sub-rede.",
      "failMsg": "Mantenha os três valores indentados em AppSubnetA > Properties, na estrutura solicitada."
    },
    {
      "name": "Referencia a VPC declarada em vez de copiar um ID físico",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref conecta a sub-rede ao ID lógico da VPC e declara a dependência.",
      "failMsg": "Use VpcId: !Ref Vpc no mapeamento Properties real."
    },
    {
      "name": "Usa o CIDR de sub-rede solicitado dentro do intervalo da VPC",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 está dentro do intervalo 10.20.0.0/16 da VPC.",
      "failMsg": "Defina CidrBlock real como 10.20.1.0/24."
    },
    {
      "name": "Associa a sub-rede de exemplo a eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "O exemplo de treinamento está explicitamente colocado em eu-west-1a.",
      "failMsg": "Defina AvailabilityZone real como eu-west-1a."
    }
  ]
}
```

## Validar o modelo localmente e manter uma referência conhecida como válida

Um linter local pode encontrar erros de esquema antes do envio. A referência abaixo mantém o exemplo de CloudFormation exatamente como validado: VPC `10.20.0.0/16`, sub-rede `10.20.1.0/24` e AZ `eu-west-1a`. O aviso W3010 esperado decorre de fixar a AZ para ensinar a propriedade; um desenho de produção pode preferir independência de AZ. YAML válido ainda pode ser um template inválido: mantenha `VpcId` em `AppSubnetA.Properties`, use o ID lógico exato e evite sobreposição de CIDR. O modelo não cria rota pública nem prova acesso à internet.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a

```

Depois da validação local, use um change set para revisar impacto antes de executar. `cfn-lint` não verifica permissões da conta, quotas, disponibilidade do serviço nem segurança de substituição. Confirme conta, Região e nome da stack; examine adições, substituições e exclusões. Uma substituição de sub-rede em uso exige plano de migração. Se a implantação falhar, leia os stack events e reconcilie alterações emergenciais com o modelo como fonte de verdade.

## Validar o modelo e revisar um change set antes de aplicar

Em uma conta de teste autorizada, `--no-execute-changeset` cria um change set e para antes de aplicar recursos. O [comando `cloudformation deploy` do AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html) é preservado abaixo como exemplo exato. Examine o change set na aba Change sets da stack antes de executar qualquer mudança.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```


## Como funciona na prática

O líder da equipe responde ao primeiro chamado com o modelo `network.yaml` validado acima. O ID lógico `AppSubnetA` referencia `Vpc` com `!Ref`, e seu CIDR está contido no bloco da VPC. Essa dependência torna a intenção legível e permite que a equipe revise a rede antes de criar a pilha.

Em uma conta autorizada de teste, a equipe prepara um change set sem executá-lo e inspeciona a lista de recursos antes da janela aprovada. O mesmo modelo pode construir outro ambiente com parâmetros revisados e um nome de pilha distinto. O ganho não é apenas velocidade: o histórico do modelo mostra o que mudou, e uma revisão pode detectar uma sub-rede ou rota inesperada antes da aplicação.

### Escolhendo a conexão dos armazéns


A decisão: começar agora com a Site-to-Site VPN para que os armazéns melhorem de imediato, encomendar o Direct Connect para o armazém principal e manter a VPN como backup quando o circuito estiver ativo.

### Mantendo as operações repetíveis

A equipe também tira as tarefas rotineiras do console. A aplicação de patches roda pelo AWS Systems Manager em um agendamento, e o registro de mudanças é o histórico dos modelos no git.

:::predict Preveja antes de conferir: um armazém precisa de conectividade privada com a AWS nesta semana e também de banda privada previsível daqui a seis meses. Qual caminho deve entrar em operação primeiro e qual deve ser encomendado para o requisito futuro?
Ative **AWS Site-to-Site VPN** nesta semana, usando o caminho IPsec pela internet já disponível. Encomende **AWS Direct Connect** para o requisito futuro de banda privada previsível, mantendo a VPN como caminho alternativo quando o circuito estiver pronto.
:::

:::warning Armadilhas comuns

- **Montar a produção à mão no console.** Funciona uma vez, mas ninguém consegue reconstruí-la do mesmo jeito. Use o CloudFormation para tudo o que você vai precisar de novo.
- **Misturar modelos de implantação com modelos de serviço.** Nuvem, híbrido e local são modelos de implantação. IaaS, PaaS e SaaS são modelos de serviço.
- **Achar que o Direct Connect é criptografado por padrão.** Ele é privado e dedicado; as equipes acrescentam criptografia, por exemplo uma VPN sobre ele, quando precisam.
- **Escolher o Direct Connect quando o prazo é na semana que vem.** Ele precisa de um circuito físico; a VPN é mais rápida de implantar.
- **Esquecer que o console, a CLI e os SDKs usam as mesmas APIs.** As permissões se aplicam do mesmo jeito, qualquer que seja a ferramenta.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Escolha o console, a CLI, o SDK ou a infraestrutura como código para uma tarefa descrita.
- Diferencie operações pontuais de processos repetíveis e prefira a automação para estes últimos.
- Identifique os modelos de implantação em nuvem, híbrido e local.
- Compare Site-to-Site VPN, Direct Connect e Client VPN pela velocidade de implantação, consistência e caso de uso.
- Reconheça os modelos e as pilhas do CloudFormation como o serviço da AWS para infraestrutura como código.
:::

## Resumo

- O console, a CLI, o CloudShell e os SDKs chamam as mesmas APIs da AWS.
- Trabalho repetível pertence a scripts ou à infraestrutura como código, não a cliques manuais.
- O CloudFormation cria pilhas a partir de modelos; apagar a pilha remove os recursos.
- Nuvem, híbrido e local são os três modelos de implantação; o híbrido é comum em empresas estabelecidas.
- A Site-to-Site VPN é rápida e passa pela internet; o Direct Connect é um link privado dedicado.
