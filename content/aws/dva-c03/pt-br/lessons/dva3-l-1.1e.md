---
id: dva3-l-1.1e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: pt-br
title: Criar APIs com o Amazon API Gateway
summary: APIs REST versus HTTP, integração proxy com Lambda, validação de requisições, mapeamento e substituição de códigos de status, limitação de taxa, planos de uso e CORS.
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
  title: Choose between REST APIs and HTTP APIs (Amazon API Gateway)
  checked: 2026-12-13
  expect:
  - http api
  - rest api
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-lambda-proxy-integrations.html
  title: Lambda proxy integrations in API Gateway
  checked: 2026-12-13
  expect:
  - statuscode
  - body
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-method-request-validation.html
  title: Request validation for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - validat
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-api-usage-plans.html
  title: Usage plans and API keys for REST APIs
  checked: 2026-12-13
  expect:
  - usage plan
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/how-to-cors.html
  title: CORS for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cors
---

:::brief Uma API REST pública precisa limitar abusos e autorizar tokens
A equipe do aplicativo móvel precisa de uma API pública para produtos e pedidos. A versão um devolve tudo o que o back-end devolve, e a primeira semana trouxe três problemas: corpos JSON malformados derrubavam a função Lambda, um parceiro inundou a API de requisições e deixou todo mundo lento, e o front-end web não conseguia chamar a API pelo navegador por causa de um erro de CORS. Você é responsável pela camada da API e precisa corrigir os três problemas sem reescrever o back-end.
:::

## Configurar integrações, estágios, throttling e autenticação no API Gateway

### O que o API Gateway faz

O Amazon API Gateway é uma porta de entrada gerenciada para APIs. Ele recebe requisições HTTPS, autentica e limita a taxa delas, valida e transforma as requisições e as encaminha para um back-end: uma função Lambda, um endpoint HTTP, outro serviço da AWS ou um recurso da VPC por meio de uma integração privada. Ele escala sozinho, e você não gerencia servidores.

O API Gateway oferece vários tipos de API:

| Tipo | Observações |
|---|---|
| **API REST** | Conjunto completo de recursos: validação de requisições, modelos de mapeamento de requisição e resposta, chaves de API e planos de uso, políticas de recurso, cache, implantação canary, AWS WAF, APIs privadas |
| **API HTTP** | Mais simples e mais barata, com latência menor, autorizadores JWT e CORS embutidos, menos recursos |
| **API WebSocket** | Comunicação bidirecional para chats e painéis em tempo real |

A prova dá mais peso às APIs REST por causa da profundidade delas, mas você precisa saber que uma API HTTP é a escolha certa quando você só precisa de um proxy rápido para o Lambda ou para HTTP com autorização JWT, e não precisa de planos de uso, cache ou validação de requisições.

### Recursos, métodos e integrações

Uma API REST é uma árvore de **recursos** (`/orders`, `/orders/{id}`) com **métodos** (`GET`, `POST`). Cada método tem uma **requisição do método** (o que o cliente envia), uma **requisição de integração** (o que é enviado ao back-end), uma **resposta de integração** e uma **resposta do método** (o que o cliente recebe de volta).

Tipos de integração:

- **Proxy Lambda (`AWS_PROXY`)**: a requisição inteira é passada para a função como um evento (cabeçalhos, caminho, query string, corpo). A função precisa devolver um objeto JSON com `statusCode`, `headers` e `body` (uma string). É a opção mais simples e mais comum. Como a função monta a resposta completa, o API Gateway faz pouca transformação.
- **Lambda personalizado (não proxy)**: você define modelos de mapeamento que moldam a requisição e a resposta com a Velocity Template Language (VTL).
- **Proxy HTTP e HTTP personalizado**: para back-ends web já existentes.
- **Integração com serviço da AWS**: chama uma API da AWS diretamente, por exemplo gravar um item no DynamoDB ou enviar uma mensagem ao SQS, sem uma função Lambda no meio.
- **Mock**: o API Gateway responde por si mesmo, útil no início do trabalho de front-end e em testes.

### Validação de requisições

Uma API REST pode verificar as requisições **antes** de invocar o back-end. Você define um **modelo** (um JSON Schema) para o corpo e marca as query strings ou cabeçalhos obrigatórios. Um validador de requisições rejeita as requisições inválidas com `400 Bad Request`, e o seu Lambda nunca é invocado, o que economiza custo e evita entradas malformadas. Ative isso por método com "validar corpo" e "validar parâmetros de query string e cabeçalhos".

### Transformações e códigos de status

Nas integrações não proxy, os **modelos de mapeamento** podem mudar o formato de uma requisição ou de uma resposta: renomear campos, adicionar valores do contexto ou achatar o JSON. As **respostas de gateway** personalizam as respostas de erro que o próprio API Gateway produz (por exemplo `403` para uma chave ausente, `429` para limitação de taxa, `504` para timeout de integração). Na resposta de integração, você pode mapear os resultados ou erros do back-end para códigos HTTP específicos, e é assim que se substitui um código de status (transformar um `200` do back-end que traz um erro em `404`, por exemplo). Com o proxy Lambda, a própria função define o código de status no objeto que devolve.

### Limitação de taxa, chaves de API e planos de uso

O API Gateway limita a taxa em vários níveis: no nível da conta por região (a página de cotas lista 10.000 requisições por segundo, mais uma capacidade de pico pelo algoritmo de balde de tokens), nas configurações por estágio ou por método, e por cliente com planos de uso. Um **plano de uso** define a limitação de taxa (taxa e pico) e a cota (requisições por dia, semana ou mês) e os associa a **chaves de API**. As chaves de API identificam e medem um cliente. Elas **não** são um mecanismo de segurança para autenticação. Para isso use IAM, Cognito ou um autorizador Lambda (veja as lições de segurança). Clientes que ultrapassam os limites recebem `429 Too Many Requests`.

### CORS

Os navegadores bloqueiam uma página web que chama uma API de outra origem, a menos que a API diga que isso é permitido. Isso é o **CORS (compartilhamento de recursos entre origens)**. Para uma chamada com um cabeçalho personalizado ou com tipo de conteúdo JSON, o navegador envia primeiro uma requisição de **verificação prévia** (preflight) com o método `OPTIONS`. A API precisa responder com `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods` e `Access-Control-Allow-Headers`. No API Gateway você ativa o CORS no recurso, o que adiciona um método `OPTIONS` (integração mock) nas APIs REST. Com uma integração proxy Lambda, a resposta **real** (`GET`, `POST`) também precisa incluir o cabeçalho `Access-Control-Allow-Origin`, porque o proxy não o adiciona. As APIs HTTP têm uma configuração de CORS que faz isso.

**Esquecer de reimplantar.** Mudanças em uma API REST só valem depois que você cria uma **implantação** em um estágio.

```oca-walkthrough
{
  "id": "dva3-l-1-1e-apigw-lifecycle",
  "mode": "flow",
  "platform": "Amazon API Gateway",
  "title": "Acompanhar uma solicitação POST /orders em uma API REST do API Gateway",
  "caption": "Esta API REST usa um autorizador JWT, validação de solicitações e integração com o Lambda.",
  "trademark": "Diagrama ilustrativo baseado na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "nodes": [
    {
      "id": "client",
      "label": "Client",
      "sub": "Requisição HTTPS"
    },
    {
      "id": "auth",
      "label": "Authorizer",
      "sub": "JWT / orders.write"
    },
    {
      "id": "throttle",
      "label": "Stage & Throttle",
      "sub": "Limites de taxa e rajada"
    },
    {
      "id": "backend",
      "label": "Integration",
      "sub": "Lambda ou HTTP"
    }
  ],
  "steps": [
    {
      "label": "1. Receber requisição HTTPS",
      "note": "O API Gateway encerra TLS e encontra a rota e método configurados.",
      "activeNodes": [
        "client"
      ]
    },
    {
      "label": "2. Avaliar autorização",
      "note": "Para POST /orders, o autorizador JWT valida o token. Um token expirado retorna 401. Um token válido sem o escopo obrigatório orders.write retorna 403.",
      "activeNodes": [
        "auth"
      ]
    },
    {
      "label": "3. Aplicar throttling e validação",
      "note": "Com a validação ativada, um corpo inválido pode retornar 400. Solicitações acima do limite podem receber 429. Essas falhas acontecem antes da integração com o Lambda.",
      "activeNodes": [
        "throttle"
      ]
    },
    {
      "label": "4. Invocar integração backend",
      "note": "Requisições autorizadas invocam a Lambda ou endpoint HTTP e mapeiam a resposta.",
      "activeNodes": [
        "backend"
      ]
    }
  ]
}
```

## Tratar erros de backend, cabeçalhos CORS e validação de requisições

Um manipulador proxy Lambda que devolve códigos de status e cabeçalhos CORS corretos:

```python
import json

def handler(event, context):
    try:
        body = json.loads(event.get("body") or "{}")
        order_id = save_order(body)           # your business code
        status, payload = 201, {"orderId": order_id}
    except KeyError as e:
        status, payload = 400, {"error": f"missing field {e}"}
    return {
        "statusCode": status,
        "headers": {
            "Content-Type": "application/json",
            "Access-Control-Allow-Origin": "https://shop.example.com",
        },
        "body": json.dumps(payload),     # body must be a string
    }
```

Um objeto devolvido sem `statusCode`, ou com `body` como dicionário em vez de string, faz o API Gateway responder `502 Bad Gateway` ("malformed Lambda proxy response"). Esse é um sintoma clássico da prova.

Defina o modelo do corpo e ative a validação (trecho de extensão OpenAPI, aceito pelo SAM e pelo CloudFormation):

```yaml
x-amazon-apigateway-request-validators:
  all:
    validateRequestBody: true
    validateRequestParameters: true
x-amazon-apigateway-request-validator: all
components:
  schemas:
    NewOrder:
      type: object
      required: [sku, quantity]
      properties:
        sku:      {type: string}
        quantity: {type: integer, minimum: 1}
```

Limite o parceiro que inunda a API com um plano de uso, usando a AWS CLI v2:

```bash
aws apigateway create-usage-plan --name partner-a \
  --throttle burstLimit=50,rateLimit=20 \
  --quota limit=100000,period=MONTH \
  --api-stages apiId=a1b2c3d4e5,stage=prod

aws apigateway create-api-key --name partner-a-key --enabled
aws apigateway create-usage-plan-key --usage-plan-id "$PLAN_ID" \
  --key-id "$KEY_ID" --key-type API_KEY
```

O método precisa ter "chave de API obrigatória" ativada, e o cliente envia a chave no cabeçalho `x-api-key`. Depois dessas mudanças: os corpos malformados param no gateway com `400`, o parceiro recebe `429` quando passa do seu plano, e a verificação prévia do navegador tem sucesso.

Quando o back-end é apenas uma gravação em tabela, uma **integração com serviço da AWS** pode eliminar a função Lambda: a requisição de integração mapeia o corpo JSON para uma chamada `PutItem` do DynamoDB, e o API Gateway assume um papel que permite `dynamodb:PutItem`. Menos partes significam menos latência e menos custo, ao preço de modelos VTL mais difíceis de testar.

:::predict Se o API Gateway retorna 403 ou 401 antes de invocar a Lambda, onde verificar primeiro?
Verifique o autorizador do API Gateway, política de recurso, chave do plano de uso ou permissões IAM antes de investigar o código da função.
:::

:::warning Evitar expor funções Lambda sem verificações explícitas de autorização
- **Devolver o formato de proxy errado.** Um `statusCode` ausente ou um `body` que não é string causa `502`. Devolva `json.dumps(payload)`.
- **CORS apenas no `OPTIONS`.** O navegador ainda bloqueia a resposta real se a função não enviar `Access-Control-Allow-Origin`.
- **Usar chaves de API como autenticação.** Qualquer pessoa pode copiar uma chave. Combine com IAM, Cognito ou um autorizador Lambda.
- **Validar somente dentro do Lambda.** Você paga por cada chamada inválida. Valide no gateway.
- **Ignorar o timeout do gateway.** A integração tem um tempo máximo. Jobs longos devem responder `202 Accepted` e terminar de forma assíncrona (fila, Step Functions).
- **Escolher API REST quando uma API HTTP basta**, ou o contrário: não é possível adicionar planos de uso ou validação de requisições a uma API HTTP.
:::

:::exam-lens Distinguir APIs REST de HTTP e comportamentos de autorizadores
- Escolha API REST, HTTP ou WebSocket pelos recursos exigidos.
- Conheça o formato de resposta do proxy Lambda e o sintoma `502` de uma resposta malformada.
- Use validação de requisições com modelos para rejeitar entradas inválidas no gateway, e modelos de mapeamento ou respostas de integração para transformar dados e substituir códigos de status.
- Aplique planos de uso, chaves de API e limitação de taxa para proteger um back-end, e saiba que chaves não são autenticação.
- Corrija erros de CORS com os cabeçalhos certos tanto na verificação prévia quanto na resposta real.

Pontos principais:

- O API Gateway protege os back-ends com autenticação, limitação de taxa, validação e transformação.
- APIs REST têm mais recursos; APIs HTTP são mais baratas e mais simples.
- O proxy Lambda repassa a requisição bruta e espera `statusCode`, `headers` e um `body` em string.
- Modelos e validadores devolvem `400` antes de o back-end rodar.
- Planos de uso medem e limitam clientes por meio de chaves de API, que não autenticam.
- O CORS precisa de cabeçalhos corretos na verificação prévia e na resposta real.
:::
