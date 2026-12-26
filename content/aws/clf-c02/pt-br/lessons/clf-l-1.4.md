---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: pt-br
title: "Economia da nuvem: custo fixo versus variável, licenças e dimensionamento correto"
summary: "O que muda no orçamento após migrar para a AWS, custos que desaparecem, impacto das licenças na conta e como dimensionamento correto, automação e serviços gerenciados reduzem gastos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Desafio de TCO em cinco anos proposto pela CFO
Uma empresa industrial compara dois orçamentos de cinco anos. O orçamento local tem a renovação de servidores, um novo array de armazenamento, energia, refrigeração, espaço de rack e dois engenheiros que passam metade da semana com hardware. A estimativa da AWS, feita na calculadora de preços, tem uma linha mensal para computação, armazenamento e transferência de dados. A CFO percebe que a estimativa da AWS parece mais barata, mas suspeita que ela deixa algo de fora, e também quer saber se as licenças de banco de dados que a empresa já tem podem ser transferidas. Ela pergunta ao gerente de TI quais números são comparáveis, o que cada lado esconde e como evitar que a conta da AWS cresça depois da mudança.
:::

## Os três fatores fundamentais de custo da AWS e o TCO

### Custo fixo e custo variável

- **Custo fixo (ambiente local)**: você compra o hardware antecipadamente e paga por ele, use ou não. Você dimensiona para o pico esperado mais uma margem, então na maior parte do ano parte da capacidade fica ociosa.
- **Custo variável (AWS)**: você paga por segundo, hora, requisição ou GB pelo que usa. Se o uso cai, a conta cai.

Custos fixos costumam ser **despesas de capital (CapEx)**: ativos comprados e depreciados ao longo de vários anos. Custos de nuvem costumam ser **despesas operacionais (OpEx)**: pagas conforme o uso, pelo orçamento operacional. A mudança altera a forma como a área financeira planeja, porque a conta passa a acompanhar o negócio.

### O que alimenta a conta da AWS

O whitepaper Como o preço da AWS funciona nomeia três direcionadores fundamentais de custo: **computação**, **armazenamento** e **transferência de dados de saída**. A transferência de dados de entrada vinda da internet geralmente não é cobrada. Os dados enviados para a internet são cobrados por GB. A maioria das outras cobranças são variações desses três, como requisições a uma API ou throughput provisionado em um banco de dados.

### Custo total de propriedade

Uma comparação justa olha para o **custo total de propriedade (TCO)**. No ambiente local, muitos custos nunca aparecem no orçamento do servidor:

| Item de custo | Ambiente local | Na AWS |
|---|---|---|
| Hardware de servidores e armazenamento | Comprado antecipadamente, renovado a cada poucos anos | Incluído no preço por hora ou por GB |
| Espaço, energia e refrigeração do datacenter | Aluguel e contas de utilidades | Incluídos |
| Segurança física | Vigilância, crachás, câmeras | Incluída (responsabilidade da AWS) |
| Contratos de manutenção de hardware | Anuais | Não são necessários |
| Tempo da equipe com racks, cabos e troca de discos | Real, mas muitas vezes oculto | Passa para trabalho de maior valor |
| Licenças de software | Compradas à parte | Traga a sua ou licença incluída |
| Aplicação de patches no sistema operacional, trabalho nas aplicações | Sua equipe | Continua sendo seu no EC2; menos com serviços gerenciados |

O tempo da equipe é a linha mais esquecida. Se dois engenheiros passam metade da semana com hardware, isso equivale a um salário de tempo integral que a estimativa da AWS não mostra como economia, a menos que alguém registre isso.

## Estratégias de licenciamento: BYOL, License Included e Dedicated Hosts

- **Traga sua própria licença (BYOL)**: você usa licenças que já possui na AWS, se os termos da licença permitirem. Algumas licenças são vinculadas a sockets ou núcleos físicos. Os **Dedicated Hosts** oferecem um servidor físico só para o seu uso, com visibilidade de sockets e núcleos, o que ajuda a cumprir esses termos.
- **Licença incluída**: o preço por hora já inclui a licença, por exemplo o Windows Server no Amazon EC2 ou alguns mecanismos de banco de dados no Amazon RDS. Você deixa de controlar a contagem de licenças e paga apenas enquanto o recurso roda.

Qual opção é mais barata depende das licenças que você já possui e dos termos delas. A prova espera que você saiba que as duas opções existem e por que os Dedicated Hosts são importantes para o BYOL.

### Dimensionamento correto

**Dimensionamento correto** significa ajustar o tamanho e o tipo do recurso à carga de trabalho real. Um servidor com 8 por cento de CPU média em uma instância grande desperdiça a maior parte do que você paga. Na nuvem, você pode trocar o tipo da instância com uma parada e um início, então o dimensionamento correto é uma tarefa de rotina, não um projeto de hardware. O AWS Compute Optimizer e as recomendações do AWS Cost Explorer mostram instâncias maiores do que a carga precisa.

## Três alavancas operacionais para manter a conta enxuta

- **Automação** economiza dinheiro ao desligar coisas que ninguém usa. Ambientes de desenvolvimento que param às 19h e voltam às 7h rodam cerca de metade das horas da semana.
- **Infraestrutura como código** com o AWS CloudFormation permite apagar um ambiente de teste inteiro depois de um projeto e reconstruí-lo depois, para que você não pague por ele no intervalo.
- **Serviços gerenciados**, como Amazon RDS, Amazon ECS no AWS Fargate ou AWS Lambda, retiram da sua equipe a aplicação de patches, os backups e a gestão de servidores. O preço por hora pode ser maior do que o de uma instância EC2 simples, mas o custo total costuma ser menor quando o tempo da equipe é contado.

## Construir uma estimativa com premissas explícitas

O gerente de TI refaz a comparação para que os dois lados contem as mesmas coisas.

```text
Resumo do TCO do fabricante em 5 anos (unidades de planejamento):
- Total local (hardware + armazenamento + energia/espaço + contratos + equipe de hardware): 1,200
- Total AWS com dimensionamento adequado (computação contínua + desenvolvimento desligado à noite + armazenamento + saída de dados + RDS): 850
- Ações principais: medir a utilização por 4 semanas, verificar BYOL versus licença incluída no RDS e revisar o Compute Optimizer mensalmente
```

## Comparar opções de compromisso de computação com o risco da carga

1. **Medir antes de dimensionar.** A equipe coleta quatro semanas de dados de CPU e memória dos servidores atuais. A maioria fica abaixo de 20 por cento, então a estimativa da AWS usa tipos de instância menores do que uma cópia um a um.
2. **Separar uso constante de uso variável.** Os servidores do ERP rodam a cada hora e são bons candidatos a um Savings Plan depois. Os servidores de teste recebem uma agenda de parada.
3. **Decidir o licenciamento por produto.** As licenças de banco de dados são por núcleo, então a equipe compara BYOL em Dedicated Hosts com o Amazon RDS com licença incluída. As licenças do sistema operacional passam para licença incluída.
4. **Contar a saída de dados.** A empresa envia desenhos a fornecedores todos os dias, então a estimativa inclui a transferência de dados de saída, que um primeiro rascunho havia deixado de fora.
5. **Revisar mensalmente.** Depois da mudança, o Cost Explorer e o Compute Optimizer são verificados todo mês, e cada recurso ocioso tem um responsável que o explica ou o remove.


A CFO deve conseguir reproduzir a estimativa, não apenas aceitar um total mensal. As taxas de prática e os valores das unidades de planejamento da tabela são fictícios. Eles não são preços de tabela, cotações nem tarifas regionais atuais. Uma estimativa real deve usar Região, sistema operacional, família de instâncias, armazenamento, destinos de transferência, plano de suporte e descontos elegíveis escolhidos no AWS Pricing Calculator.

Como exercício, considere duas instâncias de base executadas por 730 horas mensais e mais seis instâncias por 90 horas durante picos. Com uma taxa ilustrativa de 0,10 unidade de planejamento por hora-instância, o cálculo é `(2 × 730 + 6 × 90) × 0,10 = 200`. Se as oito instâncias ficarem ligadas o mês todo, o mesmo valor fictício resulta em `8 × 730 × 0,10 = 584`. A diferença de 384 nessa linha simplificada mostra como elasticidade e agendamento influenciam o custo. Ficam de fora família de instância, sistema operacional, EBS, balanceamento, solicitações, impostos e descontos.

Acrescente 2.000 GB-mês de armazenamento a 0,02 unidade fictícia por GB-mês, ou 40 unidades. Some 500 GB de transferência de saída a 0,05 por GB, ou 25 unidades. O subtotal simplificado é 265, não uma conta completa. Inclua horas e armazenamento do banco, snapshots, monitoramento, suporte e demais usos. A entrada de dados geralmente não é cobrada, mas confira serviço e destino no calculador em vez de generalizar para todos os caminhos de rede. Mantenha cada premissa visível para que a área financeira possa questionar quantidade e tarifa separadamente.

Para cinco anos, não multiplique um mês de pouco tráfego por 60 e chame isso de TCO. Modele crescimento, picos sazonais, horários de ambientes não produtivos, retenção de dados e transferência de saída. Compare capacidade e disponibilidade equivalentes. No ambiente local, inclua renovação, energia, espaço, contratos e horas de equipe; na AWS, inclua serviços e trabalho operacional que continua com o cliente. Antes de deduzir licenças reutilizadas, confirme os termos do fornecedor e os requisitos de host da AWS.

Opções de compra mudam o preço de uso de computação elegível, mas não tornam a aplicação confiável por si só. On-Demand é um ponto inicial razoável quando o uso é incerto, breve ou ainda está sendo medido. Quando o Cost Explorer mostra um piso horário estável e a empresa pode assumir compromisso de um ou três anos, compare Savings Plans. O Compute Savings Plan oferece flexibilidade entre uso elegível; o EC2 Instance Savings Plan está ligado a uma família de instância e Região. Reserved Instance envolve uma configuração e prazo consistentes. Compare os termos e a utilização prevista antes de escolher, sem comprar compromisso só porque uma recomendação mostra possível desconto.

Spot serve apenas para trabalho que tolera interrupção. Um lote de renderização ou transformação de dados que pode ser repetido pode salvar progresso, colocar tarefas incompletas de volta na fila e usar opções de capacidade alternativas. Um banco de checkout ou uma sessão síncrona de cliente não deve depender exclusivamente de Spot. O registro de decisão precisa dizer como o worker retoma após interrupção e quanto a fila pode esperar. Para este fabricante, mantenha banco e demanda web estáveis separados do aumento sazonal de seis instâncias. Se a carga adicional for um job em segundo plano interrompível, modele-a como candidata a Spot com alternativa. Refaça a estimativa quando mudarem família, Região, licença ou agenda.

:::predict Preveja antes de conferir: uma empresa tem licenças de banco de dados vinculadas estritamente a sockets e núcleos físicos. Qual opção de compra do Amazon EC2 deve avaliar para aplicar BYOL na AWS?
Resposta: consulte os critérios de evidência e os conceitos comparados nesta lição antes de escolher.
:::

:::warning Armadilhas comuns

- **Comparar o orçamento de um servidor com uma estimativa da AWS.** Compare o custo total de propriedade: espaço, energia, manutenção e tempo da equipe pertencem ao lado local.
- **Copiar os tamanhos de servidor um a um.** Os servidores locais são dimensionados para o pico e para o crescimento; meça o uso real e dimensione corretamente.
- **Esquecer a transferência de dados de saída.** A entrada geralmente é gratuita; a saída para a internet é um direcionador de custo.
- **Presumir que o BYOL é sempre mais barato.** Algumas licenças exigem Dedicated Hosts ou têm termos próprios para a nuvem; a licença incluída pode ser mais simples e mais barata.
- **Deixar ambientes que não são de produção rodando a noite toda.** Agendar ou apagar ambientes não usados é uma das economias mais fáceis.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Explique a diferença entre custo fixo e variável e a mudança de CapEx para OpEx.
- Identifique quais custos desaparecem ou se transferem depois de uma migração, incluindo custos de datacenter e de equipe de hardware.
- Conheça os três principais direcionadores de custo: computação, armazenamento e transferência de dados de saída.
- Reconheça BYOL, licença incluída e o papel dos Dedicated Hosts para licenças por socket ou por núcleo.
- Descreva como o dimensionamento correto, a automação e os serviços gerenciados reduzem o custo.
:::

## Resumo

- No ambiente local, o custo é majoritariamente fixo e antecipado; na AWS, é variável, pago conforme o uso.
- Computação, armazenamento e transferência de dados de saída impulsionam a maior parte de uma conta da AWS.
- Uma comparação justa conta o custo total de propriedade, incluindo o tempo da equipe.
- BYOL e licença incluída são ambas opções; os Dedicated Hosts dão suporte a licenças baseadas em socket.
- Dimensionamento correto, agendamentos, infraestrutura como código e serviços gerenciados mantêm a conta alinhada ao uso real.
