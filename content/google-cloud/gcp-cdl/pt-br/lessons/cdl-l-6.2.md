---
id: cdl-l-6.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.2]
lang: pt-br
title: "Operações modernas: observabilidade, confiabilidade, resiliência, golden signals e SRE"
summary: "As ferramentas do Google Cloud Observability, excelencia operacional, confiabilidade e alta disponibilidade, como desenhar infraestrutura e processos resilientes, os quatro golden signals e SLIs, SLOs e SLAs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/stackdriver/docs
    title: "Google Cloud Observability documentation"
    checked: 2026-11-24
    expect: ["Observability"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Logging"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://cloud.google.com/profiler/docs/about-profiler
    title: "About Cloud Profiler (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Profiler"]
  - url: https://cloud.google.com/stackdriver/docs/solutions/slo-monitoring
    title: "Concepts in service monitoring (Google Cloud Observability documentation)"
    checked: 2026-12-23
    expect: ["slo", "error budget"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: Reliability pillar (Google Cloud)"
    checked: 2026-11-24
    expect: ["reliability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Queda de quarenta minutos no sábado à noite
Um app de delivery ficou 40 minutos fora do ar no pico de sábado porque logs estavam espalhados em VMs sem dashboard central. A diretoria exige ver falhas antes dos clientes, acordar metas de confiabilidade e eliminar pontos únicos de falha.
:::


Ferramentas do **Google Cloud Observability**: **Cloud Monitoring** (métricas e alertas SLO), **Cloud Logging** (logs centralizados), **Cloud Trace** (latência distribuída), **Cloud Profiler** (CPU/memória) e **Error Reporting** (agrupamento de erros).

Os quatro **golden signals** são: **latência**, **tráfico**, **erro** e **saturação**. Em **SRE**: **SLI** mede o desempenho, **SLO** define a meta interna (gerando o **error budget**) e **SLA** é o contrato externo com consequências financeiras.

```text
Serviço: order-api
  SLI:  Solicitações elegíveis de pedidos com resposta HTTP 2xx em < 500 ms / todas as solicitações elegíveis de pedidos
  SLO:  Pelo menos 99.9% atendem a esse indicador nos últimos 30 dias
  SLA:  Pelo menos 99.5% atendem ao mesmo indicador em 30 dias

Alertas dos golden signals (Cloud Monitoring):
  Latência   p95 > 800 ms por 5 min      -> acionar plantonista
  Erros      5xx > 1% por 5 min          -> acionar plantonista
  Tráfego    queda > 50% vs. semana passada -> acionar plantonista (possível falha upstream)
  Saturação  CPU > 85% ou fila profunda  -> abrir chamado para revisar o escalonamento

Resiliência:
  Implantação balanceada em 3 zonas com escalonamento automático; banco em espera + backups diários testados
  Revisão sem culpa após o incidente em até 48 horas de cada acionamento
```


## Google Cloud Observability: cinco ferramentas complementares

Observabilidade reúne sinais que ajudam a entender o comportamento de um sistema. As ferramentas do Google Cloud respondem a perguntas diferentes. **Cloud Monitoring** acompanha métricas, dashboards, verificações de disponibilidade e alertas. A equipe pode receber um alerta quando uma meta de serviço se aproxima de ser violada. **Cloud Logging** centraliza registros de eventos e permite pesquisar por serviço, horário, severidade e campos estruturados.

**Cloud Trace** mostra a duração das etapas de uma solicitação distribuída. Se uma chamada passa por um serviço de pedidos, um banco e um gateway de pagamento, o trace ajuda a localizar o trecho que introduziu latência. **Cloud Profiler** ajuda a investigar consumo de CPU ou memória dentro do código. **Error Reporting** agrupa erros semelhantes para que uma equipe perceba uma nova exceção sem contar manualmente linhas repetidas de log.

| Ferramenta | Pergunta de diagnóstico | Uso durante incidente |
|---|---|---|
| **Cloud Monitoring** | O serviço está saudável agora? É hora de paginar alguém? | Dashboard, uptime check e alerta de SLO |
| **Cloud Logging** | Qual evento ocorreu e quando? | Pesquisa centralizada em logs de vários serviços |
| **Cloud Trace** | Em qual etapa da chamada está a latência? | Localizar um salto lento até um serviço externo |
| **Cloud Profiler** | Qual função consome CPU ou memória? | Investigar hotspots no código |
| **Error Reporting** | Quais falhas novas estão se repetindo? | Agrupar traces de stack e identificar regressões |

Nenhuma dessas ferramentas, sozinha, explica todo incidente. Um alerta em Monitoring pode indicar impacto, Logging oferece os eventos, Trace revela a sequência de chamadas e Profiler ajuda a encontrar trabalho excessivo no processo. A combinação reduz a necessidade de entrar por SSH em cada VM e procurar arquivos isolados.

## Confiabilidade, resiliência e quatro golden signals

Confiabilidade é a capacidade de entregar a função esperada de forma consistente. Alta disponibilidade busca reduzir o tempo em que o serviço fica inacessível. Resiliência descreve como o sistema continua ou se recupera diante de falhas. Uma aplicação pode ter disponibilidade razoável e ainda ser frágil se uma única falha causar perda de dados ou exigir recuperação manual longa.

Quatro padrões ajudam a limitar impacto. **Redundância** distribui componentes por mais de uma zona, removendo um ponto único de falha. **Replicação** mantém cópias de dados ou serviços, em zonas ou regiões conforme a arquitetura. **Escalabilidade** combina balanceamento de carga e capacidade ajustável para absorver crescimento de demanda. **Backups separados e testados** permitem recuperar dados apagados ou corrompidos. Réplicas podem copiar uma exclusão acidental ou corrupção, portanto não substituem backups.

A prática de Site Reliability Engineering usa quatro **golden signals** para acompanhar a experiência do usuário:

- **Latência** mede quanto tempo uma solicitação leva. Compare respostas bem-sucedidas e falhas, pois uma falha rápida pode esconder lentidão nas chamadas que funcionam.
- **Tráfego** representa a demanda, como solicitações por segundo ou checkouts simultâneos.
- **Erros** mostram a proporção de solicitações que falham, incluindo respostas HTTP 5xx, timeouts e resultados incorretos.
- **Saturação** indica quão perto um recurso está do limite, como CPU, memória, I/O de disco ou profundidade de fila.

Uma métrica isolada pode induzir a uma resposta ruim. CPU elevada em um processo sem impacto ao cliente pode virar um alerta informativo, enquanto aumento de latência e erros deve levar a uma investigação imediata. Defina limites com base no efeito percebido pelos usuários e na capacidade real dos componentes.

## DevOps, SRE, SLI, SLO, SLA e error budget

DevOps aproxima desenvolvimento e operações para entregar mudanças com segurança e frequência. SRE aplica engenharia de software aos problemas de operação e explicita acordos quantitativos de confiabilidade. Os termos SLI, SLO e SLA ajudam produto, engenharia e clientes a conversar sobre o mesmo serviço.

| Termo | Significado simples | Público principal | Exemplo de delivery |
|---|---|---|---|
| **SLI** (indicador) | Medida quantitativa da saúde do serviço | Engenharia | Percentual de chamadas de pedido HTTP 2xx concluídas em menos de 500 ms |
| **SLO** (objetivo) | Meta interna em uma janela móvel | Engenharia e produto | 99,9% das solicitações válidas atendem ao indicador nos últimos 30 dias |
| **SLA** (acordo) | Compromisso contratual externo com possíveis créditos | Clientes e jurídico | 99,5% das solicitações válidas atendem ao mesmo indicador em 30 dias |

Use a mesma unidade para o indicador e para o orçamento. Uma meta de 99,9% medida pelo tempo de disponibilidade admite cerca de 43 minutos de indisponibilidade em 30 dias. Uma meta de 99,9% por solicitação admite que 0,1% das solicitações válidas não atendam ao indicador. Oito minutos durante o pico podem consumir mais desse orçamento que uma falha mais longa de madrugada.

Enquanto o orçamento de erro está saudável, a equipe pode continuar entregando recursos dentro do risco acordado. Se incidentes consumirem o orçamento, produto e engenharia podem priorizar confiabilidade, testes e correções antes de aprovar lançamentos arriscados. O SLA não precisa ser igual ao SLO. Uma meta interna mais rigorosa dá à equipe espaço para detectar e corrigir problemas antes de alcançar o compromisso contratual.

## Usando sinais juntos durante um incidente

Em uma falha real, a pessoa de plantão segue as evidências em sequência. Primeiro, **Cloud Monitoring** identifica mudança em um golden signal ou no burn rate do SLO e sinaliza possível impacto. **Error Reporting** agrupa exceções repetidas e ajuda a verificar se uma implantação recente introduziu um erro. **Cloud Trace** mostra qual chamada distribuída acrescentou segundos à resposta. **Cloud Logging** fornece payloads estruturados, IDs de requisição e contexto de auditoria. **Cloud Profiler** pode revelar um loop de CPU ou uso crescente de memória.

A ordem não é uma receita rígida. Se os logs indicarem uma negação de permissão, a equipe pode começar por Logging e IAM. Se o sistema estiver lento, Trace pode mostrar que o gateway de pagamento é o salto mais demorado. O objetivo é seguir uma hipótese testável e relacionar cada sinal com o impacto observado, sem trocar configurações às cegas.

## Projetando resiliência na arquitetura e no trabalho da equipe

Distribua computação sem estado por várias zonas para continuar atendendo durante uma falha zonal. Use replicação de banco quando os requisitos de disponibilidade justificarem a complexidade e o custo. Combine Cloud Load Balancing com escalabilidade para lidar com picos. Mantenha backups automáticos separados e faça restaurações de teste em intervalos definidos. Um backup que nunca foi restaurado ainda não provou que atende ao plano de recuperação.

Processos de operação também importam. Um runbook curto ligado ao alerta pode indicar a mitigação segura para quem está de plantão às três da manhã. Uma rotação sustentável reduz fadiga. Lançamentos graduais, como canary ou blue-green, limitam o impacto de uma versão defeituosa. Depois do incidente, uma revisão sem culpa procura causas sistêmicas: alerta que faltou, padrão de retry perigoso ou configuração insegura. O objetivo é evitar repetição, não apontar uma pessoa.

## Como error budgets alinham produto e engenharia

Sem SLOs compartilhados, produto pode pedir recursos continuamente enquanto operações solicita congelamentos sem prazo. Um error budget transforma o debate em uma decisão observável. As equipes podem combinar uma meta, a janela de medição e a resposta quando o orçamento se esgota. Se a disponibilidade está dentro do objetivo, a equipe pode liberar mudanças com controles adequados. Se um incidente consumir a margem, a prioridade passa a ser estabilizar o serviço, automatizar testes e corrigir falhas recorrentes.

Um dashboard acessível a engenharia, produto e liderança mostra tendências de SLI, orçamento restante, alertas dos golden signals e ações de revisões anteriores. Revisões periódicas de runbooks e exercícios de failover tornam o plano operacional mais confiável. A métrica só é útil quando leva a uma decisão combinada, não quando vira um número sem responsável.

## Plano de observabilidade para o order-api

O exemplo abaixo usa metas ilustrativas. Cada serviço deve escolher indicadores e limites coerentes com sua função e com o compromisso feito ao cliente.



Um mês depois, **Cloud Trace** indica demora no provedor de pagamentos. A pessoa de plantão segue o runbook e muda para o provedor alternativo. O incidente dura oito minutos e acrescenta 800 pedidos lentos ou com erro. A janela tem dois milhões de solicitações válidas. A meta de 99,9% admite 2.000 solicitações fora do indicador. Como 1.000 já haviam sido registradas, restam 200. Registre o tempo do incidente e o número de pedidos afetados. O cálculo deste orçamento usa a quantidade de solicitações.

:::predict Por que evitar SLO de 100% e manter SLA mais folgado que o SLO?
**100% paralisa entregas.** O **SLA mais folgado** dá aviso antecipado para agir antes de pagar multas contratuais.
:::

:::warning Alertas ruidosos escondem falhas reais
Alerte sobre **golden signals e SLOs**, e faça testes mensais de restauração de backups.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-6.2
Diferencie **Monitoring, Logging, Trace, Profiler e Error Reporting**, os **golden signals** e **SLI, SLO, SLA e error budget**.
:::
