---
id: ace-l-1.2b
exam: gcp-ace
lang: pt-br
title: "Orçamentos, alertas e exportação de faturamento"
summary: "Crie orçamentos com limites de alerta, encaminhe notificações e exporte os dados de faturamento para o BigQuery para análise."
---

## Cenário

Uma equipe de ciência de dados executou um longo treinamento de modelo durante o fim de semana e ninguém percebeu até a fatura mensal chegar. As finanças pedem um alerta em 50, 90 e 100 por cento de um valor mensal, um e-mail para o líder da equipe e uma forma de ver o custo por serviço e por rótulo em um painel. Você vai construir os três e também explicar o que um orçamento não faz.

## O que você precisa saber

### Orçamentos

Um **orçamento** acompanha os gastos em relação a um valor definido para uma conta de faturamento, opcionalmente filtrado por projetos, serviços, rótulos ou um período. O valor pode ser fixo ou definido como **o gasto do período anterior**. Você anexa **regras de limite**: percentuais do orçamento, avaliados sobre o gasto real ou o gasto previsto. Quando um limite é atingido, o Cloud Billing envia uma notificação.

Um **orçamento apenas de alertas** acompanha os custos e envia notificações; ele não interrompe o uso nem o faturamento. O Google Cloud também oferece **orçamentos com limite de gastos** para serviços compatíveis. Eles são configurados separadamente e limitam o uso no nível do projeto. Verifique o suporte atual do serviço antes de depender desse recurso.

Para outras ações de controle, encaminhe as notificações programáticas pelo Pub/Sub para sua própria automação. Por exemplo, uma Cloud Run function pode desvincular o faturamento de um projeto que não seja de produção ou reduzir uma carga de trabalho a zero. Essa resposta separada pode demorar para ser executada e não garante um limite rígido de gastos. Desvincular o faturamento também interrompe os serviços em execução.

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

## Como funciona na prática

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

Uma pequena Cloud Run function pode assinar esse tópico e ler `costAmount` e `budgetAmount` na mensagem. Ela pode publicar no chat aos 90 por cento e, somente em um projeto de sandbox, desvincular o faturamento aos 100 por cento:

```python
import base64, json
def on_budget(event, context):
    data = json.loads(base64.b64decode(event["data"]))
    if data["costAmount"] >= data["budgetAmount"]:
        print("Budget reached for", data["budgetDisplayName"])
```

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

## Armadilhas comuns

- **Tratar um orçamento apenas de alertas como limite de gastos.** Ele só notifica. Use um orçamento com limite de gastos para serviços compatíveis ou uma automação cuidadosamente projetada para outras respostas.
- **Acompanhar apenas o gasto real.** Um limite de gasto previsto dá aviso mais cedo em uma fatura que cresce rápido.
- **E-mail que não chega a ninguém.** Os destinatários padrão são os administradores de faturamento. Adicione o canal da equipe, ou os alertas não chegarão ao responsável.
- **Ativar a exportação tarde.** Os dados começam no dia em que você a liga. Não há preenchimento retroativo.
- **Desvincular o faturamento em produção.** Um interruptor automático de emergência combina com sandboxes. Em produção, ele transforma um problema de custo em uma interrupção de serviço.
- **Recursos sem rótulos.** A exportação tem uma coluna de rótulos, mas ela fica vazia se as equipes nunca definirem rótulos.

## Foco do exame

- Diferencie orçamentos apenas de alertas de orçamentos com limite de gastos, disponíveis somente para serviços compatíveis.
- Escolha o Pub/Sub quando um orçamento precisar disparar automação.
- Escolha a exportação do faturamento para o BigQuery para uma análise de custos detalhada e consultável.
- Selecione cotas e o Recommender para prevenção de custos e limpeza.
- Saiba que as regras de limite podem usar gasto real ou gasto previsto.

## Resumo

- Um orçamento compara os gastos com um valor e notifica nos limites que você definiu.
- Por padrão ele é apenas informativo; a automação via Pub/Sub é a forma de agir sobre ele.
- A exportação do faturamento para o BigQuery oferece dados detalhados e sensíveis a rótulos desde o dia em que é ativada.
- Cotas, rótulos e o Recommender são os controles práticos de custo em torno dos orçamentos.
- Defina o escopo dos orçamentos por projetos ou rótulos para que o responsável certo receba o alerta.
- Teste a automação em um projeto de sandbox antes de depender dela.
