---
id: cdl-l-3.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: pt-br
title: "Construindo com seus próprios dados: Gemini Enterprise Agent Platform, Agent Studio, AutoML e BigQuery ML"
summary: "O que a Gemini Enterprise Agent Platform faz, como o Agent Studio e o AutoML permitem que equipes construam modelos e agentes com seus próprios dados e como o BigQuery ML executa machine learning com SQL."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Gemini Enterprise Agent Platform", "AutoML"]
  - url: https://cloud.google.com/vertex-ai/docs/beginner/beginners-guide
    title: "Beginner's guide to AutoML (Gemini Enterprise Agent Platform documentation)"
    checked: 2026-11-24
    expect: ["AutoML"]
  - url: https://cloud.google.com/bigquery/docs/bqml-introduction
    title: "Introduction to AI and ML in BigQuery (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["SQL", "BigQuery ML"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retendo alunos da academia usando apenas SQL
Uma rede de academias perde alunos todo janeiro. Os dados já estão no **BigQuery** com analistas fluentes em SQL, enquanto marketing precisa de um assistente baseado nos regulamentos internos. A meta é entregar ambos sem contratar um novo time de ciência de dados.
:::

## Gemini Enterprise Agent Platform, Agent Studio, AutoML e BigQuery ML

A **Gemini Enterprise Agent Platform** reúne todo o ciclo de vida de IA e ML em um ambiente único e governado: **Model Garden** (acesso a Gemini, modelos parceiros e open-weight), **construção de agentes e apps generativos** com grounding, **treino customizado** (**AutoML** ou código próprio em PyTorch/TensorFlow), **endpoints gerenciados escaláveis** atrás de IAM e VPC, e **MLOps** (pipelines, registro, monitoramento de deriva e governança).

Dentro dela, o **Agent Studio** oferece um workspace visual onde desenvolvedores, analistas e times de produto testam prompts, comparam modelos lado a lado, conectam documentos internos para **grounding** e avaliam qualidade antes de publicar.

| Capacidade | **Agent Studio (Gemini)** | **AutoML** | **BigQuery ML** | **Treino customizado** |
|---|---|---|---|---|
| Construtor | Desenvolvedores, produto | Analistas, devs | **Analistas SQL** | Engenheiros ML |
| Onde os dados ficam | Docs e bancos conectados | Datasets Agent Platform | Direto no **BigQuery** | Qualquer origem |
| Melhor uso | Assistentes de conhecimento | ML tabular/imagem baixo código | Churn e previsão via SQL | Arquiteturas inéditas |
| Código | Baixo (visual + prompts) | Muito baixo | Apenas SQL padrão | Python / frameworks |

O **AutoML** automatiza engenharia de atributos, seleção de algoritmo e ajuste para **classificação**, **regressão** e **previsão de séries temporais**. O **BigQuery ML** evita exportar dados sensíveis treinando, avaliando e prevendo direto no warehouse com **SQL** (`CREATE MODEL`, `ML.PREDICT`), reduzindo experimentos de semanas para horas e mantendo governança intacta.

## Um fluxo unificado na Gemini Enterprise Agent Platform

Em organizações que espalham experimentos de IA em laptops individuais e contas isoladas, levar um protótipo para produção se torna lento e arriscado. A **Gemini Enterprise Agent Platform** resolve essa fragmentação unindo descoberta de modelos, prototipagem visual, treinamento, implantação escalável e governança no mesmo ambiente:

- **Model Garden**: catálogo central onde equipes descobrem, comparam e habilitam modelos **Gemini**, opções de parceiros e modelos open-weight sob as mesmas políticas de segurança e IAM corporativas.
- **Agent Studio**: ambiente visual voltado para desenvolvedores, gerentes de produto e analistas testarem prompts, avaliarem respostas lado a lado, conectarem fontes internas de **grounding** e criarem agentes corporativos sem montar infraestrutura do zero.
- **Endpoints gerenciados**: publicam modelos e agentes atrás de controle de acesso granular, VPC privada e escalonamento automático conforme a demanda de usuários oscila.

## Quando escolher BigQuery ML versus AutoML

Na rede de academias, os dados de frequência, aulas reservadas, reclamações e falhas de pagamento já residem no **BigQuery**. Retirar milhares ou milhões de registros sensíveis para um ambiente separado apenas para testar uma regressão logística cria risco de vazamento e atrasa entregas.

- **BigQuery ML** permite que analistas que já dominam **SQL** criem modelos de classificação (risco de cancelamento), regressão (receita esperada) ou previsão de séries temporais (ocupação de unidades) em poucas linhas de consulta. As permissões, auditoria e criptografia do warehouse permanecem aplicadas durante todo o processo.
- **AutoML** é ideal quando o problema envolve dados tabulares complexos, imagens ou texto e você deseja automação completa de seleção de algoritmos, ajuste de hiperparâmetros e engenharia de atributos sem escrever código profundo em Python.
- **Treino customizado** continua reservado para situações em que cientistas de dados precisam de arquiteturas inéditas, funções de perda específicas ou controle total sobre o loop de treinamento em PyTorch ou TensorFlow.

## Da prova de conceito ao MLOps confiável

Um modelo que funciona bem na semana de lançamento perde qualidade com o tempo à medida que o comportamento dos alunos, a concorrência e a sazonalidade mudam. Esse fenômeno é chamado de **deriva de modelo (drift)**. Práticas sólidas de **MLOps** mantêm o sistema confiável:

1. **Versionamento completo**: armazene código SQL, prompts do Agent Studio, conjuntos de avaliação e versões de modelo em controle de versão (Git) para garantir rastreabilidade.
2. **Avaliação contínua de segurança e precisão**: antes de expor qualquer agente aos alunos ou à equipe de atendimento, verifique se ele cita documentos aprovados (**grounding factual**), resiste a tentativas de manipulação (**jailbreaks**), evita expor dados pessoais (**PII**) e respeita metas de latência e custo por conversa.
3. **Retreino e escalonamento humano**: agende revisões periódicas de desempenho no **Looker** e configure regras claras para transferir casos sensíveis (como disputas de cobrança ou cancelamentos contratuais) para um atendente humano.

Combinando **BigQuery ML** para previsões rápidas em SQL e **Agent Studio** para assistentes fundamentados em políticas internas, a rede de academias entrega resultados reais logo no primeiro trimestre sem precisar montar um grande departamento de ciência de dados antes da hora.

No fechamento de cada trimestre, compare a taxa real de retenção de alunos e o tempo economizado pela equipe de suporte contra o custo total da plataforma. Medir o impacto financeiro concreto garante apoio contínuo da liderança para evoluir os modelos mais valiosos ao longo do ano.

## MLOps, avaliação prévia e governança de negócio

Todo modelo sofre **deriva** com mudanças sazonais e de mercado. O **MLOps** versiona dados e artefatos, agenda retreinos e monitora qualidade contínua. Antes de publicar assistentes criados no **Agent Studio**, valide quatro pontos: **grounding factual**, **segurança contra jailbreaks e vazamento de PII**, **latência e custo por conversa** e **escalonamento claro para humanos** em disputas financeiras. Versione prompts e SQL em Git e meça impacto real de negócio mensalmente no **Looker**.

```sql
-- Train churn classifier directly inside BigQuery
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current active members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

Antes de publicar agentes, avalie **grounding factual**, **segurança contra jailbreaks/PII**, **latência/custo** e **transferência humana**, mantendo prompts e SQL versionados em Git com métricas de negócio acompanhadas no Looker.

:::predict Um analista quer prever receita no BigQuery sem aprender Python nem exportar dados. Qual ferramenta usar?
**BigQuery ML**, pois executa treino e predição com **SQL** onde os dados já vivem.
:::

:::warning Baixo código não dispensa dados limpos nem avaliação
Teste sempre casos de borda, segurança e regras de escalonamento humano antes do lançamento.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-3.2b
Compare **Gemini Enterprise Agent Platform**, **Agent Studio**, **AutoML**, **BigQuery ML** e **MLOps**.
:::
