---
id: cysa-l-3.2b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.2
lang: pt-br
title: Planos e playbooks de resposta a incidentes, exercícios e serviços CSIRT
summary: Como elaborar e manter um plano e playbooks de resposta a incidentes, realizar exercícios de mesa e funcionais, definir serviços CSIRT
  e relacionar resposta a incidentes à continuidade de negócios e à recuperação de desastres.
origin: ai-draft
sources:
- url: https://www.first.org/standards/frameworks/csirts/csirt_services_framework_v2.1
  title: CSIRT Services Framework version 2.1 (FIRST)
  checked: 2026-11-24
  expect:
  - csirt
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-24
  expect:
  - cybersecurity framework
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
Após o incidente no checkout, o conselho da varejista aprova um projeto para reconstruir a prontidão da resposta a incidentes. O gerente de segurança deve entregar um plano atualizado, playbooks para os cinco tipos de incidente mais prováveis, um primeiro exercício de mesa com executivos e uma descrição clara do que o CSIRT interno faz e do que é terceirizado. Tudo precisa estar pronto antes da temporada de compras de fim de ano.
:::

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
Mês 1
  - Reescrever IRP: incluir escopo de nuvem e SaaS, direitos de decisão (CIO pode tirar o checkout do ar),
    matriz de gravidade, escala de plantão 24/7, contatos externos
  - Assinar contrato de resposta a incidentes; confirmar requisitos de notificação da seguradora
Mês 2
  - Playbooks: phishing, ransomware, conta comprometida, comprometimento da Web, exfiltração de dados
  - Automatizar triagem de phishing no SOAR (análise de cabeçalhos, execução de URL em sandbox, remoção da caixa de correio)
Mês 3
  - Simulação de mesa com CEO, CFO, CIO, jurídico e comunicação: ransomware na manhã da Black Friday
    Constatações: não havia comunicado inicial pré-aprovado; tempo de restauração do backup desconhecido; linha direta da seguradora
    não estava na lista de contatos
  - Exercício funcional: restaurar banco de dados de pedidos do backup -> 9 horas (meta 4)
Ações
  - Preparar comunicados; testar restaurações trimestralmente; atualizar lista de contatos; melhorar o projeto de backup
```

### Mantenha os planos atualizados

Planos ficam desatualizados rapidamente. Revise o IRP após cada incidente importante e pelo menos anualmente, atualize listas de contato trimestralmente e retire playbooks que já não correspondam ao ambiente. Armazene o plano em um local acessível durante uma interrupção, inclusive em cópias impressas ou offline, pois um incidente pode derrubar os sistemas que o guardam.

### Meça a prontidão

Acompanhe indicadores simples: data do último exercício por playbook, percentual da equipe de plantão treinada, tempo para reunir a equipe de resposta durante exercícios e tempo de restauração de sistemas críticos em testes. Essas medidas mostram à liderança se a prontidão está melhorando.

### Checklist de prontidão

Antes de períodos de pico, faça uma verificação breve: escala de plantão confirmada, contatos testados, linhas de emergência da seguradora e do contrato verificadas, backups restaurados recentemente, playbooks revisados nos últimos seis meses e cópias offline do plano disponíveis. Uma lista de dez itens revisada pelo comandante do incidente leva uma hora e evita muitas surpresas durante um evento real.

Registre o resultado de cada verificação com data e nome de quem a executou, corrija falhas antes do período de pico e mantenha o checklist junto ao plano para facilitar a repetição no ano seguinte.

### Exemplo resolvido: transformar uma constatação de exercício em prontidão

Em um exercício de mesa, o comandante solicita registros de auditoria da nuvem, mas o contato listado direciona a uma fila geral de suporte. A equipe não deve considerar o exercício concluído apenas porque o plano cita o nome do fornecedor. O coordenador registra o atraso, identifica o responsável pelo contrato e confirma o canal de incidentes documentado pelo fornecedor e os dados de conta necessários. As equipes jurídica e de compras revisam os termos de serviço aplicáveis, enquanto o responsável técnico confirma quais tipos de log o serviço pode fornecer e como as solicitações são autenticadas.

O relatório pós-ação designa o responsável pelo contrato para atualizar a lista de contatos e o líder do CSIRT para incluir uma breve lista de verificação de solicitação de evidências no playbook pertinente. O responsável pelo plano atualiza a cópia online e a offline. Uma nova injeção no exercício testa se o analista de plantão encontra o canal e se o fornecedor confirma a solicitação pelo meio esperado. O resultado é registrado com data, participantes e limitações restantes.

O mesmo método se aplica à autoridade para decisões. Se ninguém sabe quem pode tirar o checkout do ar, a liderança deve nomear um aprovador e definir um substituto para escalonamento. O playbook deve identificar o responsável pela ação, o ponto de aprovação, as evidências a preservar e o responsável pelas comunicações. Isso dá aos respondentes estrutura suficiente para agir, mantendo espaço para julgamento específico do incidente.

:::predict O plano de incidentes lista um telefone antigo da seguradora, o provedor de nuvem tem um canal de escalonamento separado e o exercício de feriado começa em três semanas. O que o coordenador deve priorizar?
Primeiro, verifique os contatos ativos e os canais de notificação contratuais; depois teste-os no exercício e atribua responsáveis às lacunas. Um plano que cita um serviço, mas não oferece um contato funcional, não permite coordenação no prazo. O coordenador deve confirmar quem pode autorizar o isolamento do serviço, onde estão armazenadas cópias offline do plano e qual equipe responde às solicitações de evidências da nuvem. Em seguida, o exercício de mesa pode testar uma decisão realista e revelar se o CSIRT interno, o fornecedor e o serviço de resposta contratado entendem seus limites. Atribua cada constatação a um responsável e uma data e teste novamente correções importantes antes da alta temporada.
:::

```oca-lab
{
  "id": "cysa-32b-readiness-branch",
  "type": "branch",
  "title": "Resolva uma lacuna de contato identificada no exercício",
  "start": "contact",
  "nodes": {
    "contact": {
      "prompt": "Durante um exercício de mesa, o contato do provedor de nuvem no plano direciona ao suporte geral. O que o coordenador deve fazer antes do fim do exercício?",
      "choices": [
        {
          "label": "Confirme com o responsável o canal de incidentes previsto no contrato e documente o caminho verificado.",
          "verdict": "best",
          "outcome": "Os respondentes obtêm um canal de escalonamento utilizável.",
          "explain": "O responsável pode verificar o contato específico do serviço e os dados exigidos na solicitação.",
          "next": "authority"
        },
        {
          "label": "Mantenha a entrada como está porque o nome do fornecedor aparece nela.",
          "verdict": "avoid",
          "outcome": "A resposta pode perder tempo em uma fila geral.",
          "explain": "Um nome sem um canal testado não comprova suporte a incidentes."
        }
      ]
    },
    "authority": {
      "prompt": "O exercício também mostra que ninguém sabe quem pode isolar o checkout. O que o responsável pelo plano deve registrar?",
      "choices": [
        {
          "label": "Peça aos respondentes que decidam durante uma interrupção real.",
          "verdict": "avoid",
          "outcome": "Uma decisão de alto impacto continua sem definição.",
          "explain": "O plano precisa de um aprovador responsável e um substituto para escalonamento."
        },
        {
          "label": "Identifique no playbook o aprovador, o substituto, o responsável pela ação e a data de revisão.",
          "verdict": "best",
          "outcome": "O próximo exercício pode validar a autoridade para decidir.",
          "explain": "Funções específicas tornam a decisão de contenção acionável e verificável."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Planos guardados na prateleira** sem serem testados.
- **Playbooks sem responsáveis ou pontos de decisão.**
- **Falta de participação executiva** até ocorrer um incidente real.
- **Desconhecer o tempo de restauração de backups** até precisar deles.
- **Supor que o provedor MDR cuida de tudo**; responsabilidades devem estar claras.
:::

:::exam-lens Foco do exame
- Descreva o conteúdo de um plano de resposta a incidentes.
- Explique playbooks e runbooks e dê exemplos.
- Compare exercícios de mesa, walkthrough, funcionais e de escala completa.
- Explique serviços CSIRT e a relação com planos BC/DR.
:::

## Resumo

- O IRP define funções, severidade, escalonamento, comunicação e contatos.
- Playbooks orientam respostas a tipos específicos de incidente; runbooks fornecem etapas técnicas.
- Exercícios encontram lacunas antes de incidentes reais.
- Defina claramente serviços CSIRT e responsabilidades terceirizadas.
- Relacione resposta a incidentes à continuidade de negócios e à recuperação de desastres.
