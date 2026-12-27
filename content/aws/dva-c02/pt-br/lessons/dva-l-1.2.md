---
id: dva-l-1.2
exam: dva-c02
lang: pt-br
title: "Configurar funções do AWS Lambda"
summary: "Handler, runtime, memória, timeout, variáveis de ambiente, layers, versões e aliases, extensões e papéis de execução, com os limites documentados."
---

## Cenário

Um desenvolvedor implanta uma nova função de redimensionamento de imagens. Ela funciona com uma foto de teste de 3 MB, depois dá timeout em uma foto de 40 MB, lê o banco de dados errado no ambiente de homologação porque a string de conexão está fixa no código, e falha com "access denied" quando grava o resultado no S3. Em uma revisão de código, você percorre cada configuração que uma função Lambda tem e verifica qual delas resolve cada sintoma.

## O que você precisa saber

### As peças de uma função

Uma função AWS Lambda é o seu código mais a sua configuração. As principais configurações:

- **Runtime**: o ambiente de linguagem, por exemplo Python, Node.js, Java, .NET, Ruby ou um runtime personalizado. Escolha uma versão suportada e atual.
- **Handler**: o ponto de entrada que o Lambda chama, escrito como arquivo e função, por exemplo `app.handler` (arquivo `app.py`, função `handler`). Um texto de handler errado gera o erro "unable to import module" ou "handler not found".
- **Arquitetura**: `x86_64` ou `arm64`. A arquitetura Arm (Graviton) costuma ser mais barata por unidade de trabalho, se as suas dependências a suportarem.
- **Memória**: de 128 MB a 10.240 MB, em passos de 1 MB. O Lambda fornece poder de CPU proporcional à memória, e uma função com 1.769 MB tem o equivalente a uma vCPU. Aumentar a memória por si só não garante mais largura de banda de rede.
- **Timeout**: por quanto tempo uma invocação pode rodar. A página de cotas lista um máximo de 1.800 segundos (30 minutos) por invocação de uma Lambda Event Function sob demanda. O padrão de uma função nova é curto (3 segundos no console), por isso jobs longos falham até que você aumente o valor. Defina apenas o necessário. Um limite protege você de pagar por uma chamada travada.
- **Armazenamento efêmero (`/tmp`)**: 512 MB por padrão, configurável até 10.240 MB. Ele é local a um ambiente de execução, não é compartilhado nem durável.
- **Papel de execução (execution role)**: o papel do IAM que a função assume. Ele dá à função as permissões para chamar serviços da AWS. Ele também precisa da permissão para gravar logs no CloudWatch Logs, que a política básica de execução fornece.
- **Política baseada em recurso**: controla **quem pode invocar** a função (por exemplo o S3 ou o API Gateway). Não a confunda com o papel de execução, que controla **o que a função pode fazer**.

### Variáveis de ambiente

As variáveis de ambiente guardam configuração separada do código: um nome de tabela, um nível de log, um nome de estágio. Juntas, são limitadas a 4 KB por função. O Lambda as criptografa em repouso com uma chave gerenciada pela AWS por padrão, e você pode escolher uma **chave KMS gerenciada pelo cliente** para mais controle. Para segredos, como senhas, uma variável de ambiente não é o melhor lugar, porque qualquer pessoa com acesso de leitura à configuração pode vê-la. Guarde os segredos no AWS Secrets Manager ou no SSM Parameter Store e busque-os na inicialização (veja as lições de segurança). Ler a configuração do ambiente permite que o mesmo pacote rode em desenvolvimento, teste e produção.

### Pacote de implantação: ZIP ou imagem de contêiner

Você implanta o código como um **arquivo .zip** (50 MB compactado quando enviado diretamente, 250 MB descompactado incluindo layers) ou como uma **imagem de contêiner** do Amazon ECR (até 10 GB). Use uma imagem para dependências grandes, como bibliotecas de machine learning, ou quando sua equipe já constrói contêineres. Arquivos zip maiores passam pelo S3.

### Layers

Uma **layer** é um arquivo zip com bibliotecas, um runtime personalizado ou outros arquivos, que você anexa às funções. Ela é extraída em `/opt`. Uma função pode usar até cinco layers. As layers mantêm o pacote da função pequeno, permitem que muitas funções compartilhem a mesma dependência e deixam você atualizar uma biblioteca em um único lugar. Cada versão da função aponta para uma **versão** específica da layer, então anexar uma nova versão de layer exige uma nova configuração da função.

### Versões e aliases

Toda função tem `$LATEST`, que você pode editar. **Publicar uma versão** cria um instantâneo imutável do código e da configuração, com um número (1, 2, 3). Um **alias** é um ponteiro nomeado para uma versão, como `prod` ou `staging`. As fontes de eventos e os chamadores usam o ARN do alias, então você promove uma release movendo o alias sem mudar nenhum chamador. Um alias pode dividir o tráfego entre duas versões por **pesos**, por exemplo 90% para a versão 5 e 10% para a versão 6, o que dá uma implantação canary.

### Extensões

As **extensões do Lambda** rodam ao lado da sua função no mesmo ambiente para integrar ferramentas de monitoramento, segurança ou configuração, por exemplo uma layer que envia telemetria ou guarda segredos em cache. Elas iniciam na fase de inicialização (init) e podem rodar durante e depois da invocação.

### Gatilhos e destinos

Um **gatilho** é o que invoca a função: API Gateway, S3, SQS, EventBridge, um stream e muitos outros. Os **destinos** enviam o resultado de uma invocação assíncrona, sucesso ou falha, para outro serviço (coberto na lição de tratamento de erros).

## Como funciona na prática

Corrija os três sintomas do cenário.

1. **Timeout e memória.** Fotos grandes precisam de CPU e de tempo. Aumente a memória (o que também aumenta a CPU) e o timeout, e depois meça. Configurar 2.048 MB e um timeout de 60 segundos é uma primeira tentativa típica.
2. **Configuração por ambiente.** Substitua o nome fixo do banco de dados por uma variável de ambiente.
3. **Permissão.** Adicione ao **papel de execução** uma instrução que permita `s3:PutObject` no prefixo do bucket de saída.

Com a AWS CLI v2:

```bash
aws lambda update-function-configuration \
  --function-name image-resize \
  --memory-size 2048 --timeout 60 \
  --environment 'Variables={TABLE_NAME=thumbs-staging,LOG_LEVEL=INFO}'

aws lambda publish-version --function-name image-resize --description "resize v6"

aws lambda create-alias --function-name image-resize \
  --name prod --function-version 5

# envia 10 por cento do tráfego de prod para a versão 6
aws lambda update-alias --function-name image-resize --name prod \
  --function-version 5 \
  --routing-config 'AdditionalVersionWeights={"6"=0.1}'
```

A política adicionada ao papel:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::photo-uploads/*"
  },{
    "Effect": "Allow",
    "Action": ["s3:PutObject"],
    "Resource": "arn:aws:s3:::photo-thumbs/*"
  }]
}
```

No código, leia o ambiente uma vez, fora do handler, para que um ambiente já aquecido o reutilize:

```python
import os, boto3

TABLE = os.environ["TABLE_NAME"]           # lido uma vez por ambiente
dynamodb = boto3.resource("dynamodb")      # clientes criados fora do handler
table = dynamodb.Table(TABLE)

def handler(event, context):
    # somente trabalho por invocação
    return {"remaining_ms": context.get_remaining_time_in_millis()}
```

O objeto `context` expõe o nome da função, a versão, o id da requisição e `get_remaining_time_in_millis()`, útil para interromper loops longos antes que o timeout seja atingido. Depois de promover a versão 6 para 100% do alias, voltar atrás é uma atualização de uma linha no alias, e os chamadores não mudam.

### Configurações em resumo

| Configuração | Limite ou padrão a lembrar | Efeito |
|---|---|---|
| Memória | 128 a 10.240 MB | A CPU aumenta com a memória |
| Timeout | Até 1.800 segundos | Invocação sob demanda |
| Variáveis de ambiente | 4 KB no total | Configuração, não é cofre de segredos |
| Layers | Até 5 por função | Dependências compartilhadas em `/opt` |
| `/tmp` | 512 a 10.240 MB | Não durável, não compartilhado |
| Pacote zip | 50 MB compactado, 250 MB descompactado | Use o S3 para enviar arquivos ZIP maiores. O limite após a descompactação continua valendo. |
| Imagem de contêiner | Até 10 GB | Enviada para o ECR |

## Armadilhas comuns

- **Confundir o papel de execução com a política baseada em recurso.** "Access denied" ao chamar o S3 a partir da função é um problema do papel de execução. "Access denied" quando o S3 ou o API Gateway invoca a função é um problema da política baseada em recurso.
- **Colocar segredos em variáveis de ambiente em texto puro.** Eles ficam legíveis para qualquer pessoa com acesso à configuração. Use um cofre de segredos.
- **Mexer só no timeout.** Uma função limitada por CPU continua lenta com pouca memória. Aumente a memória para acelerar, e o custo pode até cair, porque ela roda por menos tempo.
- **Apontar gatilhos para `$LATEST`.** A versão muda sem aviso. Use uma versão publicada ou um alias.
- **Criar clientes do SDK dentro do handler.** Você paga a configuração a cada chamada. Crie-os no escopo global.
- **Tratar `/tmp` como armazenamento.** Ele desaparece junto com o ambiente. Use S3, EFS ou DynamoDB para dados duráveis.
- **Uma layer compilada para o runtime ou a arquitetura errados.** Uma biblioteca nativa compilada para x86_64 falha em arm64.

## Foco do exame

- Escolha qual configuração corrige um sintoma: memória para lentidão limitada por CPU, timeout para jobs longos, handler para erros de importação, papel de execução para permissão de saída.
- Use variáveis de ambiente para configuração, conheça o limite de tamanho e a opção KMS, e use um cofre de segredos para credenciais.
- Use versões e aliases (com roteamento por pesos) para releases e rollback.
- Escolhas de pacote: zip, layers, imagem de contêiner, e os limites que decidem entre elas.
- Entenda que os limites de cada configuração do Lambda vêm da página de cotas, e que a CPU escala com a memória.

## Resumo

- Uma função é código mais runtime, handler, arquitetura, memória, timeout, papel, armazenamento e variáveis de ambiente.
- A memória define a CPU. O timeout tem limite máximo. As variáveis de ambiente somam 4 KB e podem usar uma chave KMS gerenciada pelo cliente.
- Layers compartilham dependências, até cinco por função, montadas em `/opt`.
- Versões são imutáveis. Aliases apontam para versões e podem dividir o tráfego por peso.
- O papel de execução define o que a função pode fazer; a política baseada em recurso define quem pode invocá-la.
