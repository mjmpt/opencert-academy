---
id: saa-l-4.2
exam: saa-c03
lang: pt-br
title: "Computação com custo otimizado: opções de compra, Spot, Savings Plans e dimensionamento correto"
summary: "Como reduzir o custo de computação do EC2 e de contêineres escolhendo entre On-Demand, Savings Plans, Reserved Instances e Spot, dimensionando com o Compute Optimizer, usando Graviton e serviços sem servidor, e agendando recursos que não são de produção."
---

## Cenário

Um varejista online roda 120 instâncias EC2, todas On-Demand. Os servidores web de produção ficam no ar 24 horas por dia, com cerca de 15% de CPU em tipos de instância grandes. O processamento noturno de imagens roda em uma frota que fica ociosa 20 horas por dia. Os ambientes de desenvolvimento e de teste ficam ligados o fim de semana inteiro. O CFO pede à equipe de arquitetura que corte um terço dos gastos com computação neste trimestre, sem prejudicar o desempenho do site dos clientes.

## O que você precisa saber

### Opções de compra

| Opção | Compromisso | Desconto | Melhor para |
|---|---|---|---|
| On-Demand | Nenhum | Nenhum | Cargas de curto prazo, imprevisíveis ou novas |
| Savings Plans (Compute) | 1 ou 3 anos de gasto em US$/hora | Significativo | Uso constante entre EC2, Fargate e Lambda, qualquer família ou Região |
| Savings Plans (instância EC2) | 1 ou 3 anos, uma família de instância em uma Região | Maior | Uso estável de uma família específica |
| Reserved Instances (Standard, Conversível) | 1 ou 3 anos para atributos específicos | Significativo | EC2 constante e alguns serviços gerenciados, como o RDS |
| Spot Instances | Nenhum | Descontos grandes | Trabalhos tolerantes a falhas, flexíveis e que podem ser interrompidos |
| Dedicated Hosts / Instances | Varia | Nenhum (adicional) | Necessidades de licenciamento ou conformidade |

Os **Savings Plans** se aplicam automaticamente ao uso correspondente, até o valor horário comprometido. Os **Compute Savings Plans** são os mais flexíveis: valem entre famílias de instância, tamanhos, sistemas operacionais e Regiões, e também cobrem Fargate e Lambda. As **Reserved Instances** estão vinculadas a atributos da instância; as RIs **Conversíveis** podem ser trocadas. As **Reservas de Capacidade** garantem capacidade em uma AZ, mas não dão desconto por si só; combine-as com Savings Plans ou RIs.

### Instâncias Spot

O Spot usa capacidade ociosa do EC2 com um desconto grande. A AWS pode recuperá-la com um **aviso de interrupção de dois minutos**. O Spot se encaixa em trabalhos em lote, builds de CI, renderização, big data e contêineres sem estado. Projete para a interrupção: faça pontos de verificação (checkpoints) do trabalho, use **grupos do Auto Scaling com instâncias mistas** (base On-Demand mais Spot), distribua por vários tipos de instância e AZs, e use a estratégia de alocação otimizada para capacidade para reduzir as taxas de interrupção.

### Dimensionamento correto

O **AWS Compute Optimizer** analisa as métricas do CloudWatch e recomenda tipos e tamanhos de instância melhores para EC2, grupos do Auto Scaling, EBS, Lambda e ECS no Fargate. Dimensione corretamente antes de comprar compromissos, senão você se compromete com desperdício. Instale o agente do CloudWatch para as métricas de memória, o que melhora as recomendações.

### Escolhas de arquitetura que reduzem custos

- As instâncias **Graviton** (baseadas em Arm) costumam oferecer melhor relação preço-desempenho para cargas compatíveis.
- O **Auto Scaling** ajusta a capacidade à demanda, em vez de dimensionar para o pico o dia inteiro.
- Serviços **sem servidor**, como Lambda e Fargate, cobram pelo uso real; são bons para cargas irregulares ou de baixo volume.
- Os **contêineres** colocam mais cargas em cada instância.
- **Agendamento**: pare as instâncias de desenvolvimento e de teste fora do horário de trabalho com o Instance Scheduler ou com regras do EventBridge.

### Visibilidade

Use o **Cost Explorer** para ver o uso por serviço, conta e tag, as **recomendações de Savings Plans** para o tamanho do compromisso, o **AWS Budgets** para alertas e as **tags de alocação de custos** para que cada equipe veja os próprios custos.

## Como funciona na prática

Plano do varejista:

```text
1. Visibilidade: ativar as tags de alocação de custos (equipe, ambiente); Cost Explorer por tag
2. Dimensionar: Compute Optimizer -> camada web m5.2xlarge com 15% de CPU -> m7g.large (Graviton)
   após testes de carga; Auto Scaling mínimo 4, máximo 16, rastreamento de alvo em 50% de CPU
3. Comprometer: depois de dimensionar, comprar um Compute Savings Plan de 1 ano para a linha de base constante
   (cerca de 70% do gasto On-Demand após o dimensionamento)
4. Spot: frota de processamento de imagens como grupo do Auto Scaling com política de instâncias mistas,
   OnDemandBaseCapacity 0, Spot em 6 tipos de instância, otimizado para capacidade; checkpoints do trabalho no S3
5. Agendar: instâncias de desenvolvimento e teste param às 19:00 e iniciam às 07:00 em dias úteis; desligadas nos fins de semana
6. Acompanhar: revisão mensal da economia no Cost Explorer; alerta do Budgets em 80% da meta
```

Um trecho de política de instâncias mistas para a frota em lote:

```text
"MixedInstancesPolicy": {
  "InstancesDistribution": {
    "OnDemandBaseCapacity": 0,
    "OnDemandPercentageAboveBaseCapacity": 0,
    "SpotAllocationStrategy": "capacity-optimized"
  },
  "LaunchTemplate": {
    "Overrides": [ {"InstanceType":"c6i.xlarge"}, {"InstanceType":"c6a.xlarge"},
                   {"InstanceType":"c7g.xlarge"}, {"InstanceType":"m6i.xlarge"} ]
  }
}
```

### Conta aproximada de economia

Se a camada web custa 40.000 USD por mês em On-Demand e o dimensionamento correto a reduz pela metade, para 20.000 USD, um Savings Plan que cubra 70% disso (14.000 USD) com um desconto de, digamos, 30%, economiza cerca de 4.200 USD a mais. O Spot para a frota em lote e o agendamento de desenvolvimento e teste somam economias adicionais. A ordem importa: dimensione primeiro, depois comprometa, e só então otimize o restante.

### Acompanhando os compromissos

Os compromissos só economizam se forem usados. Monitore os relatórios de **utilização** e de **cobertura** dos Savings Plans. Utilização baixa significa que você se comprometeu demais; cobertura baixa significa que poderia se comprometer mais. Revise a cada trimestre, e alinhe os novos compromissos às migrações planejadas, para não se comprometer com famílias de instância que você está prestes a abandonar.

### Custos de contêineres e de serviços sem servidor

Para contêineres, o **ECS e o EKS em EC2** permitem usar Savings Plans, provedores de capacidade Spot e empacotamento (bin packing) para preencher as instâncias; o **Fargate** elimina a gestão de instâncias e suporta o **Fargate Spot** para tarefas interrompíveis, e os Compute Savings Plans também cobrem o Fargate. Para o Lambda, o custo depende de requisições, duração e tamanho de memória; mais memória pode terminar mais rápido e, às vezes, custar menos, então ajuste-a com medições reais. Funções Lambda que rodam o tempo todo com alto volume podem sair mais baratas como contêineres. Escolha o modelo pelo padrão de uso: carga alta e constante favorece instâncias com compromissos, e carga irregular ou baixa favorece serviços sem servidor.

### Governança que mantém a economia

A economia desaparece quando ninguém é dono dela. Dê a cada equipe um relatório mensal de custos por tag, configure o AWS Budgets por conta com alertas para os responsáveis, e use as políticas de controle de serviço ou as políticas de tags do AWS Organizations para exigir tags de alocação de custos em novos recursos. Uma revisão mensal curta das dez maiores variações de custo pega desperdícios novos cedo, como uma frota de teste de carga esquecida ou uma instância superdimensionada lançada para uma demonstração.

## Armadilhas comuns

- **Comprar Reserved Instances ou Savings Plans antes de dimensionar.**
- **Rodar cargas com estado e sensíveis a interrupções no Spot** sem um plano de contingência.
- **Usar um único tipo de instância Spot**, o que aumenta as interrupções.
- **Deixar ambientes que não são de produção ligados 24 horas por dia, 7 dias por semana.**
- **Ignorar o Graviton** em cargas compatíveis.
- **Não usar tags**, então nenhuma equipe é dona dos próprios custos.

## Foco do exame

- Escolha entre On-Demand, Savings Plans, Reserved Instances, Spot e opções dedicadas para uma carga.
- Projete arquiteturas baseadas em Spot que tolerem interrupções.
- Dimensione com o Compute Optimizer e use o Auto Scaling.
- Use serviços sem servidor, contêineres, Graviton e agendamento para reduzir o custo de computação.

## Resumo

- Dimensione primeiro, depois comprometa com Savings Plans ou RIs para o uso constante.
- O Spot oferece descontos grandes para cargas flexíveis e que podem ser interrompidas.
- Os Compute Savings Plans oferecem a maior flexibilidade entre serviços e Regiões.
- Agende os recursos que não são de produção e use o Auto Scaling para cargas variáveis.
- Acompanhe a utilização e a cobertura dos compromissos.
