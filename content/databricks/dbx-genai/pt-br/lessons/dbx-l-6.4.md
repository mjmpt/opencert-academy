---
id: dbx-l-6.4
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.4
lang: pt-br
title: Usar registro de inferência para avaliar desempenho de aplicação RAG implantada
summary: O registro de inferência registra pedidos ao vivo, evidência e respostas por versão. Identificadores recuperados separam falhas de atualidade
  de falhas de geração. Pontuadores amostrados sobre registros produzem tendências comparáveis de qualidade em produção. Campos de registro ausentes
  limitam a capacidade de diagnóstico durante incidentes. O alinhamento a eventos de mudança atribui regressões a lançamentos ou atualizações.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
  title: Set up production monitoring (Databricks docs)
  checked: 2026-12-10
  expect:
  - production monitoring
- url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
  title: RAG on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - retrieval-augmented generation
  - Delta Lake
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
Um assistente RAG implantado passou na avaliação, mas usuários agora relatam respostas desatualizadas após uma atualização do corpus. A equipe tem registros de endpoint, mas sem visão clara do que foi recuperado ou respondido ao vivo. O engenheiro deve usar registro de inferência e traces de produção para avaliar desempenho implantado, separando falhas de atualidade de recuperação de falhas de geração com evidência ao vivo.
:::

## O que você precisa saber

### O registro de inferência registra o que a produção realmente fez

Registros de inferência e traces de produção capturam pedidos ao vivo, respostas, evidência recuperada, chamadas de ferramentas, latência e uso de tokens da versão implantada. Esse registro é a base de evidência para avaliação pós-lançamento, substituindo reproduções de memória. Consultá-lo por janela de tempo, segmento de usuário ou padrão de pergunta mostra se uma classe de reclamação é real, ampla ou confinada a um segmento. A atualização do corpus no cenário se torna verificável: trechos recuperados após a atualização carregavam identificadores novos, ou respostas continuaram citando fragmentos substituídos? Enunciados de exame que apontam para perguntas sobre comportamento ao vivo esperam evidência de registro e trace examinada antes de correções propostas.

### Separe atualidade da recuperação de comportamento de geração ao vivo

A avaliação ao vivo lê as mesmas etapas do diagnóstico em desenvolvimento. Se registros mostram identificadores obsoletos de fragmentos em evidência recuperada após a atualização, a falha está em sincronização ou vínculo de índice. Se registros mostram evidência nova com respostas ainda citando redação aposentada, a falha está na fundamentação da geração ou no tratamento do prompt. Se registros mostram nenhuma evidência que cubra as perguntas de reclamação, cobertura de fontes ou fragmentação regrediu durante a atualização. Cada padrão nomeia um dono e uma correção diferentes. Enunciados plantam um padrão em seus fatos. Combinar o padrão de evidência ao vivo com a etapa é o raciocínio avaliado, e ele só funciona quando o registro de inferência realmente registra identificadores de recuperação e respostas juntos.

### Pontuadores amostrados transformam registros em tendências de qualidade

O monitoramento em produção executa pontuadores sobre traces amostrados de registros de inferência, acompanhando correção, fundamentação e segurança ao longo de tempo e segmentos. Quebras de tendência alinhadas a lançamentos, atualizações de corpus ou movimentos de alias de prompt atribuem a mudança ao evento que a causou. As amostras devem incluir perguntas em formato de reclamação, e não apenas tráfego aleatório, ou classes raras de falha permanecem invisíveis. A disciplina de privacidade do domínio cinco vale para o que registros retêm e quem pode consultá-los. Opções de exame que avaliam desempenho implantado apenas por anedota de usuário, quando registros existem, perdem o caminho sistemático de evidência. Amostre, pontue, segmente e alinhe tendências a eventos de mudança.

### Completude do registro é requisito de desenho

A qualidade da avaliação é limitada pelo que o registro captura. Registros sem identificadores recuperados não podem diagnosticar recuperação. Registros sem versionamento de prompt ou modelo não podem atribuir mudança de geração. Registros sem campos de latência e tokens não podem avaliar regressões operacionais ou de custo. O desenho declara campos por pedido, retenção que respeita privacidade e acesso limitado a operadores que precisam deles. O registro de payload por tabelas de inferência, coberto nas lições de gateway, é um caminho governado de implementação para registros em nível de endpoint. Quando um enunciado pergunta por que uma falha implantada não pode ser diagnosticada, campos de registro ausentes são frequentemente a resposta. Desenhe o registro antes do incidente, e não durante ele.

## Como funciona na prática

O exemplo resume inspeção de registros ao vivo como contagens agrupadas que uma equipe calcularia sobre registros governados de inferência. Identificadores e campos mostrados são o conjunto diagnóstico mínimo para o cenário.

```sql
SELECT
  retrieved_chunk_id,
  COUNT(*) AS hits
FROM main.observability.rag_requests
WHERE request_time >= current_timestamp() - INTERVAL 1 DAY
GROUP BY retrieved_chunk_id
ORDER BY hits DESC
LIMIT 20;
```

O formato da consulta é o hábito diagnóstico: conte quais fragmentos a produção realmente recuperou após a atualização e depois compare identificadores e datas com o conjunto atual esperado. Estenda o registro com texto de resposta, versão de prompt e desfechos de pontuadores em amostras, e cada classe de reclamação se resolve em uma etapa. Identificadores obsoletos acusam sincronização ou vínculo de índice. Identificadores novos com respostas erradas acusam geração. Identificadores ausentes para perguntas de reclamação acusam cobertura ou fragmentação. Nenhuma dessas conclusões está disponível apenas pela disponibilidade do endpoint. O registro de inferência ganha seu lugar tornando o comportamento RAG implantado inspecionável por pedido, que é a promessa que este objetivo testa.

O planejamento de retenção de registros equilibra diagnosticabilidade contra privacidade e custo em uma agenda. Retenção quente para incidentes recentes, seguida de retenção agregada ou mascarada para análise de tendências, dá a operadores evidência detalhada quando nova e exposição limitada depois. O desenho declara janelas por classe de campos, em vez de um único período geral para cada payload. Revisões de acesso para leitores de registros pertencem à mesma agenda, pois o estagiário de ontem vira o leitor não autorizado de amanhã sem desativação. Enunciados de exame ocasionalmente culpam registros ausentes ou registros acumulados. A resposta equilibrada desenha níveis de retenção com donos, combinando necessidade investigativa com exposição em cada idade do registro.

### Comparação

| Padrão de evidência ao vivo | Etapa acusada | Primeira investigação |
| --- | --- | --- |
| Identificadores de fragmentos substituídos recuperados | Sincronização ou vínculo de índice | Verifique atualização e identidade do índice após mudança de corpus |
| Evidência nova, redação aposentada em respostas | Fundamentação da geração | Inspecione spans de prompt e traces amostrados |
| Sem evidência que cubra reclamações | Fontes ou fragmentação | Compare perguntas de reclamação com cobertura do corpus |
| Quebras de tendência de latência ou tokens | Camada operacional ou de custo | Alinhe quebra de tendência a eventos de lançamento |

Registros ao vivo separam falhas de recuperação, geração e operação com evidência por pedido.

Um usuário relata uma resposta desatualizada após uma atualização de política. Localize a solicitação usando o identificador e o intervalo de tempo aprovados. Verifique qual versão da aplicação a atendeu e se o registro disponível inclui o trecho recuperado. Se o registro contiver somente a pergunta e a resposta final, ele não poderá demonstrar qual documento foi selecionado. Use evidências autorizadas de rastros para distinguir recuperação desatualizada de síntese incorreta. Registre a observação ausente como requisito de registro e revise o impacto sobre a privacidade antes de coletar campos adicionais. Preserve apenas as evidências necessárias para essa decisão.

:::predict Após uma atualização do corpus, usuários relatam respostas desatualizadas. Os registros do endpoint mostram as solicitações, mas não quais trechos foram recuperados ou citados. O que o engenheiro deve inspecionar por meio do registro de inferência?
Rastreie entradas reais, identificadores e versões dos trechos recuperados, saídas e tempos pertinentes para determinar se as evidências desatualizadas vieram da admissão da fonte, da sincronização do índice, da recuperação ou da geração. Associe a constatação à alteração do corpus e acrescente o caso confirmado à avaliação.
:::

:::warning Armadilhas comuns
- Diagnosticar reclamações implantadas de memória quando registros de inferência guardam o registro.
- Registrar respostas sem identificadores recuperados, cegando o diagnóstico de recuperação.
- Fazer média da qualidade de produção entre segmentos para uma falha de atualização se esconder na média.
- Reter payloads sensíveis brutos em registros além da disciplina de privacidade e mascaramento.
- Culpar geração por evidência obsoleta que falhas de sincronização entregaram.
:::

:::exam-lens Foco do exame
- Avalie comportamento RAG implantado a partir de registros de inferência e traces de produção.
- Leia identificadores recuperados e respostas juntos para localizar a etapa com falha.
- Pontue traces ao vivo amostrados e alinhe quebras de tendência a eventos de mudança.
- Desenhe campos de registro, retenção e acesso para diagnosticabilidade com privacidade.
:::

## Resumo

- O registro de inferência registra pedidos ao vivo, evidência e respostas por versão.
- Identificadores recuperados separam falhas de atualidade de falhas de geração.
- Pontuadores amostrados sobre registros produzem tendências comparáveis de qualidade em produção.
- Campos de registro ausentes limitam a capacidade de diagnóstico durante incidentes.
- O alinhamento a eventos de mudança atribui regressões a lançamentos ou atualizações.
