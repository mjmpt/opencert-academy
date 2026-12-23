---
id: dva3-l-1.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: pt-br
title: 'Chamar a AWS pelo código: SDKs, CLI, novas tentativas e resiliência'
summary: Como os SDKs e a CLI assinam e enviam requisições, como funcionam as novas tentativas com backoff exponencial e jitter, e como criar chamadas resilientes à AWS e a serviços de terceiros.
sources:
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - retry
  - backoff
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Programming.Errors.html
  title: Error handling with DynamoDB
  checked: 2026-12-13
  expect:
  - provisionedthroughputexceededexception
  - exponential backoff
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
  title: Configuration and credential file settings (AWS CLI)
  checked: 2026-12-13
  expect:
  - credentials
  - profile
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro documentation overview
  checked: 2026-12-13
  expect:
  - Spec-driven coding
  - generating code, tests
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Carry out a conversation with the Converse API
  checked: 2026-12-13
  expect:
  - Converse API
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-in-scope-services.html
  title: DVA-C03 in-scope AWS services
  checked: 2026-12-13
  expect:
  - Amazon Bedrock AgentCore
  - Amazon Quick
  - Kiro
- url: https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html
  title: Converse (Amazon Bedrock Runtime API Reference)
  checked: 2026-12-13
  expect:
  - modelId
  - stopReason
---

:::brief Retentativas do SDK amplificam throttling transitório em cobranças duplicadas
O job de importação da sua equipe copia 40.000 registros para o Amazon DynamoDB todas as noites. Duas vezes por semana ele para no meio do caminho com `ProvisionedThroughputExceededException`, e uma vez travou por uma hora porque a API de preços de um parceiro parou de responder. O job chama a AWS pelo SDK e o parceiro por HTTP simples. Você precisa fazer as duas chamadas sobreviverem a falhas curtas sem sobrecarregar um serviço que já está com dificuldades.
:::

## Configurar clientes do SDK, retentativas, timeouts e backoff com segurança

### Todo serviço da AWS é uma API HTTPS

Todo serviço da AWS expõe uma API HTTPS. Uma requisição informa uma ação (`PutItem`, `SendMessage`), carrega parâmetros e é **assinada** com credenciais usando a Assinatura Versão 4, para que o serviço saiba qual principal a enviou. Raramente você monta isso à mão:

- Os **SDKs da AWS** (boto3 em Python, JavaScript, Java, .NET, Go e outros) encapsulam a API em objetos da linguagem, assinam as requisições, serializam os dados e fazem novas tentativas.
- A **AWS CLI v2** é uma linha de comando construída sobre as mesmas APIs: `aws <service> <operation> --parameter value`.
- **Ferramentas de infraestrutura**, como o AWS SAM e o CloudFormation, chamam as mesmas APIs por você.

Todos eles procuram credenciais em uma ordem fixa chamada **cadeia de provedores de credenciais** (credential provider chain). Uma cadeia típica verifica primeiro as configurações explícitas no código, depois as variáveis de ambiente, depois os arquivos compartilhados de configuração e credenciais, depois web identity ou SSO e, por fim, as credenciais do papel (role) do contêiner ou da instância. A ordem exata varia um pouco entre os SDKs, e por isso a regra padrão na AWS é: o código não deve conter chaves. Em serviços de computação, o SDK encontra automaticamente as credenciais do papel da função Lambda, da tarefa ECS ou da instância EC2.

### Erros que você precisa diferenciar

| Classe | Exemplos | Tentar de novo? |
|---|---|---|
| Erro do cliente (4xx), a requisição está errada | `ValidationException`, `AccessDeniedException`, `ResourceNotFoundException` | Não. Corrija a requisição. |
| Limitação (throttling) | `ThrottlingException`, `ProvisionedThroughputExceededException`, `TooManyRequestsException` | Sim, com backoff. |
| Erro do servidor (5xx), transitório | `InternalServerError`, `ServiceUnavailable` | Sim, com backoff. |
| Timeouts e conexões encerradas | timeout de leitura, falha de DNS | Sim, se a chamada puder ser repetida com segurança. |

Tentar de novo uma requisição que nunca vai dar certo (uma permissão que falta) desperdiça tempo e cota.

### Backoff exponencial e jitter

Se muitos clientes tentam de novo no mesmo instante, eles voltam a bater no serviço todos juntos. O **backoff exponencial** espera mais a cada tentativa falha (por exemplo 100 ms, 200 ms, 400 ms, 800 ms). O **jitter** adiciona aleatoriedade a cada espera, para que os clientes não tentem em sincronia. A documentação do DynamoDB recomenda backoff exponencial para requisições limitadas, e os SDKs da AWS já fazem isso por você. O comportamento de novas tentativas dos SDKs tem configurações: um **número máximo de tentativas**, um **modo de retry** (por exemplo `standard` ou `adaptive`) e timeouts. O modo `adaptive`, em alguns SDKs, também reduz o ritmo do cliente quando percebe limitação.

Você pode definir isso sem mudar o código. Com variáveis de ambiente ou com o arquivo compartilhado de configuração:

```ini
# ~/.aws/config
[default]
region = eu-west-1
retry_mode = standard
max_attempts = 5
```

E, para um único cliente em Python:

```python
import boto3
from botocore.config import Config

cfg = Config(
    retries={"max_attempts": 6, "mode": "standard"},
    connect_timeout=3,
    read_timeout=10,
)
dynamodb = boto3.client("dynamodb", config=cfg)
```

Defina sempre **timeouts**. Uma chamada sem timeout pode ficar travada por muito tempo e segurar uma thread, uma conexão ou uma invocação do Lambda, que você paga.

### Resiliência para chamadas a terceiros

O SDK faz novas tentativas das chamadas à AWS por você. Para outras dependências HTTP, você aplica as mesmas ideias manualmente:

- **Nova tentativa com backoff exponencial e jitter**, apenas para falhas transitórias, com um máximo pequeno.
- **Timeouts** de conexão e de leitura.
- **Circuit breaker** (disjuntor): depois de um número de falhas consecutivas, o disjuntor "abre" e as chamadas falham imediatamente durante um período de espera, protegendo suas threads e também o serviço com problema. Após o período de espera, ele deixa passar uma chamada de teste ("meio aberto") e fecha de novo se ela der certo.
- **Idempotência**: uma nova tentativa não pode gerar uma segunda cobrança ou um segundo pedido. Envie uma chave de idempotência que o receptor usa para ignorar uma repetição, ou use uma escrita condicional.
- **Fallbacks**: sirva dados em cache ou padrões quando a dependência estiver fora do ar, e coloque em uma fila o trabalho que você não consegue fazer agora.
- **Tratamento de mensagens mortas**: falhas que esgotam as tentativas vão para um lugar onde uma pessoa ou um job possa analisá-las.

### Paginação e lotes

Operações de listagem e de varredura devolvem páginas. A resposta pode incluir um token de continuação (`NextToken`, `LastEvaluatedKey`, `NextContinuationToken`). Um loop que ignora esse token processa silenciosamente apenas a primeira página. Os SDKs oferecem paginadores. Operações em lote, como `BatchWriteItem` (até 25 itens) ou `SendMessageBatch` do SQS (até 10 mensagens), reduzem idas e vindas pela rede, mas podem **falhar parcialmente**: a resposta lista os itens não processados, e você precisa tentar de novo apenas esses.

### Desenvolvimento de código com assistência de IA

Um assistente de código pode rascunhar uma função com base em uma especificação, sugerir completações, explicar código ou propor uma refatoração. Trate cada saída como uma alteração proposta. O desenvolvedor ainda verifica o comportamento, as dependências, as permissões e os achados de segurança antes da mesclagem. Um teste gerado pode ignorar um caso limite se a especificação não o mencionar. Mantenha a especificação e os testes de aceitação no controle de versão para que a revisão compare a alteração com o comportamento esperado.

O Kiro oferece desenvolvimento orientado por especificações. Mantenha requisitos, projeto e tarefas de implementação passíveis de revisão e depois verifique o código gerado com testes e ferramentas de segurança. O Amazon Bedrock Runtime oferece inferência de modelos; o Amazon Bedrock AgentCore dá suporte a aplicações de agentes; o Amazon Quick é uma aplicação de IA gerenciada incluída no escopo. Escolha o serviço conforme a tarefa e os controles de dados.

### Integração de um serviço de IA gerenciado da AWS

Uma aplicação pode invocar modelos gerenciados pelas APIs do Amazon Bedrock Runtime. A aplicação envia uma solicitação a um modelo aprovado e processa a resposta. Mantenha o acesso ao modelo na função IAM da aplicação, escolha o modelo de forma intencional e valide os dados da solicitação e da resposta. A resposta do modelo é uma entrada não confiável. Ela não deve ignorar a autorização nem as regras de negócio.

Por exemplo, um serviço de suporte pode enviar um resumo redigido do chamado para obter uma classificação preliminar e armazenar o resultado para revisão humana. A aplicação deve lidar com limitação de solicitações e erros, enviar apenas os dados necessários e não tratar o texto gerado como uma instrução executável. A API Converse do Bedrock oferece uma interface uniforme de mensagens para os modelos compatíveis.

| Tarefa de desenvolvimento | Uso adequado | Verificação necessária |
| --- | --- | --- |
| Complementação de código | Rascunhar código local repetitivo | Revisar lógica, dependências e permissões |
| Assistência à revisão de código | Sinalizar possíveis defeitos | Confirmar cada achado com o código e os testes |
| Inferência de modelo gerenciado | Classificar ou resumir dados aprovados | Validar o tratamento dos dados e tratar a saída como não confiável |

Erros comuns incluem integrar código gerado sem testes, enviar dados confidenciais sem aprovação da política, conceder permissões IAM amplas à aplicação do modelo e executar diretamente a saída gerada.

```oca-lab
{
  "id": "dva3-l-1-1b-sdk-retry-triage",
  "type": "branch",
  "title": "Diagnosticar retentativas do SDK e cobranças duplicadas",
  "prompt": "Um worker de pagamentos observa picos de ThrottlingException e duas cobranças duplicadas após uma lentidão breve. Escolha o próximo passo.",
  "trademark": "Simulação no navegador baseada na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "start": "retry",
  "nodes": {
    "retry": {
      "prompt": "O worker tenta novamente imediatamente em loop sem espera. O que corrige a tempestade de retentativas com segurança?",
      "choices": [
        {
          "label": "Usar backoff exponencial limitado com jitter e token de idempotência",
          "next": "verify",
          "verdict": "best",
          "outcome": "O tráfego de retentativas se estabiliza e as cobranças duplicadas param",
          "explain": "Backoff com jitter reduz a contenção e chaves de idempotência evitam efeitos duplicados."
        },
        {
          "label": "Dobrar o número máximo de retentativas sem atraso",
          "verdict": "avoid",
          "outcome": "O throttling piora e as escritas duplicadas aumentam",
          "explain": "Retentativas imediatas sobrecarregam ainda mais o endpoint já limitado."
        }
      ]
    },
    "verify": {
      "prompt": "Uma requisição ainda sofre timeout no cliente após o servidor confirmar a escrita. Como confirmar o estado?",
      "choices": [
        {
          "label": "Repetir com a mesma chave de idempotência para o servidor deduplicar",
          "verdict": "best",
          "outcome": "O servidor retorna o resultado existente sem cobrar duas vezes",
          "explain": "A idempotência garante retentativas seguras quando o retorno de rede é incerto."
        },
        {
          "label": "Gerar um novo ID de pedido a cada tentativa",
          "verdict": "avoid",
          "outcome": "Cada retentativa cria uma cobrança separada",
          "explain": "Trocar a chave anula a deduplicação no servidor."
        }
      ]
    }
  }
}
```

## Combinar retentativas com jitter e chaves de idempotência

Um manipulador de suporte recebe um ID de modelo aprovado e um resumo do chamado que a etapa de redação já sanitizou. A chamada retorna um rascunho na mesma solicitação. Verifique `stopReason` e encaminhe o texto para revisão humana antes de usá-lo. A saída do modelo continua sendo conteúdo não confiável.

```python
import boto3


def summarize_ticket(approved_model_id: str, sanitized_ticket: str) -> str:
    runtime = boto3.client("bedrock-runtime")
    response = runtime.converse(
        modelId=approved_model_id,
        messages=[{
            "role": "user",
            "content": [{"text": f"Summarize this support ticket in one sentence: {sanitized_ticket}"}],
        }],
        inferenceConfig={"maxTokens": 128},
    )

    stop_reason = response["stopReason"]
    if stop_reason != "end_turn":
        raise ValueError(f"Review incomplete model response: {stop_reason}")

    message = response["output"]["message"]
    draft = "".join(
        block["text"] for block in message["content"] if "text" in block
    ).strip()
    return draft
```


Corrija a importação noturna em três passos.

1. **Deixe o SDK tentar de novo nas limitações.** Aumente `max_attempts` e use o modo `standard`. Se o DynamoDB continuar limitando depois disso, a correção real é a capacidade (veja as lições sobre DynamoDB), e não mais tentativas.
2. **Trate as falhas parciais de lote.** `BatchWriteItem` pode devolver `UnprocessedItems`. Repita com backoff até a lista ficar vazia:

```python
import random
import time

def write_all(client, table, items):
    request = {table: [{"PutRequest": {"Item": i}} for i in items]}
    delay = 0.1
    while request:
        resp = client.batch_write_item(RequestItems=request)
        request = resp.get("UnprocessedItems") or {}
        if request:
            time.sleep(delay + random.uniform(0, delay))  # jitter
            delay = min(delay * 2, 5)                      # exponential, capped
```

3. **Proteja a chamada ao parceiro.** Envolva a requisição HTTP com um timeout, uma nova tentativa limitada e um circuit breaker. Um disjuntor mínimo precisa apenas de um contador de falhas e de um registro de tempo:

```python
import time
import requests

class Breaker:
    def __init__(self, limit=5, cooldown=30):
        self.limit, self.cooldown = limit, cooldown
        self.failures, self.opened_at = 0, 0.0

    def call(self, url):
        if self.failures >= self.limit and time.time() - self.opened_at < self.cooldown:
            raise RuntimeError("circuit open: skipping call")
        try:
            r = requests.get(url, timeout=(3, 10))
            r.raise_for_status()
            self.failures = 0
            return r.json()
        except requests.RequestException:
            self.failures += 1
            self.opened_at = time.time()
            raise
```

Com o circuito aberto, o job grava o registro em uma fila de "tentar depois" em vez de esperar. A importação termina, e os preços que falharam são processados de manhã.

Para verificar quais credenciais a CLI vai usar quando você investiga um "access denied" em um script, execute `aws sts get-caller-identity`. Ele mostra a conta e o ARN do principal que a cadeia do SDK resolveu, que é a forma mais rápida de ver se o job roda com o papel que você imagina.

:::predict Por que adicionar jitter ao backoff exponencial ajuda durante um breve evento de throttling?
O jitter espalha as retentativas no tempo para evitar que todos os clientes retornem ao mesmo tempo e agravem a sobrecarga.
:::

:::warning Evitar retentativas ilimitadas em escritas não idempotentes
- **Tentar de novo tudo.** `AccessDeniedException` e `ValidationException` vão falhar de novo. Tente novamente apenas limitações, erros 5xx e erros de rede.
- **Novas tentativas sem backoff.** Um loop de repetição apertado transforma uma lentidão curta em uma indisponibilidade, porque todos os clientes atacam o serviço ao mesmo tempo.
- **Ausência de timeouts.** Uma dependência travada deixa seu Lambda parado até o tempo limite total, e você paga pela espera.
- **Ignorar `UnprocessedItems` ou tokens de paginação.** O job informa sucesso enquanto faltam dados.
- **Colocar chaves de acesso no código** ou em uma imagem de contêiner. Use papéis e a cadeia de credenciais, e guarde as chaves locais em perfis de `~/.aws/credentials`.
- **Repetir cegamente chamadas não idempotentes.** Um "cobrar cartão" repetido pode cobrar duas vezes. Use chaves de idempotência.
:::

:::exam-lens Diagnosticar throttling, timeouts e tempestades de retentativas
- Escolha backoff exponencial com jitter para limitações, e saiba que os SDKs já fazem novas tentativas por padrão.
- Diferencie erros que devem ser repetidos (limitação, 5xx) de erros que devem ser corrigidos (4xx de autorização e de validação).
- Reconheça o circuit breaker como o padrão para uma dependência de terceiros que falha, e a fila de mensagens mortas para trabalho que continua falhando.
- Explique a cadeia de provedores de credenciais e por que papéis são melhores do que chaves embutidas.
- Trate paginação e falhas parciais de lote corretamente no código.

Pontos principais:

- Os SDKs e a CLI assinam as chamadas à API e encontram credenciais por meio de uma cadeia de provedores.
- Tente de novo limitações e erros transitórios com backoff exponencial e jitter. Não tente de novo erros de autorização ou de validação.
- Defina timeouts e um número máximo de tentativas em todo cliente.
- Use circuit breakers, fallbacks e chaves de idempotência nas chamadas a terceiros.
- Faça loop pelos tokens de paginação e pelo `UnprocessedItems` das chamadas em lote.
:::
