---
id: dva3-l-3.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
- dva3-3.1
lang: pt-br
title: 'Testando em ambientes de desenvolvimento: SAM local, versões e aliases do Lambda, estágios do API Gateway'
summary: 'Teste o código antes da produção: execute funções Lambda e APIs localmente com a SAM CLI, use eventos de teste e mocks, e separe os ambientes com versões e aliases do Lambda e estágios e variáveis de estágio do API Gateway.'
sources:
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-using-invoke.html
  title: Introduction to testing with sam local invoke
  checked: 2026-12-13
  expect:
  - sam local invoke
  - event
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/using-sam-cli-local-start-api.html
  title: Introduction to testing with sam local start-api
  checked: 2026-12-13
  expect:
  - sam local start-api
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-versions.html
  title: Manage Lambda function versions
  checked: 2026-12-13
  expect:
  - $latest
  - version
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Create an alias for a Lambda function
  checked: 2026-12-13
  expect:
  - alias
  - weight
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/stage-variables.html
  title: Use stage variables for a REST API in API Gateway
  checked: 2026-12-13
  expect:
  - stage variable
---

:::brief Bug chega ao staging porque os testes pularam o roteamento por alias
Um desenvolvedor muda a lógica de desconto em uma função de pedidos. Hoje, o único jeito de testar é implantar na conta compartilhada de desenvolvimento e clicar pelo aplicativo, o que leva dez minutos a cada tentativa. Duas vezes neste mês, uma mudança não testada chegou à função que recebe o tráfego de produção, porque todos implantavam em `$LATEST`. O líder da equipe abre um chamado: os desenvolvedores precisam testar localmente com eventos realistas, cada ambiente deve chamar a sua própria versão do código, e a API deve direcionar o tráfego de dev, test e prod para a função correspondente sem código separado. Esta lição mostra as ferramentas para isso.
:::

## Testar localmente com SAM CLI, versões/aliases Lambda e estágios API

### Níveis de teste para código serverless

- **Testes unitários** executam a lógica do handler com chamadas à AWS simuladas (por exemplo `botocore.stub.Stubber` ou `moto` em Python, `aws-sdk-client-mock` em JavaScript). São rápidos e rodam a cada commit.
- **Testes de integração locais** executam a função em um contêiner parecido com o Lambda usando a SAM CLI, com eventos de exemplo, e opcionalmente com recursos reais de desenvolvimento.
- **Testes de integração na nuvem** chamam a API ou a função implantada em um estágio de dev ou test, porque alguns comportamentos (permissões do IAM, mapeamentos de origem de eventos, acesso à VPC, cotas de serviço) só aparecem na AWS.

A prova espera que você saiba qual ferramenta serve a cada nível, e que a emulação local não testa políticas do IAM.

### Testando localmente com a SAM CLI

- `sam local invoke` executa uma função uma vez em um contêiner Docker que imita o runtime do Lambda, com um arquivo de evento (`-e event.json`) e substituições de variáveis de ambiente (`--env-vars env.json`).
- `sam local generate-event` cria eventos de exemplo para muitas origens, por exemplo `sam local generate-event s3 put` ou `sam local generate-event apigateway aws-proxy`, que depois você edita.
- `sam local start-api` roda um servidor HTTP local que direciona as requisições para suas funções como o API Gateway faria, para você testar com `curl` ou um navegador. Em runtimes interpretados, as mudanças de código são lidas sem reiniciar o servidor.
- `sam local start-lambda` expõe um endpoint local que o SDK ou a AWS CLI pode chamar como se fosse o serviço Lambda, o que combina com testes automatizados.
- `sam sync --watch` envia mudanças de código para uma stack de dev na nuvem em poucos segundos, uma forma rápida de testar com recursos reais (somente em stacks de desenvolvimento, nunca em produção).

As execuções locais usam as credenciais do seu perfil quando o código chama a AWS, então a função pode acessar recursos reais. Aponte os testes locais para recursos de desenvolvimento.

### Versões do Lambda

Quando você **publica uma versão**, o Lambda tira um instantâneo do código e da configuração da função e lhe atribui um número (1, 2, 3). Uma versão publicada é imutável. `$LATEST` é a cópia editável e não publicada. Cada versão tem seu próprio ARN (`arn:aws:lambda:region:account:function:orders:7`), então um cliente que chama a versão 7 sempre recebe o mesmo código.

### Aliases do Lambda

Um **alias** é um ponteiro com nome para uma versão, por exemplo `dev`, `test` e `prod`, com ARN próprio (`arn:aws:lambda:region:account:function:orders:prod`). Origens de eventos, integrações do API Gateway e outros serviços devem chamar um alias, nunca `$LATEST`. Promover uma versão significa atualizar o alias para uma nova versão; fazer rollback significa apontá-lo de volta. Um alias também pode ter uma **configuração de roteamento ponderado**: enviar, por exemplo, 90 por cento das invocações para a versão 7 e 10 por cento para a versão 8. Essa é a base das implantações canário (tratadas nas lições de CI/CD). As permissões de um alias são separadas: uma política de recurso que permite ao API Gateway chamar `orders:prod` não permite chamar `orders:dev`.

### Estágios e variáveis de estágio do API Gateway

Uma **implantação** de uma REST API é um instantâneo da configuração da API, e um **estágio** (`dev`, `test`, `prod`) é uma referência com nome a uma implantação, com URL, configurações, logs, limitação de taxa e cache próprios. **Variáveis de estágio** são pares nome-valor associados a um estágio, como variáveis de ambiente da API. Uma integração com o Lambda pode usar uma variável de estágio no ARN da função, por exemplo `arn:aws:lambda:eu-west-1:111122223333:function:orders:${stageVariables.lambdaAlias}`, então o estágio `dev` chama o alias `dev` e o estágio `prod` chama o alias `prod` com uma única definição de API. O API Gateway precisa de permissão em cada alias que chama.

### Como as peças se correspondem

| Preocupação do ambiente | Lambda | API Gateway |
|---|---|---|
| Instantâneo imutável | Versão publicada | Implantação |
| Ponteiro com nome por ambiente | Alias (`dev`, `prod`) | Estágio (`dev`, `prod`) |
| Configurações por ambiente | Variáveis de ambiente por versão | Variáveis de estágio, configurações do estágio |
| Troca gradual de tráfego | Alias ponderado | Release canário em um estágio |
| Rollback | Apontar o alias para a versão anterior | Apontar o estágio para a implantação anterior |

### Dados de teste e mocks

O API Gateway pode devolver **integrações simuladas** (uma resposta sem nenhum backend), útil para equipes de front-end antes de o backend existir. Para dados, use tabelas ou buckets separados por ambiente (nomeados pelo parâmetro `Stage` do modelo), preenchidos com registros sintéticos, nunca cópias de dados pessoais de produção.

## Promover versões imutáveis em vez de apontar aliases para $LATEST

O desenvolvedor testa a mudança de desconto localmente:

```bash
sam build
sam local generate-event apigateway aws-proxy --method POST --path /orders \
  --body '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}' > events/create.json
sam local invoke CreateOrderFunction -e events/create.json --env-vars env.dev.json
```

O `env.dev.json` aponta a função para a tabela de desenvolvimento:

```json
{ "CreateOrderFunction": { "TABLE_NAME": "orders-dev", "STAGE": "dev" } }
```

Depois, a API inteira roda localmente para um teste manual rápido:

```bash
sam local start-api --env-vars env.dev.json
curl -X POST http://127.0.0.1:3000/orders -d '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}'
```

Os testes unitários simulam o DynamoDB, então rodam em milissegundos no pipeline. Depois do merge, o pipeline implanta e publica uma versão, e então move os aliases:

```bash
aws lambda publish-version --function-name orders --description "discount fix"
# returns "Version": "8"
aws lambda update-alias --function-name orders --name dev --function-version 8
# after tests pass in dev and test:
aws lambda update-alias --function-name orders --name prod --function-version 8
```

No lado da API, o estágio `dev` tem a variável de estágio `lambdaAlias=dev` e o estágio `prod` tem `lambdaAlias=prod`. A URI de integração usa `${stageVariables.lambdaAlias}`, e a equipe concede ao API Gateway permissão para invocar cada alias:

```bash
aws lambda add-permission --function-name "orders:prod" \
  --statement-id apigw-prod --action lambda:InvokeFunction \
  --principal apigateway.amazonaws.com \
  --source-arn "arn:aws:execute-api:eu-west-1:111122223333:a1b2c3d4e5/prod/POST/orders"
```

Se a versão 8 se comportar mal em prod, `update-alias --function-version 7` faz o rollback em segundos, sem um novo build.

:::predict Por que um estágio de produção do API Gateway deve apontar para um alias de versão publicada em vez de `$LATEST`?
Versões publicadas são imutáveis, oferecendo roteamento previsível e rollback instantâneo.
:::

:::warning Evitar editar $LATEST diretamente durante a validação
- **Apontar integrações para `$LATEST`.** Qualquer implantação muda o comportamento da produção. Use aliases.
- **Esperar que os testes locais detectem problemas de IAM.** As execuções locais usam as suas próprias credenciais. Teste as permissões em um estágio de dev implantado.
- **Esquecer a permissão de cada alias.** O API Gateway devolve erro 500 ("invalid permissions") quando a variável de estágio aponta para um alias que ele não pode invocar.
- **Editar uma versão publicada.** Versões são imutáveis. Altere `$LATEST` e publique uma nova versão.
- **Usar dados de produção em dev.** Use dados sintéticos e recursos separados por estágio.
- **Reimplantar a API sem reimplantar o estágio.** Mudanças em REST API só entram em vigor depois que você cria uma implantação para o estágio.
:::

:::exam-lens Distinguir versões imutáveis de aliases mutáveis na Lambda
- Escolha o comando da SAM CLI para testar localmente uma função (`sam local invoke`) ou uma API (`sam local start-api`), e saiba gerar eventos.
- Explique versões versus aliases do Lambda, e use aliases para ambientes e rollback.
- Use estágios e variáveis de estágio do API Gateway para direcionar cada estágio a um alias do Lambda.
- Saiba quando usar mocks (testes unitários, integrações simuladas do API Gateway) e quando é preciso um ambiente de teste implantado.
- Reconheça os aliases ponderados como a forma de testar uma nova versão com uma parte do tráfego.

Pontos principais:

- Teste em camadas: testes unitários com mocks, execuções locais com a SAM CLI, depois os estágios de dev e test implantados.
- `sam local invoke`, `generate-event`, `start-api` e `start-lambda` cobrem os testes locais.
- Uma versão do Lambda é um instantâneo imutável; um alias é um ponteiro móvel, com escopo de permissão, para uma ou duas versões.
- Estágios do API Gateway apontam para implantações, e variáveis de estágio permitem que uma mesma API chame um alias diferente em cada estágio.
- Promoção e rollback são atualizações de alias e de estágio, não reconstruções.
:::
