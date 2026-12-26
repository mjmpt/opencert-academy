---
id: gail-l-3.1b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.1
lang: pt-br
title: Monitorar, avaliar e gerenciar IA generativa em produção
summary: Gerencie versões e descontinuações de modelos, avalie agentes, acompanhe a qualidade e os KPIs, audite com Cloud Observability e escale
  RAG com Feature Store.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - retirement dates
  - recommended upgrades
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/agent-evaluation
  title: Agent evaluation
  checked: 2026-12-13
  expect:
  - Environment simulation
  - Multi-turn evaluation
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/evaluate-online
  title: Continuous evaluation with online monitors
  checked: 2026-12-13
  expect:
  - quality drift
  - Online Monitors
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/observability/overview
  title: Observability overview
  checked: 2026-12-13
  expect:
  - Observability signals
  - dual-attribution logging
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/rag-engine/use-feature-store-with-rag
  title: Use Feature Store in RAG Engine
  checked: 2026-12-13
  expect:
  - FeatureOnlineStore
  - vector similarity search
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
Seis meses após lançar um agente de suporte na Gemini Enterprise Agent Platform, uma empresa de comércio eletrônico nota queda na resolução de chamados e aumento de reclamações. As regras de devolução mudaram no mês passado, o tráfego passou a incluir mais transcrições de voz móvel e a engenharia recebeu um aviso de que a versão do modelo Gemini usada chegará à data de descontinuação no próximo trimestre. A equipe precisa acompanhar indicadores-chave de desempenho (KPIs), detectar automaticamente a queda de qualidade, atualizar o modelo sem quebrar fluxos, auditar ações por segurança e manter a recuperação RAG rápida conforme o catálogo cresce.
:::

## O que você precisa saber

### Versões, prazos de descontinuação e atualizações

Modelos de IA generativa evoluem rapidamente. Equipes de produção devem gerenciar ativamente seu ciclo de vida, em vez de tratar um endpoint como permanente. Na Gemini Enterprise Agent Platform, modelos de disponibilidade geral (GA) têm dois prazos:

- **Modelos padrão de 12 meses.** Disponíveis por pelo menos 12 meses após o lançamento inicial, com datas fixas de descontinuação que não serão antecipadas em relação ao que foi publicado.
- **Modelos de disponibilidade mais curta.** Permanecem ativos até o lançamento de um modelo substituto e o anúncio de uma data de descontinuação. Após o agendamento, há pelo menos 45 dias para migração.

Para cada versão em descontinuação, o Google informa o ID do substituto recomendado. Por exemplo, `gemini-2.5-pro` foi descontinuado em 20 de outubro de 2026. O Google indicou `gemini-3.8-flash` ou `gemini-3.5-flash` para a migração. Ao migrar versões ativas, atualize as configurações para o substituto recomendado, execute testes de regressão dos prompts e recursos críticos e implante pelos pipelines habituais. Tratar migrações como operações rotineiras evita interrupções quando endpoints antigos são descontinuados.

### Avaliação estruturada antes e depois da implantação

Avalie respostas finais e chamadas intermediárias de ferramentas em conversas com várias interações. O serviço de avaliação Gen AI da Gemini Enterprise Agent Platform tem quatro fases:

1. **Design.** Defina casos de avaliação com tarefas, contexto da conversa e planos opcionais de simulação de usuários.
2. **Execution.** Execute inferências no agente para gerar rastreamentos de conversas reais ou simuladas.
3. **Scoring.** Calcule métricas com avaliadores automatizados. Métricas com referência, como Exact Match, comparam a saída com respostas conhecidas. Métricas sem referência, como Helpfulness, Task Success e Safety, avaliam rastreamentos reais ou simulados diretamente.
4. **Refinement.** Analise resultados e falhas, ajuste prompts ou ferramentas e teste novamente.

Use essa estrutura durante o desenvolvimento e para avaliar agentes implantados com rastreamentos históricos ou benchmarks sintéticos. Três recursos aumentam a cobertura sem criar testes manualmente: **scenario generation and user simulation** cria diálogos de várias interações; **environment simulation** injeta dados de ferramentas simulados, erros HTTP 503 e picos de latência; **multi-turn evaluation** usa autoraters para verificar se as instruções foram seguidas durante toda a sessão.

### Online Monitors, queda de qualidade e KPIs

Passar nos testes antes do lançamento não garante qualidade contínua. Em produção, pode ocorrer **quality drift**, uma queda observável de desempenho causada por mudanças no comportamento dos usuários, novas gírias ou fontes de dados externas atualizadas.

**Online Monitors** detectam essa queda com avaliações agendadas, em geral a cada 10 minutos:

- **Query.** Amostram rastreamentos ativos do Cloud Trace e Cloud Logging, com filtros opcionais, por exemplo, duração ou uso de tokens.
- **Evaluate.** Avaliam os rastreamentos de forma assíncrona pelo serviço de avaliação da Gemini Enterprise Agent Platform, medindo qualidade, segurança e taxa de alucinação.
- **Report.** Grava resultados no Cloud Logging e exporta pontuações numéricas para painéis do Cloud Monitoring.

Para controlar custos em aplicativos de alto volume, configure uma porcentagem de amostragem e um limite máximo por execução. Online Monitors dependem de spans e eventos OpenTelemetry (`gen_ai.agent.name`, `gen_ai.conversation.id`, `gen_ai.input.messages`, `gen_ai.output.messages`, `gen_ai.system_instructions` e `gen_ai.tool.definitions`). Como `OnlineEvaluator` usa uma conta de serviço no nível do projeto (P4SA), capaz de se conectar a agentes do projeto, restrinja a criação a administradores autorizados.

KPIs de negócio e avaliações online transformam qualidade em um painel executivo. Combine sucesso de tarefas, contenção e satisfação do cliente com métricas técnicas do Cloud Observability: sessões, interações por sessão, tokens de entrada e saída, percentis de latência (p50, p95, p99), erros e falhas de cota.

### Observabilidade completa, auditoria e Feature Store

Cloud Observability unifica métricas, rastreamentos distribuídos e registros da Agent Platform, Agent Gateway e Model Armor. Na guia Observability de um agente, veja Overview, Evaluation, Models (latência, chamadas e erros de cota por modelo), Tools (latência e chamadas por ferramenta, além da frequência sem ferramenta), Usage (CPU, memória e tokens do contêiner), Logs, Traces por etapa e mapas de dependência Topology.

| Recurso | Objetivo | Sinais ou saídas | Frequência em produção |
|---|---|---|---|
| Versões e ciclo de vida de modelos | Planejar migrações antes da descontinuação | Lançamento, descontinuação e IDs substitutos | Aviso mínimo de 45 dias para modelos de curto prazo; 12+ meses para GA |
| Agent evaluation | Testar tarefas com várias interações, ferramentas e resiliência | Rastreamentos, Exact Match, Task Success e Safety | Iteração local, pré-lançamento ou avaliação de rastreamentos |
| Online Monitors | Detectar queda de qualidade automaticamente | Séries de alucinação, segurança e qualidade de resposta | Ciclo agendado, geralmente a cada 10 minutos |
| Cloud Observability e auditoria | Acompanhar saúde, latência, custos e segurança | p50/p95/p99, tokens e registros `is_agentic=true` | Aplicação imediata pelo gateway; registros quase em tempo real |
| Feature Store | Fornecer vetores de baixa latência para RAG | Busca de similaridade em `FeatureOnlineStore` apoiado pelo BigQuery | Recuperação online em tempo real pelo RAG Engine |

Para segurança e conformidade, a Gemini Enterprise Agent Platform registra **dual-attribution logging** no Cloud Logging. Quando um agente atua em nome de alguém, registros de auditoria e execução incluem a identidade SPIFFE do agente e a identidade humana iniciadora, marcadas com `is_agentic=true`. Encaminhe os registros para buckets WORM (Write-Once-Read-Many) bloqueados e invioláveis, com retenção de 1 a 3.650 dias, ou exporte para Google SecOps, Pub/Sub ou BigQuery para análise SIEM. Agent Gateway e Model Armor interceptam violações em tempo real. **Agent Anomaly Detection** avalia telemetria de sessões de forma assíncrona e cria achados `AGENT_SESSION_ANOMALY` no Security Command Center. Em um incidente, excluir o runtime do agente ou redirecionar o tráfego da revisão interrompe o agente imediatamente. Regras de negação IAM e Unified Access Policy podem levar de 2 a 7 minutos ou mais para propagar.

O **Feature Store** é uma opção de recuperação com baixa latência. Configurado como `FeatureOnlineStore` para serviço online otimizado e conectado a uma tabela do BigQuery por `FeatureView`, ele funciona como banco vetorial gerenciado para RAG Engine. Executa busca vetorial por similaridade com baixa latência, usando vizinhos mais próximos aproximados com `DOT_PRODUCT_DISTANCE`, em grandes coleções de documentos, e aceita VPC Service Controls e CMEK.

## Como funciona na prática

A equipe de operações de comércio eletrônico cria um ciclo semanal e automatizado para evitar perdas de qualidade e preparar a atualização do modelo:

```text
1. Detecção contínua de drift (Online Monitors + Cloud Observability)
   * Online Monitor é executado a cada 10 minutos em 10% dos traces ativos (limitado por execução).
   * Acompanha KPIs de Safety, taxa de Hallucination e Task Success no Cloud Monitoring.
   * A visualização Tools sinaliza aumento na latência p95 da ferramenta de consulta de pedidos.

2. Escala da recuperação (RAG Engine + Feature Store)
   * Trechos e embeddings atualizados da política de devolução são armazenados no BigQuery.
   * FeatureOnlineStore oferece busca aproximada do vizinho mais próximo com baixa latência.

3. Atualização segura da versão do modelo (Model Lifecycle + Agent Evaluation)
   * A equipe atualiza a configuração de staging do ID de modelo que será aposentado para o substituto recomendado.
   * A avaliação do agent reproduz traces de várias interações e simula erros HTTP 503 de ferramentas.
   * Depois de passar nos limites de qualidade, segurança e latência, o tráfego muda para a nova revisão.

4. Trilha de auditoria de segurança (Cloud Logging + Security Command Center)
   * Logs com atribuição dupla (is_agentic=true) alimentam um bucket de auditoria WORM bloqueado e o SIEM.
```

Pontuação automática em produção e reprodução de rastreamentos antes da atualização ajudam a corrigir perdas de qualidade, validar substitutos e comprovar conformidade aos auditores.

:::predict A pontuação semanal de qualidade não mudou, mas as reclamações da equipe noturna dobraram. Que comparação o responsável deve solicitar?
Separe os resultados por turno e tipo de solicitação. Compare o número de reclamações com o tráfego, amostre interações malsucedidas e compare as mesmas tarefas entre turnos. Um volume noturno pequeno pode desaparecer na média semanal.
:::

:::warning Erros comuns
- **Ignorar avisos de descontinuação até os endpoints falharem.** Acompanhe IDs substitutos e teste atualizações em staging antes da data publicada.
- **Avaliar apenas respostas finais.** Uma resposta plausível pode vir após a ferramenta errada ou uma falha silenciosa. Inspecione rastreamentos de várias interações e métricas das ferramentas.
- **Ativar Online Monitors em 100% do tráfego sem limites.** Avaliação sem limites aumenta custos. Configure amostragem, filtros e máximo de amostras por execução.
- **Esquecer atributos OpenTelemetry.** Monitores e painéis ficam vazios se os agentes não exportarem spans `gen_ai.*` e detalhes de eventos de inferência necessários.
- **Depender apenas da propagação de bloqueios IAM durante um incidente.** A propagação leva minutos e não encerra fluxos ativos. Exclua o runtime ou redirecione o tráfego para interromper a execução.
:::

:::exam-lens Foco no exame
- Saiba que a Gemini Enterprise Agent Platform publica prazos de ciclo de vida e IDs substitutos para modelos GA. Teste e migre antes da descontinuação.
- Entenda as quatro fases da avaliação de agentes (Design, Execution, Scoring, Refinement), simulação de usuários e ambiente e avaliação de várias interações.
- Reconheça Online Monitors como mecanismo agendado de detecção de desvios por rastreamentos amostrados e métricas no Cloud Monitoring.
- Relacione Cloud Observability a KPIs técnicos e registros de auditoria com dupla atribuição (`is_agentic=true`).
- Identifique Feature Store como armazenamento online gerenciado e apoiado pelo BigQuery para busca vetorial RAG de baixa latência.
:::

## Resumo

- Gerencie versões e descontinuações, valide substitutos com testes essenciais e migre antes da data limite.
- Agent evaluation pontua rastreamentos multi-turn com métricas referenciadas e sem referência, simulação de usuários e falhas injetadas.
- Os Online Monitors coletam amostras de rastreamentos OpenTelemetry para detectar desvios e enviar KPIs ao Cloud Logging e Cloud Monitoring.
- Cloud Observability, registros de dupla atribuição, buckets de auditoria bloqueados e detecção de anomalias oferecem visibilidade operacional e de segurança.
- Feature Store oferece recuperação vetorial online de baixa latência para RAG Engine usando embeddings gerenciados no BigQuery.
