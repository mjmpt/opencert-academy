---
id: cysa-l-3.2b
exam: cysa
lang: pt-br
title: Planos e playbooks de resposta a incidentes, exercícios e serviços CSIRT
summary: Como elaborar e manter um plano e playbooks de resposta a incidentes, realizar exercícios de mesa e funcionais, definir serviços CSIRT e relacionar resposta a incidentes à continuidade de negócios e à recuperação de desastres.
---

## Cenário

Após o incidente no checkout, o conselho da varejista aprova um projeto para reconstruir a prontidão da resposta a incidentes. O gerente de segurança deve entregar um plano atualizado, playbooks para os cinco tipos de incidente mais prováveis, um primeiro exercício de mesa com executivos e uma descrição clara do que o CSIRT interno faz e do que é terceirizado. Tudo precisa estar pronto antes da temporada de compras de fim de ano.

## O que você precisa saber

### Plano de resposta a incidentes

Um **plano de resposta a incidentes (IRP)** é o documento de alto nível aprovado pela liderança. Geralmente inclui:

- Objetivo, escopo (sistemas, locais, nuvem e SaaS) e definições.
- **Papéis e responsabilidades**, incluindo o comandante do incidente e seus direitos de decisão, como quem pode interromper serviços.
- **Níveis de severidade** e caminhos de **escalonamento**, com metas de tempo de resposta.
- Regras de **comunicação**: atualizações internas, informes executivos, análise jurídica, mensagens a clientes e à imprensa.
- **Contatos externos**: autoridades policiais, órgãos reguladores, seguradora cibernética, contrato de resposta a incidentes e fabricantes importantes.
- Regras de **tratamento de evidências** e retenção.
- Links para **playbooks**, planos de **continuidade de negócios (BC)** e de **recuperação de desastres (DR)**.
- Cronograma de revisão e responsável.

### Playbooks e runbooks

**Playbooks** descrevem a resposta a tipos específicos de incidente, etapa por etapa, com pontos de decisão. **Runbooks** fornecem procedimentos técnicos detalhados, muitas vezes automatizados em uma plataforma SOAR. Playbooks comuns:

| Playbook | Etapas principais |
|---|---|
| Phishing | Analisar a mensagem, pesquisar e remover cópias das caixas de correio, bloquear indicadores e redefinir credenciais de quem clicou |
| Ransomware | Isolar, preservar evidências, identificar variante e escopo, proteger backups, restaurar e notificar |
| Conta comprometida | Desativar ou redefinir, revogar sessões e tokens, revisar atividade e regras de caixa de correio |
| Aplicação web comprometida | Remover do serviço, capturar evidências, aplicar patch, reconstruir e verificar exposição de dados |
| Perda ou exfiltração de dados | Definir o escopo dos dados, avaliar obrigações legais de notificação e bloquear o canal |

Playbooks eficazes definem **quem** executa cada etapa, **quais ferramentas** são usadas, **pontos de aprovação** e **evidências** a coletar.

### Exercícios

| Tipo | Atividade | Impacto nos sistemas |
|---|---|---|
| Exercício de mesa | Discussão guiada de um cenário | Nenhum |
| Walkthrough ou checklist | Revisão das etapas do plano com cada equipe | Nenhum |
| Funcional ou simulação | Equipes executam etapas específicas, como restaurar um servidor ou ativar listas de chamada | Limitado |
| Escala completa ou ao vivo | Simulação realista entre equipes, às vezes com equipe red | Maior |

Exercícios revelam lacunas em listas de contato, autoridade para decidir, ferramentas e comunicação. Exercícios de mesa com executivos são especialmente úteis: testam decisões sobre pagamento de resgate, retirada de serviços do ar e declarações públicas.

### Serviços CSIRT

O **CSIRT Services Framework** da FIRST agrupa serviços em áreas como **gerenciamento de eventos de segurança da informação**, **gerenciamento de incidentes de segurança da informação**, **gerenciamento de vulnerabilidades**, **consciência situacional** e **transferência de conhecimento**. Definir quais serviços a equipe oferece, para quem e em que horário estabelece expectativas claras. Muitas organizações combinam uma equipe interna com serviços terceirizados, como provedor de managed detection and response (MDR) ou contrato de resposta a incidentes.

### Relações com BC e DR

Incidentes podem exigir **continuidade de negócios** (manter processos críticos em operação, talvez manualmente) e **recuperação de desastres** (restaurar sistemas de TI). O IRP deve indicar quando o comandante aciona BC/DR. Prioridades de recuperação devem corresponder à análise de impacto no negócio (BIA) e às metas RTO/RPO.

### Relatórios pós-ação

Todo exercício e incidente real deve terminar com um relatório pós-ação: o que aconteceu, o que funcionou, o que não funcionou e uma lista de melhorias com responsáveis e datas. Acompanhe essas melhorias até a conclusão como qualquer outro projeto. Sem essa etapa, as mesmas fraquezas aparecem no próximo exercício e o programa perde credibilidade com a liderança.

### Coordenação com terceiros

Incidentes modernos costumam envolver provedores de nuvem, fabricantes SaaS, provedores de serviços gerenciados e processadores de pagamentos. O plano deve listar contatos para incidentes, prazos contratuais de notificação e evidências que podem fornecer, como logs de auditoria. Teste os contatos durante exercícios: um telefone do fabricante que cai na linha geral de vendas desperdiça horas durante um incidente real.

## Como funciona na prática

Plano de prontidão da varejista:

```text
Month 1
  - Rewrite IRP: add cloud and SaaS scope, decision rights (CIO can take checkout offline),
    severity matrix, 24/7 on-call rota, external contacts
  - Sign IR retainer; confirm insurer's notification requirements
Month 2
  - Playbooks: phishing, ransomware, compromised account, web compromise, data exfiltration
  - Automate phishing triage in SOAR (header analysis, URL detonation, mailbox purge)
Month 3
  - Tabletop with CEO, CFO, CIO, legal, comms: ransomware on Black Friday morning
    Findings: no pre-approved holding statement; backup restore time unknown; insurer
    hotline not in contact list
  - Functional exercise: restore the order database from backup -> 9 hours (target 4)
Actions
  - Prepare statements; test restores quarterly; update contact list; improve backup design
```

### Mantenha os planos atualizados

Planos ficam desatualizados rapidamente. Revise o IRP após cada incidente importante e pelo menos anualmente, atualize listas de contato trimestralmente e retire playbooks que já não correspondam ao ambiente. Armazene o plano em um local acessível durante uma interrupção, inclusive em cópias impressas ou offline, pois um incidente pode derrubar os sistemas que o guardam.

### Meça a prontidão

Acompanhe indicadores simples: data do último exercício por playbook, percentual da equipe de plantão treinada, tempo para reunir a equipe de resposta durante exercícios e tempo de restauração de sistemas críticos em testes. Essas medidas mostram à liderança se a prontidão está melhorando.

### Checklist de prontidão

Antes de períodos de pico, faça uma verificação breve: escala de plantão confirmada, contatos testados, linhas de emergência da seguradora e do contrato verificadas, backups restaurados recentemente, playbooks revisados nos últimos seis meses e cópias offline do plano disponíveis. Uma lista de dez itens revisada pelo comandante do incidente leva uma hora e evita muitas surpresas durante um evento real.

Registre o resultado de cada verificação com data e nome de quem a executou, corrija falhas antes do período de pico e mantenha o checklist junto ao plano para facilitar a repetição no ano seguinte.

## Erros comuns

- **Planos guardados na prateleira** sem serem testados.
- **Playbooks sem responsáveis ou pontos de decisão.**
- **Falta de participação executiva** até ocorrer um incidente real.
- **Desconhecer o tempo de restauração de backups** até precisar deles.
- **Supor que o provedor MDR cuida de tudo**; responsabilidades devem estar claras.

## Foco do exame

- Descreva o conteúdo de um plano de resposta a incidentes.
- Explique playbooks e runbooks e dê exemplos.
- Compare exercícios de mesa, walkthrough, funcionais e de escala completa.
- Explique serviços CSIRT e a relação com planos BC/DR.

## Resumo

- O IRP define funções, severidade, escalonamento, comunicação e contatos.
- Playbooks orientam respostas a tipos específicos de incidente; runbooks fornecem etapas técnicas.
- Exercícios encontram lacunas antes de incidentes reais.
- Defina claramente serviços CSIRT e responsabilidades terceirizadas.
- Relacione resposta a incidentes à continuidade de negócios e à recuperação de desastres.
