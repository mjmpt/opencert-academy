---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: pt-br
title: "Contêineres na AWS: ECS, EKS, Fargate, ECR e migração de aplicações para contêineres"
summary: "Escolha uma plataforma de contêineres da AWS e diagnostique como uma liberação posiciona, inicia e verifica novas tarefas de serviço."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon Elastic Container Service?"
    checked: 2026-12-23
    expect: ["task definition", "cluster"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-12-23
    expect: ["kubernetes", "auto mode"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/fargate.html
    title: "Simplify EKS compute management with AWS Fargate"
    checked: 2026-12-23
    expect: ["fargate profile", "daemonsets"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-23
    expect: ["container images", "repository"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html
    title: "Amazon ECS task execution IAM role"
    checked: 2026-12-23
    expect: ["task execution role", "logs"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html
    title: "Amazon ECS task networking options for Fargate"
    checked: 2026-12-23
    expect: ["elastic network interface", "vpc endpoint"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html
    title: "How the Amazon ECS deployment circuit breaker detects failures"
    checked: 2026-12-23
    expect: ["deployment circuit breaker", "rollback"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html
    title: "Amazon ECS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["describe-services", "deployment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Uma liberação de pagamentos precisa substituir nós com segurança
Um banco executa um serviço Java de pagamentos em duas instâncias EC2. Teste e produção usam versões diferentes de bibliotecas após correções manuais. A próxima liberação empacota as dependências em uma imagem de contêiner. Os operadores precisam explicar por que uma versão antiga continua recebendo tráfego mesmo que a nova imagem exista no Amazon ECR.
:::

## Escolha quem gerencia o agendamento e a computação

Uma imagem de contêiner empacota a aplicação e suas dependências de execução. O contêiner roda em kernel e arquitetura de CPU compatíveis. Publique uma nova imagem a partir de uma compilação repetível. Use um digest ou tag imutável para que implantação e reversão possam referenciar um artefato identificável. Uma tarefa ainda pode depender de configuração externa, permissões de acesso e serviços de dados acessíveis. Inclua essas dependências no registro da liberação porque duas tarefas com a mesma imagem podem se comportar diferente quando essas entradas variam.

O Amazon ECS usa uma definição de tarefa para descrever contêineres, recursos, rede, permissões e registro em log. Uma tarefa é a unidade em execução criada a partir da definição. Um serviço ECS gerencia o número desejado de tarefas e sua substituição. Serviços ECS podem registrar tarefas em um grupo de destino de balanceador de carga para manter a aplicação acessível durante substituições. Um cluster ECS agrupa tarefas e serviços junto com sua configuração de computação.

O Amazon EKS fornece um plano de controle Kubernetes gerenciado. Selecione-o quando cargas de trabalho existentes dependem de APIs, manifestos e ferramentas do Kubernetes ou quando a equipe já opera Kubernetes. A computação pode incluir grupos de nós gerenciados do EKS, EKS Auto Mode ou cargas elegíveis no Fargate. Um pod no EKS Fargate precisa corresponder a um perfil Fargate. Se a aplicação exigir DaemonSets, contêineres privilegiados ou pods com EBS, escolha outra opção compatível além do EKS Fargate.

| Requisito | Escolha | O que a equipe continua gerenciando |
|---|---|---|
| Executar um serviço integrado à AWS sem gerenciar hosts | ECS no Fargate | Definição de tarefa, recursos, caminhos de rede e comportamento do serviço |
| Usar manifestos Kubernetes existentes com cargas em nível de nó | EKS com computação de nós compatível | Manifestos de carga Kubernetes e configuração do serviço |
| Controlar a seleção de instâncias EC2 em uma frota ECS | ECS em capacidade EC2 | Capacidade EC2 e seu ciclo de vida, além das definições de tarefa |
| Armazenar e distribuir uma imagem de contêiner versionada | Amazon ECR | Compilação da imagem, comportamento do repositório e referências de versão |

## Planeje o acesso para o download e para a aplicação

O Amazon ECR armazena imagens. A função de execução de tarefa do ECS permite ao agente realizar operações exigidas, como baixar de um repositório privado do ECR ou gravar logs do contêiner. A função de tarefa concede permissões à aplicação em execução dentro do contêiner. Por exemplo, uma tarefa de pagamentos pode ter a função de execução para baixar a imagem e a função de tarefa separada para ler sua configuração. Verifique qual identidade executa uma operação com falha antes de alterar uma política.

Tarefas do Fargate usam rede em nível de tarefa com uma interface de rede elástica. Uma tarefa em sub-rede privada precisa de um caminho até os serviços que chama. Uma combinação adequada de VPC endpoints ou saída NAT apoia o download da imagem, logs e outras dependências. Se o download falhar, verifique se a tarefa resolve e alcança o registro e os endpoints de camadas necessários, depois cheque a função de execução. Se a tarefa inicia mas não consegue ler um item do DynamoDB, investigue a função de tarefa e o caminho de rede usados pela aplicação.

Externalize o estado antes de substituir a primeira tarefa de produção. Para o banco, uma tarefa pode iniciar um pagamento e outra atender à próxima solicitação HTTP. O ID da transação e seu status pertencem a um serviço durável. Armazene sessões de usuário centralmente se a continuidade exigir, e coloque arquivos enviados em armazenamento compartilhado adequado. Migrar para contêineres pode deixar a aplicação Java como um único serviço inicialmente. Divida quando propriedade de liberações, escala e limites de dados justificarem a mudança.

## Inspecione o serviço ECS antes de substituir qualquer coisa

O [guia de ECS da AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html) mostra `describe-services` para um serviço. Esta adaptação somente leitura seleciona um cluster de treinamento nomeado e um serviço de pagamento. Substitua pelos nomes reais do ambiente isolado. A consulta projeta a definição de tarefa ativa, implantações e evento mais recente do serviço.

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

Nesta simulação a revisão antiga ainda executa duas tarefas. A nova implantação principal ainda não iniciou suas tarefas de destino. A nova revisão aparecer na resposta prova que o ECS aceitou a atualização, não que os novos contêineres conseguem atender pagamentos.

```json
{
  "Desired": 2,
  "Running": 2,
  "TaskDefinition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42",
  "Deployments": [
    {"Status": "PRIMARY", "Rollout": "IN_PROGRESS", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42", "Running": 0},
    {"Status": "ACTIVE", "Rollout": "COMPLETED", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:41", "Running": 2}
  ],
  "Event": null
}
```

O exemplo omite um evento para destacar que o estado projetado sozinho não identifica a causa. Verifique eventos do serviço, motivo da tarefa parada e logs da aplicação. Uma imagem que não baixa exige correção diferente de um contêiner que inicia e falha na verificação de integridade do grupo de destino. A incapacidade de posicionar tarefas adicionais pode indicar falta de endereços utilizáveis ou capacidade de computação. Compare resultados do grupo de destino das novas tarefas com linhas de log do contêiner no mesmo intervalo. Guarde revisão e ID da tarefa no registro do incidente.

Estenda o exercício com duas definições de tarefa descartáveis. Em uma, aponte a referência da imagem para uma tag omitida intencionalmente do repositório de treinamento. Na outra, use uma imagem publicada corretamente que escuta em porta diferente da verificação de integridade configurada. Compare as etapas de falha observadas. A primeira não consegue iniciar o contêiner esperado. A segunda inicia um contêiner cujo destino nunca fica íntegro. Reverta para a definição funcional e confirme que a aplicação volta à contagem íntegra prevista. Esse ensaio ajuda a reconhecer se a próxima falha está na entrega da imagem ou no caminho da solicitação.

## Verifique a implantação a partir de um cliente de pagamento

Em uma atualização contínua do ECS, um disjuntor de implantação (deployment circuit breaker) pode detectar uma implantação que não consegue se estabilizar. Se a reversão automática estiver habilitada e houver uma implantação anterior concluída, o ECS pode restaurá-la. A equipe ainda precisa verificar o resultado visível ao cliente. Uma nova tarefa pode passar em uma verificação de integridade leve mas usar um esquema de banco incompatível. Execute um pagamento sintético no ambiente de treinamento antes de permitir que a mudança avance. Preserve seu ID de transação e verifique se a aplicação lê a transação após a troca para a nova revisão. Repita com a versão de reversão.

Suponha que duas tarefas rodam a imagem anterior e o grupo comporta uma tarefa extra durante a atualização. Uma terceira tarefa pode receber solicitações após passar nas verificações. O serviço pode então remover uma tarefa antiga mantendo a capacidade planejada. Se a nova revisão falhar na verificação de integridade, confirme que os destinos anteriores íntegros seguem disponíveis e use o evento do serviço para identificar a etapa com falha. Garanta que uma política de escalonamento meça a demanda do serviço e deixe capacidade tanto para implantação quanto para reversão.

Registre juntos o digest da imagem e a revisão da definição de tarefa. Verifique a versão de destino registrada após a reversão para confirmar o artefato realmente alcançado pelos clientes.

:::exam-lens Distinga registro, orquestrador e capacidade
O ECR guarda a imagem, ECS ou EKS agendam a carga de trabalho e Fargate ou capacidade de nós a executam. Escolha a combinação que suporta as interfaces e necessidades operacionais da aplicação. Diagnostique uma liberação pelo limite observado: download, posicionamento, início do contêiner, integridade do balanceador ou solicitação de negócio com falha.
:::
