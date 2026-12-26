---
id: sap-l-3.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.1
lang: pt-br
title: 'Projetar em torno dos modelos de preço da AWS para computação: On-Demand, Reserved, Savings Plans e Spot'
summary: O On-Demand compra flexibilidade, compromissos compram linhas de base com desconto. O Spot só está seguro onde a interrupção foi projetada.
  Savings Plans comprometem dólares de computação, Reserved Instances comprometem formatos. O dimensionamento correto deve preceder o compromisso,
  ou os descontos travam o desperdício. Cobertura e desperdício são métricas recorrentes de governança.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
  title: What are Savings Plans (AWS)
  checked: 2026-12-10
  expect:
  - savings plans
- url: https://aws.amazon.com/ec2/pricing/on-demand/
  title: Amazon EC2 On-Demand pricing (AWS)
  checked: 2026-12-10
  expect:
  - on-demand
  - pricing
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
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
Uma plataforma roda 120 instâncias EC2 em uma linha de base estável, mais um lote noturno que sobe para 300. Toda instância é On-Demand, o financeiro pergunta por que a linha de base estável paga preço cheio por anos de uso previsível, e uma tentativa de economizar movendo tudo para Spot causou falhas em lote durante interrupções de capacidade. Você precisa de um projeto de compra de computação que associe o compromisso à previsibilidade e o risco de capacidade à tolerância da carga.
:::

## O que você precisa saber

### Modelos de preço como alocação de risco

O preço On-Demand cobra por segundo ou por hora, sem compromisso, o que atende picos imprevisíveis, experimentos de curta duração e cargas cujo formato ainda está sendo aprendido. Reserved Instances comprometem uma configuração específica de instância em uma Region por um ou três anos em troca de um desconto, com opções de flexibilidade regional e variantes conversíveis que trocam família ou tamanho. Savings Plans comprometem um valor em dólares por hora de uso elegível de computação por um ou três anos, em vez de um formato específico de instância, aplicando descontos automaticamente entre famílias, tamanhos e Regions dentro do escopo do serviço. Spot Instances usam capacidade ociosa com descontos profundos, com avisos de interrupção quando a capacidade é retomada, o que atende trabalho tolerante a falhas, sem estado e em lote que pode salvar pontos de controle ou reiniciar.

A pergunta de arquitetura é a previsibilidade. A carga de base que roda em toda hora do ano é a candidata ao compromisso, porque o compromisso não usado desperdiça dinheiro exatamente como instâncias ociosas. A carga variável pertence ao On-Demand ou ao Spot, conforme a tolerância à interrupção. Cargas novas ou em rápida mudança devem provar o formato delas no On-Demand antes do compromisso, porque um compromisso de três anos com a família errada trava o desperdício. Savings Plans reduzem o risco de formato em comparação com Reserved Instances clássicos, porque a computação pode se mover entre famílias e tamanhos sob o compromisso, ainda exigindo uma previsão de utilização. O exame testa essa associação do formato da carga ao modelo de preço, e não o percentual de desconto.

A aritmética da cobertura de compromissos merece um hábito concreto, porque percentuais enganam quando são lidos sem as horas subjacentes. A cobertura responde a que parcela do uso elegível um compromisso descontou, enquanto o desperdício responde a que parcela do compromisso ficou sem uso, e os dois números são necessários antes de elogio ou alarme. Um plano com cem por cento de cobertura e vinte por cento de desperdício comprou compromisso demais para a linha de base real, enquanto noventa por cento de cobertura com zero desperdício pode ser o ponto econômico correto, onde o uso restante permanece flexível para crescer. A movimentação de família de instância após a compra complica ainda mais a leitura, já que Savings Plans acompanham a computação elegível entre formatos, enquanto formatos rígidos de Reserved deixam descontos presos quando as equipes redimensionam. Revisões trimestrais recalculam, portanto, a cobertura e o desperdício por conta e preveem o formato dos trimestres seguintes a partir de itens do roteiro, como migrações para contêineres, lançamentos de produtos novos e desativações. A centralização da autoridade de compra importa aqui porque uma compra entusiasmada de três anos em uma única conta pode prender mais dinheiro do que um programa diligente de dimensionamento correto economiza em um ano. O artefato de governança é uma previsão viva, vinculada a tags, para que as decisões de produto vejam preços efetivos em vez de taxas de catálogo.

### Dimensionamento correto antes do compromisso

Um compromisso aplicado a instâncias superdimensionadas desconta o desperdício em vez de removê-lo. O dimensionamento correto usa a utilização do CloudWatch e recomendações no estilo AWS Trusted Advisor ou Compute Optimizer para escolher famílias de instância que correspondam ao comportamento de CPU, memória e rede, incluindo instâncias baseadas em Graviton onde a compatibilidade com Linux ARM permite um custo menor por desempenho. Os custos de armazenamento e de rede anexados seguem as escolhas de instância, então uma instância menor, com volumes EBS dimensionados corretamente, remove o desperdício em várias linhas. A previsão bidirecional importa: planos de crescimento aumentam o compromisso seguro, enquanto uma migração planejada para contêineres ou serverless diminui o uso futuro de EC2 e argumenta por Savings Plans flexíveis em vez de formatos rígidos de Reserved.

Opções de compra interagem com padrões de arquitetura. Grupos de Auto Scaling podem misturar capacidade de base On-Demand com capacidade Spot para rajadas, diversificada entre tipos de instância e zonas, para que uma única retomada de pool Spot não esvazie o grupo. Sistemas em lote projetam salvamento de pontos de controle e novas tentativas idempotentes, para que interrupções de Spot desperdicem minutos em vez de trabalhos. Camadas web sem estado podem até rodar em grande parte no Spot quando combinadas com mínimos On-Demand e substituição rápida. O padrão errado no cenário é o pensamento de modelo único: tudo Spot quebra serviços previsíveis, tudo On-Demand paga demais pela linha de base. Projetos profissionais dividem a frota por tolerância e preveem cada fatia separadamente.

### Previsão e governança de compromissos

Decisões de compromisso precisam de uma previsão fundamentada em dados de uso. Relatórios de Custo e Uso (Cost and Usage Reports), com identificadores de instância, mostram horas reais por família, tamanho, Region e tag, o que suporta um cálculo de utilização e cobertura: que percentual do uso estável um compromisso proposto cobriria, e que desperdício aparece se a demanda cair. Revisões trimestrais de rebalanceamento ajustam os compromissos conforme o ambiente evolui. Descontos próprios aplicados automaticamente no nível da fatura devem ser visíveis na alocação de custos, para que as equipes vejam preços efetivos, porque caso contrário os números de rateio enganam as decisões de produto.

Barreiras impedem a proliferação de compromissos. A autoridade de compra fica com a equipe central de plataforma, sob SCPs ou política do IAM que as contas de carga não podem usar para comprar compromissos de três anos casualmente. Alertas disparam quando a cobertura cai, quando o desperdício de compromisso não usado cresce, ou quando uma equipe lança grandes frotas On-Demand fora do modelo. Registros de arquitetura declaram a linha de base presumida, a tolerância à interrupção por carga, e a data de revisão. O exame espera que candidatos recomendem On-Demand para formatos de aprendizado e com picos, compromissos para linhas de base comprovadas, e Spot apenas onde o tratamento de interrupção é projetado, com o dimensionamento correto executado antes de qualquer compra de compromisso.

## Como funciona na prática

Divida a frota: comprometa a linha de base comprovada com Savings Plans, mantenha a rajada no On-Demand, e mova o lote salvável para Spot diversificado. O bloco de comandos cria um formato de grupo de Auto Scaling que mistura opções de compra por configurações no estilo provedor de capacidade.

```bash
aws autoscaling create-auto-scaling-group --auto-scaling-group-name orders-web --min-size 20 --max-size 120 --desired-capacity 40 --vpc-zone-identifier subnet-111aaa,subnet-222bbb --region us-east-1
```

Passo 1: exporte noventa dias de uso de instância dos relatórios de custo por família, tamanho e tag. Identifique a linha de base estável que rodou continuamente, o padrão previsível de lote, e picos verdadeiros que duraram horas.

Passo 2: faça primeiro o dimensionamento correto da linha de base, incluindo um piloto com Graviton para cargas Linux compatíveis, e confirme o desempenho em homologação. Dimensione o compromisso do Savings Plan para a linha de base comprovada, com uma meta de cobertura que tolere erro de previsão.

Passo 3: mantenha a camada web sem estado em uma mistura de capacidade de base comprometida e rajada On-Demand, escalando por acompanhamento de meta. Reinicie o experimento falho de tudo Spot: o lote vai para o Spot apenas com salvamento de pontos de controle, pools diversificados de instância e lógica de nova tentativa, com reserva On-Demand para trabalhos críticos de prazo.

Passo 4: centralize a autoridade de compra, alarme sobre cobertura e desperdício, e revise o compromisso trimestralmente em relação às migrações para contêineres ou serverless que mudam o formato do EC2.

### Comparação

| Formato da carga | Modelo de preço | Requisito de projeto |
| --- | --- | --- |
| Desconhecido ou com picos, curta duração | On-Demand | Sem compromisso até o formato ser provado |
| Linha de base estável por um ano ou mais | Savings Plans ou Reserved Instances | Previsão dimensionada corretamente, com meta de cobertura |
| Trabalho interrompível sem estado ou em lote | Spot Instances | Salvamento de pontos de controle, novas tentativas e pools diversificados |
| Camada web mista | Linha de base comprometida mais rajada On-Demand | Auto Scaling entre zonas em uma camada sem estado |
| Formatos de instância em rápida mudança | Savings Plans em vez de formatos rígidos de Reserved | Flexibilidade entre família, tamanho e Region |

:::predict Uma revisão de dimensionamento mostra que a frota de computação operou perto da mesma linha de base por seis meses, mas o compromisso proposto cobre o pico e os tamanhos recentes das instâncias estão programados para mudar. Com o que o comprador deve se comprometer agora?
Comprometa-se apenas com a linha de base estável medida após o dimensionamento correto e a revisão de compatibilidade. Mantenha o pico incerto em capacidade flexível On-Demand e reavalie a cobertura após a mudança das instâncias, em vez de fixar o pico atual.
:::

```oca-lab
{
  "id": "sap-l-3.1-branch",
  "type": "branch",
  "title": "Escolha o escopo do compromisso",
  "prompt": "Leia as evidências em cada ponto de decisão e escolha a ação correspondente.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Os dados de custo mostram uma linha de base estável, um pico sazonal e uma futura mudança de família de instâncias. Qual decisão de compra a pessoa responsável por FinOps deve aprovar nesta revisão?",
      "choices": [
        {
          "label": "Assuma um compromisso com a linha de base estável após o dimensionamento correto e cubra a demanda de pico incerta com flexibilidade até medir o efeito da mudança de família.",
          "verdict": "best",
          "outcome": "A compra cobre a demanda estável medida sem pagar tarifas de compromisso pelo pico sazonal.",
          "explain": "Mantenha flexível o pico incerto e reavalie o compromisso após medir a mudança de família das instâncias.",
          "next": "second"
        },
        {
          "label": "Assuma um compromisso com o pico atual usando reservas rígidas de instâncias antes de validar a mudança de família planejada.",
          "verdict": "avoid",
          "outcome": "A reserva fixaria a capacidade de pico enquanto a demanda e a compatibilidade da família de instâncias continuam incertas.",
          "explain": "Uma configuração rígida pode deixar compromisso sem uso após o dimensionamento correto ou a migração; primeiro verifique a linha de base e a compatibilidade."
        }
      ]
    },
    "second": {
      "prompt": "O dimensionamento correto reduziu a linha de base estável, e o uso continua estável abaixo da previsão original. O que a pessoa responsável deve verificar antes de renovar a cobertura?",
      "choices": [
        {
          "label": "Recalcule a cobertura com base no uso e na compatibilidade atuais e assuma um compromisso apenas com a linha de base verificada.",
          "verdict": "best",
          "outcome": "A compra revisada reflete a linha de base estável menor e a compatibilidade atual da família.",
          "explain": "Use evidências atuais de uso e compatibilidade antes de renovar um compromisso; mantenha flexível a demanda incerta."
        },
        {
          "label": "Renove o compromisso da previsão original sem verificar o uso atual nem a compatibilidade da família de instâncias.",
          "verdict": "avoid",
          "outcome": "Isso renovaria uma capacidade que o dimensionamento correto já mostrou que talvez não seja necessária.",
          "explain": "A previsão original antecede a redução medida e a mudança de família planejada, portanto não é uma base sólida para renovação."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Comprometer três anos em instâncias superdimensionadas e descontar desperdício em escala.
- Rodar serviços previsíveis com estado no Spot sem tratamento de interrupção.
- Comprar formatos rígidos de Reserved para uma frota prestes a migrar para contêineres.
- Misturar modelos de compra sem ler a utilização por família e tag a partir dos dados de custo.
- Permitir que toda conta compre compromissos, sem nenhuma revisão central de cobertura ou desperdício.
:::

:::exam-lens Foco do exame
- Associe modelos de preço à previsibilidade e à tolerância à interrupção.
- Faça o dimensionamento correto antes do compromisso, incluindo opções Graviton onde compatíveis.
- Use Savings Plans para compromisso flexível de linha de base e Spot para tolerância a falhas projetada.
- Preveja a cobertura a partir de dados de custo e uso, e revise trimestralmente.
- Centralize a autoridade de compra e alarme sobre cobertura e desperdício.
:::

## Resumo

- O On-Demand compra flexibilidade, compromissos compram linhas de base com desconto.
- O Spot só está seguro onde a interrupção foi projetada.
- Savings Plans comprometem dólares de computação, Reserved Instances comprometem formatos.
- O dimensionamento correto deve preceder o compromisso, ou os descontos travam o desperdício.
- Cobertura e desperdício são métricas recorrentes de governança.
