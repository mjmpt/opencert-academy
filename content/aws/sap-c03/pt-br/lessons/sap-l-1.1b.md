---
id: sap-l-1.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.1
lang: pt-br
title: 'Arquiteturas escaláveis e com baixo acoplamento: elasticidade, desacoplamento e projeto sem estado'
summary: Instâncias sem estado podem ser substituídas e adicionadas sem perder o trabalho dos usuários. Filas transformam rajadas em trabalho
  pendente que os consumidores eliminam no próprio ritmo. A entrega pelo menos uma vez exige que cada consumidor trate duplicatas com segurança.
  Dead letter queues impedem que mensagens problemáticas parem o fluxo. A idade e a profundidade da fila são sinais de escalonamento, e não só
  a CPU.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
  title: What is Amazon Simple Queue Service (AWS)
  checked: 2026-12-10
  expect:
  - simple queue service
- url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
  title: What is Amazon Simple Notification Service (AWS)
  checked: 2026-12-10
  expect:
  - simple notification service
- url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
  title: What is Step Functions (AWS)
  checked: 2026-12-10
  expect:
  - step functions
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Uma plataforma de processamento de pedidos consulta um banco de dados a cada minuto para buscar pedidos novos. No fim do mês o consultor atrasa, aparecem pedidos duplicados quando dois trabalhadores leem a mesma linha, e um provedor de pagamentos lento bloqueia todo o fluxo porque cada etapa espera em uma única cadeia síncrona. A equipe quer que a plataforma absorva rajadas, processe cada pedido uma vez e permita que uma falha posterior em uma etapa tente de novo sem parar pedidos alheios. Você precisa de um projeto que escale horizontalmente e desacople as etapas.
:::

## O que você precisa saber

### Camadas sem estado escalam horizontalmente

O escalonamento horizontal funciona quando as instâncias são intercambiáveis. Um servidor de aplicativo sem estado não guarda sessão em disco local, nem uma fila em memória que só ele enxerga, nem um arquivo enviado que existe apenas no volume dele. As requisições carregam o próprio estado, as sessões vivem em um armazenamento compartilhado como ElastiCache ou DynamoDB, e os arquivos vivem em armazenamento de objetos. Qualquer instância saudável atrás de um balanceador de carga pode então atender qualquer requisição, o grupo de Auto Scaling adiciona instâncias quando a demanda sobe, e uma instância com falha pode ser encerrada e substituída sem perder o trabalho dos usuários. A verificação de integridade do balanceador de carga faz parte do contrato: ela deve testar a condição que importa, como a capacidade de alcançar a dependência do aplicativo, e não apenas se uma porta está aberta.

A elasticidade também precisa de limites sensatos. A capacidade mínima cobre a base e mantém instâncias prontas para rajadas súbitas. A capacidade máxima protege o custo e as conexões posteriores. O acompanhamento de meta sobre o número de requisições por destino ou sobre a CPU mantém a utilização perto de um nível escolhido, enquanto o escalonamento programado cobre picos previsíveis diários ou de fim de mês. As políticas de escalonamento reagem com um atraso, então um projeto que deve absorver um pico brusco precisa de margem ou de uma fila diante da camada. O exame contrapõe escalar horizontalmente, que adiciona instâncias, a escalar verticalmente, que substitui uma instância por outra maior. Escalar horizontalmente é a resposta padrão na nuvem quando o aplicativo não tem estado, porque também elimina um único ponto de falha.

### Desacoplamento com filas, tópicos e fluxos de trabalho

O baixo acoplamento significa que quem produz trabalho não precisa que o consumidor esteja disponível no mesmo momento. O Amazon SQS retém mensagens até que um trabalhador esteja pronto, suaviza rajadas e isola um consumidor lento de quem chama. O Amazon SNS distribui um evento para muitos assinantes, como uma fila, uma função Lambda e um endpoint de e-mail, sem que o publicador conheça a lista. O Amazon EventBridge roteia eventos de serviços da AWS e de aplicativos por padrão para destinos escolhidos. O AWS Step Functions coordena uma sequência de etapas com novas tentativas, tempos limite e um histórico de execução visível, o que se encaixa em fluxos de pedidos com várias etapas muito melhor do que um loop de consulta escrito à mão.

O desacoplamento por si só não garante correção. Uma fila padrão entrega pelo menos uma vez, então os consumidores devem tratar duplicatas de forma idempotente, por exemplo registrando um identificador de pedido processado antes de executar efeitos colaterais. Uma fila FIFO preserva a ordem para um escopo definido e deduplica dentro da janela dela, com menor vazão. O tempo de visibilidade deve cobrir o tempo de processamento, e uma dead letter queue captura as mensagens que falham repetidamente para que o fluxo principal continue avançando e um operador possa inspecionar a mensagem problemática. O Step Functions adiciona os próprios ajustes de nova tentativa e de captura por estado. O ponto de projeto para o cenário é que cada pedido se torna uma mensagem com um identificador, cada etapa tenta de novo de forma independente e uma interrupção de pagamentos atrasa apenas os pedidos que aguardam pagamento.

### APIs e padrões de integração que permanecem com baixo acoplamento

O estilo de integração deve corresponder à interação. A solicitação e a resposta síncronas sobre uma API se encaixam quando um usuário aguarda uma resposta, desde que tempos limite, novas tentativas com backoff e o comportamento de circuit breaker sejam projetados. A mensageria assíncrona se encaixa em trabalho que pode terminar depois que quem chama é confirmado, como gerar faturas ou processar imagens. A integração orientada a eventos se encaixa em reações a fatos que já aconteceram, como um evento de pedido criado guardado no EventBridge ou uma notificação de evento do S3 que inicia o processamento. Consultar um banco de dados em busca de linhas novas é o padrão mais fraco desta lista: acopla o consumidor a um esquema, desperdiça consultas e cria o problema de leituras duplicadas do cenário.

Contratos protegem o baixo acoplamento ao longo do tempo. Versione eventos e mensagens, mantenha identificadores estáveis e torne os consumidores tolerantes a campos opcionais adicionados. Registros de esquemas e contratos de consumidor ajudam quando muitas equipes produzem e consomem os mesmos fluxos. A contrapressão precisa de uma resposta deliberada: alarmes de profundidade de fila acionam o escalonamento de consumidores, e, se a profundidade continuar crescendo, o projeto descarta ou atrasa trabalho de menor prioridade em vez de falhar em cada requisição. A observabilidade fecha o ciclo. Idade da fila, atraso do consumidor, contagens de novas tentativas e chegadas à dead letter queue são as métricas que indicam se o desacoplamento funciona ou apenas oculta uma sobrecarga até a fila encher.

## Como funciona na prática

Refaça o fluxo de pedidos como um pipeline assíncrono. O bloco de comandos cria primeiro as primitivas de escalonamento e depois a fila que absorve a rajada.

```bash
aws autoscaling create-auto-scaling-group \
  --auto-scaling-group-name orders-web \
  --min-size 2 --max-size 20 --desired-capacity 4 \
  --vpc-zone-identifier subnet-111aaa,subnet-222bbb \
  --target-group-arns arn:aws:elasticloadbalancing:us-east-1:111122223333:targetgroup/orders/abc123
aws sqs create-queue --queue-name orders.fifo --attributes FifoQueue=true,ContentBasedDeduplication=false
```

Passo 1: torne a camada web sem estado. Mova as sessões para um armazenamento compartilhado, os uploads para o S3, e dê ao balanceador de carga uma verificação de integridade que confirme que o aplicativo consegue ler a configuração dele. O grupo de Auto Scaling agora abrange duas sub-redes em Availability Zones distintas, com um mínimo de duas instâncias.

Passo 2: substitua a consulta ao banco de dados por uma fila. O serviço de entrada grava o pedido uma vez, publica uma mensagem com um identificador de pedido estável e devolve de imediato uma resposta de aceitação. Os trabalhadores reivindicam mensagens, processam de forma idempotente conferindo o identificador e excluem a mensagem só depois que o efeito colateral tem sucesso.

Passo 3: coordine o fluxo com várias etapas, ou mantenha as etapas como consumidores de fila independentes com novas tentativas por etapa. Configure uma dead letter queue para cada fila de processamento, alarme pela idade da mensagem mais antiga e escale consumidores a partir da profundidade da fila, e não só da CPU.

Passo 4: teste os casos de falha que motivaram o redesenho. Pare a etapa de pagamento e confirme que pedidos novos continuam entrando na fila. Envie duas vezes a mesma mensagem de pedido e confirme que o segundo processamento é uma operação nula. Encerre uma instância no meio de uma rajada e confirme que o grupo a substitui enquanto a fila absorve o intervalo.

### Comparação

| Padrão | Use quando | Fique atento |
| --- | --- | --- |
| Chamada de API síncrona | Quem chama precisa do resultado agora para continuar | Tempos limite, novas tentativas sem backoff, falha em cascata |
| Trabalho baseado em fila | O trabalho pode terminar após a confirmação, há rajadas | Entrega duplicada, então os consumidores devem ser idempotentes |
| Publicar e assinar | Um fato deve chegar a muitos consumidores independentes | Atraso de assinantes e endpoints lentos |
| Fluxo de trabalho orquestrado | Muitas etapas com novas tentativas e um histórico visível | Limites de tamanho de estado e projeto de etapas longas |
| Consulta ao banco de dados | Uma restrição legada não deixa alternativa | Consultas desperdiçadas e leituras duplicadas |

### Análise guiada: verifique o limite do pedido em cada transferência

A duplicação relatada mostra que a consulta atual ao banco de dados não define um limite seguro de responsabilidade. Uma fila pode absorver um pico e permitir que o processamento de pagamentos seja repetido de forma independente, mas a entrega de uma mensagem, por si só, não garante que um efeito comercial ocorra uma única vez. Atribua a cada pedido um identificador estável, faça o consumidor registrar ou consultar esse identificador antes de aplicar o efeito e configure uma nova entrega para retornar o resultado já conhecido. Em um ensaio no ambiente de preparação, pause a dependência de pagamento e continue aceitando pedidos; a profundidade da fila e a idade da mensagem mais antiga devem aumentar de forma visível, enquanto os pedidos sem relação com o pagamento continuam sendo aceitos. Restabeleça a dependência e verifique se os processos esvaziam o acúmulo sem criar cobranças duplicadas. Inspecione também o caminho de mensagens não entregues usando uma mensagem deliberadamente inválida e confirme que um operador consegue identificá-la, corrigi-la e reproduzi-la conforme o procedimento documentado. Essas verificações relacionam o dimensionamento horizontal e o desacoplamento a comportamentos observáveis. Elas evitam tratar uma fila, uma configuração de repetição ou um diagrama de fluxo como prova de processamento comercial exatamente uma vez.

:::predict No fim do mês, a fila de pedidos cresce enquanto as chamadas de pagamento expiram, e a reprodução de uma mensagem cria um segundo registro do pedido. O que a equipe deve mudar e medir antes da implantação?
Atribua a cada pedido uma chave de idempotência estável e faça o consumidor detectar um efeito já concluído antes de gravar ou cobrar novamente. Isole as novas tentativas de pagamento da entrada de pedidos, monitore a idade da mensagem mais antiga e a profundidade da fila e ensaie uma interrupção da dependência seguida da recuperação do acúmulo. Confirme que os pedidos sem relação com a falha continuam e que as duplicações não voltam a ocorrer.
:::

```oca-lab
{
  "id": "sap-c03-order-decoupling-recovery",
  "type": "branch",
  "title": "Mantenha a entrada de pedidos disponível durante uma interrupção no pagamento",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A importação mensal aumenta o volume de pedidos, as solicitações de pagamento expiram e a consulta ao banco de dados começou a atrasar. Qual é a primeira ação de arquitetura?",
      "choices": [
        {
          "label": "Coloque os pedidos aceitos em uma fila com IDs estáveis e deixe os processos de pagamento fazerem novas tentativas de forma independente.",
          "verdict": "best",
          "outcome": "A entrada pode confirmar o recebimento do trabalho persistido enquanto a lentidão no pagamento fica isolada no acúmulo do consumidor.",
          "explain": "Uma fila absorve picos e separa quem faz a chamada de uma dependência posterior. IDs estáveis são necessários porque ainda podem ocorrer novas tentativas ou entregas duplicadas.",
          "next": "second"
        },
        {
          "label": "Aumente a frequência das consultas e prolongue o tempo limite da solicitação síncrona para que cada pedido aguarde o pagamento.",
          "verdict": "avoid",
          "outcome": "Mais leituras do banco de dados aumentam a pressão, enquanto quem faz a chamada continua dependendo do provedor que já está expirando.",
          "explain": "Consultas mais frequentes não eliminam a contenção entre processos, e esperas mais longas não isolam a falha de pagamento. O trabalho desacoplado e as novas tentativas controladas respondem às evidências."
        }
      ]
    },
    "second": {
      "prompt": "Depois que o pedido entra na fila, a mesma mensagem é entregue de novo durante a recuperação. Que verificação deve ser feita no consumidor?",
      "choices": [
        {
          "label": "Presuma que a fila garante uma única entrega e encerre o incidente se a mensagem for confirmada.",
          "verdict": "avoid",
          "outcome": "Uma mensagem duplicada ainda pode chegar ao consumidor, e a confirmação de recebimento não prova que o pedido foi processado uma única vez.",
          "explain": "A aplicação precisa tolerar entregas duplicadas, em vez de concluir que o resultado comercial ocorreu uma única vez com base na confirmação da fila. Verifique o efeito e o respectivo registro de idempotência."
        },
        {
          "label": "Consulte um registro estável de idempotência antes de aplicar o efeito do pedido ou do pagamento e verifique a idade do acúmulo durante a reprodução.",
          "verdict": "best",
          "outcome": "A entrega repetida não repete o efeito comercial, e os operadores conseguem ver se a recuperação está esvaziando a fila.",
          "explain": "A entrega pela fila e as novas tentativas podem repetir uma mensagem. O consumidor precisa tornar seguro o processamento repetido, enquanto a idade e a profundidade mostram o andamento da recuperação."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Manter sessão ou arquivos enviados em disco local, o que bloqueia o escalonamento horizontal e perde dados quando uma instância é substituída.
- Partir do princípio de que uma fila padrão entrega exatamente uma vez. Não entrega, então consumidores não idempotentes criam pedidos duplicados.
- Definir um tempo de visibilidade menor que o tempo de processamento, o que reentrega uma mensagem enquanto ainda se trabalha nela.
- Escalar só pela CPU e perder o sinal real, que é a profundidade e a idade da fila.
- Permitir que uma etapa posterior lenta bloqueie a entrada, em vez de isolá-la atrás da própria fila com novas tentativas.
:::

:::exam-lens Foco do exame
- Torne as camadas de aplicativo sem estado para poder adicionar, remover e substituir instâncias livremente.
- Use filas para absorver rajadas e tópicos ou barramentos de eventos para distribuir sem acoplar publicadores a consumidores.
- Projete consumidores idempotentes, dead letter queues e tempos de visibilidade para sistemas de mensagens.
- Escale consumidores a partir de sinais de fila e camadas web a partir da carga de requisições, com máximos que protejam o custo.
- Reserve chamadas síncronas para interações em que quem chama realmente precisa da resposta.
:::

## Resumo

- Instâncias sem estado podem ser substituídas e adicionadas sem perder o trabalho dos usuários.
- Filas transformam rajadas em trabalho pendente que os consumidores eliminam no próprio ritmo.
- A entrega pelo menos uma vez exige que cada consumidor trate duplicatas com segurança.
- Dead letter queues impedem que mensagens problemáticas parem o fluxo.
- A idade e a profundidade da fila são sinais de escalonamento, e não só a CPU.
