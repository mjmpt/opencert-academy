---
id: clf-l-3.3
exam: clf-c02
lang: pt-br
title: "Computação na AWS: EC2, contêineres, Lambda, Auto Scaling e balanceadores de carga"
summary: "Famílias de instâncias do EC2, quando usar contêineres ou serverless, como o Auto Scaling e o Elastic Load Balancing trabalham juntos, e as opções de plataforma mais simples."
---

## Cenário

Uma empresa de mídia roda três cargas de trabalho em servidores antigos. Um front end web tem um tráfego que triplica todo dia na hora do almoço e cai quase a zero à noite. Um job noturno de transcodificação de vídeo precisa de CPUs potentes por cerca de duas horas. Um pequeno trecho de código redimensiona cada imagem que os editores enviam, algumas centenas de vezes por dia. Os servidores estão para ser substituídos, e o arquiteto tem um chamado: "Escolha a opção de computação certa da AWS para cada carga de trabalho, e faça o front end web sobreviver à falha de um servidor sem que ninguém seja acionado."

## O que você precisa saber

### Amazon EC2

O **Amazon Elastic Compute Cloud (Amazon EC2)** oferece servidores virtuais chamados **instâncias**. Você escolhe uma **Amazon Machine Image (AMI)** com o sistema operacional, um **tipo de instância** com CPU e memória, armazenamento, rede e um security group. Você gerencia o sistema operacional e tudo o que roda nele. O EC2 serve para cargas de trabalho que exigem controle total, um SO específico ou software que espera um servidor.

### Famílias de instâncias

Os tipos de instância são agrupados em famílias pelo que fazem bem.

| Família | Ponto forte | Cargas de trabalho típicas |
|---|---|---|
| **Uso geral** | Equilíbrio entre CPU, memória e rede | Servidores web, bancos pequenos, desenvolvimento |
| **Otimizadas para computação** | Alto desempenho de CPU | Processamento em lote, codificação de vídeo, servidores de jogos, modelagem científica |
| **Otimizadas para memória** | Muita memória para conjuntos de dados mantidos em RAM | Bancos em memória, análise de big data em tempo real |
| **Otimizadas para armazenamento** | Entrada e saída de disco local, rápida e de alto volume | Data warehouses, processamento de logs, grandes bancos transacionais |
| **Computação acelerada** | GPUs ou outros aceleradores de hardware | Aprendizado de máquina, renderização gráfica, processamento de vídeo |

O job de transcodificação se encaixa em uma instância otimizada para computação. O front end web se encaixa em uso geral.

### Contêineres

Um contêiner empacota uma aplicação com suas bibliotecas para que ela rode da mesma forma em qualquer lugar. A AWS oferece:

- **Amazon Elastic Container Service (Amazon ECS)**: o serviço próprio da AWS de orquestração de contêineres.
- **Amazon Elastic Kubernetes Service (Amazon EKS)**: Kubernetes gerenciado, para equipes que já usam Kubernetes ou querem o seu ecossistema.
- **AWS Fargate**: um motor de computação serverless para contêineres no ECS e no EKS. Você define CPU e memória para cada tarefa e não gerencia as instâncias EC2 por baixo.
- **Amazon Elastic Container Registry (Amazon ECR)**: armazena imagens de contêiner.

Com ECS ou EKS, você pode rodar contêineres em instâncias EC2 que gerencia, ou no Fargate, onde a AWS gerencia os servidores.

### Computação serverless: AWS Lambda

O **AWS Lambda** roda o seu código sem provisionar nem gerenciar servidores. Uma função começa quando um evento chega, como o upload de um arquivo no S3, uma chamada de API ou um agendamento. O Lambda escala executando mais cópias em paralelo, e você paga pelo número de requisições e pelo tempo de computação usado. As Lambda Event Functions sob demanda aceitam até 30 minutos por invocação. No Lambda Managed Instances, invocações assíncronas e mapeamentos de origem de eventos elegíveis aceitam até 90 minutos. Os mapeamentos do Amazon MQ e do Amazon DocumentDB ficam fora dessa extensão. Invocações síncronas têm limite de 30 minutos. O código de redimensionamento de imagens é um caso clássico de Lambda: roda algumas centenas de vezes por dia e tem cobrança por solicitações e tempo de execução nesse modelo sob demanda.

### Comparando opções de computação

| Opção | Você gerencia | Escalonamento | Melhor para |
|---|---|---|---|
| **EC2** | SO, patches, runtime, aplicação | Auto Scaling groups | Controle total, servidores de longa duração |
| **ECS ou EKS sobre EC2** | Instâncias e contêineres | Escalonamento de cluster e de serviço | Contêineres com controle sobre os hosts |
| **Fargate** | Apenas os contêineres | Por tarefa | Contêineres sem servidores para gerenciar |
| **Lambda** | Apenas o código | Automático, por requisição | Tarefas curtas e orientadas a eventos |

### Amazon EC2 Auto Scaling

Um **Auto Scaling group** mantém um número definido de instâncias saudáveis em execução. Você define um mínimo, um máximo e uma capacidade desejada. Se uma instância falhar em uma verificação de integridade, o grupo a substitui. As **políticas de escalonamento** adicionam ou removem instâncias, por exemplo para manter a CPU média perto de 50 por cento. Um **modelo de execução** (launch template) informa ao grupo qual AMI, tipo de instância e security group usar.

### Elastic Load Balancing

O **Elastic Load Balancing (ELB)** distribui o tráfego de entrada entre destinos saudáveis em várias Zonas de Disponibilidade.

| Balanceador de carga | Camada | Uso |
|---|---|---|
| **Application Load Balancer** | HTTP e HTTPS (camada 7) | Aplicações web; roteamento por caminho ou nome de host |
| **Network Load Balancer** | TCP e UDP (camada 4) | Desempenho muito alto, IPs estáticos, protocolos que não são HTTP |
| **Gateway Load Balancer** | Tráfego de rede para appliances | Firewalls e ferramentas de inspeção de terceiros |

O Auto Scaling e o ELB funcionam em dupla: o grupo adiciona e substitui instâncias, e o balanceador de carga envia tráfego só para as saudáveis.

### Opções de plataforma mais simples

- **AWS Elastic Beanstalk**: você envia o código da aplicação, e ele provisiona e gerencia para você as instâncias, o balanceador de carga e o Auto Scaling. Você ainda pode ver e alterar os recursos por trás.
- **Amazon Lightsail**: servidores virtuais simples com um pacote mensal fixo, para sites pequenos e aplicações simples.
- **AWS Batch**: executa jobs de computação em lote em qualquer escala e gerencia a computação para você.

## Como funciona na prática

O arquiteto escreve o plano de computação.

```text
Carga de trabalho    Escolha                               Motivo
Front end web        EC2 de uso geral em um Auto Scaling   Pico do almoço, precisa sobreviver
                     group, mín. 2, máx. 10, atrás de um   à falha de uma instância ou AZ
                     Application Load Balancer
Transcodificação     EC2 otimizado para computação,        Duas horas de CPU pesada por noite
de vídeo             iniciado por agendamento, encerrado
                     após o job
Redimensionar        AWS Lambda acionado por upload no S3  Curto, orientado a eventos,
imagem                                                     ocioso a maior parte do dia
```

### Construindo a camada web

1. Crie um modelo de execução com a AMI web, um tipo de instância de uso geral e o security group web.
2. Crie um Auto Scaling group em duas Zonas de Disponibilidade com mínimo 2, desejado 2 e máximo 10.
3. Adicione uma política de acompanhamento de destino: manter a CPU média em 50 por cento.
4. Crie um Application Load Balancer em sub-redes públicas e associe o target group do grupo.

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

No horário do almoço, a CPU sobe, a política adiciona instâncias, e o balanceador de carga começa a enviar tráfego para cada nova instância assim que ela passa nas verificações de integridade. À noite, o grupo volta a dois. Se uma instância falhar, o grupo a substitui e ninguém é acionado.

### A função de imagens

A função Lambda é conectada ao bucket de upload por uma notificação de evento do S3. Cada upload executa a função uma vez. Não há servidor para aplicar patches, e o custo mensal são algumas centenas de invocações curtas.

## Armadilhas comuns

- **Rodar código curto e orientado a eventos em uma instância EC2 sempre ligada.** A AWS gerencia os servidores do Lambda. Ativar Provisioned Concurrency gera cobrança separada.
- **Colocar duas horas de transcodificação de vídeo em uma única invocação.** Use EC2, Fargate, AWS Batch ou divida o trabalho.
- **Confundir Auto Scaling com balanceamento de carga.** O Auto Scaling altera o número de instâncias. O ELB distribui o tráfego entre elas.
- **Achar que o Fargate é um orquestrador de contêineres separado.** O Fargate é o motor de computação serverless do ECS e do EKS.
- **Colocar todas as instâncias em uma única Zona de Disponibilidade.** Distribua o Auto Scaling group em pelo menos duas AZs para alta disponibilidade.

## Foco do exame

- Associe uma carga de trabalho a uma família de instâncias do EC2.
- Escolha entre EC2, contêineres no ECS ou EKS, Fargate e Lambda para uma necessidade descrita.
- Explique como os Auto Scaling groups dão elasticidade e substituem instâncias com falha.
- Descreva o que o Elastic Load Balancing faz e quando usar um Application ou um Network Load Balancer.
- Reconheça o Elastic Beanstalk e o Lightsail como formas mais simples de rodar aplicações.

## Resumo

- O EC2 oferece servidores virtuais agrupados em famílias: uso geral, computação, memória, armazenamento e aceleradas.
- O ECS e o EKS rodam contêineres; o Fargate os roda sem servidores para gerenciar.
- O Lambda executa código orientado a eventos. Confira o limite para o tipo de invocação em uso.
- O Auto Scaling ajusta e recupera o número de instâncias; o ELB distribui o tráfego entre destinos saudáveis.
- O Elastic Beanstalk e o Lightsail simplificam a execução de uma aplicação quando você não precisa de controle total.
