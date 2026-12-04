---
id: saa-l-2.2d
exam: saa-c03
lang: pt-br
title: "Infraestrutura imutável, automação, cotas e monitoramento para confiabilidade"
summary: "Mantenha a infraestrutura consistente com código e automação, gerencie as cotas de serviço e use monitoramento e rastreamento para detectar falhas cedo, inclusive em aplicações legadas."
---

## Cenário

A frota de produção de uma empresa de software saiu do padrão: três servidores rodam versões ligeiramente diferentes de bibliotecas, porque engenheiros os corrigiram à mão. Uma implantação com falha na semana passada derrubou a aplicação, e o rollback levou duas horas. O alarme de monitoramento só disparou depois que os clientes ligaram. Em um exercício, a Região de standby não conseguiu lançar as instâncias, porque a cota da conta para aquela família de instâncias era de apenas 5. Você deve tornar a plataforma repetível, observável e pronta para escalar em uma emergência.

## O que você precisa saber

### Infraestrutura imutável

Em uma infraestrutura **mutável**, você altera os servidores no lugar: aplica patches, edita, reinicia. Com o tempo, eles divergem e se tornam "flocos de neve" únicos. Em uma infraestrutura **imutável**, você nunca modifica um servidor em execução. Você cria uma nova imagem, lança novas instâncias a partir dela e exclui as antigas. Os benefícios são ambientes idênticos, rollback fácil (mantenha a imagem anterior), ausência de divergência de configuração e artefatos testados. Na AWS, isso significa AMIs de referência (golden AMIs) criadas com o EC2 Image Builder, imagens de contêiner no ECR e modelos de execução referenciados pelos grupos do Auto Scaling. Uma nova versão é implantada com uma **atualização de instâncias** (instance refresh) do ASG, com implantação blue/green (CodeDeploy, Elastic Beanstalk, ECS) ou com DNS ponderado e releases canário. Fazer rollback significa voltar para a imagem anterior.

### Infraestrutura como código e automação

O **AWS CloudFormation** cria, atualiza e exclui **pilhas** (stacks) a partir de modelos em JSON ou YAML. Ele gerencia dependências, suporta conjuntos de alterações (change sets) para visualizar atualizações, reversão em caso de falha e **detecção de desvios** (drift detection) para encontrar alterações manuais. Os **StackSets** implantam pilhas em várias contas e Regiões. O AWS CDK gera modelos a partir de linguagens de programação. Outras ferramentas de automação: AWS Systems Manager (runbooks de Automation, Patch Manager, State Manager, Session Manager), remediação do AWS Config e autocorreção do Auto Scaling. Automatizar a construção e a recuperação da infraestrutura garante integridade: ambientes na Região principal e na Região de DR vêm do mesmo modelo, então são iguais.

### Cotas de serviço e limitação

Todo serviço da AWS tem **cotas** (antes chamadas de limites) por conta e por Região, algumas ajustáveis e outras fixas. Exemplos: cotas de vCPU do EC2 por grupo de família de instância, VPCs por Região, Elastic IPs, concorrência do Lambda. O **Service Quotas** permite ver e solicitar aumentos e configurar alarmes do CloudWatch sobre o uso. Os serviços também **limitam** (throttle) chamadas de API e requisições, respondendo com erros como HTTP 429 ou `ThrottlingException`. Projetos confiáveis solicitam cotas com antecedência, especialmente em uma Região de standby na qual você espera escalar apenas durante um desastre, usam novas tentativas com recuo exponencial e jitter, e usam filas ou cache para suavizar picos. Os SDKs da AWS fazem novas tentativas automaticamente, com recuo.

### Monitoramento e visibilidade da carga de trabalho

A confiabilidade precisa de medições e alertas.

- O **Amazon CloudWatch** coleta métricas, logs e eventos e dispara **alarmes**. Use alarmes compostos para reduzir o ruído, painéis para as visões operacionais, o Logs Insights para consultas e filtros de métricas para transformar padrões de logs em métricas. Os **canários** do Synthetics executam verificações roteirizadas em endpoints, e o RUM e o Application Signals acrescentam visões de usuários reais e de nível de serviço.
- O **AWS X-Ray** rastreia requisições entre serviços, mostrando um mapa de serviços, a latência por segmento e os erros. Ele encontra qual chamada a jusante está lenta. Também há suporte a rastreamento baseado em OpenTelemetry.
- O **AWS CloudTrail** registra a atividade de API. O **AWS Config** acompanha a configuração.
- O **AWS Health** e o Painel de Saúde mostram eventos que afetam seus recursos, como manutenções programadas. O Trusted Advisor oferece verificações, incluindo recomendações de cotas de serviço e de tolerância a falhas.
- **Métricas baseadas em objetivos de negócio**: escolha indicadores que correspondam ao que o negócio considera importante, como taxa de sucesso de pedidos, latência p99, idade da fila ou consumo do orçamento de erros, e não apenas CPU.

### Melhorando a confiabilidade de aplicações legadas

Quando você não pode alterar a aplicação, envolva-a com serviços da AWS:

| Problema | Opção |
|---|---|
| Um servidor único não pode ser escalado | Auto Scaling group de tamanho 1 com um modelo de execução para autocorreção, mais snapshots do EBS |
| Precisa de um IP fixo | Network Load Balancer com Elastic IPs, ou um Elastic IP reassociado no failover |
| Precisa de arquivos compartilhados | EFS ou FSx |
| Falhas de conexão com o banco no failover | RDS Proxy |
| Sem alta disponibilidade integrada | Elastic Disaster Recovery, recuperação automática do EC2 ou Windows Server Failover Clustering no FSx ou no EC2 entre AZs |
| Dependência fixa de um ambiente local | VPN ou Direct Connect, Storage Gateway, Route 53 Resolver |

A **recuperação automática** (auto recovery) do EC2 reinicia uma instância com problemas em outro hardware, com o mesmo ID de instância, os mesmos endereços IP e os mesmos volumes EBS anexados. Ela é configurada com uma ação de alarme do CloudWatch sobre a verificação de status do sistema.

## Como funciona na prática

Tornando a plataforma repetível e observável:

1. Defina a VPC, o ASG, o ALB e os alarmes em um modelo do CloudFormation guardado no Git. Revise as alterações por meio de change sets no pipeline.
2. Construa uma AMI de referência por semana com o EC2 Image Builder. Atualize a versão do modelo de execução e, depois, inicie uma atualização de instâncias do ASG com uma porcentagem mínima saudável de 90.
3. Use o blue/green do CodeDeploy para a aplicação. Se o novo ambiente falhar nas verificações de integridade, o tráfego nunca é transferido.
4. Ative a detecção de desvios e uma regra do Config que sinalize instâncias lançadas fora do ASG.
5. Na Região de standby, solicite aumentos de cota para a família de vCPU de que você vai precisar, e adicione um alarme do Service Quotas em 80% de uso.
6. Adicione alarmes do CloudWatch sobre métricas de negócio (taxa de sucesso do checkout) e sobre erros 5xx do ALB, e o rastreamento do X-Ray na camada de API.

```bash
aws autoscaling start-instance-refresh --auto-scaling-group-name web-asg \
  --preferences '{"MinHealthyPercentage":90,"InstanceWarmup":120}'

aws service-quotas request-service-quota-increase --service-code ec2 \
  --quota-code L-1216C47A --desired-value 256
```

O último comando aumenta a cota de instâncias On-Demand Standard em execução (confira o código no console ou com `list-service-quotas`).

## Armadilhas comuns

- **Aplicar patches nos servidores à mão.** Eles divergem. Crie uma imagem e substitua os servidores.
- **Esquecer as cotas na Região de DR.** Uma recuperação que não consegue lançar instâncias não é uma recuperação.
- **Alarmes só sobre a infraestrutura.** Os clientes sentem erros e latência. Crie alarmes sobre eles também.
- **Novas tentativas sem recuo.** Elas amplificam uma interrupção. Use recuo exponencial e jitter.
- **Implantar modelos sem change sets.** Uma atualização pode substituir um banco de dados. Visualize as alterações antes.
- **Nenhum rastreamento em microsserviços.** Sem ele, encontrar a dependência lenta leva horas.

## Foco do exame

- Escolha implantações imutáveis (nova AMI ou imagem, blue/green) em vez de alterações no lugar.
- Use CloudFormation, Systems Manager e Config para manter a infraestrutura consistente.
- Planeje cotas e o tratamento de limitação para ambientes de standby.
- Escolha CloudWatch, X-Ray, CloudTrail e Health para visibilidade, e defina métricas a partir das necessidades do negócio.
- Melhore aplicações legadas com Auto Scaling de um, recuperação automática, EFS, NLB e RDS Proxy.

## Resumo

- A infraestrutura imutável substitui servidores em vez de alterá-los, o que dá repetibilidade e rollback rápido.
- O CloudFormation e o Systems Manager automatizam a criação, os patches e a detecção de desvios.
- Cotas e limitação precisam ser planejadas, especialmente nas Regiões de recuperação.
- Alarmes do CloudWatch, rastreamentos do X-Ray e o AWS Health dão alerta antecipado.
- Defina métricas de confiabilidade a partir dos objetivos de negócio.
- Aplicações legadas ganham confiabilidade ao serem envolvidas por serviços, sem mudanças no código.
