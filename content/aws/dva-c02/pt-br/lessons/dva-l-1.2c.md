---
id: dva-l-1.2c
exam: dva-c02
lang: pt-br
title: "Desempenho do Lambda: cold starts, concorrência e acesso à VPC"
summary: "O ciclo de vida do ambiente de execução, cold starts e como reduzi-los, concorrência reservada e provisionada, ajuste de memória e acesso a recursos privados em uma VPC."
---

## Cenário

Uma API de checkout roda no Lambda. Às 09:00, os primeiros clientes veem uma resposta de quatro segundos, e depois tudo fica rápido. Durante uma promoção relâmpago, a função atinge o teto de concorrência, outras funções da conta começam a sofrer limitação, e a função que lê um banco RDS privado deixa de alcançar a API pública de pagamento depois que alguém a conectou a uma VPC. São três comportamentos diferentes do Lambda, e cada um tem um controle documentado.

## O que você precisa saber

### O ciclo de vida do ambiente de execução

O Lambda roda o seu código em um **ambiente de execução**, uma caixa isolada com o seu runtime, o código e as layers. A vida dele tem três fases:

1. **Init (inicialização)**: o Lambda inicia o ambiente, carrega as extensões e o runtime, e executa o seu código **fora do handler** (imports, criação de clientes, variáveis globais).
2. **Invoke (invocação)**: o handler roda para um evento.
3. **Shutdown (encerramento)**: o Lambda encerra o ambiente depois de um período sem uso.

Um **cold start** é uma invocação que precisa executar a fase de init antes. Uma invocação **warm** (aquecida) reutiliza um ambiente existente e pula o init. O reuso não é garantido, então você nunca deve depender dele para a correção do sistema, mas deve aproveitá-lo para ganhar velocidade: crie clientes do SDK, conexões com banco de dados e configurações carregadas **fora do handler**, para que sejam construídos uma vez por ambiente.

O que aumenta um cold start: um pacote ou uma imagem grande, imports pesados, um início lento do runtime (Java e .NET iniciam mais devagar do que Python ou Node.js, a menos que sejam ajustados), a configuração de rede e trabalho feito no init, como buscar segredos. Para reduzi-lo, corte dependências, importe de forma tardia (lazy), escolha um runtime mais leve, dê mais memória (mais CPU acelera o init) e use recursos de pré-aquecimento (concorrência provisionada, SnapStart para runtimes suportados).

### Concorrência

**Concorrência** é o número de ambientes de execução atendendo requisições ao mesmo tempo. Um ambiente trata uma requisição por vez. Se chegarem requisições enquanto todos os ambientes estiverem ocupados, o Lambda cria mais, até os limites:

- A **cota de concorrência da conta** por região (a página de cotas lista um padrão de 1.000, que pode ser aumentado). Todas as funções compartilham essa cota.
- Uma **taxa de escala** por função (1.000 ambientes de execução a cada 10 segundos, por função).

Quando a demanda passa do limite, o Lambda **limita a taxa (throttling)**: chamadores síncronos recebem `429` (`TooManyRequestsException`), eventos assíncronos ficam em fila e são repetidos, e origens baseadas em polling desaceleram.

Duas configurações controlam a fatia de uma função:

| Configuração | O que faz | Custo | Use quando |
|---|---|---|---|
| **Concorrência reservada** | Garante à função uma parte do pool da conta **e** limita a função a esse número. Definir 0 interrompe a função. | Gratuita | Proteger uma função crítica contra falta de recursos, ou proteger um banco de dados downstream de conexões demais |
| **Concorrência provisionada** | Mantém um número de ambientes inicializados e prontos, para que essas invocações não tenham cold start | Você paga pela quantidade provisionada | Tráfego sensível à latência com picos previsíveis |

A concorrência provisionada se aplica a uma **versão ou alias**, não a `$LATEST`. Ela pode ser agendada com o Application Auto Scaling (escalar antes das 09:00, reduzir à noite). Requisições acima da quantidade provisionada usam ambientes sob demanda comuns.

### Ajuste de memória

A memória define a CPU. Uma função pode rodar **mais rápido e custar o mesmo ou menos** com mais memória, porque o preço é a memória multiplicada pela duração. A forma de encontrar o ponto ideal é executar a função com vários tamanhos de memória e comparar duração e custo. A ferramenta de código aberto AWS Lambda Power Tuning automatiza isso com o Step Functions. O CloudWatch mostra `Max Memory Used` na linha de log REPORT, então você consegue ver se está superdimensionado.

### Acessar recursos privados: Lambda em uma VPC

Por padrão, uma função roda em uma rede gerenciada pela AWS que tem acesso à internet de saída, mas não alcança sub-redes privadas da sua VPC. Para alcançar uma instância RDS, um cluster ElastiCache ou um serviço interno, você conecta a função à sua VPC informando **sub-redes** e **grupos de segurança**. O Lambda cria interfaces de rede elásticas nessas sub-redes (compartilhadas entre ambientes, pelo Hyperplane).

Uma função conectada a uma VPC perde o acesso padrão à internet. Ela usa as tabelas de rotas das **suas** sub-redes. Para chamadas de saída para a internet, coloque a função em **sub-redes privadas** com uma rota para um **gateway NAT** em uma sub-rede pública. Para serviços da AWS, você pode evitar o NAT criando **VPC endpoints**: um endpoint de gateway para S3 e DynamoDB, e endpoints de interface para a maioria dos outros (Secrets Manager, SQS e assim por diante). Verifique também se o grupo de segurança permite tráfego de saída e se o grupo de segurança do destino permite entrada vinda do grupo de segurança da função.

Não conecte uma função a uma VPC a menos que ela precise de recursos privados. Isso adiciona configuração, e o gateway NAT tem custo por hora e por GB.

### Conexões com o banco de dados

Cada ambiente mantém a sua própria conexão. Com centenas de ambientes simultâneos, um banco relacional pode ficar sem conexões. O **Amazon RDS Proxy** agrupa e compartilha conexões para que as funções não esgotem o banco. A concorrência reservada na função também pode limitar o paralelismo.

## Como funciona na prática

Diagnostique a lentidão das 09:00. No CloudWatch Logs, os cold starts mostram um `Init Duration` na linha REPORT:

```
REPORT RequestId: 7a1f... Duration: 112.40 ms Billed Duration: 113 ms
Memory Size: 512 MB Max Memory Used: 98 MB Init Duration: 3412.55 ms
```

Um tempo de init de cerca de 3,4 segundos aponta para imports pesados ou um pacote grande. Mova a criação de clientes para fora do handler e carregue bibliotecas pouco usadas de forma tardia:

```python
import os, json
import boto3                               # roda uma vez por ambiente

ssm = boto3.client("ssm")
_config = None                             # guardado em cache após a primeira chamada

def get_config():
    global _config
    if _config is None:                    # tardio, uma vez por ambiente
        _config = json.loads(ssm.get_parameter(Name=os.environ["CFG"])["Parameter"]["Value"])
    return _config

def handler(event, context):
    cfg = get_config()
    import pandas as pd                    # somente no caminho de código que precisa dela
    ...
```

Para o tráfego previsível da manhã, adicione concorrência provisionada ao alias e limite a função barulhenta:

```bash
aws lambda put-provisioned-concurrency-config \
  --function-name checkout --qualifier prod \
  --provisioned-concurrent-executions 20

aws lambda put-function-concurrency \
  --function-name report-export --reserved-concurrent-executions 50
```

Para o problema da VPC, a função precisa de uma rota, a partir de uma sub-rede privada, para um gateway NAT (ou para um endpoint de VPC de interface do serviço da AWS que ela chama). Conecte-a:

```bash
aws lambda update-function-configuration --function-name orders-db \
  --vpc-config SubnetIds=subnet-0a1,subnet-0b2,SecurityGroupIds=sg-0f3
```

Em seguida, confirme que a tabela de rotas dessas sub-redes envia `0.0.0.0/0` para um gateway NAT. O papel de execução também precisa das permissões gerenciadas `AWSLambdaVPCAccessExecutionRole` (para criar e excluir as interfaces de rede).

A promoção relâmpago: aumente a cota da conta com uma solicitação ao Service Quotas, coloque concorrência provisionada no alias do checkout e reserve concorrência para as funções em lote, para que elas não tirem recursos do checkout.

## Armadilhas comuns

- **Criar clientes dentro do handler.** Cada invocação paga a configuração e pode esgotar as conexões.
- **Concorrência provisionada em `$LATEST`.** Não é suportada. Use uma versão ou um alias.
- **Tratar a concorrência reservada só como garantia.** Ela também é um limite rígido. Defini-la baixa demais limita a própria função.
- **Conectar a função a uma VPC e perder a internet.** Adicione um gateway NAT ou endpoints de VPC. Uma sub-rede pública não ajuda, porque as interfaces da função não têm IPs públicos.
- **Ajustar só o timeout.** A memória controla a CPU. Meça em vários tamanhos de memória.
- **Abrir uma nova conexão com o banco a cada invocação sem um proxy.** A concorrência multiplica as conexões. Use o RDS Proxy.
- **Presumir reuso aquecido.** Use cache para ganhar velocidade, nunca para a correção.

## Foco do exame

- Explique init, invoke e o cold start, e decida onde colocar o código de inicialização.
- Escolha concorrência reservada ou provisionada pelo sintoma: falta de recursos ou proteção versus latência de cold start.
- Resolva a limitação de taxa (`429`) pela cota, pela concorrência reservada ou por uma fila na frente.
- Dê a uma função Lambda acesso à rede privada e restaure o acesso de saída com NAT ou endpoints de VPC.
- Ajuste a memória medindo, e use o RDS Proxy para pressão de conexões.

## Resumo

- O código de init roda uma vez por ambiente. Crie clientes e carregue configurações fora do handler.
- Concorrência são ambientes em paralelo. O pool da conta é compartilhado, com cota padrão de 1.000.
- A concorrência reservada garante e limita. A concorrência provisionada elimina cold starts e custa dinheiro.
- Conecte-se a uma VPC somente para recursos privados, e planeje NAT ou endpoints para chamadas de saída.
- Mais memória significa mais CPU. Ajuste por medição.
