---
id: dva3-l-3.3
exam: dva-c03
lang: pt-br
title: "CI/CD com AWS CodePipeline, CodeBuild e CodeDeploy"
summary: "Crie um pipeline de liberação: estágios e ações do CodePipeline, gatilhos de origem, projetos do CodeBuild, aprovações manuais, ações de implantação do CloudFormation e do CodeDeploy, artefatos e implantação entre contas."
---

## Cenário

No início de uma janela de mudança, o desenvolvedor recebe um chamado de lançamento para um serviço de pedidos. A organização já executa um pipeline aprovado no CodePipeline. O desenvolvedor precisa confirmar que o artefato passou pelos testes, seguir a ação de aprovação existente, implantar a versão aprovada e verificar a atualização. Outro serviço agora é executado em contêineres, então a mesma revisão também confere a definição da tarefa e a integridade antes de ampliar o tráfego.

## O que você precisa saber

### Conceitos do CodePipeline

O AWS CodePipeline modela uma liberação como um **pipeline** formado por **estágios** (Source, Build, Test, Deploy-Dev, Approve, Deploy-Prod). Cada estágio tem uma ou mais **ações** que rodam em sequência ou em paralelo. As categorias de ação são **source**, **build**, **test**, **deploy**, **approval** e **invoke** (por exemplo uma função Lambda ou uma state machine do Step Functions). As ações passam **artefatos** entre si por meio de um bucket de artefatos no S3, criptografado com uma chave do KMS. Uma **execução do pipeline** é uma rodada, disparada por uma mudança na origem, por um agendamento, por um início manual ou por uma regra do EventBridge. Os estágios só podem ter uma execução por vez, então as novas mudanças esperam ou substituem as antigas, dependendo do modo de execução (substituída, em fila ou paralela).

### Ações de origem e gatilhos

Os provedores de origem incluem repositórios Git no GitHub, GitLab e Bitbucket por meio do **AWS CodeConnections** (antes AWS CodeStar Connections), objetos do Amazon S3 e imagens do Amazon ECR. Os gatilhos do pipeline podem filtrar por branches, tags e caminhos de arquivos, então uma mudança em `docs/` não inicia uma liberação.

### Projetos do CodeBuild

Um projeto do CodeBuild define o ambiente de build (uma imagem gerenciada ou uma imagem personalizada do ECR, o tamanho de computação, acesso à VPC quando o build precisa alcançar recursos privados), o perfil de serviço, as variáveis de ambiente e onde fica o `buildspec.yml`. Os builds são cobrados por minuto. Use o **cache local** ou o cache no S3 para acelerar o download de dependências.

### Ações de implantação

- **CloudFormation**: criar ou atualizar uma stack, ou criar um **change set** e executá-lo em uma ação posterior. Os change sets mostram o que será adicionado, modificado ou substituído antes de acontecer, o que combina com uma implantação de produção revisada. Os parâmetros do modelo podem vir de um arquivo de configuração por ambiente.
- **CodeDeploy**: implanta em instâncias EC2 e on-premises, aliases do Lambda e serviços do ECS com configurações de implantação (tudo de uma vez, canário, linear, blue/green).
- **Ação de deploy padrão do ECS**, **Elastic Beanstalk**, **S3** (sites estáticos) e outros.

Para aplicações serverless, o padrão comum é: o CodeBuild roda `sam build` e `sam package`, depois as ações de deploy do CloudFormation criam e executam um change set; o `DeploymentPreference` do SAM faz o CloudFormation delegar a troca de tráfego do Lambda ao CodeDeploy.

### Tipos de implantação do CodeDeploy

| Plataforma | Tipos | Observações |
|---|---|---|
| EC2 / on-premises | No local (in-place) ou blue/green | Agente do CodeDeploy nas instâncias, `appspec.yml` com hooks como `BeforeInstall`, `AfterInstall`, `ApplicationStart`, `ValidateService` |
| AWS Lambda | Troca de tráfego em um alias: canário, linear, tudo de uma vez | Hooks `BeforeAllowTraffic`, `AfterAllowTraffic` |
| Amazon ECS | Blue/green com dois target groups atrás de um load balancer | Listener de teste opcional, hooks como `AfterAllowTestTraffic` |

### Aprovações manuais

Uma **ação de aprovação** pausa o pipeline até que uma pessoa autorizada aprove ou rejeite no console ou na CLI. Ela pode enviar uma notificação SNS com uma URL de revisão (por exemplo o change set ou um relatório de teste) e comentários. A permissão do IAM `codepipeline:PutApprovalResult` controla quem pode aprovar. As aprovações expiram depois de sete dias se ninguém agir. Cada aprovação ou rejeição fica registrada com o usuário e o comentário, o que responde à pergunta de auditoria.

### Pipelines entre contas e entre Regiões

Muitas empresas mantêm as ferramentas, o dev e a produção em contas separadas da AWS. Um pipeline na conta de ferramentas implanta em outras contas assumindo um **perfil entre contas** em cada conta de destino. A chave do KMS do bucket de artefatos precisa ser uma **chave gerenciada pelo cliente** cuja política de chave permita que esses perfis descriptografem, porque a chave gerenciada pela AWS do S3 não pode ser compartilhada entre contas. As ações também podem rodar em outras Regiões, com um armazenamento de artefatos por Região.

### Implantação de contêineres e assistência de IA para lançamentos

Para cargas de trabalho em contêineres, escolha o destino de implantação que corresponda ao aplicativo existente. As definições de tarefas do Amazon ECS descrevem a imagem do contêiner, as configurações de execução e os recursos da tarefa. O Amazon EKS usa manifestos do Kubernetes, como Deployments e Services. O AWS Fargate fornece um tipo de inicialização para executar tarefas ECS ou pods EKS compatíveis sem gerenciar os servidores subjacentes. Uma atualização gradual substitui tarefas ou pods em lotes controlados. Verifique as verificações de integridade, a capacidade e o comportamento de reversão antes de ampliar o tráfego. As tags e os digests da imagem devem identificar o artefato exato promovido de teste para produção.

A DVA-C03 também inclui ferramentas de IA da AWS que podem apoiar o trabalho de CI/CD. Elas podem explicar uma compilação com falha, elaborar um script de validação ou sugerir uma verificação pós-implantação. Use essas sugestões no pipeline existente e aprovado. Execute as verificações na versão implantada, armazene o resultado no registro de lançamento e mantenha as ações de aprovação e os perfis de serviço configurados controlando a promoção. O guia do exame pede que desenvolvedores usem serviços de CI/CD para implantar código. O guia exclui do perfil esperado o projeto ou a criação do próprio pipeline.

O AWS Quick para desktop pode delegar tarefas de programação ao Kiro. Um desenvolvedor pode usar esse fluxo para elaborar um script de validação de lançamento e depois executar o script revisado no pipeline existente.

## Como funciona na prática

O pipeline da equipe:

```
Source (GitHub main via CodeConnections)
  -> Build (CodeBuild: unit tests, sam build, sam package)
  -> Deploy-Dev (CloudFormation: create + execute change set, stack orders-dev)
  -> Test (CodeBuild: integration tests against orders-dev)
  -> Approve (manual approval, SNS to product owner, link to the change set)
  -> Deploy-Prod (CloudFormation: create change set, execute; CodeDeploy shifts Lambda traffic)
```

Parte do buildspec de build que entrega os artefatos às ações de deploy:

```yaml
version: 0.2
phases:
  build:
    commands:
      - sam build
      - sam package --s3-bucket "$ARTIFACT_BUCKET" --output-template-file packaged.yaml
artifacts:
  files:
    - packaged.yaml
    - config/dev.json
    - config/prod.json
```

O `config/prod.json` guarda os parâmetros da stack de produção, no formato de configuração de modelo da ação do CloudFormation:

```json
{ "Parameters": { "Stage": "prod" }, "Tags": { "app": "orders" } }
```

As duas ações do CloudFormation do estágio de produção usam os modos `CHANGE_SET_REPLACE` e depois `CHANGE_SET_EXECUTE`. Entre elas, a ação de aprovação permite que o product owner leia o change set. Quando ele é executado, o `DeploymentPreference` do modelo inicia um canário do CodeDeploy no alias `live`.

Para inspecionar uma execução pela CLI:

```bash
APPROVAL_TOKEN=$(aws codepipeline get-pipeline-state --name orders-pipeline \
  --query 'stageStates[?stageName==`Approve`].actionStates[?actionName==`ProductOwner`].latestExecution.token | [0][0]' \
  --output text)
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result 'status=Approved,summary=Release reviewed' \
  --token "$APPROVAL_TOKEN"
```

## Armadilhas comuns

- **Refazer o build em cada estágio.** Faça o build uma vez e passe o artefato adiante. Um novo build em produção pode não corresponder ao que foi testado.
- **Implantações entre contas falhando com acesso negado nos artefatos.** A chave dos artefatos precisa ser gerenciada pelo cliente, e a política dela precisa permitir os perfis da conta de destino; a política do bucket também.
- **Nenhum registro de aprovação.** Use uma ação de aprovação manual com poucos aprovadores, em vez de uma mensagem de chat.
- **Rodar o CloudFormation diretamente em produção sem change set.** Um recurso substituído (por exemplo uma tabela do DynamoDB renomeada) pode apagar dados. Revise os change sets de produção.
- **O CodeBuild não consegue acessar um banco de dados privado.** Configure o projeto para rodar na VPC, com sub-redes e grupos de segurança.
- **Chaves de acesso de longa duração para o pipeline.** Use perfis de serviço e conexões, nunca chaves de usuário do IAM em variáveis de build.

## Foco do exame

- Use um pipeline existente para inspecionar ações de origem, build, teste, aprovação e implantação no CodePipeline, CodeBuild e CodeDeploy.
- Escolha change sets do CloudFormation para mudanças de produção revisadas.
- Conheça os tipos de implantação do CodeDeploy por plataforma e seus hooks do AppSpec.
- Use ações de aprovação manual com notificações SNS e controle do IAM.
- Saiba o que a implantação entre contas exige: perfis assumidos e uma chave do KMS gerenciada pelo cliente para os artefatos.

## Resumo

- O CodePipeline orquestra estágios e ações, passando os artefatos por um bucket S3 criptografado.
- O CodeBuild roda builds e testes a partir de um buildspec; o CodeDeploy implanta em EC2, Lambda e ECS.
- As ações do CloudFormation criam e executam change sets; o SAM delega a troca de tráfego do Lambda ao CodeDeploy.
- Aprovações manuais criam um portão de produção registrado e controlado por permissões.
- Pipelines entre contas assumem perfis nas contas de destino e usam uma chave gerenciada pelo cliente para os artefatos.
