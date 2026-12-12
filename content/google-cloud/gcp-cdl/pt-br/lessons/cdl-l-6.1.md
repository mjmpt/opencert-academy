---
id: cdl-l-6.1
exam: gcp-cdl
lang: pt-br
title: "Controlando custos de nuvem: de CapEx para OpEx, governança financeira, a hierarquia de recursos e controles de consumo"
summary: "Como a ida para a nuvem troca CapEx por OpEx e muda o TCO, quem deve gerenciar os custos de nuvem, como pessoas, processos e tecnologia mantêm os gastos sob controle, como a hierarquia de recursos ajuda e quais ferramentas controlam o consumo."
---

## Cenário

Seis meses depois de ir para o Google Cloud, uma empresa de educação online recebe uma conta 40% maior que o planejado. Finanças não consegue dizer qual equipe causou isso. Um ambiente de teste rodou VMs grandes o fim de semana inteiro. Um projeto de ciência de dados treinou modelos em GPUs caras sem data para terminar. Ninguém recebeu aviso. O CFO manda um e-mail ao CTO com o assunto "Quem é dono da conta de nuvem?" e pede um plano de controle de custos para a próxima reunião do comitê.

## O que você precisa saber

### De CapEx para OpEx

**Despesa de capital (CapEx)** é o dinheiro gasto antecipadamente em ativos de longa duração, como servidores, armazenamentos e espaço em datacenter. Você compra para o pico esperado e deprecia os ativos ao longo dos anos. **Despesa operacional (OpEx)** é o gasto contínuo com serviços à medida que você os usa, como uma conta mensal de nuvem.

Ir para a nuvem troca a maior parte do gasto de TI de CapEx para OpEx. Isso traz benefícios claros: nada de grandes compras, nada de pagar por capacidade ociosa e um gasto que pode acompanhar a demanda. Também traz um risco novo: gastar é fácil de começar e fácil de esquecer. Em um datacenter, um projeto precisava de um pedido de compra de hardware. Na nuvem, um engenheiro pode iniciar um recurso caro em um minuto.

### Custo total de propriedade (TCO)

O **TCO** é o custo completo de rodar uma carga ao longo do tempo, não apenas o preço dos servidores. No local, o TCO inclui hardware, licenças de software, energia, refrigeração, espaço, pessoal, manutenção e ciclos de renovação. Na nuvem, boa parte disso está no preço do serviço, e os custos restantes são seu uso, as licenças e as pessoas que operam e otimizam. Uma comparação justa conta tudo isso dos dois lados. O TCO na nuvem costuma ser menor, mas só quando o uso é gerenciado.

### Governança financeira na nuvem

O Google recomenda tratar o custo como uma responsabilidade compartilhada, com donos claros:

- **Identificar quem gerencia os custos de nuvem**: normalmente uma equipe central (muitas vezes chamada de FinOps ou equipe de custos de nuvem) que define políticas e ferramentas, com finanças, tecnologia e donos de negócio responsáveis cada um pela sua parte. Cada projeto deve ter um dono que responda por seu gasto.
- **Usar as ferramentas de gestão de custos do Google Cloud**: relatórios do Cloud Billing, orçamentos e alertas, exportação do faturamento para o BigQuery para análise detalhada, rótulos (labels) para marcar custos por equipe ou produto e recomendações para recursos ociosos ou superdimensionados.

### Pessoas, processos e tecnologia

O controle de custos precisa dos três:

- **Pessoas**: engenheiros que veem o custo de suas escolhas, parceiros de finanças que entendem os preços de nuvem e líderes que patrocinam o esforço. Treinamento e metas compartilhadas importam.
- **Processos**: revisões regulares de custo, orçamentos por equipe, regras de rótulos, aprovação para recursos caros e limpeza de recursos sem uso.
- **Tecnologia**: as ferramentas que impõem e relatam, como orçamentos, cotas, rótulos e relatórios.

Uma ferramenta sem processo é ignorada. Um processo sem pessoas que se importam é uma checklist que ninguém segue.

### A hierarquia de recursos

O Google Cloud organiza os recursos em uma hierarquia pai e filho:

- **Nó da organização**: a raiz, ligada ao domínio da empresa.
- **Pastas**: grupos opcionais, muitas vezes por departamento, unidade de negócio ou ambiente. Pastas podem conter pastas.
- **Projetos**: a unidade básica para ativar serviços, gerenciar recursos e faturar. Todo recurso pertence a um projeto.
- **Recursos**: VMs, buckets, bancos de dados e assim por diante.

Benefícios que o exame cita:

- **Controle de acesso**: conceder papéis do IAM no nível adequado.
- **Herança e propagação**: políticas definidas na organização ou em uma pasta descem para tudo abaixo, então uma regra definida uma vez vale em todo lugar.
- **Segurança e conformidade**: políticas da organização (como regiões permitidas) se aplicam de forma consistente.
- **Visibilidade e auditoria**: custos e logs podem ser vistos por projeto ou pasta, o que mostra quem gasta o quê.

### Controlando o consumo

| Ferramenta | O que faz | Exemplo |
|---|---|---|
| Cotas de recursos | Limitam quanto de um recurso um projeto pode usar; o Google usa cotas para manter o uso justo e reduzir picos, e você pode reduzi-las | Limitar GPUs no projeto sandbox |
| Orçamento apenas de alertas | Notifica quando os gastos reais ou previstos ultrapassam um limite | Alertas em 50%, 90% e 100% (padrões) |
| Orçamento com limite de gastos (serviços compatíveis) | Limita o uso do projeto quando o limite é atingido | Reduz o uso de serviços compatíveis |
| Relatórios do Cloud Billing | Mostram tendências de custo por projeto, serviço, SKU e rótulo | Encontrar o pico de VMs do fim de semana |
| Dynamic Workload Scheduler | Obtém capacidade escassa de GPU e TPU para um job, com os modos Flex Start e Calendar | Agendar treinamento de modelos com eficiência |
| Spot VMs | VMs com grande desconto que podem ser preemptadas | Jobs em lote e testes que podem recomeçar |

Orçamentos apenas de alertas notificam; não interrompem o uso nem o faturamento. Orçamentos com limite de gastos são um recurso separado para serviços compatíveis e limitam o uso do projeto. Para outras ações automáticas, as equipes podem conectar notificações a automações pelo Pub/Sub. Não trate uma automação personalizada como garantia de um limite rígido de gastos.

## Como funciona na prática

O CTO apresenta um plano de controle de custos ao comitê.

```text
Hierarchy
  Organization: example-edu.com
    Folder: production   -> projects per product
    Folder: non-prod     -> dev, test projects
    Folder: data-science -> one project per experiment
Ownership
  every project has an owner label and a cost-center label
  FinOps lead (finance + platform) runs a monthly cost review
Budgets
  per folder; alerts at 50%, 90%, 100% actual, and 110% forecasted
  alerts go to the project owner and the FinOps lead
Quotas
  data-science: GPU quota set to what the approved plan needs
  non-prod: lower CPU quota than production
Process
  non-prod VMs stop at 20:00 and on weekends (scheduled)
  GPU training: plan through Dynamic Workload Scheduler; Spot VMs for retryable jobs
Reporting
  Cloud Billing reports by label; billing export to BigQuery for dashboards
```

### Encontrando as causas do mês passado

Os relatórios do Cloud Billing filtrados por projeto mostram o pico de fim de semana do projeto de teste. O projeto de ciência de dados não tinha orçamento nem cota. Os dois agora têm donos, orçamentos e limites.

### O mês seguinte

Os alertas de 50% chegam ao líder de ciência de dados no meio do mês. A equipe pausa um experimento de baixo valor. As VMs fora de produção param à noite. A conta fecha a menos de 5% do plano, e finanças consegue explicar cada linha importante.

## Armadilhas comuns

- **Achar que OpEx é automaticamente mais barato.** Uso sem gestão pode custar mais que o datacenter antigo.
- **Tratar um orçamento apenas de alertas como limite de gastos.** Use orçamentos com limite quando o serviço for compatível, ou cotas e automação cuidadosamente projetada para outros limites.
- **Nenhum dono por projeto.** Gasto sem dono é gasto que ninguém controla.
- **Pular os rótulos.** Sem rótulos, você não consegue dividir o custo por equipe ou produto.
- **Usar Spot VMs para trabalhos que não podem ser interrompidos.** Elas podem ser preemptadas a qualquer momento.
- **Ignorar a herança.** Defina políticas comuns no nível da organização ou da pasta, em vez de projeto a projeto.

## Foco do exame

- Explicar como a nuvem troca CapEx por OpEx e o que isso faz com o TCO.
- Descrever a governança financeira na nuvem: quem gerencia os custos e quais ferramentas ajudam.
- Reconhecer o papel de pessoas, processos e tecnologia no controle de custos.
- Descrever a hierarquia de recursos (organização, pastas, projetos, recursos) e seus benefícios.
- Escolher cotas, limites de orçamento, relatórios do Billing, Dynamic Workload Scheduler ou Spot VMs para controlar o consumo.

## Resumo

- A nuvem transforma grandes gastos antecipados de CapEx em OpEx pago conforme o uso.
- O TCO compara todos os custos ao longo do tempo, não apenas o hardware.
- Dê a cada projeto um dono e faça revisões de custo regulares.
- A hierarquia faz políticas e acessos descerem e mostra o custo por pasta e projeto.
- Cotas limitam recursos específicos, orçamentos apenas de alertas notificam e orçamentos com limite limitam o uso de serviços compatíveis.
- Dynamic Workload Scheduler e Spot VMs tornam o gasto com computação mais eficiente.
