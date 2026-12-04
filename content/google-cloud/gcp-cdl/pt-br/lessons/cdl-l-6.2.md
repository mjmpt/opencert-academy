---
id: cdl-l-6.2
exam: gcp-cdl
lang: pt-br
title: "Operações modernas: observabilidade, confiabilidade, resiliência, golden signals e SRE"
summary: "As ferramentas do Google Cloud Observability, excelência operacional, confiabilidade e alta disponibilidade, como desenhar infraestrutura e processos resilientes, os quatro golden signals e SLIs, SLOs e SLAs."
---

## Cenário

Um app de entrega de comida fica fora do ar por 40 minutos em um sábado à noite, seu horário de maior movimento. Os clientes reclamam nas redes sociais. O engenheiro de plantão gastou os primeiros 25 minutos só para descobrir qual serviço tinha falhado, porque os logs estavam em servidores separados e ninguém tinha um dashboard. Na revisão pós-incidente, o VP de engenharia escreve três ações: "Ver os problemas antes dos clientes. Combinar o quanto precisamos ser confiáveis. Desenhar para que uma falha não pare os pedidos."

## O que você precisa saber

### Google Cloud Observability

O **Google Cloud Observability** (antes chamado de operations suite) é o conjunto de ferramentas para acompanhar e entender sistemas rodando no Google Cloud e em outros lugares:

- **Cloud Monitoring**: coleta métricas, mostra dashboards e envia alertas quando uma condição é atendida, como taxa de erros acima de 2% por cinco minutos. Também oferece verificações de disponibilidade (uptime checks) e monitoramento de serviços com SLOs.
- **Cloud Logging**: coleta, armazena, pesquisa e analisa logs de serviços do Google Cloud e de aplicações em um só lugar.
- **Cloud Trace**: segue requisições entre serviços e mostra onde o tempo é gasto, para você encontrar gargalos de latência.
- **Cloud Profiler**: amostra continuamente o uso de CPU e memória de aplicações em execução, com baixa sobrecarga, mostrando qual código usa mais recursos.
- **Error Reporting**: agrupa erros e falhas de aplicações, conta-os e avisa a equipe quando surgem erros novos.

| Ferramenta | Pergunta que responde |
|---|---|
| Cloud Monitoring | O sistema está saudável agora? Alguém deve ser acionado? |
| Cloud Logging | O que exatamente aconteceu, e quando? |
| Cloud Trace | Onde a requisição está lenta? |
| Cloud Profiler | Qual código usa mais CPU ou memória? |
| Error Reporting | Quais erros são novos ou estão crescendo? |

Modernizar as operações significa sair da verificação manual de servidores individuais para uma observabilidade central e automatizada.

### Termos centrais de operações

- **Excelência operacional**: operar e melhorar sistemas com eficiência, com automação, processos claros e aprendizado com incidentes.
- **Confiabilidade**: a capacidade de um sistema executar sua função de forma consistente, como os usuários esperam.
- **Alta disponibilidade**: desenhar um sistema para continuar acessível com o mínimo de indisponibilidade, normalmente eliminando pontos únicos de falha.

### Desenhando infraestrutura e processos resilientes

- **Redundância**: duplicar componentes críticos, como rodar instâncias em várias zonas, para que uma falha seja coberta.
- **Replicação**: manter cópias dos dados em mais de um lugar, como uma réplica de banco de dados em outra zona ou região.
- **Infraestrutura escalável**: escalonamento automático e balanceamento de carga para que o sistema aguente picos em vez de cair.
- **Backups**: cópias regulares e testadas dos dados, guardadas separadamente, para recuperar de exclusões, corrupção ou ransomware. A replicação sozinha copia os erros também.

Os processos importam tanto quanto a infraestrutura: runbooks, escalas de plantão, revisões de incidentes sem culpados e prática de recuperação.

### Medindo desempenho e confiabilidade: os quatro golden signals

A prática de SRE do Google recomenda quatro sinais para qualquer serviço voltado ao usuário:

- **Latência**: quanto tempo as requisições levam. Acompanhe separadamente requisições bem-sucedidas lentas e erros lentos.
- **Tráfego**: quanta demanda o sistema recebe, como requisições por segundo.
- **Erros**: a taxa de requisições com falha.
- **Saturação**: quão cheio o sistema está, como CPU, memória ou profundidade da fila perto do limite.

Se você só puder acompanhar quatro coisas, acompanhe estas.

### DevOps e Site Reliability Engineering

**DevOps** é uma cultura e um conjunto de práticas que une desenvolvimento e operações para entregar mudanças com rapidez e confiabilidade. **Site Reliability Engineering (SRE)** é a forma do Google de operar produção: aplica engenharia de software a problemas de operações e usa metas de confiabilidade mensuráveis.

- **Indicador de nível de serviço (SLI)**: uma medida de desempenho, como a porcentagem de requisições de pedido que dão certo em menos de 500 ms.
- **Objetivo de nível de serviço (SLO)**: a meta para um SLI em um período, como 99,9% de requisições boas em 30 dias. Um SLO útil fica abaixo de 100%, porque a diferença define o **orçamento de erro (error budget)**: a quantidade de falta de confiabilidade que você aceita. Enquanto sobra orçamento, as equipes lançam recursos; quando ele acaba, focam em confiabilidade.
- **Acordo de nível de serviço (SLA)**: um contrato com os clientes que define o nível de serviço prometido e as consequências, como créditos, se não for cumprido. SLAs costumam ser mais folgados que os SLOs internos, para que a equipe seja avisada antes de quebrar uma promessa.

| Termo | O que é | Público |
|---|---|---|
| SLI | O valor medido | Engenharia |
| SLO | A meta interna | Engenharia e produto |
| SLA | A promessa contratual com consequências | Clientes e jurídico |

## Como funciona na prática

A equipe de engenharia escreve seu novo plano de confiabilidade.

```text
Service: order-api
SLI   good requests = HTTP 2xx and latency < 500 ms
SLO   99.9% good over rolling 30 days  (error budget = 0.1%, about 43 min)
SLA   99.5% monthly to restaurant partners, with service credits
Golden signal alerts (Cloud Monitoring)
  latency  p95 > 800 ms for 5 min      -> page on-call
  errors   5xx rate > 1% for 5 min      -> page on-call
  traffic  drop > 50% vs last week      -> page (possible outage upstream)
  saturation  CPU > 85% or queue depth high -> ticket, scale review
Tools
  logs from all services in Cloud Logging, saved queries per service
  Cloud Trace on checkout path; Error Reporting notifies on new errors
  Cloud Profiler on order-api to find hot code paths
Resilience
  order-api in 3 zones behind a load balancer, autoscaling on
  database with a standby in another zone; daily backups, restore tested monthly
Process
  blameless review within 48 h of any page; runbook per alert
```

### O próximo incidente

Um mês depois, a latência na etapa de pagamento sobe. Um alerta aciona o engenheiro de plantão em cinco minutos. O Cloud Trace mostra que o atraso está em uma chamada a um provedor de pagamentos externo. A equipe muda para um provedor reserva usando o runbook. Impacto total para os clientes: oito minutos, dentro do orçamento de erro.

### Usando o orçamento de erro

A indisponibilidade de 40 minutos tinha consumido a maior parte do orçamento do mês, então a equipe passou o sprint seguinte em trabalho de confiabilidade. Quando o orçamento se recupera, o trabalho em recursos volta. O SLO transforma "quão confiável é confiável o bastante?" em um número com que todos concordaram.

## Armadilhas comuns

- **Mirar em 100% de confiabilidade.** É irreal e trava as mudanças; defina um SLO abaixo de 100% com um orçamento de erro.
- **Confundir SLO com SLA.** O SLO é a meta interna; o SLA é o contrato com consequências.
- **Tratar replicação como backup.** Réplicas copiam exclusões e corrupção; mantenha backups separados.
- **Alertar sobre tudo.** Alertas demais escondem os problemas reais; alerte sobre golden signals e SLOs.
- **Logs em servidores individuais.** Centralize os logs para que possam ser pesquisados durante um incidente.
- **Pular testes de restauração.** Um backup que nunca foi restaurado pode não funcionar.

## Foco do exame

- Descrever o Google Cloud Observability: Cloud Monitoring, Cloud Logging, Cloud Trace, Cloud Profiler e Error Reporting.
- Definir excelência operacional, confiabilidade e alta disponibilidade.
- Reconhecer o desenho resiliente: redundância, replicação, infraestrutura escalável e backups.
- Citar os quatro golden signals: latência, tráfego, erros, saturação.
- Diferenciar SLI, SLO e SLA, e explicar o orçamento de erro.

## Resumo

- As ferramentas de observabilidade mostram saúde, logs, traces, perfis e erros em um só lugar.
- Confiabilidade e alta disponibilidade vêm da eliminação de pontos únicos de falha.
- A resiliência usa redundância, replicação, escalonamento automático e backups testados.
- Os golden signals são latência, tráfego, erros e saturação.
- SLIs medem, SLOs definem metas, SLAs prometem aos clientes.
- Os orçamentos de erro equilibram velocidade de recursos e confiabilidade.
