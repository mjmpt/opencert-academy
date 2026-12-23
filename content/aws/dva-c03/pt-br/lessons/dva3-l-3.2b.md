---
id: dva3-l-3.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
lang: pt-br
title: 'Automatizando testes de implantação: estágios de teste, relatórios do CodeBuild e verificações antes do tráfego'
summary: 'Execute testes automatizados dentro do pipeline de entrega: relatórios de teste do CodeBuild, testes de integração contra um estágio implantado, hooks de ciclo de vida do CodeDeploy que validam uma nova versão do Lambda antes do tráfego, e verificações de canário do API Gateway.'
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
  title: Test reports in AWS CodeBuild
  checked: 2026-12-13
  expect:
  - test report
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/reference-appspec-file-structure-hooks.html
  title: AppSpec hooks section (CodeDeploy)
  checked: 2026-12-13
  expect:
  - beforeallowtraffic
  - afterallowtraffic
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/canary-release.html
  title: Set up an API Gateway canary release deployment
  checked: 2026-12-13
  expect:
  - canary
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to generate tests and automate repetitive testing workflows
  - Create application test events
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief Build quebrado avança para deploy porque os testes não bloqueiam
O serviço de pedidos agora tem um pipeline, mas o único teste dele é "o build compilou". Na sexta-feira passada, uma versão passou pelo pipeline e quebrou o checkout, porque um novo nome de campo não batia com o atributo da tabela do DynamoDB. Um único chamado à API implantada teria pego o erro. A revisão pós-incidente pede três coisas: resultados dos testes unitários visíveis no pipeline, um teste de integração que chame o estágio de dev implantado antes da promoção, e uma verificação que rode na nova versão do Lambda em produção antes de qualquer tráfego de cliente chegar a ela. Esta lição trata de como automatizar essas verificações com serviços da AWS.
:::

## Automatizar estágios de teste, relatórios do CodeBuild e hooks pré-tráfego

### Onde os testes rodam em um pipeline

| Estágio | O que roda | Ferramenta da AWS | Reprova a entrega quando |
|---|---|---|---|
| Build | Testes unitários, lint, análise estática | Fase `build` do CodeBuild | Qualquer teste falha |
| Implantação em dev ou test | Testes de integração e de contrato com recursos reais | Ação de teste do CodeBuild depois da ação de deploy | A API devolve dados ou status errados |
| Produção, antes do tráfego | Teste de fumaça da nova versão antes de ela receber tráfego | Hook `BeforeAllowTraffic` do CodeDeploy | O hook informa `Failed` |
| Produção, durante a troca | Acompanhar alarmes enquanto o tráfego é movido | CodeDeploy com alarmes do CloudWatch | Um alarme entra em `ALARM` |
| Produção, depois do tráfego | Verificações finais após a troca | Hook `AfterAllowTraffic` do CodeDeploy | O hook informa `Failed` |

Testes no início do pipeline são baratos e rápidos. Testes no fim do pipeline são mais lentos, mas detectam problemas que só recursos reais mostram: permissões do IAM, nomes de atributos de tabela, cotas de serviço, acesso de rede.

### CodeBuild e buildspec

O AWS CodeBuild executa comandos de build e de teste em um contêiner gerenciado. O arquivo `buildspec.yml` define **fases** (`install`, `pre_build`, `build`, `post_build`), variáveis de ambiente (incluindo valores do Parameter Store e do Secrets Manager), **artefatos** para passar à próxima etapa e **relatórios**. Um comando que termina com status diferente de zero reprova a fase, e uma fase reprovada reprova a ação do pipeline.

### Relatórios de teste do CodeBuild

A seção `reports` do buildspec coleta arquivos de resultado de testes em formatos como JUnit XML, Cucumber JSON, TestNG XML e NUnit, além de relatórios de cobertura de código (por exemplo JaCoCo, Cobertura, Clover, SimpleCov). O CodeBuild mostra a contagem de aprovações e falhas e a tendência de cada grupo de relatórios no console, para que um revisor veja qual teste falhou sem ler logs brutos.

### Testes de integração depois da implantação

Uma ação separada do CodeBuild no estágio de dev ou test do pipeline executa testes de integração contra o endpoint implantado. A ação de deploy exporta a URL da API (por exemplo uma saída do CloudFormation, passada como variável de saída ou lida com `aws cloudformation describe-stacks`). Os testes criam dados de teste, chamam a API, verificam as respostas e limpam tudo depois. Eles usam um perfil de teste dedicado, com acesso somente ao ambiente de teste.

### Hooks de ciclo de vida do CodeDeploy para Lambda

Quando o CodeDeploy (diretamente, ou pelo `DeploymentPreference` do SAM) move o tráfego de um alias do Lambda, o arquivo AppSpec pode indicar duas funções de hook:

- **`BeforeAllowTraffic`**: roda depois que a nova versão é publicada e antes de qualquer tráfego ser movido para ela. Uma função de teste invoca a nova versão diretamente com um evento de teste e verifica o resultado.
- **`AfterAllowTraffic`**: roda depois que todo o tráfego foi movido, para a validação final.

Cada função de hook precisa informar o resultado chamando a API do CodeDeploy `PutLifecycleEventHookExecutionStatus` com `Succeeded` ou `Failed`. Um resultado `Failed`, ou nenhuma resposta antes do tempo limite, interrompe a implantação e faz o rollback do alias. Para implantações blue/green no ECS há mais hooks, incluindo `AfterAllowTestTraffic`, que roda depois que um **listener de teste** envia tráfego de teste para o novo conjunto de tarefas.

### Alarmes como testes automatizados

Uma implantação pode listar alarmes do CloudWatch (taxa de erros, latência, uma métrica de negócio como checkouts com falha). Se algum alarme entrar no estado `ALARM` durante uma troca canário ou linear, o CodeDeploy para e faz o rollback. Isso transforma o monitoramento de produção em um portão de liberação.

### Releases canário no API Gateway

Um estágio de REST API pode ter um **canário**: uma porcentagem do tráfego do estágio vai para uma nova implantação, enquanto o restante continua na atual. O canário tem seus próprios logs e métricas, e pode substituir variáveis de estágio, então pode chamar um alias diferente do Lambda. Depois de verificar as métricas do canário, você **promove** o canário (ele se torna a implantação do estágio) ou o apaga.

### Geração de testes com assistência de IA

A tarefa de testes da DVA-C03 inclui ferramentas de IA da AWS para gerar testes e automatizar tarefas repetitivas. Um desenvolvedor pode pedir a um assistente de programação aprovado que elabore testes unitários a partir de um handler, critérios de aceitação ou relatório de defeito. Revise os casos propostos conforme o contrato real. Verifique o comportamento esperado e as falhas, incluindo entrada inválida, novas tentativas, eventos duplicados e valores de limite. Execute os testes na mesma compilação que produz o artefato, publique os resultados e confira a cobertura das ramificações previstas. Os testes gerados podem repetir as premissas da implementação, portanto um resultado verde não prova, por si só, que as verificações sejam úteis.

Use a automação para reduzir a repetição manual: execute testes unitários e de regressão após cada alteração de código, implante em um ambiente de teste, faça verificações de integração com eventos representativos e mantenha os relatórios associados ao identificador da compilação. Uma pessoa deve aprovar o escopo dos testes e a decisão de lançamento. Código ou texto de aprovação gerado por um assistente não deve contornar as permissões e os controles de revisão existentes no pipeline.

O Kiro pode transformar prompts ou especificações revisadas em código e testes funcionais. O desenvolvedor pode pedir um rascunho de testes unitários com base no handler ou nos critérios de aceitação e depois revisar e executar os testes.

## Falhar o pipeline cedo em testes unitários, integração e smoke

**Testes unitários com relatório** na etapa de build:

```yaml
version: 0.2
phases:
  install:
    runtime-versions:
      python: 3.13
    commands:
      - pip install -r requirements-dev.txt
  build:
    commands:
      - pytest tests/unit --junitxml=reports/unit.xml --cov=src --cov-report=xml:reports/coverage.xml
      - sam build
reports:
  unit-tests:
    files: [unit.xml]
    base-directory: reports
    file-format: JUNITXML
  coverage:
    files: [coverage.xml]
    base-directory: reports
    file-format: COBERTURAXML
artifacts:
  files: ['**/*']
  base-directory: .aws-sam/build
```

**Testes de integração** em um segundo projeto do CodeBuild, depois da implantação em dev:

```yaml
version: 0.2
phases:
  build:
    commands:
      - export API_URL=$(aws cloudformation describe-stacks --stack-name orders-dev --query "Stacks[0].Outputs[?OutputKey=='ApiUrl'].OutputValue" --output text)
      - pytest tests/integration --junitxml=reports/integration.xml
reports:
  integration-tests:
    files: [integration.xml]
    base-directory: reports
```

Um teste envia um pedido com o novo campo, lê o pedido de volta e verifica o nome do atributo gravado. O erro de sexta-feira falha aqui, em dev.

**Hook de pré-tráfego em produção**, declarado no modelo do SAM:

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent5Minutes
      Alarms:
        - !Ref CheckoutErrorsAlarm
      Hooks:
        PreTraffic: !Ref PreTrafficCheckFunction
```

A função de hook invoca a nova versão e informa o resultado:

```python
import boto3, json, os
cd = boto3.client("codedeploy")
lam = boto3.client("lambda")

def handler(event, context):
    status = "Succeeded"
    try:
        r = lam.invoke(FunctionName=os.environ["NEW_VERSION_ARN"],
                       Payload=json.dumps({"body": json.dumps({"items": [{"sku": "TEST", "qty": 1}], "dryRun": True})}))
        body = json.loads(r["Payload"].read())
        if r.get("FunctionError") or body.get("statusCode") != 200:
            status = "Failed"
    except Exception:
        status = "Failed"
    cd.put_lifecycle_event_hook_execution_status(
        deploymentId=event["DeploymentId"],
        lifecycleEventHookExecutionId=event["LifecycleEventHookExecutionId"],
        status=status)
```

O SAM define a ARN da nova versão para o hook pelo modelo (um padrão comum é uma variável de ambiente que referencia `CreateOrderFunction.Version`). O perfil do hook precisa de `lambda:InvokeFunction` na função e de `codedeploy:PutLifecycleEventHookExecutionStatus`.

:::predict Qual hook do CodeDeploy valida a nova versão Lambda antes de desviar qualquer tráfego real?
O hook BeforeAllowTraffic executa verificações pré-tráfego e interrompe o deploy em caso de falha.
:::

:::warning Evitar ignorar códigos de saída diferentes de zero no buildspec
- **Funções de hook que nunca informam um status.** A implantação espera até o hook expirar e então falha. Sempre chame `PutLifecycleEventHookExecutionStatus`, inclusive nos caminhos de erro.
- **Testes de integração contra dados de produção.** Use um estágio de teste com recursos próprios, ou requisições de simulação (dry-run) com marcadores de teste.
- **Relatórios de teste configurados, mas com arquivos na pasta errada.** Os padrões de `base-directory` e `files` precisam bater com os caminhos que o seu executor de testes grava.
- **Nenhum alarme na implantação.** Um canário sem alarmes só adia uma release ruim. Associe alarmes de erro e de latência.
- **Testes que dependem dos dados uns dos outros.** Execuções em paralelo então falham de forma aleatória. Crie e apague os próprios registros de cada teste.
- **Pular testes para economizar tempo.** Acelere com lotes paralelos do CodeBuild.
:::

:::exam-lens Conectar relatórios do CodeBuild aos hooks do CodeDeploy
- Coloque testes unitários, de integração e de fumaça no estágio certo do pipeline.
- Configure as fases do buildspec do CodeBuild e a seção `reports` para resultados de teste e cobertura.
- Use os hooks `BeforeAllowTraffic` e `AfterAllowTraffic` do CodeDeploy para Lambda, e saiba que o hook precisa informar seu status.
- Associe alarmes do CloudWatch para que uma implantação faça rollback automaticamente.
- Use canários do API Gateway para testar uma nova implantação com uma parte do tráfego do estágio.

Pontos principais:

- Automatize testes em cada estágio: unitários no build, de integração após o deploy, de fumaça antes do tráfego de produção.
- O CodeBuild roda os testes definidos no buildspec e publica relatórios JUnit e de cobertura.
- Os hooks do CodeDeploy para Lambda validam uma nova versão antes e depois do tráfego, e informam `Succeeded` ou `Failed`.
- Alarmes durante a troca de tráfego são um teste automatizado de produção, com rollback.
- Canários do API Gateway enviam parte do tráfego de um estágio para uma nova implantação antes da promoção.
:::
