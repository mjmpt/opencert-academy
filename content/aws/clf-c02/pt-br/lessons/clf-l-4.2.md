---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: pt-br
title: "Faturamento e gestão de custos: Budgets, Cost Explorer, Calculadora de Preços, Organizations e tags"
summary: "Estime antes de construir, receba alertas antes de gastar demais, analise depois dos fatos, e divida uma única fatura entre muitas contas e projetos com o AWS Organizations e as tags de alocação de custos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

O departamento de TI de uma universidade hospeda projetos de 30 grupos de pesquisa na AWS. Cada grupo tem sua própria conta e seu próprio dinheiro de bolsa. No mês passado, um grupo deixou um cluster de GPUs rodando durante um fim de semana prolongado e gastou todo o orçamento trimestral em quatro dias. Ninguém percebeu até a fatura chegar. O gerente de TI recebe um chamado do setor financeiro: "Dê a cada grupo uma estimativa antes de um projeto começar, um alerta antes de o dinheiro acabar, um relatório mensal de quem gastou o quê, e uma fatura única que possamos dividir de forma justa."

## O que você precisa saber

### Antes, durante e depois

As ferramentas de custo se encaixam em uma linha do tempo simples. Aprenda qual ferramenta pertence a cada momento.

| Quando | Pergunta | Ferramenta |
|---|---|---|
| **Antes** de construir | Quanto isto vai custar? | **AWS Pricing Calculator** |
| **Durante** o mês | Estamos prestes a gastar demais? | **AWS Budgets** |
| **Depois** dos fatos | Para onde foi o dinheiro, e qual é a tendência? | **AWS Cost Explorer** |
| **Detalhe** para análise | Cada item da fatura, para os nossos próprios relatórios | **AWS Cost and Usage Report** e exportações de dados |
| **Estrutura** | Como agrupamos contas e dividimos a fatura? | **AWS Organizations**, tags de alocação de custos, categorias de custo |

### AWS Pricing Calculator

A **AWS Pricing Calculator** monta uma **estimativa** para uma arquitetura planejada. Você adiciona serviços, escolhe Regiões e informa o uso, e ela mostra o custo mensal e anual. Você pode agrupar itens, salvar a estimativa e compartilhar um link. Ela usa preços públicos, então funciona antes de qualquer recurso existir. Cada proposta de pesquisa recebe uma estimativa anexada.

### AWS Budgets

O **AWS Budgets** permite definir um valor de custo ou de uso e receber **alertas** por e-mail ou pelo Amazon SNS quando o gasto real ou **previsto** ultrapassa um limite, como 80 por cento do valor mensal. Os tipos de orçamento incluem orçamentos de custo, de uso, de Savings Plans e de Reserved Instances. As **ações de orçamento** podem responder automaticamente, por exemplo aplicando uma política restritiva do IAM ou parando instâncias EC2 específicas. Um alerta de previsão teria pego o cluster de GPUs no primeiro dia.

### AWS Cost Explorer

O **Cost Explorer** mostra o custo e o uso passados em gráficos e tabelas, com filtros e agrupamentos por serviço, conta, Região, tag e outros critérios. Ele prevê gastos futuros e oferece recomendações de dimensionamento correto e de Savings Plans. Use-o para responder "por que a conta cresceu" e "qual conta ou tag gastou mais".

### Dados detalhados de faturamento

O **AWS Cost and Usage Report (CUR)** entrega os dados de custo e uso mais detalhados, linha por linha, em um bucket do S3. As equipes consultam esses dados com o Amazon Athena ou os carregam em uma ferramenta de BI, como o Amazon Quick, para os seus próprios relatórios.

### AWS Organizations e cobrança consolidada

O **AWS Organizations** agrupa contas sob uma única **conta de gerenciamento**.

- A **cobrança consolidada** oferece uma fatura e uma forma de pagamento para todas as contas-membro. O uso é somado para as faixas de preço por volume, e os descontos de Reserved Instances e de Savings Plans podem ser compartilhados.
- As **unidades organizacionais (OUs)** agrupam contas, por exemplo "Pesquisa" e "Ensino".
- As **políticas de controle de serviço (SCPs)** definem o máximo de permissões para as contas de uma OU, por exemplo "nenhum tipo de instância GPU na OU Ensino".

### Tags de alocação de custos

Uma **tag** é um rótulo com chave e valor, como `project=genomics-lab`. Para usar tags na cobrança, você as **ativa** como **tags de alocação de custos** no console de Faturamento e Gerenciamento de Custos. As tags ativadas aparecem no Cost Explorer e no Cost and Usage Report. Existem dois tipos:

- Tags **geradas pela AWS**, como `aws:createdBy`.
- Tags **definidas pelo usuário**, que você cria e aplica.

As tags não são aplicadas a custos passados, então ative-as cedo. As **categorias de custo** agrupam custos por regras, como todas as contas e tags que pertencem a uma faculdade.

## Como funciona na prática


```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "Faturamento e gerenciamento de custos da AWS: AWS Budgets",
  "title": "Leia um modelo de orçamento mensal sem enviá-lo",
  "trademark": "As capturas de tela vêm do tutorial AWS Control Your AWS Costs. Os recortes removem o cabeçalho do console e as marcas do fornecedor e foram adaptados sob CC BY-SA 4.0. Copyright Amazon Web Services. AWS e AWS Budgets são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy é independente da AWS.",
  "steps": [
    {
      "label": "Inspecione o caminho do modelo simplificado",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Configuração de orçamento com a opção Use a template (simplified) selecionada",
      "hotspots": [
        {
          "x": 2.31,
          "y": 13.55,
          "w": 47.06,
          "h": 17.29
        }
      ],
      "note": "Leia a opção selecionada Use a template (simplified). Este percurso é apenas visual. Ele não cria nem salva um orçamento."
    },
    {
      "label": "Encontre Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Modelo Monthly cost budget selecionado entre os modelos de orçamento da AWS",
      "hotspots": [
        {
          "x": 50.63,
          "y": 58.64,
          "w": 47.06,
          "h": 17.52
        }
      ],
      "note": "O modelo Monthly cost budget serve para uma meta recorrente de custo mensal. Selecioná-lo nesta imagem não executa uma ação na conta."
    },
    {
      "label": "Leia o campo de valor",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Campo de valor do orçamento mostrando o valor ilustrativo 100.00",
      "hotspots": [
        {
          "x": 2.31,
          "y": 40.84,
          "w": 62.71,
          "h": 6.3
        }
      ],
      "note": "O valor 100.00 exibido é um exemplo do tutorial. Não é um limite de gastos nem uma autorização para gastar."
    },
    {
      "label": "Inspecione os limites de alerta padrão",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Resumo informativo com limites de alerta de custo real e previsto",
      "hotspots": [
        {
          "x": 2.42,
          "y": 82.63,
          "w": 95.06,
          "h": 13.74
        }
      ],
      "note": "O resumo do modelo mostra custos reais em 85% e 100%, além de custo previsto em 100%. Um alerta não interrompe os gastos."
    }
  ]
}
```

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```


O gerente de TI configura os controles de custo.

### Criando um orçamento pela CLI

O arquivo de orçamento define o valor, a unidade de tempo (mensal) e os filtros de custo. O arquivo de alertas lista os limites, se cada um é real ou previsto, e os assinantes por e-mail ou SNS. No console, **Budgets** e depois **Create budget** oferecem modelos, incluindo um **orçamento de gasto zero**, que gera alerta assim que qualquer cobrança aparece.

### Reproduzindo o incidente da GPU

Com a nova configuração, o cluster de GPUs começa na sexta-feira à noite. Na manhã de sábado, a previsão passa de 100 por cento do orçamento mensal, então o líder do grupo e a TI recebem um e-mail. Se ninguém agir, a ação de orçamento aplica a política de negação quando o gasto real atinge o orçamento, e novas instâncias não conseguem iniciar. O fim de semana custa uma fração do que custou antes.

### Dividindo a fatura

O financeiro recebe uma fatura consolidada única. O relatório do Cost Explorer agrupado por `grant-id` mostra a parte de cada bolsa, e a consulta do CUR fornece os itens de linha que os auditores pedem. Recursos sem tag aparecem como "No tag", e o gerente de TI acompanha esses casos todo mês.

### Separar a captura do tutorial da leitura simulada

A captura do tutorial mostra o caminho **Use a template (simplified)** e o modelo **Monthly cost budget**. O campo de valor mostra **100.00**, e o resumo exibe alertas em **85% actual**, **100% actual** e **100% forecasted**. Esses controles observados pertencem à captura; não são limites universais nem foram enviados para uma conta. Um aviso não bloqueia o consumo e o valor da imagem não autoriza gastos.

A leitura CLI abaixo é outro exercício, com fixture independente: o orçamento mensal `research-training-monthly` tem limite configurado de **USD 2.000**. O `describe-budget` apenas lê nome, limite e período. Ele não cria orçamento, alerta ou ação, e não confirma o escopo de filtros, destinatários ou limites de notificação. Confira esses elementos no chamado antes de qualquer proposta de alteração. Nunca trate a imagem de USD 100 como se fosse a configuração da fixture de USD 2.000.

Para a concessão de pesquisa, estime um cluster antes da implantação e anexe premissas de Região, horas, armazenamento e transferência. Durante o uso, avalie um budget com o escopo correto, destinatário aprovado e alertas reais e previstos. Depois que os dados de custo forem atualizados, use Cost Explorer para comparar conta, serviço e período. Se a equipe precisar de itens detalhados, use CUR ou Data Exports. A ativação da tag de alocação precisa ocorrer no escopo de faturamento adequado; uma tag comum ainda não é necessariamente uma dimensão ativa.


:::brief Surpresa de custos em uma bolsa de pesquisa
Uma universidade possui trinta contas de pesquisa. Após um feriado prolongado, um cluster GPU experimental rodou mais que o esperado. Finanças precisa estimar uma substituição planejada, alertar a equipe antes de ultrapassar o alvo, explicar a fatura depois do fechamento e distribuir os custos por bolsa. A aula usa apenas inspeção visual e leituras simuladas.
:::

:::predict A equipe tem três pedidos: estimar uma implantação planejada do Aurora, avisar finanças se custo real ou previsto ultrapassar o limite da bolsa, e explicar qual conta e serviço causaram o aumento do mês passado. Quais ferramentas AWS atendem cada pedido?
Use **AWS Pricing Calculator** para a estimativa, **AWS Budgets** para alertas de limite e **AWS Cost Explorer** para análise histórica. CUR ou Data Exports oferecem linhas detalhadas para relatórios próprios.
:::

:::warning Um alerta de budget não é um limite rígido de gastos
O uso pode continuar acumulando depois do aviso. Ações de orçamento exigem escopo, alvo, função e aprovação explícitos; não trate a captura do tutorial como configuração aprovada.
:::

:::exam-lens Objetivo CLF-C02 clf-4.2: diferenciar ferramentas de cobrança e custos
Pricing Calculator estima antes da implantação; Budgets compara custos reais ou previstos com limites; Cost Explorer analisa uso histórico; CUR e Data Exports fornecem detalhes. Organizations consolida cobrança, e tags precisam ser ativadas no escopo adequado para alocação.
:::

## Armadilhas comuns

- **Usar o Cost Explorer para impedir gastos excessivos.** Ele analisa gastos passados; os alertas e ações do Budgets atuam antes de o dinheiro acabar.
- **Esperar que a Pricing Calculator mostre custos reais.** Ela estima custos planejados; os custos reais estão no Cost Explorer e na fatura.
- **Marcar recursos com tags e nunca ativar as tags.** Só as tags de alocação de custos ativadas aparecem nas ferramentas de faturamento.
- **Rodar cargas de trabalho na conta de gerenciamento.** Mantenha-a para faturamento e governança.
- **Achar que a cobrança consolidada une as contas.** As contas continuam separadas; só a cobrança e os descontos são combinados.

## Foco do exame

- Escolha a Pricing Calculator, o Budgets, o Cost Explorer ou o Cost and Usage Report para uma necessidade descrita.
- Explique a cobrança consolidada, os descontos por volume e a economia compartilhada no AWS Organizations.
- Saiba que as tags de alocação de custos precisam ser ativadas para aparecer nas ferramentas de faturamento.
- Reconheça os alertas do Budgets sobre gasto real e previsto, e as ações de orçamento.
- Identifique as SCPs como forma de limitar o que as contas de uma organização podem fazer.

### Crédito e fontes das capturas de tela

As capturas são recortes do tutorial oficial [AWS Control Your AWS Costs](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html), que usa a imagem original [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png). Os recortes removem o cabeçalho do console e as marcas do fornecedor, sem alterar os controles. Copyright Amazon Web Services. Adaptação sob a licença [Creative Commons Attribution-ShareAlike 4.0 International](https://creativecommons.org/licenses/by-sa/4.0/), conforme os [AWS Site Terms](https://aws.amazon.com/terms/). AWS e AWS Budgets são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy é independente da AWS.

## Resumo

- A Pricing Calculator estima antes de construir; o Budgets alerta durante o mês; o Cost Explorer analisa depois.
- O Cost and Usage Report oferece os dados mais detalhados, por item de linha.
- O AWS Organizations oferece uma fatura única, preço por volume combinado e descontos compartilhados entre contas.
- As tags de alocação de custos, depois de ativadas, dividem os custos por projeto, equipe ou bolsa.
- As SCPs e as ações de orçamento criam barreiras que impedem gastos excessivos antes da fatura.
