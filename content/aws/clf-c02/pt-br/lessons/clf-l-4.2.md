---
id: clf-l-4.2
exam: clf-c02
lang: pt-br
title: "Faturamento e gestão de custos: Budgets, Cost Explorer, Calculadora de Preços, Organizations e tags"
summary: "Estime antes de construir, receba alertas antes de gastar demais, analise depois dos fatos, e divida uma única fatura entre muitas contas e projetos com o AWS Organizations e as tags de alocação de custos."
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

O gerente de TI configura os controles de custo.

```text
Estrutura
  Conta de gerenciamento: uni-billing (sem cargas de trabalho)
  OU Pesquisa: 30 contas de grupos
  OU Ensino: contas de disciplinas
  SCP em Ensino: negar famílias de instâncias GPU
Tags (ativadas como tags de alocação de custos)
  project, grant-id, owner
Por grupo
  Estimativa da Pricing Calculator anexada à proposta
  Orçamento mensal de custo = valor da bolsa / 12
    alerta 1: real > 50 por cento       -> líder do grupo
    alerta 2: previsto > 100 por cento  -> líder do grupo e TI
    ação: com real em 100 por cento, aplicar política de negar novas instâncias
Mensal
  Relatório do Cost Explorer agrupado por conta e grant-id
  CUR para o S3, consulta no Athena para a divisão do financeiro
```

### Criando um orçamento pela CLI

```text
aws budgets create-budget --account-id 111122223333 --budget file://budget.json --notifications-with-subscribers file://alerts.json
```

O arquivo de orçamento define o valor, a unidade de tempo (mensal) e os filtros de custo. O arquivo de alertas lista os limites, se cada um é real ou previsto, e os assinantes por e-mail ou SNS. No console, **Budgets** e depois **Create budget** oferecem modelos, incluindo um **orçamento de gasto zero**, que gera alerta assim que qualquer cobrança aparece.

### Reproduzindo o incidente da GPU

Com a nova configuração, o cluster de GPUs começa na sexta-feira à noite. Na manhã de sábado, a previsão passa de 100 por cento do orçamento mensal, então o líder do grupo e a TI recebem um e-mail. Se ninguém agir, a ação de orçamento aplica a política de negação quando o gasto real atinge o orçamento, e novas instâncias não conseguem iniciar. O fim de semana custa uma fração do que custou antes.

### Dividindo a fatura

O financeiro recebe uma fatura consolidada única. O relatório do Cost Explorer agrupado por `grant-id` mostra a parte de cada bolsa, e a consulta do CUR fornece os itens de linha que os auditores pedem. Recursos sem tag aparecem como "No tag", e o gerente de TI acompanha esses casos todo mês.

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

## Resumo

- A Pricing Calculator estima antes de construir; o Budgets alerta durante o mês; o Cost Explorer analisa depois.
- O Cost and Usage Report oferece os dados mais detalhados, por item de linha.
- O AWS Organizations oferece uma fatura única, preço por volume combinado e descontos compartilhados entre contas.
- As tags de alocação de custos, depois de ativadas, dividem os custos por projeto, equipe ou bolsa.
- As SCPs e as ações de orçamento criam barreiras que impedem gastos excessivos antes da fatura.
