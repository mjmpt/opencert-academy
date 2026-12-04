---
id: cdl-l-3.2b
exam: gcp-cdl
lang: pt-br
title: "Construindo com seus próprios dados: Gemini Enterprise Agent Platform, Agent Studio, AutoML e BigQuery ML"
summary: "O que a Gemini Enterprise Agent Platform faz, como o Agent Studio e o AutoML permitem que equipes construam modelos e agentes com seus próprios dados e como o BigQuery ML executa machine learning com SQL."
---

## Cenário

Uma rede de academias perde membros todo mês de janeiro. A equipe de associações mantém todos os dados dos membros no BigQuery: visitas, aulas, pagamentos e reclamações. Os analistas dali conhecem bem SQL, mas nunca treinaram um modelo. A equipe de marketing, separadamente, quer um assistente que responda perguntas dos membros sobre horários de aulas e regras de associação, usando os documentos de políticas da própria rede. O diretor de operações abre uma solicitação de projeto: "Prever quem vai cancelar, para ligarmos primeiro, e dar aos membros um assistente que conheça nossas regras. Sem nova equipe de ciência de dados."

## O que você precisa saber

### Gemini Enterprise Agent Platform

A **Gemini Enterprise Agent Platform** é a plataforma unificada do Google Cloud para construir, implantar e gerenciar modelos de machine learning, aplicações de IA generativa e agentes de IA. Em vez de ferramentas separadas para cada etapa, uma plataforma cobre todo o ciclo de vida:

- **Acesso a modelos**: o Gemini e muitos outros modelos do Google, de parceiros e abertos, disponíveis no Model Garden.
- **Construção de agentes e apps generativos**: desenhar prompts, ancorar respostas nos dados da empresa, conectar ferramentas e testar agentes.
- **Treinamento de modelos personalizados**: com AutoML de pouco código ou com código personalizado em frameworks populares.
- **Implantação e execução**: rodar modelos atrás de endpoints que escalam.
- **Operações (MLOps)**: pipelines, monitoramento, avaliação e governança de modelos em produção.

Casos de uso de negócio incluem agentes de atendimento, processamento de documentos, recomendações personalizadas, previsão de demanda, detecção de fraude e assistentes de conhecimento interno.

### Agent Studio

O **Agent Studio** na Agent Platform é o espaço de trabalho onde as equipes desenham, testam e refinam prompts, modelos e agentes. Uma equipe pode testar modelos diferentes, dar instruções a um agente, conectá-lo a fontes de dados da empresa para que suas respostas se baseiem nos documentos da própria rede e avaliar os resultados antes do lançamento. Por ser em grande parte visual e baseado em prompts, equipes de produto e de negócio podem participar, não só engenheiros.

### AutoML

O **AutoML** na Agent Platform treina modelos personalizados com seus próprios dados rotulados, com pouco ou nenhum código. Você fornece um conjunto de dados e o alvo que quer prever; o AutoML cuida da engenharia de atributos, da seleção do modelo e do ajuste. Objetivos comuns incluem:

- **Classificação**: prever uma categoria, como "vai cancelar" ou "vai ficar".
- **Regressão**: prever um número, como o gasto do próximo mês.
- **Previsão (forecasting)**: prever uma série de valores futuros, como a demanda diária por três meses.

O AutoML serve a equipes com bons dados e um alvo claro, mas pouco conhecimento de ML. A qualidade do resultado ainda depende da qualidade e do tamanho dos dados de treino.

### BigQuery ML

O **BigQuery ML** permite criar, treinar e executar modelos de machine learning dentro do BigQuery usando **SQL** padrão. Os dados não precisam ser exportados para outra ferramenta, o que economiza tempo e reduz a movimentação de dados e seu risco de governança. Analistas que sabem SQL podem:

- Treinar modelos como regressão linear e logística, clusterização, árvores com boosting e previsão de séries temporais.
- Avaliar modelos e fazer previsões com funções SQL.
- Chamar o Gemini e outros modelos a partir do SQL para tarefas como resumir o texto de uma coluna.

A flexibilidade para experimentar é um benefício-chave: um analista pode testar um modelo em uma tarde, compará-lo com outro e continuar iterando sem mover dados.

| Opção | Quem usa | Onde estão os dados | Melhor para |
|---|---|---|---|
| Gemini com grounding (Agent Studio) | Desenvolvedores, equipes de negócio | Seus documentos e bancos de dados | Assistentes e agentes sobre o conhecimento da empresa |
| AutoML | Analistas, desenvolvedores | Datasets da Agent Platform | Previsão personalizada com pouco código |
| BigQuery ML | Analistas de SQL | BigQuery | ML rápido sobre dados do warehouse, sem exportar |
| Treinamento personalizado | Engenheiros de ML | Qualquer lugar | Controle total, modelos únicos |

### MLOps em palavras simples

Um modelo não está pronto quando é treinado. O comportamento dos clientes muda, então um modelo de cancelamento treinado no ano passado piora aos poucos. MLOps é a prática de operar modelos em produção como qualquer outro sistema: versionar dados e modelos, retreinar em uma agenda, monitorar a qualidade das previsões e reverter um modelo ruim. A Agent Platform inclui pipelines, um registro de modelos e monitoramento para isso. Para a rede de academias, um pipeline mensal de retreino e um dashboard de precisão das previsões bastam para manter o modelo útil. Líderes de negócio devem perguntar quem é dono do modelo após o lançamento, assim como perguntam quem é dono de uma aplicação.

## Como funciona na prática

Os analistas constroem o modelo de cancelamento no BigQuery ML.

```sql
-- Train a model that predicts cancellation
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

### Transformando a nota em ação

Toda manhã, os membros com alta probabilidade prevista aparecem em uma lista de ligações para o gerente da academia. Um dashboard no Looker acompanha quantos membros contatados permanecem. O modelo é retreinado todo mês com os dados novos.

### Construindo o assistente dos membros

A equipe de marketing usa o Agent Studio. Ela escolhe um modelo Gemini, escreve instruções ("responda apenas com base nas políticas da rede, seja amigável, encaminhe disputas de cobrança para a equipe"), conecta os documentos de políticas e a grade de aulas como fontes de dados e testa cinquenta perguntas comuns. Depois da revisão do jurídico, o assistente entra no ar no site da rede.

### Quando escolheriam o AutoML

Se a equipe de operações quiser depois classificar fotos de equipamentos quebrados enviadas por membros, SQL não é a ferramenta certa. A classificação de imagens do AutoML, treinada com fotos rotuladas, serviria melhor.

## Armadilhas comuns

- **Exportar dados do warehouse só para treinar um modelo simples.** O BigQuery ML treina onde os dados já estão.
- **Achar que o AutoML dispensa bons dados.** Ele reduz código, não a necessidade de dados limpos, rotulados e representativos.
- **Fazer fine-tuning ou treinar quando grounding basta.** Para respostas baseadas em documentos da empresa, ancorar um modelo de fundação costuma ser mais rápido e mais fácil de manter atualizado.
- **Lançar um agente sem avaliação.** Teste perguntas comuns e difíceis e defina quando passar para pessoas.
- **Tratar a plataforma como exclusiva de cientistas de dados.** A Agent Platform também atende desenvolvedores, analistas e equipes de negócio.

## Foco do exame

- Descrever o que a Gemini Enterprise Agent Platform faz ao longo do ciclo de vida da IA e citar casos de uso.
- Explicar como o Agent Studio e o AutoML ajudam a construir modelos e agentes com dados da empresa.
- Explicar como o BigQuery ML treina e executa modelos com SQL padrão no BigQuery.
- Escolher entre grounding de um modelo de fundação, AutoML, BigQuery ML e treinamento personalizado.

## Resumo

- A Gemini Enterprise Agent Platform unifica modelos, agentes, treinamento, execução e MLOps.
- O Agent Studio é onde as equipes desenham, ancoram e testam prompts e agentes.
- O AutoML treina modelos personalizados com seus dados e pouco código.
- O BigQuery ML cria e executa modelos com SQL onde os dados estão.
- Escolha a opção que combina com suas habilidades, a localização dos dados e quão única é a necessidade.
