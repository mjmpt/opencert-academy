---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: pt-br
title: "Computação na AWS: EC2, contêineres, Lambda, Auto Scaling e balanceadores"
summary: "Famílias EC2, uso de contêineres e serverless, integração de Auto Scaling com Elastic Load Balancing e opções de plataforma simplificadas."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Modernização da computação de uma plataforma de mídia
Uma empresa de mídia roda três cargas de trabalho em servidores antigos. Um front end web tem um tráfego que triplica todo dia na hora do almoço e cai quase a zero à noite. Um job noturno de transcodificação de vídeo precisa de CPUs potentes por cerca de duas horas. Um pequeno trecho de código redimensiona cada imagem que os editores enviam, algumas centenas de vezes por dia. Os servidores estão para ser substituídos, e o arquiteto tem um chamado: "Escolha a opção de computação certa da AWS para cada carga de trabalho, e faça o front end web sobreviver à falha de um servidor sem que ninguém seja acionado."
:::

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

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Combinar Application Load Balancer com EC2 Auto Scaling e AWS Lambda orientado a eventos",
  "caption": "Site de mídia ilustrativo. Um Application Load Balancer verifica os destinos web, um Auto Scaling group mantém capacidade, e uploads no S3 acionam uma Lambda Event Function.",
  "trademark": "Diagrama arquitetural original do OpenCert Academy baseado na documentação da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "nodes": [
    { "id": "alb", "role": "Camada 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Mín. 2 / Máx. 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "Gatilho de evento", "label": "S3 Upload Bucket" },
    { "id": "lam", "role": "Event Function sob demanda", "label": "Redimensionamento no AWS Lambda" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "registered targets" },
    { "from": "asg", "to": "s3", "label": "editor uploads image" },
    { "from": "s3", "to": "lam", "label": "event invocation" }
  ],
  "steps": [
    {
      "label": "1. Direcione tráfego HTTP para destinos saudáveis (Elastic Load Balancing)",
      "note": "Um Application Load Balancer pode encaminhar solicitações HTTP por host ou caminho. Normalmente, envia tráfego para destinos saudáveis. Se todos os destinos registrados em um target group falharem nos health checks em todas as zonas habilitadas, o balanceador poderá operar em fail-open e encaminhar tráfego para esses destinos.",
      "activeNodes": ["alb"],
      "states": { "alb": "Verificações de integridade ativas" },
      "badge": "ELB distribui tráfego; Auto Scaling altera a quantidade de instâncias"
    },
    {
      "label": "2. Amplie capacidade no almoço e substitua falhas (EC2 Auto Scaling)",
      "note": "O grupo inicia instâncias a partir de um template distribuído por duas Availability Zones. Neste exemplo, o mínimo é dois, o máximo é dez e o alvo de CPU de 50 por cento é configurado separadamente. Os health checks do grupo podem acionar a substituição de instâncias não saudáveis.",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 instâncias" },
      "badge": "Confirme que a substituta fica saudável"
    },
    {
      "label": "3. Redimensione uma imagem após upload no S3 (AWS Lambda)",
      "note": "A notificação de upload invoca a Lambda Event Function sob demanda configurada. O timeout máximo é de 30 minutos. Este desenho usa cobrança sob demanda por solicitação e computação, e a tarefa de imagem precisa de muito menos que o timeout máximo.",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "Cobrança por solicitação e ms" },
      "badge": "A conversão de duas horas roda como tarefa em lote separada"
    }
  ]
}
```

### Construindo a camada web

1. Crie um modelo de execução com a AMI web, um tipo de instância de uso geral e o security group web.
2. Crie um Auto Scaling group em duas Zonas de Disponibilidade com mínimo 2, desejado 2 e máximo 10.
3. Adicione uma política de acompanhamento de destino: manter a CPU média em 50 por cento.
4. Crie um Application Load Balancer em sub-redes públicas e associe o target group do grupo.

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

No horário do almoço, a CPU sobe, a política adiciona instâncias, e o balanceador de carga começa a enviar tráfego para cada nova instância assim que ela passa nas verificações de integridade. À noite, o grupo volta a dois. Se uma instância falhar, o grupo a substitui e ninguém é acionado.

### A função de imagens

A função Lambda é conectada ao bucket de upload por uma notificação de evento do S3. Cada upload executa a função uma vez. Não há servidor para aplicar patches, e o custo mensal são algumas centenas de invocações curtas.

:::predict Preveja antes de conferir: uma equipe quer executar microsserviços em contêineres no **Amazon ECS** sem provisionar, aplicar patches ou dimensionar hosts EC2. Qual mecanismo de computação deve usar?
**AWS Fargate** é o mecanismo serverless para contêineres no Amazon ECS ou Amazon EKS. A equipe define CPU e memória por tarefa, e a AWS gerencia os hosts.
:::

:::warning Armadilhas comuns

- **Rodar código curto e orientado a eventos em uma instância EC2 sempre ligada.** A AWS gerencia os servidores do Lambda. Ativar Provisioned Concurrency gera cobrança separada.
- **Colocar duas horas de transcodificação de vídeo em uma única invocação.** Use EC2, Fargate, AWS Batch ou divida o trabalho.
- **Confundir Auto Scaling com balanceamento de carga.** O Auto Scaling altera o número de instâncias. O ELB distribui o tráfego entre elas.
- **Achar que o Fargate é um orquestrador de contêineres separado.** O Fargate é o motor de computação serverless do ECS e do EKS.
- **Colocar todas as instâncias em uma única Zona de Disponibilidade.** Distribua o Auto Scaling group em pelo menos duas AZs para alta disponibilidade.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Associe uma carga de trabalho a uma família de instâncias do EC2.
- Escolha entre EC2, contêineres no ECS ou EKS, Fargate e Lambda para uma necessidade descrita.
- Explique como os Auto Scaling groups dão elasticidade e substituem instâncias com falha.
- Descreva o que o Elastic Load Balancing faz e quando usar um Application ou um Network Load Balancer.
- Reconheça o Elastic Beanstalk e o Lightsail como formas mais simples de rodar aplicações.
:::

### Leia capacidade e saúde como evidências separadas

O Auto Scaling group informa capacidade desejada, mínima e máxima, estado do ciclo de vida das instâncias e grupos de destino associados. O balanceador de carga informa a saúde de cada destino. Uma instância `InService` no grupo não prova que o target esteja saudável para receber tráfego. Se o estado de saúde indicar `Target.ResponseCodeMismatch`, compare a resposta HTTP configurada para o health check com o que a aplicação realmente retorna. Um grupo pode ter capacidade suficiente e ainda entregar erros se todos os destinos falharem no health check; por isso, valide as duas consultas antes de atribuir o incidente ao tamanho do grupo.

No exemplo da equipe web, mínimo 2 e máximo 10 delimitam o intervalo de capacidade, mas não determinam por si só quando haverá scale out. A política precisa de uma métrica e um alvo configurados separadamente. O exemplo usa CPU alvo de 50 por cento. O período de carência de 600 segundos também pertence à configuração do cenário e não é um valor universal. Depois de uma falha, confira se a substituta entra em `InService` e se o target group a marca saudável. Se isso não acontecer, compare os eventos do grupo, o health check e os logs da aplicação antes de aumentar o máximo.

### Escolha execução de longa duração com base no limite real

Uma função Lambda acionada pelo upload é adequada para transformar uma imagem curta sob demanda. A documentação de [configuração de timeout do Lambda](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) define o limite; o padrão de [notificação de eventos do S3 para Lambda](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html) explica o acionamento. O limite máximo de tempo para uma função on-demand é de 30 minutos, mas esse teto não significa que uma tarefa longa deva consumir todo o limite. Um transcode de duas horas excede esse máximo e precisa de outro padrão, como AWS Batch, com processamento em lote. O exemplo de Managed Instances assíncronos tem um limite distinto de 90 minutos, ainda abaixo das duas horas. Não trate esses limites como equivalentes nem use o nome “serverless” como prova de adequação.

Para evitar recursão, grave o resultado em outro bucket ou use um prefixo de saída excluído do filtro de eventos. Uma notificação de upload que aciona a própria gravação de saída pode iniciar um ciclo de invocações. Antes de aprovar a arquitetura, registre o tipo de evento, o prefixo de entrada, o destino de saída, o limite da tarefa e a estratégia de repetição. Para tarefas que excedem o limite, a resposta correta é separar o trabalho em etapas ou escolher um serviço de processamento apropriado, e não simplesmente elevar a capacidade do grupo web.

## Resumo

- O EC2 oferece servidores virtuais agrupados em famílias: uso geral, computação, memória, armazenamento e aceleradas.
- O ECS e o EKS rodam contêineres; o Fargate os roda sem servidores para gerenciar.
- O Lambda executa código orientado a eventos. Confira o limite para o tipo de invocação em uso.
- O Auto Scaling ajusta e recupera o número de instâncias; o ELB distribui o tráfego entre destinos saudáveis.
- O Elastic Beanstalk e o Lightsail simplificam a execução de uma aplicação quando você não precisa de controle total.
