---
id: sap-l-3.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.3
lang: pt-br
title: 'Alocação de custos e visibilidade: tags, relatórios, orçamentos e projeto de rateio'
summary: A alocação começa com tags impostas, e não com estimativas de planilha. O CUR mostra preços efetivos por linha após os descontos. Orçamentos
  e detecção de anomalias tornam o mês corrigível. Serviços compartilhados precisam de regras explícitas de alocação. Visibilidade sem dono da
  remediação não muda nada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
  title: Cost and usage reports (AWS Data Exports)
  checked: 2026-12-10
  expect:
  - cost and usage reports
- url: https://docs.aws.amazon.com/cost-management/latest/userguide/what-is-ce.html
  title: AWS Cost Management and Cost Explorer (AWS)
  checked: 2026-12-10
  expect:
  - cost management
  - aws cost
- url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
  title: Managing costs with AWS Budgets (AWS)
  checked: 2026-12-10
  expect:
  - aws budgets
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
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
O financeiro recebe uma única fatura combinada de 40 contas e pergunta a cada equipe quanto ela gastou. Engenheiros respondem com palpites, três contas compartilham um conjunto de tags, e um balanceador de carga descontrolado em uma conta sandbox chega à revisão mensal depois que o dinheiro acabou. Você precisa de um projeto de alocação de custos construído sobre tags, relatórios detalhados e orçamentos, que atribua cada dólar a um dono enquanto o mês ainda é corrigível.
:::

## O que você precisa saber

### Tags e chaves de alocação como arquitetura

A alocação de custos começa com uma estratégia de tags imposta antes que os recursos existam em volume. Políticas de tags do AWS Organizations restringem chaves e valores permitidos, SCPs podem exigir tags na criação para serviços-chave, e a provisão de contas aplica tags de linha de base automaticamente. Chaves úteis nomeiam dono, produto, ambiente, centro de custo e classificação de dados. As tags devem ser ativadas para alocação de custos no centro de faturamento, e as colunas do CUR as carregam por linha. Gasto sem tag é um defeito de governança, com um relatório próprio, porque recursos sem tag não podem ser rateados e subsidiam silenciosamente equipes sem tag. Grupos de recursos e o editor de tags suportam varreduras de remediação entre contas pela administração delegada.

Chaves de alocação devem sobreviver à mudança de arquitetura. Marcar só por equipe se quebra quando um balanceador de carga ou NAT gateway compartilhado atende muitos produtos, então os custos de recursos compartilhados precisam de uma regra de alocação: divisão pelo uso medido, onde disponível, ou por um fator documentado, como a contagem de requisições. As próprias contas são uma dimensão de alocação, e a estrutura de OUs pode espelhar unidades de negócio, para que os relatórios financeiros se consolidem naturalmente. O projeto registra, para cada serviço compartilhado, quem paga e como a divisão é calculada, o que é uma decisão de arquitetura que financeiro e engenharia devem ambos assinar. Sem esse registro, debates de rateio consomem as economias que o sistema de alocação foi construído para criar.

A governança de tags falha de maneiras sociais previsíveis que a ferramenta isoladamente não corrige. Equipes medidas pela velocidade de entrega tratam tags como sobrecarga administrativa até o gasto sem tag aparecer na revisão de orçamento delas, momento em que a conversa passa a ser sobre justiça em vez de engenharia. Publicar semanalmente o gasto sem tag por conta, com os recursos nomeados anexados, muda o incentivo porque o custo da desordem se torna visível ao dono dela enquanto a correção ainda é barata. Disputas de alocação de recursos compartilhados seguem o mesmo padrão, e o fator documentado acordado com o financeiro antes do primeiro ciclo de rateio impede a renegociação mensal que destrói a confiança nos números. A qualidade dos dados do CUR também precisa de curadoria, já que atrasos de ativação de tags, identificadores de recurso que expiram com as instâncias, e movimentações entre contas podem quebrar as junções entre linhas de custo e registros de ativos se ninguém for dono do pipeline. A reconciliação financeira com a fatura da organização a cada mês, com explicações de variância registradas, é o controle que prova que o sistema de alocação ainda descreve a realidade. A visibilidade de custos é, portanto, um acordo operacional entre plataforma, financeiro e equipes de produto, implementado em tags e relatórios, mas sustentado por rotinas semanais e fatores acordados.

### Relatórios que mostram preços efetivos e tendências

Os Relatórios de Custo e Uso (Cost and Usage Reports) da AWS, entregues por Data Exports para um bucket S3 dedicado na conta de faturamento ou de segurança, oferecem detalhe por linha de recurso, conta, tag e elemento de preço, incluindo os descontos aplicados. O Cost Explorer dá visões interativas por serviço, conta, tag e previsão para a revisão mensal. Relatórios de alocação de custos nos dados do CUR respondem a perguntas como quais volumes EBS queimaram dinheiro, quais NAT gateways processaram mais GB, e que preço efetivo uma equipe pagou após os Savings Plans. Consultas Athena sobre arquivos CUR transformam a fatura mensal em um conjunto de dados de engenharia que pode alertar dentro da semana.

O projeto de visibilidade separa três públicos. O financeiro precisa de consolidações por conta e produto, com preços efetivos. A plataforma precisa de detalhe por medidor de serviço para encontrar padrões de desperdício, como snapshots órfãos, balanceadores de carga ociosos e volumes desanexados. As equipes de produto precisam da visão filtrada pelas próprias tags, com orçamentos e anomalias anexados. Um único painel para os três públicos não atende bem a nenhum deles. A retenção dos arquivos CUR segue os períodos financeiros, o acesso é delimitado porque as linhas revelam a arquitetura, e os relatórios são automatizados para o canal de chamados ou de chat onde os donos já trabalham.

### Orçamentos, anomalias e ciclos corretivos

O AWS Budgets define limites de custo ou de uso por conta, tag, serviço ou escopo de conta vinculada, com previsões e limites de alerta em percentuais do orçamento. Ações podem notificar interessados por e-mail ou SNS, e podem automatizar respostas por runbooks para casos comprovadamente seguros, como parar uma frota sandbox marcada com tags. A detecção de anomalias de custo sinaliza padrões incomuns de gasto por dimensão, o que captura o balanceador de carga descontrolado em dias em vez de no fim do mês. Achados de dimensionamento correto e de recursos ociosos de fontes no estilo Trusted Advisor e Compute Optimizer alimentam uma fila de remediação, com donos e prazos, para que a visibilidade se converta em exclusões.

O ciclo corretivo é o ponto do exercício. A revisão semanal do gasto sem tag, do armazenamento órfão, e dos principais medidores de NAT e de transferência impede o acúmulo lento que as revisões mensais descobrem tarde demais. Revisões trimestrais de cobertura de compromissos conectam os dados de alocação às decisões de compra. Exceções, como um teste de carga que legitimamente eleva o gasto, são pré-registradas no sistema de orçamentos, com dono e expiração. Uma arquitetura de custo que só relata é um projeto de observabilidade de custos, enquanto uma arquitetura de custo que exclui recursos ociosos, ajusta compromissos e para fugas dentro do mês é um sistema de controle financeiro que a engenharia pode operar.

## Como funciona na prática

Ative as políticas de tags e a ativação de tags no nível da conta, entregue o CUR ao bucket do financeiro, e defina orçamentos por conta, com detecção de anomalias. O bloco de comandos cria um orçamento mensal para um escopo de conta.

```bash
aws budgets create-budget --account-id 111122223333 --budget file://budget.json
```

Passo 1: defina a taxonomia de tags com o financeiro: dono, produto, ambiente e centro de custo como chaves obrigatórias, com valores permitidos em uma política de tags. Ative as chaves para alocação de custos e audite o gasto sem tag semanalmente, até ele se aproximar de zero.

Passo 2: entregue os relatórios de custo e uso para um bucket S3 na conta central, com acesso pelo Athena para consultas da plataforma, e publique visões salvas do Cost Explorer por unidade de negócio, usando dimensões de conta e de tag.

Passo 3: crie orçamentos por conta e por tag de produto, na previsão mais uma faixa de tolerância, notifique os donos pelos tópicos SNS que eles monitoram, e ative monitores de detecção de anomalias por dimensão.

Passo 4: documente regras de alocação para NAT gateways, balanceadores de carga e transit gateways compartilhados, pelo fator de uso, revise semanalmente os achados de recursos ociosos, e reconcilie os totais de rateio com a fatura organizacional todo mês, com o financeiro presente.

### Comparação

| Camada de visibilidade | Pergunta que responde | Ação do dono |
| --- | --- | --- |
| Linhas do CUR com tags | Quanto exatamente cada recurso custou | Excluir ou redimensionar o recurso nomeado |
| Cost Explorer por conta e tag | Como cada produto evolui mês a mês | Reprever e ajustar compromissos |
| Budgets com limites | Estamos prestes a estourar o plano | Agir antes que o mês feche |
| Detecção de anomalias | O que disparou inesperadamente esta semana | Investigar a dimensão amanhã |
| Relatório de gasto sem tag | Cujo custo não pode ser atribuído | Marcar com tag ou atribuir propriedade em dias |

:::predict Um relatório mensal de custos mostra que os gastos de um projeto dobraram, mas muitos recursos não têm tag de responsável e a fatura os agrupa como não alocados. Qual é a primeira ação corretiva?
Use os dados de custo e uso para identificar os recursos e as contas por trás do aumento; depois atribua responsáveis e corrija as tags de alocação pelo processo de provisionamento. Defina um orçamento ou alerta de anomalia e verifique se o próximo relatório reflete a atribuição corrigida.
:::

:::warning Armadilhas comuns
- Permitir que as equipes inventem chaves de tag por conta, de modo que os dados de alocação não possam ser unidos.
- Revisar uma única fatura organizacional combinada mensalmente e descobrir fugas de sandbox após o pagamento.
- Alocar custos compartilhados de NAT e de balanceador de carga sem um fator documentado, causando disputas de rateio.
- Comprar painéis dos quais ninguém é dono, com achados de recursos ociosos envelhecendo sem revisão.
- Relatar preços sem desconto às equipes enquanto o financeiro paga preços efetivos combinados, corroendo a confiança.
:::

:::exam-lens Foco do exame
- Imponha uma taxonomia de tags, com políticas de tags e linhas de base de provisão de contas.
- Entregue os dados do CUR centralmente e consulte-os por recurso e tag.
- Dê ao financeiro, à plataforma e às equipes de produto visões separadas.
- Faça orçamentos por conta e tag, com alertas de anomalia dentro do mês.
- Documente fatores de alocação de custos compartilhados e feche o ciclo semanal de remediação.
:::

## Resumo

- A alocação começa com tags impostas, e não com estimativas de planilha.
- O CUR mostra preços efetivos por linha após os descontos.
- Orçamentos e detecção de anomalias tornam o mês corrigível.
- Serviços compartilhados precisam de regras explícitas de alocação.
- Visibilidade sem dono da remediação não muda nada.
