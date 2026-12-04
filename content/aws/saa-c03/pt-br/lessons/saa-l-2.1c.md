---
id: saa-l-2.1c
exam: saa-c03
lang: pt-br
title: "Contêineres na AWS: ECS, EKS, Fargate, ECR e a migração de aplicações para contêineres"
summary: "Decida quando usar contêineres, orquestre-os com ECS ou EKS e planeje a migração de uma aplicação existente para contêineres."
---

## Cenário

Um banco executa uma aplicação Java em um par de instâncias EC2 grandes. As releases levam um fim de semana, as instâncias ficam ociosas 70% do tempo, e uma atualização de dependência derrubou a produção uma vez, porque os servidores de teste e de produção eram diferentes. A equipe de arquitetura quer empacotar a aplicação em contêineres, rodar vários serviços lado a lado, escalar cada serviço separadamente e evitar gerenciar uma frota de servidores. Alguns desenvolvedores já conhecem o Kubernetes.

## O que você precisa saber

### Por que contêineres

Um contêiner empacota uma aplicação com suas bibliotecas e roda como um processo isolado em um kernel de sistema operacional compartilhado. Os contêineres iniciam em segundos, têm menos sobrecarga que máquinas virtuais, rodam de forma igual em qualquer lugar e permitem colocar muitos serviços em um mesmo host. Eles se encaixam naturalmente em microsserviços: serviços pequenos, implantados de forma independente, cada um com seu próprio ciclo de escalonamento e de release. Uma imagem de contêiner é imutável. Implantar significa substituir os contêineres em execução por uma nova imagem, o que sustenta a **infraestrutura imutável**.

### Amazon ECR

O Amazon Elastic Container Registry armazena, verifica e gerencia imagens de contêiner. Ele suporta repositórios privados e públicos, verificação de imagens (com o Inspector), políticas de ciclo de vida para expirar imagens antigas, tags imutáveis e replicação entre Regiões e contas. ECS, EKS, Fargate e imagens de contêiner do Lambda fazem pull a partir dele.

### Amazon ECS

O Amazon Elastic Container Service é o orquestrador nativo da AWS. Conceitos:

- **Definição de tarefa** (task definition): o modelo (imagens, CPU, memória, portas, variáveis de ambiente, funções do IAM, logs).
- **Tarefa** (task): uma instância em execução de uma definição de tarefa. Um **serviço** mantém um número desejado de tarefas em execução, substitui as que falham e se integra com balanceadores de carga e com o Application Auto Scaling.
- **Cluster**: grupo lógico de tarefas e serviços.
- **Tipos de execução e capacidade**: **Fargate** (sem servidor, sem instâncias para gerenciar), **EC2** (você gerencia as instâncias de contêiner, o que dá controle sobre tipos de instância, GPUs, preços Spot e Reserved) e o ECS Anywhere para servidores locais.
- **Função de tarefa** (task role) dá aos contêineres permissões da AWS. A **função de execução da tarefa** (task execution role) permite que o ECS faça pull das imagens e grave os logs.
- O modo de rede `awsvpc` dá a cada tarefa a sua própria interface de rede e o seu próprio grupo de segurança.

### Amazon EKS

O Amazon Elastic Kubernetes Service executa um plano de controle Kubernetes gerenciado. Você executa as cargas de trabalho como pods em grupos de nós gerenciados (EC2), no Fargate ou no EKS Auto Mode, que gerencia os nós para você. Escolha o EKS quando precisar das APIs do Kubernetes, de manifestos e Helm charts existentes, de portabilidade com outras nuvens ou clusters locais, ou do ecossistema Kubernetes. O EKS Distro e o EKS Anywhere executam a mesma distribuição fora da AWS. As funções do IAM para contas de serviço ou o EKS Pod Identity dão a cada pod permissões individuais da AWS.

### ECS versus EKS e Fargate versus EC2

| Pergunta | Escolha |
|---|---|
| Caminho mais simples, somente AWS, equipe pequena | ECS |
| Conhecimento de Kubernetes, portabilidade multinuvem ou híbrida | EKS |
| Nenhuma gestão de servidores, carga variável | Fargate (com ECS ou EKS) |
| Alta utilização constante, GPUs, preço Spot, tipos específicos de instância | Capacidade EC2 |
| Aplicação web de contêiner único e curto, com configuração mínima | AWS App Runner |

### Migrando aplicações para contêineres

Um caminho prático de migração:

1. **Avalie** a aplicação. Ela é sem estado? Onde ela guarda dados de sessão, arquivos e configuração? As partes com estado precisam sair do contêiner: sessões para o ElastiCache ou o DynamoDB, arquivos para o S3 ou o EFS, configuração para o Parameter Store ou o Secrets Manager.
2. **Conteinerize**: escreva um Dockerfile, construa a imagem e envie-a ao ECR. O AWS App2Container pode analisar aplicações Java e .NET em servidores e gerar imagens de contêiner e artefatos de implantação.
3. **Implante** no ECS ou no EKS atrás de um Application Load Balancer, usando implantações contínuas (rolling) ou blue/green (o CodeDeploy suporta blue/green no ECS).
4. **Escale** com o auto scaling de serviço por CPU, memória ou número de requisições por alvo.
5. **Observe** com o CloudWatch Container Insights e o X-Ray.

Cargas de trabalho com estado são possíveis: volumes EFS se conectam ao ECS e ao EKS (incluindo o Fargate) para arquivos compartilhados, e volumes EBS podem se conectar a tarefas do ECS e a pods do EKS. Os bancos de dados normalmente continuam em serviços gerenciados, como o RDS.

### Princípios de design de microsserviços

Cada serviço é dono dos próprios dados e expõe uma API ou eventos. Os serviços são **sem estado** sempre que possível, então qualquer cópia pode atender qualquer requisição, e as substituições são baratas. Eles se comunicam por balanceadores de carga, filas ou eventos (lições anteriores). São implantados e escalados de forma independente. Use uma malha de serviço ou o AWS Cloud Map para descoberta de serviços quando necessário, e o ECS Service Connect para uma descoberta simples dentro do ECS.

## Como funciona na prática

Conteinerizando a aplicação do banco:

1. Escreva um Dockerfile que construa o JAR em uma imagem de runtime enxuta. Construa e envie:

```bash
aws ecr create-repository --repository-name bank/payments
aws ecr get-login-password | docker login --username AWS --password-stdin 111122223333.dkr.ecr.eu-west-1.amazonaws.com
docker build -t bank/payments .
docker tag bank/payments:latest 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
```

2. Registre uma definição de tarefa com 1 vCPU e 2 GB de memória, uma função de tarefa que permita ler um segredo e um driver de log para o CloudWatch Logs.
3. Crie um serviço ECS no Fargate com três tarefas em sub-redes privadas em três AZs, atrás de um grupo de destino do ALB com verificações de integridade.
4. Anexe o escalonamento por rastreamento de alvo com base no número de requisições do ALB por alvo.
5. Mova o armazenamento de sessões para o ElastiCache e os arquivos enviados para o S3, para que as tarefas fiquem sem estado.
6. Use o blue/green do CodeDeploy para que uma release ruim volte atrás automaticamente.

A equipe que quer Kubernetes pode seguir os mesmos passos no EKS com perfis do Fargate, e o manifesto de Deployment substitui a definição de tarefa.

## Armadilhas comuns

- **Guardar estado dentro do contêiner.** Ele desaparece quando a tarefa é substituída.
- **Um contêiner enorme com muitos processos.** Divida por responsabilidade, para que cada parte escale e falhe sozinha.
- **Escolher o EKS sem habilidades em Kubernetes.** O ECS é mais simples quando a portabilidade não é necessária.
- **Esquecer as funções.** A função de tarefa é para a aplicação. A função de execução é para o próprio ECS.
- **Sub-redes públicas com IPs públicos para as tarefas.** Use sub-redes privadas e um ALB.
- **Rodar contêineres como root com a tag mutável `latest`.** Fixe as versões e use tags imutáveis.

## Foco do exame

- Decida se uma carga de trabalho deve usar contêineres, e ECS versus EKS.
- Escolha o Fargate para não gerenciar servidores e o EC2 para controle ou custo em cargas constantes.
- Explique como migrar uma aplicação: externalizar o estado, construir no ECR e implantar atrás de um balanceador de carga.
- Aplique funções de tarefa e rede privada para segurança.
- Conecte contêineres com filas, eventos e balanceadores de carga para baixo acoplamento.

## Resumo

- Contêineres empacotam aplicações para uma implantação consistente, rápida e densa, e servem bem a microsserviços.
- O ECR armazena imagens. O ECS é o orquestrador nativo da AWS. O EKS executa Kubernetes gerenciado.
- O Fargate elimina a gestão de nós. A capacidade EC2 oferece opções de controle e custo.
- A migração exige externalizar o estado e a configuração antes de conteinerizar.
- Funções de tarefa e sub-redes privadas protegem os contêineres.
- Imagens imutáveis sustentam implantações e reversões seguras.
