---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: pt-br
title: "Modelos de preço da AWS: On-Demand, Savings Plans, Reserved, Spot e opções dedicadas"
summary: "Qual opção de compra de computação serve para cada carga de trabalho, como funcionam o pagamento antecipado e o compartilhamento no AWS Organizations, como a transferência de dados é cobrada e como as camadas de armazenamento mudam o preço."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

Uma startup de análise de vídeo tem quatro tipos de computação e uma conta que cresceu mais rápido do que a receita. Uma API web roda todas as horas do ano com carga estável. Um job noturno em lote processa as filmagens, pode reiniciar se for interrompido e termina quando termina. Um banco de dados licenciado precisa de um servidor físico porque a licença conta sockets. Duas vezes por ano a empresa faz uma grande demonstração para clientes e precisa ter certeza de que a capacidade existe em uma Zona de Disponibilidade naquele dia. O responsável financeiro abre um chamado: "Para cada carga de trabalho, qual é a opção mais barata que ainda funciona, e o que devemos contratar como compromisso?"

## O que você precisa saber

### Opções de compra de computação

| Opção | Como funciona | Compromisso | Indicada para |
|---|---|---|---|
| **On-Demand Instances** | Paga por segundo ou hora pelo que roda | Nenhum | Cargas curtas, imprevisíveis ou novas, testes |
| **Savings Plans** | Compromete-se com um valor em dólares de uso de computação por hora, por um ou três anos, por uma taxa menor | 1 ou 3 anos | Uso constante que pode mudar de tipo de instância ou de serviço |
| **Reserved Instances (RIs)** | Compromete-se com uma configuração específica de instância em uma Região ou AZ por um ou três anos | 1 ou 3 anos | Uso constante de um tipo de instância conhecido; também oferecidas para RDS e outros serviços |
| **Spot Instances** | Usa capacidade ociosa do EC2 com grande desconto; a AWS pode interrompê-la; os avisos são best-effort | Nenhum | Jobs tolerantes a falhas e flexíveis: lote, builds de CI, renderização, análise |
| **Dedicated Hosts** | Um servidor físico totalmente dedicado a você, com visibilidade de sockets e núcleos | On-Demand ou reservado | Licenças por socket ou por núcleo, conformidade |
| **Dedicated Instances** | Suas instâncias em hardware não compartilhado com outros clientes, sem controle no nível do host | On-Demand ou reservado | Requisitos de isolamento sem necessidade de licença |
| **On-Demand Capacity Reservations** | Reserva capacidade em uma AZ específica por qualquer período, cobrada pela tarifa On-Demand | Nenhum; cancele quando quiser | Capacidade garantida para eventos ou planos de recuperação |

### Savings Plans em mais detalhes

Existem vários tipos de Savings Plans. Dois são os mais importantes para esta prova:

- **Compute Savings Plans** se aplicam ao uso de EC2 independentemente da família, do tamanho, da AZ, da Região ou do sistema operacional da instância, e também ao AWS Fargate e ao AWS Lambda. São os mais flexíveis.
- **EC2 Instance Savings Plans** se aplicam a uma família de instâncias em uma Região, com um desconto maior em troca de menos flexibilidade.

Você se compromete com um gasto por hora, como 10 dólares de computação por hora. O uso até esse valor recebe a taxa com desconto; o uso acima dele é cobrado como On-Demand.

### Opções de pagamento antecipado

Savings Plans e Reserved Instances oferecem pagamento **total antecipado**, **parcial antecipado** e **sem antecipação**. Mais pagamento antecipado dá um desconto maior. Prazos de três anos dão descontos maiores do que prazos de um ano.

### Compartilhando descontos no AWS Organizations

Com a cobrança consolidada do AWS Organizations, o desconto de Reserved Instances e de Savings Plans comprados em uma conta pode ser aplicado ao uso equivalente em outras contas da mesma organização. A conta de gerenciamento pode desativar o compartilhamento para contas específicas. Isso permite que uma equipe central compre compromissos para a empresa inteira.

### Preço da transferência de dados

| Tráfego | Cobrança típica |
|---|---|
| **De entrada**, da internet para a AWS | Geralmente sem cobrança |
| **De saída**, da AWS para a internet | Cobrada por GB, com valor menor por GB em volumes maiores |
| **Entre Regiões** | Cobrada por GB |
| **Entre Zonas de Disponibilidade** em uma Região | Cobrada para muitos serviços |
| **Dentro de uma mesma AZ**, usando IPs privados | Muitas vezes gratuita |

A transferência de dados de saída é um dos três principais direcionadores de custo, junto com computação e armazenamento. O Amazon CloudFront pode reduzir o custo de entregar conteúdo aos usuários.

### Preço do armazenamento

O armazenamento é cobrado principalmente por GB-mês. As classes mais baratas trocam um preço menor de armazenamento por taxas de recuperação, durações mínimas de armazenamento ou acesso mais lento. O S3 Standard custa mais por GB do que o S3 Glacier Deep Archive, mas não tem taxa de recuperação. Os tipos de volume do EBS variam de preço conforme o desempenho, e os IOPS provisionados aumentam o custo. Requisições, como chamadas PUT e GET do S3, também são cobradas.

## Como funciona na prática

O responsável financeiro e o arquiteto analisam as cargas de trabalho.

### Dimensionando o Savings Plan

O arquiteto abre as recomendações de Savings Plans no console de Faturamento e Gerenciamento de Custos. Com base nos últimos 30 dias, ele sugere um compromisso por hora e mostra a economia estimada. A equipe se compromete com um valor um pouco abaixo da linha de base constante, para que cada dólar comprometido seja usado, e deixa os picos rodarem em On-Demand.

### Tornando o Spot seguro

O job em lote salva o progresso depois de cada arquivo de vídeo. Avisos de interrupção do Spot são best-effort. Interrupções de parada ou término normalmente oferecem dois minutos; quando a hibernação é escolhida, ela começa imediatamente quando o aviso é emitido. O job salva o progresso após cada arquivo e reinicia a partir do último checkpoint. Não dependa do aviso para terminar um arquivo: ele pode chegar tarde ou não chegar a tempo. Usar vários tipos de instância aumenta a chance de haver capacidade ociosa disponível.

### Comparando a conta

### Validar o desenho de interrupção antes da compra

Para uma carga tolerante a interrupções, o ticket deve definir como salvar progresso, como reiniciar o trabalho e onde persistir o checkpoint. Use mais de um tipo de instância quando isso fizer sentido para ampliar as opções de capacidade, e teste retomada a partir de um arquivo já concluído. A notificação de Spot não é um SLA nem uma promessa de que haverá dois minutos úteis para terminar o arquivo. Em modo hibernar, o processo de hibernação começa imediatamente quando o aviso é emitido, então a aplicação precisa persistir estado com antecedência.

Não confunda uma On-Demand Capacity Reservation com um desconto: ela reserva capacidade que corresponde aos atributos escolhidos em uma AZ e é cobrada à tarifa On-Demand. Um Savings Plan separado pode reduzir cobranças elegíveis, mas não transforma a reserva em desconto. Para licenciamento vinculado a sockets ou cores físicos, Dedicated Hosts expõem o host; Dedicated Instances oferecem isolamento de hardware sem o mesmo controle no nível do host. Dimensione um compromisso a partir da linha de base estável, e mantenha picos variáveis em On-Demand se isso for adequado.


:::brief Renovação de capacidade para análise de vídeo
Uma empresa mantém uma API estável, processa vídeos em lote à noite, executa um banco com licença vinculada a socket e precisa de capacidade garantida para uma demonstração de dois dias em uma AZ. O arquiteto deve separar compromisso, interrupção, reserva de capacidade e visibilidade do host antes de comparar o custo.
:::

:::predict Uma liderança financeira propõe desconto de 40% para uma On-Demand Capacity Reservation de vinte instâncias e pergunta se Dedicated Instances atendem uma licença de banco por socket. O que deve ser corrigido?
A reserva de capacidade é cobrada à tarifa On-Demand e não é, por si só, um desconto. Para licenciamento vinculado a sockets físicos, avalie **Dedicated Hosts**, que oferecem visibilidade de host; Dedicated Instances não dão esse mesmo controle.
:::

:::warning Compromissos não limitam a fatura
Savings Plans e Reserved Instances podem reduzir uso elegível quando há compromisso, mas uso acima da cobertura continua cobrado. Uma Capacity Reservation garante capacidade compatível em uma AZ à tarifa On-Demand, não um teto de custo.
:::

:::exam-lens Objetivo CLF-C02 clf-4.1: comparar modelos de preço
Use estabilidade para avaliar Savings Plans ou Reserved Instances; tolerância a interrupções para Spot; necessidade de capacidade em uma AZ para Capacity Reservations; e requisito de licenciamento físico para Dedicated Hosts. Confirme cobertura e uso antes de assumir economia.
:::

## Armadilhas comuns

- **Rodar jobs em lote interrompíveis em On-Demand.** O Spot foi feito para eles, com grande desconto.
- **Colocar um banco de dados de produção que não pode parar em Spot.** A capacidade Spot pode ser recuperada com aviso best-effort; não projete a recuperação contando com uma janela garantida.
- **Comprar um compromisso maior do que o uso constante.** Compromisso não usado continua sendo pago; dimensione pela linha de base.
- **Confundir Dedicated Hosts com Dedicated Instances.** Só os Dedicated Hosts dão visibilidade de sockets e núcleos para licenciamento.
- **Achar que uma Capacity Reservation é um desconto.** Ela garante capacidade pela tarifa On-Demand; combine-a com um Savings Plan para ter desconto.

## Foco do exame

- Escolha On-Demand, Savings Plans, Reserved Instances, Spot, Dedicated Hosts, Dedicated Instances ou Capacity Reservations para uma carga de trabalho descrita.
- Conheça os prazos de um e três anos e as opções de pagamento antecipado.
- Explique como os descontos são compartilhados entre contas no AWS Organizations.
- Descreva as cobranças de transferência de dados: entrada geralmente gratuita, saída e transferência entre Regiões cobradas.
- Entenda que as classes de armazenamento trocam o preço do armazenamento pelo custo e pela velocidade da recuperação.

## Resumo

- O On-Demand não tem compromisso; Savings Plans e Reserved Instances trocam um compromisso de 1 ou 3 anos por taxas menores.
- Os Compute Savings Plans são os mais flexíveis e também cobrem Fargate e Lambda.
- O Spot oferece desconto para trabalho interrompível; avisos são best-effort, parada ou término normalmente oferecem dois minutos e a hibernação começa imediatamente após o aviso.
- Dedicated Hosts dão suporte a licenças por socket; Capacity Reservations garantem capacidade em uma AZ.
- A entrada de dados geralmente é gratuita, a saída e a transferência entre Regiões são cobradas, e o preço do armazenamento varia por classe.
