---
id: sap-l-3.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.1
lang: pt-br
title: 'Modelos de preço além da computação: licenciamento, preços de serviços gerenciados e estratégia de compromissos'
summary: Serviços diferentes cobram por medidores diferentes. O custo de licença pode dominar o custo total do banco de dados. Compromissos seguem
  medidores estáveis comprovados, revistos por serviço. Transferência e processamento NAT são projetos de custo de primeira ordem. O showback
  com preços efetivos muda o comportamento das equipes.
origin: ai-draft
sources:
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
- url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
  title: What are Savings Plans (AWS)
  checked: 2026-12-10
  expect:
  - savings plans
- url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
  title: Cost and usage reports (AWS Data Exports)
  checked: 2026-12-10
  expect:
  - cost and usage reports
- url: https://aws.amazon.com/ec2/pricing/on-demand/
  title: Amazon EC2 On-Demand pricing (AWS)
  checked: 2026-12-10
  expect:
  - on-demand
  - pricing
- url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
  title: Managing costs with AWS Budgets (AWS)
  checked: 2026-12-10
  expect:
  - aws budgets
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
O financeiro revisa uma fatura em nuvem que cresceu mais rápido do que a receita. Descontos de computação cobrem apenas parte do ambiente, licenças premium de banco de dados dominam uma carga, cobranças de transferência de dados surpreendem duas equipes, e ninguém consegue explicar quais compromissos se aplicam a quais contas. Você precisa de uma revisão da arquitetura de preços que vá além das instâncias EC2, para licenças, serviços gerenciados e linhas de transferência, com uma estratégia do que comprometer e do que manter flexível.
:::

## O que você precisa saber

### Formatos de preço de serviços diferem e orientam o projeto

Cada serviço da AWS tem um preço diferente, e a arquitetura controla o medidor. O EC2 cobra tempo e formato. O RDS cobra horas de instância, mais armazenamento e E/S, conforme o mecanismo e as opções, com o preço do Aurora separando horas de instância de armazenamento e E/S e oferecendo uma opção otimizada para E/S para bancos de dados pesados em E/S. O DynamoDB cobra requisições e armazenamento sob cobrança sob demanda, ou unidades de capacidade provisionada sob cobrança provisionada. O Lambda cobra requisições e GB-segundos. O S3 cobra armazenamento por classe, requisições, e transferência de dados para fora. Balanceadores de carga cobram por hora mais unidades de uso. NAT gateways cobram por hora mais processamento de dados. Um projeto que otimiza apenas horas de instância perde os medidores que dominam cargas específicas.

Modelos de licença interagem com a escolha de serviço. Mecanismos comerciais de banco de dados carregam custo de licença dentro do preço do RDS para opções Oracle e SQL Server, enquanto o Aurora e mecanismos de código aberto evitam alguns prêmios de licença. Modelos BYOL para certos produtos transferem a propriedade da licença para o cliente. Instâncias Windows incluem a licença nas taxas horárias na maioria das Regions. Mover uma carga pesada em licença para um serviço gerenciado compatível com código aberto é uma decisão legítima de arquitetura de custo quando os testes de compatibilidade a sustentam, assim como o dimensionamento correto. O exame espera que candidatos leiam o modelo de preço do serviço no enunciado antes de recomendar um mecanismo de desconto.

A análise de licenças merece a mesma disciplina de medidor da análise de computação, porque prêmios de licença se escondem dentro de preços horários onde os engenheiros raramente olham. Um mecanismo de banco de dados com um pequeno prêmio de instância em um teste pode dominar o custo total no formato de produção de E/S e armazenamento, então comparações de mecanismos devem precificar o padrão completo da carga, incluindo duplicação Multi AZ, réplicas, armazenamento de backup e transferência de dados. Arranjos BYOL transferem o custo da licença para acordos de propriedade do cliente, cujos termos de conformidade restringem o posicionamento em nuvem e a mobilidade de instâncias, o que pode apagar economias aparentes quando as cargas precisam mudar de formato ou de Region. Prêmios de Windows e Linux comercial dentro do preço do EC2 seguem a mesma regra, relevantes quando um padrão de frota foi escolhido por familiaridade em vez de custo total. A migração para mecanismos gerenciados compatíveis com código aberto começa, portanto, com evidência de compatibilidade, teste do padrão de consulta e revisão das obrigações de licença, e depois precifica toda a pilha de medidores. O exame espera que perguntas de custo sejam respondidas ao nível do custo total da carga, e enunciados pesados em licença são armadilhas projetadas para candidatos que otimizam apenas a linha de hora de instância.

### Estratégia de compromissos em todo o ambiente

Compromissos devem seguir consumo comprovado e estável no nível organizacional, visível pelos Relatórios de Custo e Uso (Cost and Usage Reports) unidos a tags. Compute Savings Plans e Reserved Instances cobrem EC2 e famílias relacionadas de computação. Reserved Instances do RDS descontam horas de instância de banco de dados por um compromisso de formato. O preço de armazenamento do Amazon S3 não tem desconto geral de compromisso comparável à computação, então o trabalho de custo de armazenamento segue o projeto de classe e de ciclo de vida em vez disso. Programas empresariais de desconto e acordos privados de preço são construtos negociados cuja implicação de arquitetura é simplesmente manter o consumo nos serviços e Regions comprometidos que o acordo cobre.

Falhas de estratégia espelham falhas de instância única na escala do ambiente. Comprometer na estrutura de contas errada pode deixar descontos presos se o uso se move entre contas sem configurações de compartilhamento compreendidas. Comprometer com um serviço do qual o roteiro vai sair desperdiça dinheiro pelo período. Comprar compromissos antes do dimensionamento correto e antes que os caminhos de transferência de dados sejam corrigidos desconta os medidores errados. Uma cadência central de revisão recalcula a cobertura por serviço e conta, aposenta compromissos que não correspondem mais ao roteiro, e mantém cobertura flexível sob demanda para crescimento genuinamente variável. Registros de decisão de arquitetura declaram quais medidores estão comprometidos, quais permanecem flexíveis e por quê.

### Projetar o consumo para que o preço trabalhe a seu favor

Moldar o consumo é arquitetura. Janelas em lote podem usar Spot e classes mais baratas de armazenamento. Camadas sem estado escalam para zero fora do horário comercial onde o produto permite. Serviços serverless removem o custo ocioso para cargas de eventos com picos, ao preço da economia por requisição em taxas altas e estáveis, então o ponto de cruzamento é calculado a partir do volume de requisições em vez de presumido. O projeto de transferência de dados, tratado nas próximas lições, costuma importar mais do que descontos de instância para sistemas pesados em dados. O custo de observabilidade também pertence à revisão, porque logging de alto volume e retenção de métricas são custos legítimos, mas não gerenciados.

A previsão fecha o ciclo. Orçamentos com alertas capturam o consumo descontrolado antes do fim do mês. A detecção de anomalias sinaliza picos por serviço, conta e tag. Relatórios de showback usando tags do CUR atribuem preços efetivos com desconto às equipes, o que muda o comportamento de forma mais confiável do que palestras sobre desperdício. A resposta profissional de preços cobre, portanto, muito mais do que EC2: escolha de mecanismo ciente de licenças, medidores por serviço, cobertura organizacional de compromissos, moldagem do consumo e observabilidade financeira, cada um revisado em uma cadência.

## Como funciona na prática

Reconstrua a revisão da fatura a partir dos dados de custo e uso, por medidor de serviço e tag. O bloco de comandos consulta o custo por serviço para a revisão de compromissos.

```bash
aws ce get-cost-and-usage --time-period Start=2026-11-01,End=2026-12-01 --granularity MONTHLY --metrics UnblendedCost --group-by Type=DIMENSION,Key=SERVICE --region us-east-1
```

Passo 1: exporte os relatórios de custo e uso e decomponha os gastos por medidor de serviço: horas de computação, horas de banco de dados e E/S, armazenamento por classe, requisições, transferência de dados para fora, processamento NAT e uso de balanceador de carga. Nomeie os cinco principais medidores por conta.

Passo 2: para bancos de dados pesados em licença, teste um caminho de migração para Aurora ou compatível com código aberto em homologação, com verificações completas de compatibilidade de aplicativo e desempenho. Precifique a mudança pelo custo total dos medidores, e não só por horas de instância.

Passo 3: calcule a cobertura de compromissos por serviço a partir do uso estável, compre centralmente para a organização, e confirme a aplicação dos descontos entre contas na fatura. Aposente ou evite compromissos para serviços no roteiro de saída.

Passo 4: defina Budgets e alertas de anomalia por conta e tag, publique o showback com preços efetivos, e revise os medidores trimestralmente conforme mudanças de arquitetura movem o consumo entre serviços.

### Comparação

| Medidor de custo | Alavanca principal de projeto | Encaixe de compromisso |
| --- | --- | --- |
| Horas de instância de computação | Dimensionamento correto e mistura de modelos de compra | Savings Plans ou Reserved para linha de base comprovada |
| Horas de banco de dados, armazenamento e E/S | Escolha de mecanismo, opções Aurora, dimensionamento de instância | RDS Reserved para formatos estáveis de banco de dados |
| Volume de armazenamento e requisições | Projeto de classe de armazenamento e de ciclo de vida | Sem compromisso amplo, disciplina de classe em vez disso |
| Transferência de dados e processamento NAT | Projeto de caminho com endpoints e cache | Corrija os caminhos antes de comprometer qualquer outra coisa |
| Requisições e GB-segundos em serverless | Volume de requisições e dimensionamento de memória | Análise do ponto de cruzamento de computação, e não migração cega |

:::predict Um banco de dados funciona continuamente com demanda previsível, enquanto uma frota de desenvolvimento é usada apenas no horário comercial e pode ser desligada. Qual plano de compra melhor se ajusta a essas evidências?
Avalie um compromisso para a linha de base estável do banco de dados após confirmar o mecanismo, a região e as premissas de dimensionamento. Programe a frota de desenvolvimento para parar fora do horário de trabalho e meça a redução do uso antes de comprar qualquer compromisso adicional.
:::

:::warning Armadilhas comuns
- Descontar horas de EC2 enquanto o preço de banco de dados pesado em licença domina a fatura intocado.
- Comprometer com um serviço do qual o roteiro de produto sai no ano seguinte.
- Otimizar o preço da instância ignorando os medidores de transferência de dados e processamento NAT.
- Deixar descontos presos em contas cujo uso se moveu, sem nenhuma revisão de cobertura.
- Migrar para serverless por slogan, sem calcular o cruzamento por volume de requisições.
:::

:::exam-lens Foco do exame
- Leia o medidor de preço de cada serviço antes de escolher uma alavanca.
- Inclua escolhas de mecanismo cientes de licença na arquitetura de custo.
- Comprometa centralmente em relação ao uso estável comprovado, por serviço.
- Molde o consumo por ciclo de vida, escalonamento para zero e padrões em lote.
- Revise cobertura, desperdício e principais medidores em uma cadência trimestral.
:::

## Resumo

- Serviços diferentes cobram por medidores diferentes.
- O custo de licença pode dominar o custo total do banco de dados.
- Compromissos seguem medidores estáveis comprovados, revistos por serviço.
- Transferência e processamento NAT são projetos de custo de primeira ordem.
- O showback com preços efetivos muda o comportamento das equipes.
