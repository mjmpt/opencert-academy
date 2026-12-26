---
id: aif-l-1.3b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: pt-br
title: MLOps, métricas de modelo e métricas de negócio
summary: As práticas de MLOps que tornam o ML repetível e pronto para produção, como ler acurácia, precisão, revocação (recall) e F1, e as métricas
  de negócio que mostram se um modelo vale a pena ser executado.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/mlops.html
  title: MLOps (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - mlops
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor.html
  title: Data and model quality monitoring with Amazon SageMaker Model Monitor
  checked: 2026-11-24
  expect:
  - model monitor
  - data quality
  - model quality
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/pipelines.html
  title: Amazon SageMaker Pipelines
  checked: 2026-11-24
  expect:
  - pipelines
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
  title: Model Registry (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - model registry
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
  title: Metrics and validation (Amazon SageMaker Autopilot)
  checked: 2026-11-24
  expect:
  - precision
  - recall
  - harmonic mean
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
Um grupo de hospitais mantém um modelo que prevê quais pacientes vão faltar à consulta ambulatorial, para que a equipe possa ligar para eles no dia anterior. No lançamento, ele funcionou bem. Seis meses depois, os gerentes das clínicas reclamam: as listas de ligação estão cheias de pessoas que comparecem de qualquer forma, e muitas faltas nunca foram alvo de ligação. O cientista de dados que construiu o modelo saiu da empresa, o notebook de treinamento não roda mais, e ninguém sabe qual versão está em produção. O novo líder de ML recebe o chamado de incidente com dois objetivos: tornar o processo repetível e provar com números se o modelo ainda vale a pena ser executado.
:::

## O que você precisa saber

### O que é MLOps

O **MLOps** aplica ideias de DevOps ao aprendizado de máquina. É o conjunto de práticas que leva um modelo do experimento a um sistema confiável em produção e o mantém saudável. O guia da prova lista as ideias-chave:

- **Experimentação**: registrar cada execução de treinamento, seus dados, código, parâmetros e resultados, para que seja possível compará-las e reproduzi-las.
- **Processos repetíveis**: treinamento e implantação rodam como pipelines automatizados, e não à mão a partir de um notebook.
- **Sistemas escaláveis**: o mesmo pipeline funciona para mais dados, mais modelos e mais equipes.
- **Gestão da dívida técnica**: sistemas de ML acumulam dívida oculta, como dependências de dados não documentadas, código de cola e características obsoletas. O MLOps mantém essa dívida visível e tratada.
- **Prontidão para produção**: modelos versionados, aprovações, planos de reversão, segurança e monitoramento antes que um modelo entre no ar.
- **Monitoramento de modelos**: acompanhar os dados de entrada e a qualidade das previsões em produção.
- **Retreinamento de modelos**: retreinar com dados novos em uma agenda ou quando o monitoramento mostrar desvio.

### Desvio: por que os modelos se degradam

Um modelo aprende o mundo como ele era nos dados de treinamento. Quando o mundo muda, a acurácia cai.

- **Desvio de dados (data drift)**: os dados de entrada mudam. Depois que o hospital abriu clínicas no período noturno, os horários das consultas mudaram.
- **Desvio de conceito (concept drift)**: a relação entre as entradas e o resultado muda. Um novo serviço de lembrete por mensagem de texto mudou quem falta às consultas.

O **SageMaker Model Monitor** compara os dados e as previsões em tempo real com uma linha de base e emite alertas sobre qualidade dos dados, qualidade do modelo, desvio de viés e desvio na atribuição de características.

### MLOps na AWS

| Necessidade | Recurso do SageMaker AI |
|---|---|
| Automatizar preparação de dados, treinamento, avaliação e registro | SageMaker Pipelines |
| Versionar modelos, registrar métricas, aprovar para produção | SageMaker Model Registry |
| Detectar desvios e problemas de qualidade | SageMaker Model Monitor |
| Acompanhar experimentos e execuções | Rastreamento de experimentos do SageMaker AI |
| Infraestrutura repetível | Infraestrutura como código, CI/CD |

### Métricas de desempenho de modelos de classificação

Tudo parte da **matriz de confusão**:

| | Realmente positivo (falta) | Realmente negativo (comparece) |
|---|---|---|
| Previsto positivo | Verdadeiro positivo (VP) | Falso positivo (FP) |
| Previsto negativo | Falso negativo (FN) | Verdadeiro negativo (VN) |

- **Acurácia** = (VP + VN) / todas as previsões. A parcela de previsões corretas. Engana quando as classes são desbalanceadas: se apenas 10 por cento dos pacientes faltam às consultas, um modelo que sempre diz "comparece" tem 90 por cento de acurácia e não serve para nada.
- **Precisão** = VP / (VP + FP). Dos pacientes que sinalizamos, quantos realmente faltaram? Precisão alta significa poucas ligações desperdiçadas. É importante quando um falso positivo é caro.
- **Revocação (recall)** = VP / (VP + FN). Dos pacientes que realmente faltaram, quantos sinalizamos? Revocação alta significa poucas faltas não detectadas. É importante quando um falso negativo é caro, como deixar passar um caso de câncer.
- **Pontuação F1** = 2 x (precisão x revocação) / (precisão + revocação), a média harmônica das duas. É útil quando você precisa de equilíbrio e as classes são desbalanceadas.
- **AUC** (área sob a curva ROC) resume o desempenho em todos os limiares. 0,5 não é melhor que o acaso; 1 é perfeito.

Para regressão, as métricas comuns são **MAE**, **MSE**, **RMSE** e **R quadrado**: medem o quanto as previsões se afastam dos números reais.

### Métricas de negócio

Um modelo pode ter boa pontuação e mesmo assim dar prejuízo. O guia da prova lista métricas de negócio para acompanhar junto com as do modelo:

- **Custo por usuário** ou por previsão: custos de hospedagem, inferência e suporte divididos pelo uso.
- **Custos de desenvolvimento**: pessoas, rotulagem de dados, computação de treinamento.
- **Feedback dos clientes**: reclamações, notas de satisfação, feedback da equipe sobre a ferramenta.
- **Retorno sobre o investimento (ROI)**: (benefício menos custo) / custo, em um período.

## Como funciona na prática

O líder de ML extrai as previsões de produção do mês passado e os registros reais de comparecimento, e então calcula as métricas.

```text
Modelo de faltas: últimos 30 dias (12.000 consultas)

                     Falta real   Compareceu de fato
Previsto falta           540           1.460
Previsto comparece       660           9.340

Acurácia  = (540 + 9.340) / 12.000        = 0,82
Precisão  = 540 / (540 + 1.460)           = 0,27
Revocação = 540 / (540 + 660)             = 0,45
F1        = 2 x 0,27 x 0,45 / (0,27+0,45) = 0,34

No lançamento (conjunto de validação): precisão 0,41, revocação 0,72, F1 0,52
```

A acurácia ainda parece boa, em 0,82, e por isso ninguém percebeu. Precisão e revocação caíram de forma acentuada: a equipe desperdiça a maioria das ligações, e mais da metade das faltas nunca recebe contato. Isso bate com a reclamação dos gerentes das clínicas.

### Visão de negócio

```text
Custo de um horário de consulta perdido:      120
Faltas evitadas no mês passado (estimativa):  540 sinalizadas x 35% salvas pela ligação = 189
Benefício:                                    189 x 120 = 22.680
Custo: hospedagem + 2.000 ligações x custo de 3 funcionários: 1.800 + 6.000 = 7.800
ROI do mês passado: (22.680 menos 7.800) / 7.800    = 1,9
ROI no lançamento (mesmo método):                   cerca de 3,6
```

O modelo ainda se paga, mas rende a metade do que rendia no lançamento.

### A correção de MLOps

O líder de ML reconstrói o processo como um pipeline do SageMaker Pipelines: busca os últimos 18 meses de consultas, prepara as características, treina, avalia no mês mais recente e registra o modelo no Model Registry somente se a revocação for de pelo menos 0,65 e a precisão de pelo menos 0,35. Um gerente aprova a nova versão antes da implantação. O Model Monitor roda sobre os dados de entrada diários, com alertas de desvio, e o pipeline é executado de novo a cada trimestre. Cada versão agora tem registrados os seus dados, código, métricas e aprovador.

### Exemplo resolvido: interprete a mudança nas métricas considerando os custos da clínica

A tabela de 12.000 consultas oferece evidências mais úteis do que a acurácia isolada. A distribuição das classes é desequilibrada, então um modelo pode prever corretamente muitos comparecimentos e ainda deixar de identificar uma grande parcela das faltas. Uma precisão de 0.27 significa que apenas uma minoria dos pacientes contatados foi identificada corretamente; uma revocação de 0.45 significa que mais da metade das faltas reais não foi identificada. A queda em relação aos valores do lançamento deve levar à revisão de mudanças nas entradas, da rotulagem dos resultados e do limiar operacional, mas não comprova uma causa única. As clínicas noturnas e os lembretes são mudanças plausíveis a investigar, pois podem alterar os padrões de entrada ou a relação entre os atributos e o comparecimento. Compare a população atual com a referência de treinamento e verifique a qualidade dos dados antes de interpretar um sinal de desvio. Em seguida, avalie se um novo modelo treinado melhora o equilíbrio entre faltas não identificadas e chamadas desnecessárias em um conjunto de validação adequado. Também é preciso revisar o cálculo de negócio: uma estimativa de consultas evitadas não comprova automaticamente que as chamadas causaram esse resultado. Acompanhe os resultados operacionais observados junto às métricas do modelo e aos custos, e mantenha visíveis a versão implantada e sua aprovação para que a equipe saiba quais pontuações orientaram o trabalho.

### Nota de revisão: mantenha as medidas de negócio junto às pontuações do modelo

Antes de colocar uma substituição em operação, compare a quantidade esperada de chamadas da equipe com a capacidade da clínica e confirme que a lista de previsões chega à equipe certa a tempo. Documente o equilíbrio aceito entre faltas não identificadas e chamadas desnecessárias e revise esse equilíbrio após mudanças no limiar. Uma comparação versionada permite interpretar um resultado posterior, em vez de transformar uma mudança de métrica em uma troca de modelo sem explicação.

:::predict O modelo de faltas agora tem acurácia de 0.82, precisão de 0.27 e revocação de 0.45, abaixo dos valores do lançamento, enquanto clínicas noturnas e lembretes foram alterados. O que a liderança de ML deve investigar?
Trate a queda como um problema de qualidade em produção, apesar do valor de acurácia. Compare as entradas e os resultados atuais com a referência para detectar desvios nos dados ou no conceito, verifique os rótulos e o comportamento do limiar e, em seguida, avalie um modelo candidato com dados reservados. Compare também os custos das chamadas da equipe e os resultados das consultas antes de aprovar a promoção.
:::

:::warning Armadilhas comuns
- **Acompanhar só a acurácia.** Em dados desbalanceados, a acurácia esconde a falha. Acompanhe precisão, revocação e F1.
- **Confundir precisão com revocação.** A precisão pergunta "dos meus alertas, quantos estavam certos?". A revocação pergunta "dos casos reais, quantos eu capturei?".
- **Não controlar a versão dos modelos.** Sem um registro, você não sabe qual modelo está no ar nem consegue reverter.
- **Retreinar à mão quando alguém lembra.** Use um pipeline com agenda ou gatilho de desvio.
- **Ignorar as métricas de negócio.** Um modelo com bom F1 ainda pode ter ROI negativo se executá-lo custar mais do que economiza.
:::

:::exam-lens Foco do exame
- Descreva as práticas de MLOps: experimentação, repetibilidade, escalabilidade, dívida técnica, prontidão para produção, monitoramento e retreinamento.
- Cite o SageMaker Pipelines, o Model Registry e o Model Monitor, e o que cada um faz.
- Calcule e interprete acurácia, precisão, revocação e F1, e escolha qual importa mais em um cenário.
- Escolha métricas de negócio como custo por usuário, custo de desenvolvimento, feedback dos clientes e ROI para julgar um modelo.
:::

## Resumo

- O MLOps torna o ML repetível: pipelines, modelos versionados, aprovações, monitoramento e retreinamento.
- O desvio de dados e o desvio de conceito fazem os modelos se degradar; o Model Monitor os detecta.
- A precisão limita os alarmes falsos, a revocação limita os casos perdidos, a F1 equilibra as duas; a acurácia engana em dados desbalanceados.
- Métricas de negócio como custo por usuário e ROI decidem se um modelo vale a pena ser executado.
- Condicione a liberação de novas versões de modelo a métricas acordadas antes de chegarem à produção.
