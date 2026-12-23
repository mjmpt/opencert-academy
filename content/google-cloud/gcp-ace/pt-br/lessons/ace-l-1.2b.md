---
id: ace-l-1.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.2]
lang: pt-br
title: "Orçamentos, alertas e exportação de faturamento"
summary: "Crie orçamentos com limites de alerta, encaminhe notificações e exporte os dados de faturamento para o BigQuery para análise."
origin: ai-draft
sources:
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Google Cloud)"
    checked: 2026-12-12
    expect: ["budget", "threshold"]
  - url: https://cloud.google.com/billing/docs/how-to/notify
    title: "Manage programmatic budget alert notifications (Google Cloud)"
    checked: 2026-11-23
    expect: ["pub/sub"]
  - url: https://cloud.google.com/billing/docs/how-to/export-data-bigquery
    title: "Set up Cloud Billing data export to BigQuery (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
  - url: https://docs.cloud.google.com/billing/docs/how-to/modify-project
    title: "Enable, disable, or change billing for a project"
    checked: 2026-12-23
    expect: ["24 hours"]
  - url: https://docs.cloud.google.com/run/docs/write-functions
    title: "Write Cloud Run functions"
    checked: 2026-12-23
    expect: ["cloud_event.data"]
  - url: https://docs.cloud.google.com/billing/docs/how-to/budgets-programmatic-notifications
    title: "Set up programmatic budget notifications"
    checked: 2026-12-23
    expect: ["alertThresholdExceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Uma equipe de ciência de dados executou um longo treinamento de modelo durante o fim de semana e ninguém percebeu até a fatura mensal chegar. As finanças pedem um alerta em 50, 90 e 100 por cento de um valor mensal, um e-mail para o líder da equipe e uma forma de ver o custo por serviço e por rótulo em um painel. Você vai construir os três e também explicar o que um orçamento não faz.
:::

## Orçamentos, alertas e exportação ao BigQuery

### Orçamentos

Um **orçamento** acompanha os gastos em relação a um valor definido para uma conta de faturamento, opcionalmente filtrado por projetos, serviços, rótulos ou um período. O valor pode ser fixo ou definido como **o gasto do período anterior**. Você anexa **regras de limite**: percentuais do orçamento, avaliados sobre o gasto real ou o gasto previsto. Quando um limite é atingido, o Cloud Billing envia uma notificação.

Um **orçamento apenas de alertas** acompanha os custos e envia notificações; ele não interrompe o uso nem o faturamento. O Google Cloud também oferece **orçamentos com limite de gastos** para serviços compatíveis. Eles são configurados separadamente e limitam o uso no nível do projeto. Verifique o suporte atual do serviço antes de depender desse recurso.

Para outras ações de controle, encaminhe as notificações programáticas pelo Pub/Sub para sua própria automação. Por exemplo, uma Cloud Run function pode desvincular o faturamento de um projeto que não seja de produção ou reduzir uma carga de trabalho a zero. Essa resposta separada pode demorar para ser executada e não garante um limite rígido de gastos. Desvincular o faturamento também interrompe os serviços em execução.

Desvincular o faturamento interrompe os serviços faturáveis. Depois de reativá-lo, os recursos podem levar até 24 horas para voltar a funcionar e alguns serviços exigem reinício manual. Encaminhe as anomalias de orçamento da produção para FinOps e para a pessoa de plantão. Reserve o desligamento automático para projetos de treinamento ou sandbox descartáveis.

Os filtros do orçamento permitem definir o escopo: um orçamento por ambiente, por rótulo de equipe ou por produto. Os créditos podem ser incluídos ou excluídos do cálculo do orçamento, o que muda o comportamento dos alertas, então leia essa opção ao criar o orçamento.

### Canais de notificação

- Os alertas por **e-mail** vão, por padrão, para os administradores e usuários da conta de faturamento, e você pode adicionar canais de notificação do Cloud Monitoring para alcançar outras pessoas.
- As notificações do **Pub/Sub** enviam uma mensagem JSON em um cronograma e sempre que um limite é atingido. Elas são o bloco de construção para automação.

### Exportação de faturamento

A **exportação do Cloud Billing para o BigQuery** grava dados detalhados de custo em um conjunto de dados que você escolhe. Existem vários tipos de exportação: custo de uso padrão, custo de uso detalhado (com dados no nível do recurso) e dados de preços. As exportações começam a partir do momento em que você as ativa e não são preenchidas retroativamente para períodos anteriores, por isso ativá-las cedo é um hábito operacional. Com os dados no BigQuery, você pode consultar por projeto, SKU, rótulo e tempo, e montar gráficos no Looker Studio.

O conjunto de dados da exportação fica em um projeto e em um local que você escolhe. Escolha um local que siga a política de dados da empresa. O acesso aos dados exige papéis do BigQuery, além dos papéis de faturamento.

### Controle de custos além dos orçamentos

| Ferramenta | Finalidade |
|---|---|
| Orçamento apenas de alertas | Notificar quando os gastos reais ou previstos ultrapassam um limite |
| Orçamento com limite de gastos (somente serviços compatíveis) | Limitar o uso do projeto quando o limite é atingido |
| Cotas | Limitar a quantidade de um recurso que um projeto pode usar |
| Recomendações (Recommender) | Sugerir VMs ociosas, redimensionamento e discos não anexados |
| Descontos por uso comprometido | Preço menor em troca de um compromisso de uso |
| VMs Spot | Computação mais barata e que pode ser interrompida |

As cotas limitam recursos específicos; orçamentos com limite de gastos limitam o uso de serviços compatíveis. Nenhum substitui o monitoramento e a revisão de custos.

## Configurar visibilidade de custos e alertas

Crie o orçamento mensal com alertas de limite para o projeto de dados:

```bash
gcloud billing budgets create \
  --billing-account=0X0X0X-0X0X0X-0X0X0X \
  --display-name="data-science-monthly" \
  --budget-amount=2000USD \
  --filter-projects=projects/ecom-data-dev-4823 \
  --threshold-rule=percent=0.5 \
  --threshold-rule=percent=0.9 \
  --threshold-rule=percent=1.0 \
  --notifications-rule-pubsub-topic=projects/billing-ops/topics/budget-alerts
```

A flag `--notifications-rule-pubsub-topic` publica os alertas no Pub/Sub. O e-mail do administrador do orçamento é enviado de qualquer forma, a menos que você o desative.

Uma função do Cloud Run pode receber a notificação do Pub/Sub como um CloudEvent. O exemplo em Python usa o Functions Framework e escreve um log estruturado quando o gasto real supera um limite configurado de pelo menos 90%. O exemplo só grava logs.

```python
import base64
import json

import functions_framework


@functions_framework.cloud_event
def on_budget(cloud_event):
    message = cloud_event.data["message"]
    budget = json.loads(base64.b64decode(message["data"], validate=True))
    threshold = budget.get("alertThresholdExceeded", 0)

    if threshold >= 0.9:
        print(json.dumps({
            "budgetDisplayName": budget["budgetDisplayName"],
            "costAmount": budget["costAmount"],
            "budgetAmount": budget["budgetAmount"],
            "currencyCode": budget["currencyCode"],
            "alertThresholdExceeded": threshold,
        }))
```

Uma previsão pode incluir `forecastThresholdExceeded` sem `alertThresholdExceeded`. Esta função verifica o campo de gasto real. O Pub/Sub pode entregar uma mensagem novamente e repetir o log. Se você conectar uma ação externa no futuro, prepare a operação para aceitar novas tentativas com segurança.

Ative a exportação no console: Billing, Billing export, depois selecione o conjunto de dados do BigQuery para o custo de uso padrão e detalhado. Em seguida, consulte:

```sql
SELECT service.description AS service,
       (SELECT value FROM UNNEST(labels) WHERE key = 'team') AS team,
       ROUND(SUM(cost), 2) AS cost
FROM `billing-ops.billing_export.gcp_billing_export_v1_0X0X0X`
WHERE usage_start_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 30 DAY)
GROUP BY service, team
ORDER BY cost DESC;
```

Para o treinamento do fim de semana, a correção preventiva é uma cota de GPU para o projeto de dados e um limite sobre o gasto previsto, que avisa antes que o dinheiro seja gasto.

### Lendo uma notificação de orçamento

A mensagem do Pub/Sub é um objeto JSON. Os campos que você mais vai usar são `budgetDisplayName`, `costAmount`, `budgetAmount`, `alertThresholdExceeded` (uma fração, como 0.9) e `costIntervalStart`, que marca o início do período do orçamento. Uma função que só age quando `alertThresholdExceeded` é pelo menos 1.0 ignora os avisos antecipados, o que costuma ser o desejado para a etapa automática, enquanto uma notificação no chat pode disparar a cada mensagem. Como o Pub/Sub entrega pelo menos uma vez, faça a função ser segura para executar duas vezes: verifique se o projeto já foi desvinculado antes de chamar a API de faturamento novamente.

Planeje também o acesso à exportação. As pessoas que leem os dados de custo precisam do papel BigQuery Data Viewer no conjunto de dados, e algumas podem precisar do papel de visualizador de faturamento para ver os relatórios do console. Mantenha o conjunto de dados em um projeto próprio, para que um desenvolvedor com Editor em um projeto de carga de trabalho não consiga ler nem alterar o registro financeiro.

Um hábito de revisão de custos completa o quadro. Uma vez por mês, abra a página do Recommender para recursos ociosos, compare o custo por rótulo com o orçamento e decida se alguma cota deve ser reduzida. Equipes que fazem isso raramente têm uma surpresa na fatura, porque o alerta, a cota e a revisão pegam tipos diferentes de erro.

## Pontos de atenção operacionais

- **Tratar um orçamento apenas de alertas como limite de gastos.** Ele só notifica. Use um orçamento com limite de gastos para serviços compatíveis ou uma automação cuidadosamente projetada para outras respostas.
- **Acompanhar apenas o gasto real.** Um limite de gasto previsto dá aviso mais cedo em uma fatura que cresce rápido.
- **E-mail que não chega a ninguém.** Os destinatários padrão são os administradores de faturamento. Adicione o canal da equipe, ou os alertas não chegarão ao responsável.
- **Ativar a exportação tarde.** Os dados começam no dia em que você a liga. Não há preenchimento retroativo.
- **Desvincular o faturamento em produção.** Um interruptor automático de emergência combina com sandboxes. Em produção, ele transforma um problema de custo em uma interrupção de serviço.
- **Recursos sem rótulos.** A exportação tem uma coluna de rótulos, mas ela fica vazia se as equipes nunca definirem rótulos.

:::warning Alertas de orçamento não interrompem os gastos automaticamente
Os budgets do Cloud Billing notificam as partes interessadas por e-mail ou mensagem Pub/Sub quando os gastos reais ou previstos ultrapassam os limites configurados, por exemplo, 50%, 90% ou 100%. Eles **nunca** limitam o uso nem desligam VMs automaticamente, a menos que você conecte intencionalmente um assinante Pub/Sub, como uma Cloud Run function, para agir após a notificação.
:::

:::exam-lens O que o exame testa
- Diferencie orçamentos apenas de alertas de orçamentos com limite de gastos, disponíveis somente para serviços compatíveis.
- Escolha o Pub/Sub quando um orçamento precisar disparar automação.
- Escolha a exportação do faturamento para o BigQuery para uma análise de custos detalhada e consultável.
- Selecione cotas e o Recommender para prevenção de custos e limpeza.
- Saiba que as regras de limite podem usar gasto real ou gasto previsto.
:::
