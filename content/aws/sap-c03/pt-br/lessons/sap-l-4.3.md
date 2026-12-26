---
id: sap-l-4.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.3
lang: pt-br
title: 'Requisitos de continuidade de negócio e resiliência: raio de impacto, isolamento de falhas e degradação graciosa'
summary: Redundância sem isolamento ainda compartilha o destino. Mudança é uma classe de falha que precisa de controle do raio de impacto. Novas
  tentativas sem orçamentos amplificam interrupções. Prioridades de degradação são decisões de produto tomadas com antecedência. Falha controlada
  transforma alegações de resiliência em medições.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
  title: Choosing a routing policy (Amazon Route 53)
  checked: 2026-12-10
  expect:
  - routing policy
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
Uma plataforma sobrevive a falhas de servidor único, mas um erro de implantação já se propagou para todas as contas, uma interrupção de dependência posterior cascateou para falhas no checkout, e um tenant ruidoso consumiu a capacidade compartilhada de todos. A liderança pede requisitos de continuidade que limitem o raio de impacto por projeto, degradem graciosamente sob falha de dependência, e isolem tenants. Você precisa de padrões de resiliência além da redundância simples.
:::

## O que você precisa saber

### Projeto de isolamento de falhas e raio de impacto

O raio de impacto é o conjunto de componentes que uma falha pode afetar. O isolamento de falhas o encolhe deliberadamente: separação por Availability Zone para falhas de infraestrutura, separação por conta para falhas de configuração e de credenciais, separação por Region para falhas regionais, e arquitetura baseada em células para falhas de tenant, em que uma célula atende um subconjunto limitado de tenants e uma implantação defeituosa toca apenas aquela célula. Anteparos (bulkheads) reservam capacidade por tenant ou por classe de tráfego, para que vizinhos ruidosos não consumam todo o pool. Limites de taxa e cotas por cliente limitam o dano que uma única integração ou tenant pode infligir a dependências compartilhadas, como um pool de conexões de banco de dados.

O raio de impacto da implantação merece atenção igual. Um pipeline que libera para toda Region e conta ao mesmo tempo converte uma mudança ruim em um incidente em todo o ambiente. A entrega progressiva, com contas e Regions canário, reversão automática ao queimar o orçamento de erros, e mudanças de esquema retrocompatíveis durante a implantação encolhem o raio de impacto da mudança. O erro de implantação do cenário se propagou para todo lugar porque a velocidade de promoção superou a observabilidade. Requisitos de resiliência combinam, portanto, isolamento de infraestrutura com isolamento de mudanças, e ambos são expressos como regras mensuráveis de implantação e de contenção de falhas.

O pensamento do raio de impacto se estende a falhas de dados e de segurança que o isolamento de infraestrutura isoladamente não limita. Uma credencial comprometida em uma conta não deve alcançar dados regulados na conta segregada por escopo, razão pela qual fronteiras de conta, conjuntos de permissões e limites de SCP formam um raio de impacto de segurança, ao lado das fronteiras de zona. A replicação de dados propaga a corrupção lógica fielmente, então uma implantação ruim que grava registros errôneos os replica para cópias standby antes da detecção, e a recuperação depende então da restauração point-in-time em vez do failover. A retenção de pontos limpos de restauração antes de cada classe arriscada de mudança, com caminhos de restauração testados, limita esse raio de impacto de dados. O isolamento entre tenants também tem uma dimensão de dados, porque caches e índices de busca compartilhados entre tenants podem vazar uma falha de correção de um tenant para a experiência de outro, mesmo quando a computação está segregada. Reservas de capacidade por anteparo protegem o desempenho, enquanto chaves de criptografia por tenant e políticas de acesso protegem a confidencialidade, e ambos pertencem à matriz de isolamento por classe de falha. Requisitos de continuidade de negócio são escritos, portanto, como uma matriz que cruza classes de falha como zona, Region, conta, implantação, dependência, tenant e corrupção de dados, com um mecanismo de limitação e um exercício de verificação nomeados para cada célula que a liderança financia. Essa matriz, revista após cada incidente importante e mudança de arquitetura, é o projeto de continuidade. Qualquer coisa mais curta é um slogan sobre redundância.

### Degradação graciosa e comportamento diante de falha de dependência

Sistemas dependem de dependências que vão falhar lentamente, parcialmente, ou de forma enganosa. A degradação graciosa define com antecedência quais recursos descartam carga primeiro, quais caches atendem dados desatualizados, e quais filas absorvem trabalho enquanto uma dependência se recupera. Tempos limite em toda chamada a dependência impedem que pools de threads se esgotem em um serviço travado. Novas tentativas usam backoff com jitter e orçamentos, para que uma dependência com falha não seja martelada até o colapso total por clientes bem-intencionados. Circuit breakers abrem após falhas repetidas, falham rápido por um período de resfriamento, e meio-abrem para sondar a recuperação, protegendo quem chama e quem é chamado.

Caches e filas são ferramentas de degradação, com aceitação explícita de desatualização. Atender dados desatualizados do catálogo durante um evento de banco de dados preserva a receita, enquanto alarmes de atualidade notificam os operadores. Enfileirar pedidos durante uma interrupção de um provedor de pagamentos preserva a entrada, enquanto os atrasos de processamento são comunicados. O descarte de carga protege o tráfego de maior prioridade rejeitando requisições de menor prioridade com sinais claros, em vez de colapsar todas as requisições igualmente. Cada caminho de degradação precisa de uma decisão de produto registrada com antecedência, porque inventar prioridades durante um incidente produz impacto arbitrário sobre o cliente.

### Verificação de resiliência por falha controlada

Alegações de resiliência são verificadas quebrando as coisas de propósito, de maneiras limitadas. Game days injetam evacuação de zona, latência de dependência, throttling e falhas de implantação em homologação, e depois em produção, com controles de raio de impacto e critérios de aborto. Experimentos de caos, frente às hipóteses de estado estável, medem se a taxa de sucesso do checkout, a latência e os orçamentos de erros se sustentam sob a falha injetada. Revisões de arquitetura mapeiam cada dependência, com o comportamento diante de falhas, o tempo limite, o orçamento de novas tentativas e o caminho de degradação dela. Resultados de caos alimentam itens de backlog, com a mesma prioridade do trabalho de recursos, porque um caminho de degradação não testado é um palpite.

A continuidade também cobre pessoas e processo. Runbooks para falha de dependência, violações de isolamento entre tenants e implantações ruins são ensaiados, o acesso de plantão abrange contas por conjuntos de permissões do Identity Center, e templates de comunicação de status existem antes de serem necessários. Requisitos de continuidade de negócio são, por fim, expressos como objetivos mensuráveis de nível de serviço para disponibilidade, latência e durabilidade, com orçamentos de erros governando a velocidade de liberação. O projeto profissional de resiliência excede, portanto, listas de verificação de redundância: ele limita o raio de impacto na infraestrutura e na mudança, roteiriza a degradação por dependência, e verifica o comportamento por falha controlada.

## Como funciona na prática

Limite o raio de impacto da implantação, adicione tempos limite e circuit breaking, e ensaie a falha de dependência. O bloco de comandos define um formato de alarme para a queima do orçamento de erros, que condiciona promoções.

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-error-budget-burn --namespace AWS/ApplicationELB --metric-name HTTPCode_Target_5XX_Count --statistic Sum --period 300 --threshold 50 --comparison-operator GreaterThanThreshold --evaluation-periods 1 --alarm-actions arn:aws:sns:us-east-1:111122223333:platform-alerts
```

Passo 1: mapeie o raio de impacto por classe de falha: zona, Region, conta, implantação, tenant e dependência. Atribua mecanismos de isolamento e donos por classe, no registro de arquitetura.

Passo 2: converta o pipeline para entrega progressiva entre contas e Regions canário, com reversão automática diante de sinais de orçamento de erros, e torne as mudanças de esquema retrocompatíveis ao longo da janela de implantação.

Passo 3: defina tempos limite, orçamentos de novas tentativas com jitter, e circuit breakers em toda chamada a dependência, e implemente a matriz de degradação combinada: atendimento por cache desatualizado, entrada em fila durante interrupção de pagamentos, e descarte de carga por prioridade.

Passo 4: execute um game day que mate uma dependência posterior e uma sobrecarga de tenant juntas, verifique a hipótese de estado estável, e converta as lacunas em itens de backlog antes da próxima implantação em produção.

### Comparação

| Alavanca de resiliência | Limita qual falha | Decisão de produto necessária |
| --- | --- | --- |
| Isolamento por conta e por célula | Falhas de configuração, de credencial e de tenant | Agrupamento de tenants e tamanho da célula |
| Entrega progressiva | Raio de impacto de implantação ruim | Escopo canário e gatilhos de reversão |
| Tempos limite e circuit breakers | Cascata de dependência travada ou com falha | Período de resfriamento e comportamento de sonda |
| Entrada em fila durante interrupção | Falha de processamento posterior | Atraso aceitável comunicado aos clientes |
| Atendimento por cache desatualizado | Degradação da camada de dados | Desatualização máxima que o negócio aceita |

:::predict Um erro de implantação chegou a todas as contas ao mesmo tempo, e as novas tentativas de um locatário consumiram o pool compartilhado do banco de dados durante uma interrupção de uma dependência posterior. Quais limites de resiliência a equipe da plataforma deve alterar primeiro?
Limite o raio de impacto nos limites de mudança e de solicitação. Faça a implantação primeiro em uma conta canário ou célula, observe os sinais de erros percebidos pelos usuários e de saturação, e interrompa ou reverta antes de ampliar a promoção se a mudança degradar o serviço. Adicione limites de taxa por locatário e cotas para o pool de conexões para impedir que um locatário consuma a capacidade compartilhada. Defina quais funções de checkout podem operar de forma degradada quando a dependência posterior estiver indisponível. A redundância, por si só, não teria contido a implantação que atingiu todo o ambiente nem a carga excessiva de um único locatário.
:::

:::warning Armadilhas comuns
- Liberar uma mudança para toda conta e Region simultaneamente, sem nenhum portão de orçamento de erros.
- Tentar de novo agressivamente uma dependência com falha, até os dois sistemas colapsarem juntos.
- Compartilhar um único pool de capacidade entre tenants, sem limites por tenant.
- Inventar prioridades de degradação durante um incidente em vez de decidi-las com antecedência.
- Alegar resiliência a partir de diagramas de redundância, sem exercícios de falha controlada.
:::

:::exam-lens Foco do exame
- Encolha o raio de impacto por escopo de zona, conta, célula, tenant e implantação.
- Entregue mudanças progressivamente, com reversão automática diante de sinais de erro.
- Limite toda chamada a dependência com tempos limite, orçamentos de novas tentativas e circuit breakers.
- Pré-defina a degradação graciosa por dependência e classe de tráfego.
- Verifique a resiliência com game days frente a hipóteses de estado estável.
:::

## Resumo

- Redundância sem isolamento ainda compartilha o destino.
- Mudança é uma classe de falha que precisa de controle do raio de impacto.
- Novas tentativas sem orçamentos amplificam interrupções.
- Prioridades de degradação são decisões de produto tomadas com antecedência.
- Falha controlada transforma alegações de resiliência em medições.
