---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: pt-br
title: "Computação com custo otimizado: opções de compra, Spot, Savings Plans e right-sizing"
summary: "Escolha uma opção de compra EC2 a partir de um perfil de demanda medido e diferencie um compromisso de preço de uma garantia de capacidade."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três cargas de computação aparecem na mesma fatura
Uma editora executa uma frota web EC2 durante toda a semana, abre workers extras em lançamentos de livros e executa jobs de renderização que podem reiniciar a partir de checkpoints. A frota de staging também fica ativa durante a noite, quando ninguém a usa. O financeiro pergunta em que gastos a equipe pode se comprometer e quais custos podem cair junto com a demanda. O chamado de operações exige provas de que o tráfego de lançamento e o prazo de renderização continuarão atendidos após qualquer mudança.
:::

## Meça a demanda de base antes de mudar a forma de compra

Liste o uso por hora e por mês para cada carga de trabalho. Separe a computação elegível e estável do uso variável. Use recomendações do AWS Compute Optimizer e dados do CloudWatch para encontrar recursos superdimensionados. Sempre revise as métricas e o período de observação. Uma instância com média mensal baixa ainda pode ter o tamanho correto se atender a um pico recorrente de apenas uma hora. Colete latência, throughput e pressão de recursos durante o pico usando a mistura real de solicitações. Primeiro faça o right-sizing da carga para que o compromisso proposto cubra recursos que a equipe espera manter.

Se a frota de staging atender somente ao horário de trabalho programado, revise os horários automatizados de início e parada e identifique quem é responsável por cada exceção. Parar uma instância EC2 pode pausar a cobrança de computação da instância enquanto outros recursos, como volumes EBS, continuam sendo cobrados. O staging ainda pode precisar executar um lote noturno ou um teste. Confira se a programação permite esses trabalhos, documente o fuso horário e confirme que o teste crítico pode ser executado a tempo. Revise separadamente o armazenamento sem uso e os demais recursos.

| Demanda ou restrição | Opção | Verificação |
|---|---|---|
| Computação incerta ou de curta duração | On-Demand | Uso real por hora e surgimento de uma linha de base recorrente |
| Gasto previsível com mudanças de família de instância ou Região | Compute Savings Plans | Gasto elegível e utilização dentro do compromisso por hora |
| Uso estável de família EC2 em uma Região | EC2 Instance Savings Plans | Escopo correspondente da instância e efeito de uma migração planejada na linha de base |
| Configurações correspondentes a um compromisso EC2 existente | EC2 Reserved Instance aplicável | Atributos de cobrança e se o escopo é Regional ou zonal |
| Workers tolerantes a interrupção | EC2 Spot Instances | Recuperação de checkpoints e diversidade de capacidade |
| Capacidade disponível garantida para atributos EC2 específicos em uma AZ | On-Demand Capacity Reservation correspondente | Capacidade disponível, posicionamento e requisitos de recuperação |

## Separe o desconto da reserva de capacidade

Compute Savings Plans cobrem uso elegível de EC2, Fargate e Lambda sob um compromisso de gasto por hora durante o prazo. EC2 Instance Savings Plans têm escopo de uma família de instâncias e Região selecionadas. Um plano pode aplicar tarifas com desconto quando o uso e os termos correspondem. Se o uso elegível cair, a parte não utilizada do compromisso continua sendo um custo. Comece o modelo com a linha de base que a editora espera durante as horas de baixa demanda; depois, compare o que ainda seria cobrado à tarifa On-Demand durante um lançamento. Inclua uma provável mudança de família de instâncias ou Região na previsão.

Savings Plans aplicam tarifas ao uso elegível. Reserve separadamente capacidade real em uma AZ se a editora precisar conseguir iniciar uma configuração EC2 específica em um cenário de recuperação. Uma On-Demand Capacity Reservation é um mecanismo de capacidade com atributos de instância específicos. Uma EC2 Zonal Reserved Instance pode incluir uma reserva de capacidade para seu escopo correspondente, enquanto uma Regional Reserved Instance oferece o benefício de cobrança sem reservar capacidade em uma AZ específica. Antes de usar um mecanismo para atender ao objetivo do outro, confirme os compromissos atuais da conta, os requisitos de disponibilidade e as regras de correspondência das instâncias.

Em um cálculo de treinamento, suponha que a equipe avalie um compromisso por hora de 10 unidades monetárias e use 9,8 nas tarifas de Savings Plans em uma hora. A utilização é de 98%. Esse número não indica que proporção de todo o uso elegível recebeu desconto. A cobertura responde à segunda pergunta. Uma utilização alta do compromisso pode coexistir com um volume considerável de uso elegível cobrado a tarifas On-Demand. Acompanhe os dois relatórios e mantenha as hipóteses por carga de trabalho junto da estimativa. A equipe pode escolher uma linha de base menor e aceitar deliberadamente o uso de pico sem cobertura.

## Leia a utilização em um período real de relatório

O [guia de utilização do Savings Plans](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html) explica como o percentual é medido. A referência da [AWS CLI para utilização](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html) define o período e os campos de resposta. A consulta somente leitura a seguir projeta valores agregados para um intervalo de relatório de treinamento. Use uma conta de relatórios de custo e um profile autorizado para Cost Explorer. Atualize os limites para um período concluído dentro do intervalo histórico aceito pela API. A data inicial é inclusiva e a final é exclusiva.

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

Registre se os dados da conta escolhida incluem outras equipes e todos os serviços AWS aplicáveis. Um agregado pode parecer saudável enquanto a carga web diminui e o uso de outro serviço consome o restante. Na revisão, identifique o que o compromisso realmente cobre e se esse consumo deve continuar. Compare períodos consecutivos com o mesmo escopo de relatório. A consulta do laboratório lê as métricas e não cria, compra nem altera um compromisso de preço.

## Ensaie uma interrupção Spot e meça o custo por resultado

Use Spot para jobs de renderização que podem parar e retomar. Armazene checkpoints em armazenamento durável e confirme que uma instância substituta consegue lê-los. Se o agendamento permitir, prefira uma faixa de tipos de instância e pools de capacidade compatíveis para que a interrupção de um pool não pare toda a fila. O EC2 envia um aviso antes de interromper uma instância Spot, normalmente com dois minutos de antecedência. A hibernação começa imediatamente quando esse comportamento de interrupção é selecionado. Faça com que a política de checkpoint não dependa de receber um aviso a tempo.

Em uma execução de treinamento, simule a perda de um worker na metade de um job de codificação. Confirme que o próximo worker restaura o último checkpoint e gera a mesma saída final da execução sem interrupções. Meça o tempo gasto refazendo trabalho e a espera por outro worker. Uma tarifa unitária menor ainda pode ser uma escolha ruim se os reinícios repetidos impossibilitarem cumprir o prazo. Mantenha capacidade estável apropriada para solicitações ou trabalhos que não toleram interrupções.

Para migrar para AWS Graviton, teste a arquitetura do aplicativo e as dependências de build antes de estimar a economia. Para migrar para Lambda ou Fargate, compare o tempo ou a duração reais, os recursos, a quantidade de solicitações e os requisitos de capacidade para a mesma carga. Inclua os objetivos de serviço e as janelas de mudança na comparação. Uma estimativa de custo é útil quando pode ser conferida com uma carga representativa concluída e o consumo correspondente.

:::exam-lens Combine uso previsível, tolerância a interrupções e necessidade de capacidade
Compare o uso estável real com o compromisso comercial. Use Spot quando o trabalho puder reiniciar e meça esse comportamento. Se o cenário exigir capacidade AWS em uma AZ específica, confira explicitamente o mecanismo aplicável de garantia de capacidade.
:::

## Confira as decisões de compra em relação às datas contratuais

Registre a data de encerramento do aplicativo atual, qualquer migração planejada e a data em que o financeiro espera aprovar. Faça a previsão do uso coberto durante a sobreposição. Recalcule a utilização esperada depois que o ambiente antigo for removido, para que um pico temporário de migração não determine um compromisso de vários anos. Mantenha uma observação sobre a demanda que ainda precisa de uma reserva de capacidade mesmo quando o compromisso financeiro for revisado.
