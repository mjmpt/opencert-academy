---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: pt-br
title: "O modelo de responsabilidade compartilhada da AWS: segurança da nuvem e segurança na nuvem"
summary: "O que a AWS protege, o que cabe ao cliente, como a fronteira muda entre EC2, RDS, Lambda e S3 e quais controles são compartilhados."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Início da auditoria de segurança da fintech
Um auditor que revisa uma startup de fintech faz três perguntas na reunião de início. Quem aplica patches no sistema operacional dos seus servidores web no EC2? Quem aplica patches no mecanismo de banco de dados por trás da sua instância do Amazon RDS? Quem decide se o bucket do S3 com os extratos dos clientes é público? O líder de segurança da startup tem uma semana para enviar respostas por escrito, e o auditor deixou claro que "a AWS cuida da segurança" não é uma resposta. O líder precisa traçar a linha entre a AWS e a startup para cada serviço que a empresa usa.
:::

## Segurança da nuvem (AWS) versus segurança na nuvem (cliente)

### Dois lados de um mesmo modelo

A AWS divide a segurança e a conformidade em duas partes:

- **A AWS é responsável pela segurança da nuvem.** Isso inclui a infraestrutura que roda todos os serviços da AWS: as instalações, os hosts físicos, a rede, a camada de virtualização e o software que roda as partes gerenciadas de cada serviço.
- **O cliente é responsável pela segurança na nuvem.** Isso inclui o que você coloca na AWS e como o configura: seus dados, as configurações de identidade e acesso, os sistemas operacionais que você gerencia, as regras de rede, o código da aplicação e as escolhas de criptografia.

O modelo reduz o trabalho do cliente, porque a AWS assume as camadas físicas e de infraestrutura. Ele não elimina o trabalho do cliente. Um bucket mal configurado é um problema do cliente, mesmo rodando em hardware da AWS.

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "Como a responsabilidade de segurança muda entre EC2, RDS, Lambda e S3",
  "caption": "Ao passar do Amazon EC2 para RDS, Lambda e S3, a AWS gerencia mais camadas, mas dados do cliente, acesso IAM e escolhas de criptografia continuam sempre sob responsabilidade do cliente.",
  "trademark": "Diagrama original da OpenCert Academy baseado na documentação da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "nodes": [
    {
      "id": "ec2",
      "role": "Infraestrutura (IaaS)",
      "label": "Amazon EC2"
    },
    {
      "id": "rds",
      "role": "Banco gerenciado",
      "label": "Amazon RDS"
    },
    {
      "id": "lam",
      "role": "Sem servidor",
      "label": "AWS Lambda"
    },
    {
      "id": "s3",
      "role": "Armazenamento abstraído",
      "label": "Amazon S3"
    }
  ],
  "edges": [
    {
      "from": "ec2",
      "to": "rds",
      "label": "AWS assume SO e mecanismo de banco"
    },
    {
      "from": "rds",
      "to": "lam",
      "label": "AWS assume runtime e escalabilidade"
    },
    {
      "from": "lam",
      "to": "s3",
      "label": "AWS assume a camada de armazenamento"
    }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: cliente aplica patches no SO convidado e configura Security Groups",
      "note": "A AWS protege o datacenter físico, o hardware do host e o hypervisor. O cliente aplica patches no SO Linux ou Windows convidado, configura Security Groups e IAM e criptografa dados.",
      "activeNodes": [
        "ec2"
      ],
      "states": {
        "ec2": "SO convidado = Cliente"
      },
      "badge": "Mais flexível, maior participação operacional do cliente"
    },
    {
      "label": "2. Amazon RDS: AWS aplica patches no SO do host e no mecanismo de banco dentro da janela escolhida",
      "note": "A AWS opera atualizações do mecanismo e backups automatizados quando habilitados. O cliente revisa a janela de manutenção e a retenção de backups, testa restaurações e responde por usuários do banco, Security Groups, criptografia e dados.",
      "activeNodes": [
        "ec2",
        "rds"
      ],
      "activeEdge": "ec2->rds",
      "states": {
        "rds": "Mecanismo do banco = AWS"
      },
      "badge": "O cliente continua responsável por regras de firewall do banco, criptografia e usuários"
    },
    {
      "label": "3. AWS Lambda: AWS mantém a plataforma e os runtimes gerenciados",
      "note": "A AWS opera os hosts subjacentes. Esta função usa runtime gerenciado no modo Auto. O responsável por uma função baseada em contêiner recompõe e implanta a imagem atualizada. Código, dependências, IAM e dados continuam sob responsabilidade do cliente.",
      "activeNodes": [
        "rds",
        "lam"
      ],
      "activeEdge": "rds->lam",
      "states": {
        "lam": "Código e IAM = Cliente"
      },
      "badge": "Sem servidores para aplicar patches, mas código e permissões IAM continuam sendo do cliente"
    },
    {
      "label": "4. Amazon S3: cliente responde por Bucket Policies, Block Public Access e dados",
      "note": "A AWS opera o armazenamento e criptografa objetos novos em repouso. O cliente revisa S3 Block Public Access e políticas de bucket, escolhe chaves AWS KMS quando necessário e classifica os dados.",
      "activeNodes": [
        "lam",
        "s3"
      ],
      "activeEdge": "lam->s3",
      "states": {
        "s3": "Dados e acesso = sempre Cliente"
      },
      "badge": "Dados, acesso IAM e escolhas de criptografia continuam sempre com o cliente"
    }
  ]
}
```

### O que a AWS cobre

- **Segurança física** dos datacenters: controle de acesso, vigilância, câmeras, controles ambientais.
- **Hardware e infraestrutura**: servidores, dispositivos de armazenamento, equipamentos de rede e sua manutenção e descarte.
- **Infraestrutura global**: Regiões, Zonas de Disponibilidade e locais de borda.
- **Camada de virtualização**: o hypervisor que separa as instâncias de um cliente das de outro.
- **Software dos serviços gerenciados**: por exemplo, a aplicação de patches do mecanismo de banco no Amazon RDS ou o runtime no AWS Lambda.

### O que o cliente cobre

- **Dados do cliente**: o que é armazenado, quem pode lê-lo e se está criptografado.
- **Gerenciamento de identidade e acesso**: usuários, funções, políticas, MFA.
- **Sistemas operacionais convidados** e softwares nas instâncias que você gerencia, incluindo os patches.
- **Configuração de rede e firewall**: security groups, network ACLs, rotas.
- **Escolhas de criptografia do lado do cliente e do servidor**, e proteção do tráfego de rede.

### A linha se move com o serviço

Quanto mais a AWS gerencia, mais da pilha ela assume. O lado do cliente nunca chega a zero.

| Serviço | A AWS cuida | O cliente cuida |
|---|---|---|
| **Amazon EC2** (infraestrutura como serviço) | Host físico, hypervisor, rede | Patches do SO convidado, software instalado, security groups, IAM, dados |
| **Amazon RDS** (banco de dados gerenciado) | Host, SO, aplicação de patches do mecanismo de banco, backups automáticos | Usuários e permissões do banco, acesso de rede, configurações de criptografia, dados |
| **AWS Lambda** (serverless) | Servidores, SO, aplicação de patches do runtime, escalonamento | Código da função, permissões da função, os dados que ela trata |
| **Amazon S3** (armazenamento de objetos) | Infraestrutura de armazenamento, durabilidade | Políticas de bucket, configurações de Block Public Access, escolha de criptografia, dados |

## Controles herdados, compartilhados e específicos do cliente

### Controles compartilhados

Alguns controles têm uma parte de cada lado. A AWS chama estes de controles compartilhados:

- **Gestão de patches**: a AWS aplica patches na infraestrutura; você aplica nos sistemas operacionais convidados e nas aplicações.
- **Gestão de configuração**: a AWS configura seus dispositivos de infraestrutura; você configura seus sistemas operacionais, bancos de dados e aplicações.
- **Conscientização e treinamento**: a AWS treina seus funcionários; você treina os seus.

Existem também os **controles herdados**, que o cliente recebe integralmente da AWS, como os controles físicos e ambientais. O cliente não testa as fechaduras das portas do datacenter; ele se apoia nos relatórios de conformidade da AWS para isso.

### Sempre do cliente

Qualquer que seja o serviço, três coisas ficam com o cliente: os **dados**, quem tem **acesso** a eles e a decisão de **criptografá-los** quando o serviço oferece a escolha. Esta é a forma mais curta de lembrar o modelo.

## Evidência de leitura do Block Public Access da conta

O líder de segurança escreve as respostas para o auditor como uma matriz de responsabilidades.


### Respondendo às três perguntas

1. **Patches do sistema operacional do EC2**: a startup. Ela usa uma linha de base de patches automatizada e uma janela de mudança semanal, e guarda o relatório como evidência.
2. **Patches do mecanismo do RDS**: a AWS os aplica dentro da janela de manutenção que a startup escolhe. A parte da startup é escolher a janela e manter a versão do mecanismo com suporte.
3. **Acesso ao bucket do S3**: a startup. O Block Public Access está ativado no nível da conta, e a política do bucket permite leituras apenas pela função de aplicação de extratos.

### Verificando a configuração do S3

O console do S3 mostra o Block Public Access no nível da conta e do bucket. Pela CLI, o líder captura a configuração da conta para a pasta de evidências:


A saída mostra quatro configurações, todas definidas como true. Ativá-las é uma decisão do cliente, e isso é o modelo de responsabilidade compartilhada em um único comando.

### Usando evidências da AWS para os controles da AWS

Para o lado da AWS na matriz, o líder baixa os relatórios de conformidade relevantes do AWS Artifact e os anexa. O auditor aceita esses documentos para os controles físicos e de infraestrutura, que são herdados da AWS.

A consulta abaixo lê a configuração de Block Public Access no nível da conta. Ela não altera a proteção. O resultado deve ser associado à conta, ao horário e ao responsável corretos.

```bash
aws s3control get-public-access-block --account-id 111122223333
```

:::predict Preveja antes de conferir: uma pessoa implanta uma instância Amazon EC2 com Ubuntu e uma instância Amazon RDS com PostgreSQL. Quem aplica patches de segurança Linux na EC2 e quem aplica patches do mecanismo PostgreSQL no RDS?
A segurança da nuvem se refere às proteções que a AWS opera; a segurança na nuvem cobre configuração, dados e serviços do cliente.
:::

:::warning Armadilhas comuns

- **Achar que a AWS aplica patches no sistema operacional convidado do EC2.** No EC2, o SO é seu. A AWS aplica patches apenas no host e no hypervisor.
- **Achar que um serviço gerenciado transfere a responsabilidade pelos dados para a AWS.** Dados, acesso e escolhas de criptografia continuam com o cliente em todos os serviços.
- **Tratar o acesso público ao S3 como uma configuração da AWS.** Políticas de bucket e Block Public Access são configurações do cliente.
- **Esquecer os controles compartilhados.** Patches, configuração e treinamento têm cada um uma parte da AWS e uma parte do cliente.
- **Presumir que a divisão é a mesma para todos os serviços.** Ela muda: o EC2 deixa mais coisas com você do que o RDS, e o RDS mais do que o Lambda.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Atribua uma tarefa à AWS ou ao cliente, por exemplo a segurança física para a AWS e as regras de security group para o cliente.
- Explique como a responsabilidade muda entre EC2, RDS, Lambda e S3.
- Reconheça controles compartilhados, como gestão de patches e gestão de configuração.
- Saiba que os dados do cliente, o IAM e as escolhas de criptografia sempre permanecem com o cliente.
- Use corretamente as expressões segurança da nuvem e segurança na nuvem.
:::

## Resumo

- A AWS protege a nuvem: instalações, hardware, rede, hypervisor e software dos serviços gerenciados.
- O cliente protege o que coloca na nuvem: dados, identidades, configuração, SO convidado e código.
- Quanto mais gerenciado o serviço, mais a AWS assume, mas nunca as decisões sobre dados e acesso do cliente.
- Gestão de patches, gestão de configuração e treinamento são controles compartilhados.
- Os relatórios de conformidade do AWS Artifact cobrem os controles que os clientes herdam da AWS.


## Aplicar a fronteira de responsabilidade aos quatro serviços

O nome do serviço ajuda a localizar a fronteira, mas não elimina tarefas do cliente. No Amazon EC2, a AWS responde por instalações, hardware do host, rede e virtualização; o cliente cuida dos patches do Linux ou Windows convidado, pacotes da aplicação, Security Groups, acesso IAM e dados. Registre inventário de patches, entrada de rede aprovada, função atribuída à carga e estado de criptografia.

No Amazon RDS, a AWS cuida da infraestrutura subjacente, do SO do host e da manutenção gerenciada do mecanismo. O cliente continua cuidando de usuários e permissões do banco, dados, regras de rede, escolha de criptografia e janela de manutenção. No AWS Lambda, a AWS opera servidores e plataforma de execução; o cliente mantém código, gatilhos, dependências, permissões da função e dados. “Sem servidor” não transfere o código nem a função de execução à AWS.

No Amazon S3, a infraestrutura e os mecanismos de durabilidade são operados pela AWS; classificação de dados, política de bucket, Block Public Access e configuração de criptografia são decisões do cliente. A consulta de Block Public Access no nível da conta não representa todas as políticas de bucket, access points ou identidades. Uma resposta bem-sucedida confirma apenas que a configuração da conta foi lida naquele momento. Compare também controles no recurso e mantenha evidência com o proprietário correto.

Na revisão trimestral, registre por recurso quem aplica patches, quem aprova regras de entrada e quem revisa dados. Para EC2, use o inventário de patches do SO convidado. Para RDS, registre versão do mecanismo, janela de manutenção, revisão de usuários e criptografia. Para Lambda, identifique o responsável pelo código e pela função de execução. Para S3, nomeie o proprietário dos dados e o revisor de acesso público. A evidência da AWS Artifact pode apoiar controles físicos e de infraestrutura herdados, mas não substitui inventário de patches, IAM, configuração de criptografia ou classificação que pertencem ao cliente.
