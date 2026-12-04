---
id: aif-l-1.3
exam: aif-c01
lang: pt-br
title: "O ciclo de desenvolvimento de IA/ML: etapas do pipeline, origens dos modelos e opções de produção"
summary: "As etapas de um pipeline de ML, do objetivo de negócio ao monitoramento, de onde vêm os modelos, como são servidos em produção e quais serviços da AWS apoiam cada etapa."
---

## Cenário

Uma concessionária de energia quer prever quais transformadores da sua rede têm probabilidade de falhar nos próximos 90 dias, para que as equipes de campo possam substituí-los antes de um apagão. Um cientista de dados construiu no trimestre passado um modelo promissor em um notebook, mas ninguém sabe como colocá-lo em produção, quem é o dono dele, nem como mantê-lo preciso. O gerente de operações abre um chamado: "Precisamos de um processo repetível, dos dados até um modelo em produção, com etapas claras e serviços da AWS nomeados, antes de financiar a fase dois." O arquiteto de nuvem apresenta o ciclo de vida.

## O que você precisa saber

### As etapas de um pipeline de ML

O AWS Well-Architected Machine Learning Lens descreve o ciclo de vida de ML como um conjunto de fases. Em termos simples:

1. **Objetivo de negócio e definição do problema.** Qual decisão o modelo vai apoiar, e como o sucesso será medido? "Reduzir em 20 por cento as falhas não programadas de transformadores" é um objetivo. A definição do problema o transforma em uma tarefa de ML: classificação binária, falha em 90 dias sim ou não.
2. **Coleta de dados.** Reunir leituras de sensores, registros de manutenção, clima e idade dos ativos a partir dos sistemas de origem, em um repositório central como o Amazon S3.
3. **Preparação de dados (pré-processamento).** Limpar valores ausentes, corrigir unidades, unir fontes e dividir em conjuntos de treinamento, validação e teste.
4. **Engenharia de características.** Transformar dados brutos em entradas das quais o modelo consiga aprender, como "temperatura média do óleo nos últimos 30 dias" ou "anos desde a última revisão". As características podem ser armazenadas e compartilhadas em um feature store.
5. **Rotulagem.** Para o aprendizado supervisionado, cada exemplo de treinamento precisa da resposta certa. Aqui: este transformador falhou em até 90 dias após a leitura?
6. **Treinamento do modelo.** Executar o algoritmo sobre os dados de treinamento.
7. **Ajuste de hiperparâmetros.** Testar diferentes configurações do algoritmo (como profundidade da árvore ou taxa de aprendizado) e manter a melhor.
8. **Avaliação.** Medir o modelo em dados que ele não viu, usando as métricas escolhidas na definição do problema.
9. **Implantação.** Disponibilizar o modelo para inferência: um endpoint, um job em lote ou uma API.
10. **Monitoramento e retroalimentação.** Acompanhar o modelo em produção, detectar desvios nos dados ou na qualidade, e devolver novos dados rotulados para o retreinamento.

O pipeline é um ciclo, não uma linha reta. Os resultados do monitoramento mandam trabalho de volta para a coleta de dados e para o treinamento.

### Serviços da AWS para cada etapa

| Etapa | Serviço ou recurso da AWS |
|---|---|
| Coletar e armazenar dados | Amazon S3, AWS Glue |
| Preparar dados | SageMaker Data Wrangler, AWS Glue |
| Armazenar e compartilhar características | SageMaker Feature Store |
| Rotular dados | SageMaker Ground Truth |
| Treinar e ajustar | Jobs de treinamento do SageMaker AI, ajuste automático de modelo |
| Construir sem código | SageMaker Canvas |
| Modelos pré-treinados e abertos | SageMaker JumpStart, Amazon Bedrock |
| Registrar e aprovar modelos | SageMaker Model Registry |
| Implantar | Endpoints do SageMaker AI, transformação em lote |
| Monitorar | SageMaker Model Monitor |
| Automatizar o fluxo inteiro | SageMaker Pipelines |

O guia da prova também cita o **Amazon Quick**, um espaço de trabalho onde usuários de negócio trabalham com dados, relatórios e assistentes de IA, e o **Kiro**, uma ferramenta de IA da AWS para desenvolvedores que ajuda a escrever e alterar código. Você só precisa reconhecer onde cada um se encaixa: o Quick do lado do usuário de negócio, o Kiro do lado do desenvolvedor, e o Bedrock e o SageMaker AI para construir e executar modelos.

### De onde vêm os modelos

- **Modelos pré-treinados de código aberto ou de terceiros.** Você parte de um modelo que outra pessoa treinou com dados amplos. O SageMaker JumpStart e o Amazon Bedrock oferecem muitos. Isso economiza tempo e custo de treinamento.
- **Modelos ajustados (fine-tuned).** Você pega um modelo pré-treinado e continua o treinamento com os seus próprios dados para a sua tarefa.
- **Modelos personalizados treinados do zero.** Você constrói o modelo com os seus próprios dados. Para problemas tabulares, como a falha de transformadores, isso é comum e acessível. Para grandes modelos de fundação, treinar do zero raramente vale o custo.

### Formas de usar um modelo em produção

| Opção | O que significa | Compensação |
|---|---|---|
| Serviço de API gerenciado | Chamar um modelo hospedado pelo provedor, como um modelo de fundação no Amazon Bedrock | Sem infraestrutura para rodar; paga pelo uso; menos controle sobre o ambiente de execução |
| API auto-hospedada | Implantar o modelo no seu próprio endpoint, como um endpoint do SageMaker AI ou contêineres que você executa | Controle total e personalização; você dimensiona, escala, aplica correções e paga pela capacidade |

## Como funciona na prática

O arquiteto escreve o plano de ciclo de vida para a fase dois.

```text
Modelo de falha de transformadores: plano de ciclo de vida (chamado OPS-3310)

Objetivo   Reduzir em 20% as falhas não programadas de transformadores em 12 meses
Definição  Classificação binária: falha em 90 dias (sim/não), pontuação semanal por ativo
Dados      Exportações de sensores SCADA + sistema de manutenção + clima -> s3://grid-ml-raw/
Preparar   Job do Glue toda noite: limpar, unir, agregar por ativo por semana
Características oil_temp_avg_30d, load_peak_7d, age_years, days_since_service
           -> SageMaker Feature Store (compartilhado com a equipe de confiabilidade)
Rótulos    Dos registros de falha: failed_within_90d = 1 / 0
Treinar    Job de treinamento do SageMaker AI, algoritmo XGBoost integrado, ajuste pelo recall
Avaliar    Ano de validação reservado 2025, recall mínimo de 0,75 com precisão de 0,30
Registrar  SageMaker Model Registry, status PendingManualApproval
Implantar  Transformação em lote toda segunda às 05:00 -> lista para as equipes de campo
Monitorar  SageMaker Model Monitor sobre os dados de entrada; revisão trimestral do recall
Retreinar  A cada trimestre, ou quando o alarme de desvio disparar
```

### Por que lote e auto-hospedagem aqui

As equipes de campo planejam a semana na manhã de segunda-feira. Ninguém precisa de uma pontuação em milissegundos, então uma transformação em lote semanal é mais barata do que um endpoint em tempo real. O modelo é um XGBoost personalizado com os dados da própria concessionária, por isso é auto-hospedado no SageMaker AI, em vez de ser chamado por uma API gerenciada de modelo de fundação.

### Quem é dono de quê

O plano nomeia um responsável por etapa: a equipe de engenharia de dados cuida da coleta e da preparação, o cientista de dados cuida do treinamento e da avaliação, o gerente de operações aprova os modelos no registro, e a equipe de plataforma cuida da implantação e do monitoramento. Dono claro é o que transformou um notebook em produto.

## Armadilhas comuns

- **Pular a definição do problema.** Sem um alvo claro e uma métrica de sucesso, a equipe não consegue julgar se o modelo é bom o suficiente.
- **Vazar dados de teste para o treinamento.** Se o conjunto de teste influencia o treinamento ou o desenho das características, as notas de avaliação parecem melhores do que o desempenho real.
- **Tratar a implantação como o fim.** Modelos se degradam quando os dados mudam. Monitoramento e retreinamento fazem parte do ciclo de vida.
- **Treinar um modelo de fundação do zero.** Comece por um modelo pré-treinado e adapte-o; o pré-treinamento completo custa muito mais.
- **Confundir Ground Truth com Model Monitor.** O Ground Truth rotula dados antes do treinamento. O Model Monitor acompanha os modelos depois da implantação.

## Foco do exame

- Coloque as etapas do pipeline de ML em ordem e diga o que cada uma produz.
- Nomeie o serviço da AWS que apoia determinada etapa (Ground Truth, Feature Store, Data Wrangler, Model Registry, Model Monitor, Pipelines).
- Descreva as origens dos modelos: pré-treinados de código aberto, modelos ajustados e treinamento personalizado.
- Compare um serviço de API gerenciado com uma API auto-hospedada para usar um modelo em produção.
- Reconheça onde se encaixam o Amazon Bedrock, o SageMaker AI, o Amazon Quick e o Kiro.

## Resumo

- O ciclo de vida de ML vai do objetivo de negócio aos dados, características, treinamento, avaliação e implantação, até o monitoramento, e volta ao início.
- O SageMaker AI cobre a maioria das etapas: Ground Truth, Feature Store, treinamento, Model Registry, endpoints, Model Monitor, Pipelines.
- Os modelos vêm de fontes pré-treinadas, de ajuste fino ou de treinamento personalizado.
- APIs gerenciadas eliminam o trabalho de infraestrutura; endpoints auto-hospedados dão mais controle com mais esforço.
- Nomeie um responsável por etapa para que o modelo continue sendo mantido.
