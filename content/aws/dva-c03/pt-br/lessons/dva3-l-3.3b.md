---
id: dva3-l-3.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: pt-br
title: 'Estratégias de implantação: canário, linear, blue/green, contínua e imutável'
summary: 'Escolha e configure uma estratégia de implantação para Lambda, ECS, EC2 e Elastic Beanstalk: configurações predefinidas do CodeDeploy, DeploymentPreference do SAM, políticas de implantação do Elastic Beanstalk e comportamento de rollback.'
sources:
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: 2026-12-13
  expect:
  - canary
  - linear
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.rolling-version-deploy.html
  title: Deploying applications to Elastic Beanstalk environments
  checked: 2026-12-13
  expect:
  - rolling
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.deploy-existing-version.html
  title: Deploy an existing application version (Elastic Beanstalk)
  checked: 2026-12-13
  expect:
  - immutable
  - rolling
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
---

:::brief Versão com defeito atinge 100 por cento dos usuários sem margem de rollback
Três equipes compartilham um único calendário de liberações. A equipe serverless de pedidos quer que o novo código do Lambda chegue primeiro a uma pequena parcela dos usuários. A equipe de catálogo roda um serviço em contêiner no Amazon ECS atrás de um Application Load Balancer e precisa voltar atrás em segundos se uma liberação falhar. O aplicativo de relatórios legado roda no Elastic Beanstalk com quatro instâncias, e a última implantação de uma vez só causou uma parada de cinco minutos. O líder de plataforma pede que cada equipe escolha uma estratégia de implantação com um rollback claro. Esta lição compara as estratégias e mostra como configurar cada uma na AWS.
:::

## Comparar deploys canary, linear, blue/green, rolling e immutable

### As estratégias em termos simples

- **Tudo de uma vez (all at once)**: substitui tudo em um único passo. É o mais rápido, mas todos os usuários veem a falha, e há indisponibilidade em plataformas baseadas em instâncias.
- **Contínua (rolling)**: substitui as instâncias em lotes. A capacidade cai durante a implantação, a menos que você adicione instâncias extras.
- **Contínua com lote adicional (rolling with additional batch)**: lança primeiro um lote extra, para que a capacidade total continue disponível.
- **Imutável (immutable)**: lança um conjunto completo de novas instâncias com a nova versão, verifica essas instâncias, depois as coloca em serviço e encerra as antigas. É lenta, mas uma falha afeta apenas as instâncias novas.
- **Blue/green**: roda a nova versão (green) ao lado da antiga (blue) e troca o tráfego, normalmente no nível do load balancer ou do DNS. O rollback é trocar de volta.
- **Canário (canary)**: envia uma pequena porcentagem do tráfego para a nova versão por um tempo definido, e depois o restante.
- **Linear**: move o tráfego em etapas iguais, em intervalos fixos.

### CodeDeploy para AWS Lambda

As implantações do Lambda movem o tráfego entre duas versões atrás de um alias. As configurações predefinidas incluem:

- `CodeDeployDefault.LambdaCanary10Percent5Minutes` (também variantes de 10, 15 e 30 minutos): 10 por cento pelo intervalo, depois 100 por cento.
- `CodeDeployDefault.LambdaLinear10PercentEvery1Minute` (também a cada 2, 3 e 10 minutos): mais 10 por cento a cada intervalo.
- `CodeDeployDefault.LambdaAllAtOnce`.

No AWS SAM, o `DeploymentPreference` define o tipo com nomes curtos, como `Canary10Percent5Minutes`, `Linear10PercentEvery1Minute` ou `AllAtOnce`, além de `Alarms` e `Hooks`. O SAM cria para você a aplicação do CodeDeploy, o grupo de implantação e o perfil. Se um alarme disparar ou um hook falhar, o CodeDeploy move o alias de volta para a versão antiga.

### CodeDeploy para Amazon ECS

As implantações blue/green do ECS criam um **conjunto de tarefas de substituição** e o registram em um segundo target group atrás do load balancer. O tráfego passa do target group original para o de substituição com configurações canário, linear ou de tudo de uma vez (por exemplo `CodeDeployDefault.ECSCanary10Percent5Minutes`, `ECSLinear10PercentEvery1Minutes`, `ECSAllAtOnce`). Um **listener de teste** opcional (por exemplo na porta 8443) permite que os hooks testem as novas tarefas antes do tráfego de produção. Depois do sucesso, o conjunto de tarefas original é encerrado após um tempo de espera que você define, o que mantém uma janela de rollback rápido.

### CodeDeploy para EC2 e on-premises

As implantações no local (in-place) param a aplicação, instalam a nova revisão e a reiniciam em cada instância, com uma regra de número mínimo de hosts saudáveis: `CodeDeployDefault.AllAtOnce`, `HalfAtATime` ou `OneAtATime` (o padrão quando você não escolhe um). O blue/green no EC2 provisiona uma frota de substituição (por exemplo copiando um Auto Scaling group), instala a revisão e redireciona o load balancer.

### Políticas de implantação do Elastic Beanstalk

| Política | Indisponibilidade | Capacidade durante a implantação | Rollback | Custo |
|---|---|---|---|---|
| Tudo de uma vez | Sim | Nenhuma por um curto período | Reimplantar a versão antiga | Sem custo extra |
| Contínua | Não | Reduzida em um lote | Reimplantar a versão antiga | Sem custo extra |
| Contínua com lote adicional | Não | Total | Reimplantar a versão antiga | Um lote extra |
| Imutável | Não | Total mais um conjunto novo | Encerrar as instâncias novas | Dobrado por um curto período |
| Divisão de tráfego | Não | Total mais um conjunto novo | Mover o tráfego de volta | Dobrado por um curto período |

Para um blue/green completo no Elastic Beanstalk, você cria um segundo ambiente e **troca as URLs dos ambientes** (uma troca de CNAME no DNS).

### Escolhendo uma estratégia

| Situação | Boa escolha |
|---|---|
| Função serverless, quer alerta precoce com tráfego real | Canário do Lambda com alarmes |
| Contêineres atrás de um load balancer, rollback instantâneo | Blue/green do ECS |
| Elastic Beanstalk, sem indisponibilidade, não pode reduzir a capacidade | Contínua com lote adicional ou imutável |
| A liberação não pode tocar nas instâncias existentes | Imutável |
| Ambiente de dev, a velocidade importa | Tudo de uma vez |

### Sinais de integridade e janelas de reversão

A política de implantação controla como o software avança. Os sinais de integridade determinam se ele deve continuar. Antes de uma versão, confirme se o grupo de destino do balanceador usa o caminho de verificação correto e se o aplicativo só informa que está pronto quando consegue atender às solicitações. Um contêiner que inicia, mas não consegue acessar o banco de dados, não deve receber tráfego de produção. Na implantação azul/verde do ECS, verifique os dois grupos de destino e o listener de teste. No Elastic Beanstalk, confirme a integridade do ambiente após cada lote. Um status de implantação bem-sucedido não prova, por si só, que os clientes conseguem concluir uma transação.

Defina o período de observação para cobrir tráfego representativo, mas mantenha a versão anterior disponível durante esse intervalo. Os alarmes devem medir falhas percebidas pelo usuário e latência, não apenas se um processo está em execução. Teste a reversão em um ambiente que não seja de produção, incluindo a compatibilidade do banco de dados e efeitos externos. A reversão restaura o código ou o roteamento do tráfego; ela não desfaz automaticamente os dados já gravados pela nova versão. Registre o identificador da implantação, o estado do alarme e a versão de destino para explicar por que o tráfego avançou ou voltou.

## Associar mudança de tráfego a alarmes de rollback no CloudWatch

**Equipe de pedidos (Lambda)**, no modelo do SAM:

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent10Minutes
      Alarms:
        - !Ref OrdersErrorsAlarm
        - !Ref OrdersLatencyAlarm
```

A cada liberação, 10 por cento das invocações do alias `live` vão para a nova versão por 10 minutos. Sem nenhum alarme disparado, o restante segue. Você pode acompanhar os pesos no alias:

```bash
aws lambda get-alias --function-name orders --name live \
  --query "RoutingConfig.AdditionalVersionWeights"
# {"9": 0.1}
```

**Equipe de catálogo (ECS)**, AppSpec para uma implantação blue/green:

```yaml
version: 0.0
Resources:
  - TargetService:
      Type: AWS::ECS::Service
      Properties:
        TaskDefinition: "arn:aws:ecs:eu-west-1:111122223333:task-definition/catalog:42"
        LoadBalancerInfo:
          ContainerName: "catalog"
          ContainerPort: 8080
Hooks:
  - AfterAllowTestTraffic: "CatalogSmokeTest"
```

O grupo de implantação usa `CodeDeployDefault.ECSLinear10PercentEvery1Minutes` e mantém o conjunto de tarefas original por 30 minutos depois do sucesso, então o rollback é apenas uma troca de tráfego.

**Equipe de relatórios (Elastic Beanstalk)** define a política em `.ebextensions` ou no console:

```yaml
option_settings:
  aws:elasticbeanstalk:command:
    DeploymentPolicy: RollingWithAdditionalBatch
    BatchSizeType: Fixed
    BatchSize: 1
```

Quatro instâncias continuam em serviço. Uma instância extra é lançada primeiro, depois as substituições acontecem em lotes de uma.

:::predict Em um deploy canary de 10 por cento por 5 minutos, o que ocorre se um alarme vinculado entrar em ALARM?
O CodeDeploy interrompe o rollout e redireciona automaticamente o tráfego para a versão saudável anterior.
:::

:::warning Evitar trocas all-at-once em endpoints críticos
- **Canário sem alarmes.** O tráfego avança depois da espera mesmo que os erros subam. Sempre associe alarmes.
- **Confundir canário e linear.** O canário tem duas etapas (uma parcela pequena, depois tudo); o linear tem muitas etapas iguais.
- **Implantações contínuas em uma frota que já está no limite de capacidade.** Os usuários veem respostas lentas. Use um lote adicional ou imutável.
- **Encerrar o ambiente blue cedo demais.** Você perde o rollback rápido. Mantenha-o durante um período de espera.
- **Mudanças no banco de dados que só a nova versão entende.** Blue/green e canário rodam as duas versões ao mesmo tempo. Torne as mudanças de esquema compatíveis com a versão anterior primeiro.
- **Achar que o tudo de uma vez não tem risco em dev para testes parecidos com produção.** Ele esconde problemas que uma liberação gradual mostraria; teste a estratégia real em um ambiente de homologação.
:::

:::exam-lens Escolher a estratégia que equilibra risco, velocidade e custo
- Associe um requisito (sem indisponibilidade, rollback rápido, capacidade total, menor custo, raio de impacto pequeno) a uma estratégia.
- Conheça as configurações predefinidas do CodeDeploy para Lambda, ECS e EC2, e o padrão `OneAtATime` para EC2.
- Configure o `DeploymentPreference` do SAM com tipo, alarmes e hooks.
- Compare as políticas do Elastic Beanstalk, incluindo imutável, divisão de tráfego e a troca de URL para blue/green.
- Planeje mudanças de dados compatíveis com a versão anterior quando duas versões rodam juntas.

Pontos principais:

- As estratégias trocam velocidade por risco: tudo de uma vez, contínua, contínua com lote, imutável, blue/green, canário e linear.
- A troca de tráfego do Lambda roda em aliases, com as configurações canário, linear ou de tudo de uma vez do CodeDeploy.
- O blue/green do ECS usa dois target groups, um listener de teste opcional e uma espera antes do fim das tarefas antigas.
- O Elastic Beanstalk oferece cinco políticas de implantação, além da troca de URL de ambiente para blue/green.
- Alarmes e hooks transformam qualquer estratégia gradual em um rollback automático.
:::
