---
id: clf-l-2.1
exam: clf-c02
lang: pt-br
title: "O modelo de responsabilidade compartilhada da AWS: segurança da nuvem, segurança na nuvem"
summary: "O que a AWS protege, o que o cliente protege, como a linha se desloca entre Amazon EC2, Amazon RDS, AWS Lambda e Amazon S3, e quais controles são compartilhados."
---

## Cenário

Um auditor que revisa uma startup de fintech faz três perguntas na reunião de início. Quem aplica patches no sistema operacional dos seus servidores web no EC2? Quem aplica patches no mecanismo de banco de dados por trás da sua instância do Amazon RDS? Quem decide se o bucket do S3 com os extratos dos clientes é público? O líder de segurança da startup tem uma semana para enviar respostas por escrito, e o auditor deixou claro que "a AWS cuida da segurança" não é uma resposta. O líder precisa traçar a linha entre a AWS e a startup para cada serviço que a empresa usa.

## O que você precisa saber

### Dois lados de um mesmo modelo

A AWS divide a segurança e a conformidade em duas partes:

- **A AWS é responsável pela segurança da nuvem.** Isso inclui a infraestrutura que roda todos os serviços da AWS: as instalações, os hosts físicos, a rede, a camada de virtualização e o software que roda as partes gerenciadas de cada serviço.
- **O cliente é responsável pela segurança na nuvem.** Isso inclui o que você coloca na AWS e como o configura: seus dados, as configurações de identidade e acesso, os sistemas operacionais que você gerencia, as regras de rede, o código da aplicação e as escolhas de criptografia.

O modelo reduz o trabalho do cliente, porque a AWS assume as camadas físicas e de infraestrutura. Ele não elimina o trabalho do cliente. Um bucket mal configurado é um problema do cliente, mesmo rodando em hardware da AWS.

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

### Controles compartilhados

Alguns controles têm uma parte de cada lado. A AWS chama estes de controles compartilhados:

- **Gestão de patches**: a AWS aplica patches na infraestrutura; você aplica nos sistemas operacionais convidados e nas aplicações.
- **Gestão de configuração**: a AWS configura seus dispositivos de infraestrutura; você configura seus sistemas operacionais, bancos de dados e aplicações.
- **Conscientização e treinamento**: a AWS treina seus funcionários; você treina os seus.

Existem também os **controles herdados**, que o cliente recebe integralmente da AWS, como os controles físicos e ambientais. O cliente não testa as fechaduras das portas do datacenter; ele se apoia nos relatórios de conformidade da AWS para isso.

### Sempre do cliente

Qualquer que seja o serviço, três coisas ficam com o cliente: os **dados**, quem tem **acesso** a eles e a decisão de **criptografá-los** quando o serviço oferece a escolha. Esta é a forma mais curta de lembrar o modelo.

## Como funciona na prática

O líder de segurança escreve as respostas para o auditor como uma matriz de responsabilidades.

```text
Matriz de responsabilidades: plataforma de extratos

Controle                         Camada web EC2   Banco RDS     Extratos S3
Segurança física do datacenter   AWS              AWS           AWS
Hardware do host e hypervisor    AWS              AWS           AWS
Patches do sistema operacional   Startup          AWS           n/a
Patches do mecanismo de banco    n/a              AWS           n/a
Escolha da janela de manutenção  n/a              Startup       n/a
Regras de rede (security groups) Startup          Startup       n/a
Acesso público aos dados         Startup          Startup       Startup
Configuração de criptografia em repouso  Startup  Startup       Startup
Usuários, funções e MFA do IAM   Startup          Startup       Startup
Classificação dos dados          Startup          Startup       Startup
```

### Respondendo às três perguntas

1. **Patches do sistema operacional do EC2**: a startup. Ela usa uma linha de base de patches automatizada e uma janela de mudança semanal, e guarda o relatório como evidência.
2. **Patches do mecanismo do RDS**: a AWS os aplica dentro da janela de manutenção que a startup escolhe. A parte da startup é escolher a janela e manter a versão do mecanismo com suporte.
3. **Acesso ao bucket do S3**: a startup. O Block Public Access está ativado no nível da conta, e a política do bucket permite leituras apenas pela função de aplicação de extratos.

### Verificando a configuração do S3

O console do S3 mostra o Block Public Access no nível da conta e do bucket. Pela CLI, o líder captura a configuração da conta para a pasta de evidências:

```text
aws s3control get-public-access-block --account-id 111122223333
```

A saída mostra quatro configurações, todas definidas como true. Ativá-las é uma decisão do cliente, e isso é o modelo de responsabilidade compartilhada em um único comando.

### Usando evidências da AWS para os controles da AWS

Para o lado da AWS na matriz, o líder baixa os relatórios de conformidade relevantes do AWS Artifact e os anexa. O auditor aceita esses documentos para os controles físicos e de infraestrutura, que são herdados da AWS.

## Armadilhas comuns

- **Achar que a AWS aplica patches no sistema operacional convidado do EC2.** No EC2, o SO é seu. A AWS aplica patches apenas no host e no hypervisor.
- **Achar que um serviço gerenciado transfere a responsabilidade pelos dados para a AWS.** Dados, acesso e escolhas de criptografia continuam com o cliente em todos os serviços.
- **Tratar o acesso público ao S3 como uma configuração da AWS.** Políticas de bucket e Block Public Access são configurações do cliente.
- **Esquecer os controles compartilhados.** Patches, configuração e treinamento têm cada um uma parte da AWS e uma parte do cliente.
- **Presumir que a divisão é a mesma para todos os serviços.** Ela muda: o EC2 deixa mais coisas com você do que o RDS, e o RDS mais do que o Lambda.

## Foco do exame

- Atribua uma tarefa à AWS ou ao cliente, por exemplo a segurança física para a AWS e as regras de security group para o cliente.
- Explique como a responsabilidade muda entre EC2, RDS, Lambda e S3.
- Reconheça controles compartilhados, como gestão de patches e gestão de configuração.
- Saiba que os dados do cliente, o IAM e as escolhas de criptografia sempre permanecem com o cliente.
- Use corretamente as expressões segurança da nuvem e segurança na nuvem.

## Resumo

- A AWS protege a nuvem: instalações, hardware, rede, hypervisor e software dos serviços gerenciados.
- O cliente protege o que coloca na nuvem: dados, identidades, configuração, SO convidado e código.
- Quanto mais gerenciado o serviço, mais a AWS assume, mas nunca as decisões sobre dados e acesso do cliente.
- Gestão de patches, gestão de configuração e treinamento são controles compartilhados.
- Os relatórios de conformidade do AWS Artifact cobrem os controles que os clientes herdam da AWS.
