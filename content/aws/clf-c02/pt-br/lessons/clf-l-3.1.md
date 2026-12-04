---
id: clf-l-3.1
exam: clf-c02
lang: pt-br
title: "Formas de implantar e operar na AWS: console, CLI, SDKs, CloudFormation e conectividade"
summary: "Como pessoas e programas acessam a AWS, por que a infraestrutura como código vence os cliques avulsos, os modelos de implantação em nuvem, híbrido e local, e as opções para conectar um site à AWS."
---

## Cenário

Uma empresa de logística construiu seu primeiro ambiente na AWS clicando pelo console. Seis meses depois, ninguém sabe dizer por que existe uma terceira sub-rede, e reconstruir o ambiente de teste depois de um erro levou duas semanas. Os armazéns também precisam de uma conexão privada e estável com a AWS para o sistema de estoque, que hoje roda pela internet pública e cai nos horários de pico. O líder da equipe recebe dois chamados na mesma sprint: "Tornar os ambientes repetíveis" e "Decidir como os armazéns se conectam à AWS".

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

## Como funciona na prática

O líder da equipe responde ao primeiro chamado com um modelo do CloudFormation para a rede. Uma versão resumida:

```text
AWSTemplateFormatVersion: "2010-09-09"
Description: Rede de teste para o aplicativo de estoque
Parameters:
  EnvName:
    Type: String
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
      Tags:
        - Key: env
          Value: !Ref EnvName
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Cada sub-rede agora existe por um motivo que está escrito. Implantá-la é um único comando:

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

O mesmo comando com outro nome de pilha e outro parâmetro constrói um segundo ambiente idêntico. A reconstrução de duas semanas vira alguns minutos.

### Escolhendo a conexão dos armazéns

```text
Requisito                           VPN     Direct Connect
Funcionando em duas semanas         sim     não (prazo do circuito)
Latência estável nos horários de pico não   sim
Tráfego fora da internet pública    não     sim
Custo                               menor   maior
```

A decisão: começar agora com a Site-to-Site VPN para que os armazéns melhorem de imediato, encomendar o Direct Connect para o armazém principal e manter a VPN como backup quando o circuito estiver ativo.

### Mantendo as operações repetíveis

A equipe também tira as tarefas rotineiras do console. A aplicação de patches roda pelo AWS Systems Manager em um agendamento, e o registro de mudanças é o histórico dos modelos no git.

## Armadilhas comuns

- **Montar a produção à mão no console.** Funciona uma vez, mas ninguém consegue reconstruí-la do mesmo jeito. Use o CloudFormation para tudo o que você vai precisar de novo.
- **Misturar modelos de implantação com modelos de serviço.** Nuvem, híbrido e local são modelos de implantação. IaaS, PaaS e SaaS são modelos de serviço.
- **Achar que o Direct Connect é criptografado por padrão.** Ele é privado e dedicado; as equipes acrescentam criptografia, por exemplo uma VPN sobre ele, quando precisam.
- **Escolher o Direct Connect quando o prazo é na semana que vem.** Ele precisa de um circuito físico; a VPN é mais rápida de implantar.
- **Esquecer que o console, a CLI e os SDKs usam as mesmas APIs.** As permissões se aplicam do mesmo jeito, qualquer que seja a ferramenta.

## Foco do exame

- Escolha o console, a CLI, o SDK ou a infraestrutura como código para uma tarefa descrita.
- Diferencie operações pontuais de processos repetíveis e prefira a automação para estes últimos.
- Identifique os modelos de implantação em nuvem, híbrido e local.
- Compare Site-to-Site VPN, Direct Connect e Client VPN pela velocidade de implantação, consistência e caso de uso.
- Reconheça os modelos e as pilhas do CloudFormation como o serviço da AWS para infraestrutura como código.

## Resumo

- O console, a CLI, o CloudShell e os SDKs chamam as mesmas APIs da AWS.
- Trabalho repetível pertence a scripts ou à infraestrutura como código, não a cliques manuais.
- O CloudFormation cria pilhas a partir de modelos; apagar a pilha remove os recursos.
- Nuvem, híbrido e local são os três modelos de implantação; o híbrido é comum em empresas estabelecidas.
- A Site-to-Site VPN é rápida e passa pela internet; o Direct Connect é um link privado dedicado.
