---
id: cysa-l-4.2
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-4.2
lang: pt-br
title: Relatórios e comunicação em operações de segurança e resposta a incidentes
summary: 'Como comunicar durante e após incidentes: partes interessadas e escalonamento, notificações regulatórias e a clientes, relatórios de
  incidentes, análise de causa raiz, lições aprendidas e métricas SOC, como tempo médio para detectar e responder.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/root_cause_analysis
  title: Root cause analysis (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - root cause
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://csrc.nist.gov/glossary/term/key_performance_indicator
  title: Key performance indicator (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - performance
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
Uma empresa de logística conteve um ataque de ransomware que criptografou dois servidores de gerenciamento de armazém. As operações ficaram paradas por nove horas. Agora o CEO quer um relatório para o conselho, o jurídico pergunta se clientes e reguladores devem ser avisados, a seguradora solicita uma linha do tempo e o gerente do SOC quer saber por que o ataque só foi detectado depois do início da criptografia. Comunicação clara e precisa é tão importante quanto a resposta técnica.
:::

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
Relatório ao conselho (resumo)
  - O que aconteceu: ransomware criptografou 2 servidores do armazém em 03 Nov; operações pararam por 9h
  - Causa: appliance de VPN sem patch explorado 6 dias antes; invasor usou conta de administrador válida
  - Detecção: EDR alertou no início da criptografia; movimento lateral anterior não gerou alerta
  - Dados: sem evidência de exfiltração (logs de proxy e firewall revisados); jurídico: não há
    notificação de dados pessoais necessária; clientes foram informados sobre atrasos
  - Custo: receita perdida e custos de recuperação estimados; seguradora notificada dentro do prazo da apólice
  - Decisões solicitadas: orçamento para MDR 24/7; substituição da VPN; MFA em todos os lugares
Análise de causa raiz (cinco porquês)
  - Por que criptografou? O invasor tinha direitos de administrador nos servidores.
  - Por que tinha direitos de administrador? Conta administrativa comprometida sem MFA.
  - Por que foi comprometida? Credenciais coletadas após a exploração da VPN.
  - Por que a VPN podia ser explorada? O patch foi lançado 3 semanas antes e não foi aplicado.
  - Por que não foi aplicado? Não havia SLA para appliances de rede; o responsável não estava claro.
Métricas deste incidente
  - Tempo de permanência: 6 dias; MTTD (desde o primeiro movimento lateral): 5.5 dias; tempo para conter: 50 min
```

### Comunicação durante o incidente

Defina uma frequência regular de atualizações, por exemplo, a cada duas horas para executivos, mesmo quando houver poucas novidades. Mantenha uma única fonte de informação oficial, como o registro do caso, e garanta que mensagens a clientes sejam aprovadas pelo jurídico e pela comunicação. Evite jargão técnico em atualizações de negócio e nunca especule publicamente sobre perda de dados antes de confirmar os fatos.

### Comunicação interna com funcionários

Durante um incidente, funcionários precisam de instruções curtas e claras: quais sistemas evitar, como relatar atividades suspeitas, se devem esperar redefinições de senha e onde serão publicadas atualizações. Gerentes precisam de pontos de comunicação para manter respostas consistentes. Após o incidente, um resumo breve sem detalhes sensíveis explica o ocorrido e as mudanças previstas, incentivando apoio a novos controles, como MFA ou acesso remoto mais restrito.

Mantenha modelos de cada mensagem no plano de resposta a incidentes para que a equipe edite um rascunho em vez de escrevê-lo do zero sob pressão.

Revise os modelos anualmente.

### Exemplo resolvido: emitir uma atualização confiável do incidente

Às 14:00, o comandante do incidente prepara uma atualização para a diretoria, a equipe jurídica, operações e a seguradora. O registro do caso sustenta três fatos: dois servidores de depósito ficaram indisponíveis por nove horas, a equipe de resposta restaurou o serviço a partir de sistemas confiáveis e os registros de identidade mostram atividade iniciada seis dias antes do primeiro alerta. A equipe revisou logs específicos de proxy e firewall, mas ainda não resolveu uma lacuna de visibilidade de identidade. A atualização declara esses pontos e identifica as fontes de evidência e os intervalos de tempo.

A versão executiva explica o efeito nos negócios, o estado atual do serviço, as decisões solicitadas e quando chegará a próxima atualização. Não inclui logs brutos nem indicadores técnicos que não apoiem uma decisão de negócio. A equipe jurídica recebe as categorias de dados conhecidas, os sistemas afetados, as datas relevantes e as incertezas para avaliar as obrigações aplicáveis. O SOC não anuncia uma conclusão jurídica. A seguradora recebe o aviso e a linha do tempo exigidos pelo canal de contato aprovado na apólice, e uma cópia é mantida no caso.

Para os funcionários, a equipe de comunicação prepara uma instrução curta sobre quais sistemas estão disponíveis e onde relatar problemas. Jurídico e comunicação revisam o texto destinado a clientes antes da divulgação. As equipes internas usam um canal aprovado que permanece disponível caso o e-mail corporativo seja afetado. Cada mensagem contém horário e versão para que os respondentes identifiquem o que foi enviado e quando.

Após a recuperação, a equipe conduz uma análise da causa raiz sem tratar o primeiro alerta como a causa completa. Pergunta por que a atividade anterior não estava visível, se a propriedade do ativo ou da conta atrasou o escalonamento e quais controles poderiam melhorar a detecção. Cada conclusão tem suporte em evidências ou é marcada como não resolvida. As ações recebem responsáveis, prazos e um método de verificação. MTTD, tempo para conter e tempo para recuperar são relatados com as respectivas definições de início e fim para que comparações futuras continuem válidas.

:::predict O incidente de logística está contido, mas os logs de identidade mostram uma lacuna de seis dias antes da detecção, a seguradora pede uma linha do tempo hoje e a equipe jurídica ainda não decidiu se uma notificação é necessária. O que o gerente do SOC deve comunicar?
Forneça uma linha do tempo factual com horários e identifique claramente o escopo atual, o impacto confirmado, as perguntas em aberto e o horário da próxima atualização. Dê à equipe jurídica as evidências necessárias para avaliar as obrigações de notificação, sem decidir por ela. Envie à seguradora as informações exigidas pela apólice usando o canal aprovado e mantenha o resumo à diretoria focado no impacto operacional, estado da resposta e decisões solicitadas. Declare que a lacuna nos logs limita a certeza. Não transforme ausência de evidências em prova de que nenhum dado foi acessado.
:::

```oca-lab
{
  "id": "cysa-42-incident-update-branch",
  "type": "branch",
  "title": "Prepare uma atualização de incidente defensável",
  "start": "facts",
  "nodes": {
    "facts": {
      "prompt": "A seguradora solicita uma linha do tempo e os logs de identidade têm uma lacuna de visibilidade de seis dias. O que deve constar na atualização?",
      "choices": [
        {
          "label": "Declare que não houve acesso durante a lacuna porque não há registro.",
          "verdict": "avoid",
          "outcome": "A atualização faz uma afirmação sem suporte.",
          "explain": "A falta de telemetria não estabelece que a atividade não ocorreu."
        },
        {
          "label": "Liste horários confirmados, fontes de evidências e a lacuna de visibilidade como uma limitação em aberto.",
          "verdict": "best",
          "outcome": "Os leitores podem distinguir fatos conhecidos de incertezas.",
          "explain": "Uma linha do tempo factual deve descrever as evidências e seus limites.",
          "next": "audience"
        }
      ]
    },
    "audience": {
      "prompt": "A equipe jurídica ainda está avaliando as obrigações de notificação. O que o SOC deve fornecer?",
      "choices": [
        {
          "label": "Envie à equipe jurídica os dados, sistemas e datas conhecidos e as perguntas não resolvidas.",
          "verdict": "best",
          "outcome": "A equipe jurídica recebe evidências úteis para sua avaliação.",
          "explain": "O SOC fornece fatos precisos enquanto a equipe jurídica avalia a notificação."
        },
        {
          "label": "Declare que a notificação é desnecessária com base nos logs atuais.",
          "verdict": "avoid",
          "outcome": "O SOC chega a uma conclusão jurídica sem evidências completas.",
          "explain": "A equipe jurídica avalia as obrigações com base nos fatos e requisitos aplicáveis."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Comunicar-se por canais comprometidos.**
- **Especular sobre exposição de dados** antes de concluir a análise.
- **Perder prazos de notificação** por envolver o jurídico tarde.
- **Focar em culpa nas reuniões de lições aprendidas**, ocultando informações.
- **Fazer recomendações sem responsáveis ou datas.**
:::

:::exam-lens Foco do exame
- Identifique partes interessadas e caminhos de escalonamento e comunique-se adequadamente com cada grupo.
- Explique responsabilidades de notificação regulatória, contratual e a clientes.
- Descreva o conteúdo de relatórios de incidentes, análise de causa raiz e lições aprendidas.
- Use métricas do SOC, como MTTD, MTTR e dwell time.
:::

## Resumo

- Adapte a comunicação às partes interessadas e use canais fora de banda quando necessário.
- O jurídico decide sobre notificações; o SOC fornece fatos precisos rapidamente.
- Relatórios de incidentes incluem resumo, linha do tempo, escopo, causa raiz e recomendações.
- RCA procura causas subjacentes; lições aprendidas geram ações acompanhadas.
- MTTD, MTTR e dwell time mostram melhorias na detecção e resposta.
