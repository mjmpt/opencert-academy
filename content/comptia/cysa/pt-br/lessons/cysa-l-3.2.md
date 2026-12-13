---
id: cysa-l-3.2
exam: cysa
lang: pt-br
title: 'Processo de resposta a incidentes: ciclo de vida, NIST SP 800-61 Rev. 3 e CSF 2.0'
summary: Etapas da resposta a incidentes, da preparação às atividades pós-incidente, como NIST SP 800-61 Rev. 3 as relaciona às funções do Cybersecurity Framework 2.0 e o que cada etapa significa para um analista do SOC.
---

## Cenário

O SOC de uma varejista online recebe um alerta em uma noite de sábado: dados de cartões podem estar vazando dos servidores de checkout. O analista de plantão é novo e pergunta ao líder da equipe: “O que faço primeiro?”. A empresa tem um plano de resposta a incidentes, mas ele foi escrito há anos, nunca foi testado e não menciona os serviços de nuvem que a varejista usa agora. Um processo claro, conhecido por todos antes de um incidente, transforma pânico em resposta controlada.

## O que você precisa saber

### Ciclo de vida clássico

A maioria das organizações descreve a resposta a incidentes em fases:

1. **Preparação:** políticas, planos, funções, contatos, ferramentas, logs, treinamento e exercícios.
2. **Detecção e análise:** identificar sinais de incidente, validá-los, determinar escopo, severidade e tipo e documentá-los.
3. **Contenção:** limitar danos com ações de curto prazo, como isolar hosts e bloquear contas, e de prazo maior, como aplicar correções temporárias enquanto prepara a erradicação.
4. **Erradicação:** remover a causa, como malware, contas de invasores, mecanismos de persistência e vulnerabilidades exploradas.
5. **Recuperação:** restaurar sistemas e serviços, monitorá-los com atenção e voltar às operações normais.
6. **Atividades pós-incidente:** lições aprendidas, causa raiz, melhorias, retenção de evidências e relatórios.

As fases formam um ciclo: aprendizados orientam a preparação, e contenção e análise podem se alternar conforme surgem novas evidências.

### NIST SP 800-61 Rev. 3

A Revisão 3 do NIST SP 800-61 (2025) enquadra a resposta como parte do **gerenciamento geral de riscos cibernéticos** e a relaciona às seis **funções do CSF 2.0**:

| Função do CSF 2.0 | Papel na resposta a incidentes |
|---|---|
| Governar | Políticas, papéis, responsabilidades e estratégia de risco |
| Identificar | Inventário de ativos, avaliação de risco e melhorias com lições aprendidas |
| Proteger | Salvaguardas que reduzem incidentes e apoiam a resposta, como controle de acesso, treinamento e backups |
| Detectar | Identificar e analisar anomalias e eventos adversos |
| Responder | Gerenciar, analisar, mitigar, relatar e comunicar incidentes |
| Recuperar | Restaurar ativos e operações e comunicar a recuperação |

A mensagem principal: resposta a incidentes não é responsabilidade exclusiva do SOC. Governança, preparação e recuperação envolvem liderança, operações de TI, jurídico, comunicação e responsáveis pelo negócio.

### Definições e severidade de incidentes

Um **evento** é qualquer ocorrência observável; um **evento adverso** causa consequências negativas; um **incidente** ameaça confidencialidade, integridade ou disponibilidade, ou viola uma política. Modelos de severidade geralmente combinam **impacto funcional** (efeito nos serviços de negócio), **impacto sobre informações** (dados afetados: privacidade, propriedade intelectual ou integridade) e **capacidade de recuperação** (tempo e recursos necessários). A severidade determina escalonamento e comunicação.

### Papéis

Uma resposta típica envolve um **comandante do incidente** (coordena), **analistas e responsáveis pela resposta** (trabalho técnico), **operações de TI** (mudanças nos sistemas), **jurídico e conformidade** (deveres de notificação e evidências), **comunicação** (mensagens internas e externas), **RH** (casos internos) e **executivos** (decisões de negócio). Partes externas podem incluir autoridades policiais, órgãos reguladores, bandeiras de cartão, seguradoras e empresas contratadas para resposta a incidentes.

### Documentação

Registre tudo com timestamps: alertas, decisões, quem as aprovou, ações realizadas e evidências coletadas. Use um sistema de chamados ou gerenciamento de casos. Uma boa documentação ajuda em questões legais, regulatórias e na revisão de lições aprendidas.

### Fontes de detecção e indicadores

Incidentes são descobertos por vários canais: alertas SIEM e EDR, IDS/IPS, relatos de usuários, chamados do suporte, notificações de inteligência de ameaças, parceiros, clientes, autoridades policiais e até notas de resgate dos invasores. Indicadores incluem **precursores** (sinais de que um incidente pode ocorrer, como anúncio de vulnerabilidade ou atividade de varredura) e **indicadores** (sinais de que está ocorrendo ou já ocorreu). Analistas precisam distinguir incidentes reais de falsos positivos rapidamente, o que depende de saber o que é normal em cada sistema. Linhas de base, contexto dos ativos (responsável, criticidade e dados armazenados) e correlação de fontes aceleram a validação. Todo incidente validado recebe imediatamente um número de caso, ao qual se vinculam evidências e decisões desde o começo.

### Escolhas de estratégia de contenção

Decisões de contenção equilibram danos, impacto no negócio e necessidades de preservação de evidências. Isolar um servidor de pagamentos interrompe as vendas; mantê-lo online pode causar mais perda de dados. Considere danos potenciais, preservação de evidências, disponibilidade do serviço, tempo e recursos necessários e eficácia da estratégia. Critérios acordados com antecedência no plano aceleram decisões sob pressão.

## Como funciona na prática

O incidente de sábado da varejista, passo a passo:

```text
Detection & analysis
  22:14 Alert: outbound connections from checkout-02 to unknown host on TCP 443
  22:20 Analyst validates: new process injected into web server; JS file on checkout page changed
  22:31 Severity: High (payment data, customer-facing); incident commander paged
Containment
  22:45 Remove checkout-02 from load balancer; block destination domain at WAF and proxy
  23:05 Take memory capture and disk snapshot of checkout-02 before changes
  23:20 Check checkout-01 and -03: same modified JS on -03 -> remove from pool too
Eradication
  Sun 02:00 Root cause: vulnerable plugin; attacker web shell found; remove, rotate secrets
Recovery
  Sun 06:00 Rebuild servers from clean images with patched plugin; file integrity monitoring on
  Sun 08:00 Return to service with enhanced monitoring for 30 days
Post-incident
  Legal: card brands and acquirer notified per contract; regulator assessment
  Lessons learned meeting within 2 weeks; plan updated with cloud runbooks
```

### Preparação para o próximo incidente

Grande parte das melhorias ocorre na preparação: mantenha contatos atualizados, defina quem pode tirar sistemas do ar, garanta que os logs cubram serviços de nuvem e sejam retidos pelo tempo necessário, aprove previamente ações de contenção para cenários comuns e realize exercícios de mesa com executivos ao menos uma vez por ano. Um contrato de atendimento com uma empresa externa acelera o suporte quando faltam competências internas.

Registre a decisão de contenção, quem a aprovou e o motivo no caso. Órgãos reguladores, seguradoras e a reunião de lições aprendidas vão perguntar por que uma opção foi escolhida. Uma justificativa breve, registrada no momento, é mais convincente que uma lembrança reconstruída semanas depois.

Mantenha esses registros com o caso pelo tempo exigido pela política de retenção e disponibilize-os para a reunião de lições aprendidas.

## Erros comuns

- **Apagar e reconstruir sistemas antes de coletar evidências**, impedindo a análise da causa raiz.
- **Não definir previamente quem tem autoridade** para tirar sistemas de negócio do ar.
- **Ignorar serviços de nuvem e SaaS nos planos.**
- **Pular lições aprendidas** porque o incidente “acabou”.
- **Registrar horários e anotações de forma inadequada**, enfraquecendo relatórios legais e regulatórios.

## Foco do exame

- Ordene as fases da resposta e saiba o que ocorre em cada uma.
- Explique como NIST SP 800-61 Rev. 3 alinha a resposta às funções do CSF 2.0.
- Determine a severidade por impacto funcional, impacto sobre informações e capacidade de recuperação.
- Identifique papéis e partes interessadas envolvidos na resposta.

## Resumo

- Preparação, detecção e análise, contenção, erradicação, recuperação e atividades pós-incidente.
- SP 800-61 Rev. 3 relaciona a resposta às funções Governar, Identificar, Proteger, Detectar, Responder e Recuperar do CSF 2.0.
- A severidade combina impacto no negócio, nos dados e na recuperação.
- Colete evidências antes de reconstruir sistemas.
- Lições aprendidas retornam à preparação.
