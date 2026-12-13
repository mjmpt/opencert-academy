---
id: cysa-l-4.2
exam: cysa
lang: pt-br
title: Relatórios e comunicação em operações de segurança e resposta a incidentes
summary: 'Como comunicar durante e após incidentes: partes interessadas e escalonamento, notificações regulatórias e a clientes, relatórios de incidentes, análise de causa raiz, lições aprendidas e métricas SOC, como tempo médio para detectar e responder.'
---

## Cenário

Uma empresa de logística conteve um ataque de ransomware que criptografou dois servidores de gerenciamento de armazém. As operações ficaram paradas por nove horas. Agora o CEO quer um relatório para o conselho, o jurídico pergunta se clientes e reguladores devem ser avisados, a seguradora solicita uma linha do tempo e o gerente do SOC quer saber por que o ataque só foi detectado depois do início da criptografia. Comunicação clara e precisa é tão importante quanto a resposta técnica.

## O que você precisa saber

### Partes interessadas e escalonamento

Durante um incidente, grupos diferentes precisam de informações diferentes em momentos diferentes:

| Parte interessada | Necessidade | Canal comum |
|---|---|---|
| Equipe do incidente | Detalhes técnicos em tempo real | Chat ou ponte dedicados, fora de banda se os sistemas estiverem comprometidos |
| Executivos | Impacto no negócio, decisões e prazos | Informes breves em intervalos definidos |
| Jurídico e conformidade | Fatos sobre dados afetados e deveres de notificação | Comunicação privilegiada |
| Funcionários | O que fazer e evitar | E-mail, intranet e gerentes |
| Clientes e parceiros | Impacto e ações necessárias | Mensagens acordadas |
| Reguladores e autoridades policiais | Notificações obrigatórias e cooperação | Canais formais |
| Seguradoras | Aviso, linha do tempo e custos | Conforme as condições da apólice |

**Critérios de escalonamento** no plano definem quando envolver executivos, jurídico e partes externas, conforme severidade, tipo de dado e impacto no negócio. Use **comunicação fora de banda** quando e-mail ou chat puderem estar comprometidos.

### Notificações regulatórias e contratuais

Leis e contratos definem prazos de notificação, por exemplo, leis de proteção de dados pessoais, regras setoriais para infraestrutura crítica, regras de bandeiras de cartão para dados de pagamento e obrigações contratuais com clientes. O jurídico decide se e como notificar. O SOC fornece fatos precisos: quais dados, quantos registros, quais sistemas e qual período.

### Relatório de incidente

Um relatório final de incidente geralmente inclui:

- **Resumo executivo:** o que ocorreu, impacto, status atual e decisões principais.
- **Linha do tempo:** detecção, ações importantes, contenção, erradicação e recuperação, com horários.
- **Escopo e impacto:** sistemas, dados, usuários, processos de negócio e duração.
- **Causa raiz** e caminho de ataque, frequentemente mapeado para ATT&CK.
- **Ações executadas** e evidências coletadas.
- **Recomendações** com responsáveis e datas.
- **Indicadores de comprometimento** para compartilhamento e detecção.

Escreva com objetividade e evite especulação. Identifique claramente as premissas.

### Análise de causa raiz e lições aprendidas

**Análise de causa raiz (RCA)** vai além do gatilho imediato e procura as causas subjacentes: por que a vulnerabilidade existia, por que o ataque não foi detectado antes e por que a contenção demorou? As técnicas incluem os **cinco porquês** e diagramas de causa e efeito. A **reunião de lições aprendidas** deve ocorrer logo após o incidente, incluir todas as equipes envolvidas e priorizar melhorias, não culpas. Seus resultados são ações acompanhadas.

### Métricas do SOC

| Métrica | Significado |
|---|---|
| Tempo médio para detectar (MTTD) | Do comprometimento à detecção |
| Tempo médio de resposta (MTTR) | Da detecção à contenção |
| Tempo médio para recuperar | Da contenção às operações normais |
| Volume de alertas e taxa de falsos positivos | Carga de trabalho e qualidade dos ajustes |
| Taxa de escalonamento | Parcela dos alertas que se torna incidente |
| Dwell time | Tempo durante o qual os invasores permaneceram antes da detecção |

Métricas ajudam a mostrar melhorias e justificar recursos, mas não devem incentivar o encerramento apressado de alertas.

### Compartilhamento de inteligência após um incidente

Após um incidente, compartilhar indicadores e lições com parceiros confiáveis ajuda outras organizações a se defender. ISACs, CERTs e comunidades de fabricantes aceitam indicadores anonimizados, como domínios maliciosos, hashes e técnicas de invasores. Use regras acordadas, como Traffic Light Protocol (TLP), para indicar até onde as informações podem ser repassadas. Remova detalhes internos sensíveis antes do compartilhamento. Jurídico e comunicação devem aprovar as informações que saem da organização.

## Como funciona na prática

```text
Board report (summary)
  - What happened: ransomware encrypted 2 warehouse servers on 03 Nov; operations stopped 9h
  - Cause: unpatched VPN appliance exploited 6 days earlier; attacker used valid admin account
  - Detection: EDR alerted at encryption start; earlier lateral movement not alerted
  - Data: no evidence of exfiltration (proxy and firewall logs reviewed); legal: no
    personal data notification required; customers informed of delays
  - Cost: estimated lost revenue and recovery costs; insurer notified within policy deadline
  - Decisions requested: budget for 24/7 MDR; VPN replacement; MFA everywhere
RCA (five whys)
  - Why encrypted? Attacker had admin rights on servers.
  - Why admin rights? Compromised admin account without MFA.
  - Why compromised? Credentials harvested after VPN exploit.
  - Why VPN exploitable? Patch released 3 weeks earlier, not applied.
  - Why not applied? No SLA for network appliances; owner unclear.
Metrics for this incident
  - Dwell time: 6 days; MTTD (from first lateral movement): 5.5 days; time to contain: 50 min
```

### Comunicação durante o incidente

Defina uma frequência regular de atualizações, por exemplo, a cada duas horas para executivos, mesmo quando houver poucas novidades. Mantenha uma única fonte de informação oficial, como o registro do caso, e garanta que mensagens a clientes sejam aprovadas pelo jurídico e pela comunicação. Evite jargão técnico em atualizações de negócio e nunca especule publicamente sobre perda de dados antes de confirmar os fatos.

### Comunicação interna com funcionários

Durante um incidente, funcionários precisam de instruções curtas e claras: quais sistemas evitar, como relatar atividades suspeitas, se devem esperar redefinições de senha e onde serão publicadas atualizações. Gerentes precisam de pontos de comunicação para manter respostas consistentes. Após o incidente, um resumo breve sem detalhes sensíveis explica o ocorrido e as mudanças previstas, incentivando apoio a novos controles, como MFA ou acesso remoto mais restrito.

Mantenha modelos de cada mensagem no plano de resposta a incidentes para que a equipe edite um rascunho em vez de escrevê-lo do zero sob pressão.

Revise os modelos anualmente.

## Erros comuns

- **Comunicar-se por canais comprometidos.**
- **Especular sobre exposição de dados** antes de concluir a análise.
- **Perder prazos de notificação** por envolver o jurídico tarde.
- **Focar em culpa nas reuniões de lições aprendidas**, ocultando informações.
- **Fazer recomendações sem responsáveis ou datas.**

## Foco do exame

- Identifique partes interessadas e caminhos de escalonamento e comunique-se adequadamente com cada grupo.
- Explique responsabilidades de notificação regulatória, contratual e a clientes.
- Descreva o conteúdo de relatórios de incidentes, análise de causa raiz e lições aprendidas.
- Use métricas do SOC, como MTTD, MTTR e dwell time.

## Resumo

- Adapte a comunicação às partes interessadas e use canais fora de banda quando necessário.
- O jurídico decide sobre notificações; o SOC fornece fatos precisos rapidamente.
- Relatórios de incidentes incluem resumo, linha do tempo, escopo, causa raiz e recomendações.
- RCA procura causas subjacentes; lições aprendidas geram ações acompanhadas.
- MTTD, MTTR e dwell time mostram melhorias na detecção e resposta.
