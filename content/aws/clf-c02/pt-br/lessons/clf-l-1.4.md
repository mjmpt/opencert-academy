---
id: clf-l-1.4
exam: clf-c02
lang: pt-br
title: "Economia da nuvem: custo fixo versus variável, licenciamento e dimensionamento correto"
summary: "O que muda no orçamento depois de uma mudança para a AWS, quais custos desaparecem, como as escolhas de licenciamento afetam a conta e por que o dimensionamento correto, a automação e os serviços gerenciados economizam dinheiro."
---

## Cenário

Uma empresa industrial compara dois orçamentos de cinco anos. O orçamento local tem a renovação de servidores, um novo array de armazenamento, energia, refrigeração, espaço de rack e dois engenheiros que passam metade da semana com hardware. A estimativa da AWS, feita na calculadora de preços, tem uma linha mensal para computação, armazenamento e transferência de dados. A CFO percebe que a estimativa da AWS parece mais barata, mas suspeita que ela deixa algo de fora, e também quer saber se as licenças de banco de dados que a empresa já tem podem ser transferidas. Ela pergunta ao gerente de TI quais números são comparáveis, o que cada lado esconde e como evitar que a conta da AWS cresça depois da mudança.

## O que você precisa saber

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

### Estratégias de licenciamento

- **Traga sua própria licença (BYOL)**: você usa licenças que já possui na AWS, se os termos da licença permitirem. Algumas licenças são vinculadas a sockets ou núcleos físicos. Os **Dedicated Hosts** oferecem um servidor físico só para o seu uso, com visibilidade de sockets e núcleos, o que ajuda a cumprir esses termos.
- **Licença incluída**: o preço por hora já inclui a licença, por exemplo o Windows Server no Amazon EC2 ou alguns mecanismos de banco de dados no Amazon RDS. Você deixa de controlar a contagem de licenças e paga apenas enquanto o recurso roda.

Qual opção é mais barata depende das licenças que você já possui e dos termos delas. A prova espera que você saiba que as duas opções existem e por que os Dedicated Hosts são importantes para o BYOL.

### Dimensionamento correto

**Dimensionamento correto** significa ajustar o tamanho e o tipo do recurso à carga de trabalho real. Um servidor com 8 por cento de CPU média em uma instância grande desperdiça a maior parte do que você paga. Na nuvem, você pode trocar o tipo da instância com uma parada e um início, então o dimensionamento correto é uma tarefa de rotina, não um projeto de hardware. O AWS Compute Optimizer e as recomendações do AWS Cost Explorer mostram instâncias maiores do que a carga precisa.

### Automação e serviços gerenciados

- **Automação** economiza dinheiro ao desligar coisas que ninguém usa. Ambientes de desenvolvimento que param às 19h e voltam às 7h rodam cerca de metade das horas da semana.
- **Infraestrutura como código** com o AWS CloudFormation permite apagar um ambiente de teste inteiro depois de um projeto e reconstruí-lo depois, para que você não pague por ele no intervalo.
- **Serviços gerenciados**, como Amazon RDS, Amazon ECS no AWS Fargate ou AWS Lambda, retiram da sua equipe a aplicação de patches, os backups e a gestão de servidores. O preço por hora pode ser maior do que o de uma instância EC2 simples, mas o custo total costuma ser menor quando o tempo da equipe é contado.

## Como funciona na prática

O gerente de TI refaz a comparação para que os dois lados contem as mesmas coisas.

```text
Comparação de cinco anos (unidades de planejamento, não preços de tabela)

No ambiente local
  Renovação de hardware (ano 1)            400
  Array de armazenamento (ano 1)           150
  Energia, refrigeração, espaço (5 anos)   250
  Contratos de manutenção (5 anos)         100
  Tempo da equipe com hardware (5 anos)    300
  Total                                   1200

AWS (após o dimensionamento correto)
  Computação, cargas estáveis              380
  Computação, dev/teste (desligada à noite) 90
  Armazenamento                            140
  Transferência de dados de saída           60
  Banco de dados gerenciado (patches transferidos) 180
  Total                                    850

Fora dos dois totais: equipe de suporte às aplicações (igual nos dois lados)
```

### Etapas que mantêm o número da AWS honesto

1. **Medir antes de dimensionar.** A equipe coleta quatro semanas de dados de CPU e memória dos servidores atuais. A maioria fica abaixo de 20 por cento, então a estimativa da AWS usa tipos de instância menores do que uma cópia um a um.
2. **Separar uso constante de uso variável.** Os servidores do ERP rodam a cada hora e são bons candidatos a um Savings Plan depois. Os servidores de teste recebem uma agenda de parada.
3. **Decidir o licenciamento por produto.** As licenças de banco de dados são por núcleo, então a equipe compara BYOL em Dedicated Hosts com o Amazon RDS com licença incluída. As licenças do sistema operacional passam para licença incluída.
4. **Contar a saída de dados.** A empresa envia desenhos a fornecedores todos os dias, então a estimativa inclui a transferência de dados de saída, que um primeiro rascunho havia deixado de fora.
5. **Revisar mensalmente.** Depois da mudança, o Cost Explorer e o Compute Optimizer são verificados todo mês, e cada recurso ocioso tem um responsável que o explica ou o remove.

## Armadilhas comuns

- **Comparar o orçamento de um servidor com uma estimativa da AWS.** Compare o custo total de propriedade: espaço, energia, manutenção e tempo da equipe pertencem ao lado local.
- **Copiar os tamanhos de servidor um a um.** Os servidores locais são dimensionados para o pico e para o crescimento; meça o uso real e dimensione corretamente.
- **Esquecer a transferência de dados de saída.** A entrada geralmente é gratuita; a saída para a internet é um direcionador de custo.
- **Presumir que o BYOL é sempre mais barato.** Algumas licenças exigem Dedicated Hosts ou têm termos próprios para a nuvem; a licença incluída pode ser mais simples e mais barata.
- **Deixar ambientes que não são de produção rodando a noite toda.** Agendar ou apagar ambientes não usados é uma das economias mais fáceis.

## Foco do exame

- Explique a diferença entre custo fixo e variável e a mudança de CapEx para OpEx.
- Identifique quais custos desaparecem ou se transferem depois de uma migração, incluindo custos de datacenter e de equipe de hardware.
- Conheça os três principais direcionadores de custo: computação, armazenamento e transferência de dados de saída.
- Reconheça BYOL, licença incluída e o papel dos Dedicated Hosts para licenças por socket ou por núcleo.
- Descreva como o dimensionamento correto, a automação e os serviços gerenciados reduzem o custo.

## Resumo

- No ambiente local, o custo é majoritariamente fixo e antecipado; na AWS, é variável, pago conforme o uso.
- Computação, armazenamento e transferência de dados de saída impulsionam a maior parte de uma conta da AWS.
- Uma comparação justa conta o custo total de propriedade, incluindo o tempo da equipe.
- BYOL e licença incluída são ambas opções; os Dedicated Hosts dão suporte a licenças baseadas em socket.
- Dimensionamento correto, agendamentos, infraestrutura como código e serviços gerenciados mantêm a conta alinhada ao uso real.
