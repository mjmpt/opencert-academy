---
id: cysa-l-2.4b
exam: cysa
lang: pt-br
title: Construção de um programa de gerenciamento de vulnerabilidades
summary: Ciclo de vida, papéis, políticas, métricas e tratamento de casos especiais que transformam varreduras em um programa funcional.
---

## Cenário

Há dois anos, a empresa comprou um scanner. Hoje, a ferramenta gera um relatório mensal que vai para uma caixa compartilhada que ninguém lê. O auditor pergunta quem é responsável pelas correções, quais são as metas e como a organização sabe se a quantidade de achados críticos está diminuindo. Há uma ferramenta, mas não há um programa. Esta lição explica como transformar varreduras em um programa de gerenciamento de vulnerabilidades: funções, políticas, ciclo, métricas e tratamento de casos difíceis.

## O que você precisa saber

### O ciclo

Um programa repete estas etapas em ciclo:

1. **Descobrir ativos.** Mantenha o inventário. Sem inventário, não há programa.
2. **Examinar e avaliar.** Escolha métodos e agendas para cada classe de ativo.
3. **Analisar e priorizar.** Valide achados e aplique contexto de risco.
4. **Tratar.** Aplicar patch, mitigar, isolar, aceitar ou remover.
5. **Verificar.** Faça nova varredura para confirmar.
6. **Relatar e melhorar.** Compartilhe métricas, revise exceções e ajuste o processo.

### Papéis e responsabilidades

| Papel | Responsabilidade |
| --- | --- |
| Segurança (equipe de vulnerabilidades) | Varredura, validação, priorização, relatórios e política |
| Responsáveis por sistemas e aplicações | Correção, testes e solicitações de exceção |
| Operações de TI | Implantação, janelas de mudança e reversão |
| Equipes de desenvolvimento | Corrigir código e atualizar bibliotecas |
| Gerência | Definir apetite ao risco, aprovar exceções e financiar o trabalho |
| Conformidade e auditoria | Verificar evidências e aderência |

Um quadro RACI (responsável pela execução, accountable, consultado e informado) evita o problema clássico em que a equipe de segurança encontra problemas e ninguém responde por corrigi-los.

### Política e níveis de serviço

A política de gerenciamento de vulnerabilidades define escopo, frequência de varredura, prazo de correção por prioridade, processo de exceção e aprovadores. Acordos de nível de serviço (SLAs) entre segurança e responsáveis definem prazos. CIS Critical Security Controls inclui gerenciamento contínuo de vulnerabilidades entre suas salvaguardas essenciais, com varredura automatizada, gerenciamento de patches e correção priorizada.

### Casos especiais do objetivo

- **Vulnerabilidades zero-day.** Não há patch. Use mitigações do fabricante, patch virtual, monitoramento adicional e restrições de rede. Acompanhe até a correção ser publicada.
- **Sistemas legados e sem suporte.** Isole, restrinja acesso, monitore e planeje a substituição.
- **Terceiros e SaaS.** Você não examina nem aplica patches nos sistemas deles. Gerencie por contratos, atestados de segurança, avisos do fabricante e sua própria configuração.
- **Nuvem e contêineres.** Cargas efêmeras mudam mais rápido que uma varredura mensal. Examine imagens no pipeline e em tempo de execução. Corrija a imagem, não a instância.
- **Tecnologia operacional.** Aplicar patches é raro e arriscado. Use segmentação, monitoramento passivo e orientação do fabricante.
- **Fusões e novas redes.** Descubra e examine cedo os ativos adquiridos. Eles representam uma superfície de ataque desconhecida.
- **Programa de bug bounty e divulgação.** Permite que pessoas externas relatem falhas. Um arquivo `security.txt` ou uma política publicada informa onde os pesquisadores devem enviar relatos e quais são as expectativas.

### Métricas

Métricas devem orientar decisões.

| Métrica | Uso |
| --- | --- |
| Cobertura de ativos | Parcela de ativos conhecidos examinados com credenciais no período |
| Tempo médio para corrigir por prioridade | Se os SLAs foram cumpridos |
| Achados abertos por faixa de idade | Backlog e envelhecimento do risco |
| Taxa de reincidência | Correções que não permanecem |
| Quantidade de exceções e exceções vencidas | Saúde da governança |
| Exposição de itens no KEV | Medida de maior urgência |

Escolha algumas métricas e apresente tendências, não apenas resultados pontuais.

## Como funciona na prática

Lance o programa em 90 dias.

**Dias 1 a 30: estrutura inicial.**

```text
- Inventory: reconcile network discovery, CMDB, cloud accounts and endpoint management.
  Result: 4,820 assets, 3,970 in CMDB, 850 added; 61 with no owner -> escalate.
- Policy v1: approved by CISO and CIO.
- Roles: system owner named for each of 40 business services.
- Scanner: credentialed profiles built per asset class; coverage baseline measured at 71 percent.
```

**Dias 31 a 60: operação.**

```text
- Weekly scan cycle; P1 and P2 findings opened as tickets automatically, assigned by asset owner.
- SLA table published:
    P1 48 hours   P2 7 days   P3 14 days   P4 30 days   P5 90 days
- Weekly 30-minute review with IT operations on P1 and P2 items.
- Exception process live: form, approver, expiry, compensating controls required.
```

**Dias 61 a 90: melhoria.**

```text
- Dashboard: coverage 93 percent, P1 SLA met 88 percent, 14 expired exceptions.
- Root cause: 60 percent of recurring findings come from two base images; fixed in the build pipeline.
- Executive report: backlog of criticals down from 410 to 126; KEV exposure down to 2 items with approved exceptions.
```

**Exemplo de automação de chamados** (sintaxe genérica):

```text
when finding.priority in ("P1","P2") and finding.status == "new":
    owner = cmdb.owner(finding.asset)
    ticket.create(assignee=owner, due=now + sla[finding.priority],
                  title=f"{finding.cve} on {finding.asset}",
                  body=finding.evidence + finding.solution)
    notify(owner.manager if finding.priority == "P1")
```

**Divulgação pública.** Publique um arquivo `security.txt` em `/.well-known/security.txt` com endereço de contato e URL de política, conforme descrito no RFC 9116, e defina uma regra interna para triar relatos externos em até dois dias úteis.

### Tratamento de um relato de pesquisador externo

Um pesquisador envia um e-mail ao endereço indicado em `security.txt` e relata que o portal de clientes revela dados de pedidos por um endpoint de API sem autenticação. O programa já deve definir o que fazer.

1. **Confirme o recebimento** dentro do prazo prometido, agradeça e peça passos para reproduzir, se faltarem. Não ameace com ação legal pesquisadores de boa-fé que sigam a política.
2. **Valide** em ambiente de teste, classifique usando CVSS e contexto e defina a prioridade.
3. **Atribua** a correção à equipe de desenvolvimento com o mesmo prazo de SLA de um achado interno P1 ou P2.
4. **Corrija e verifique**, depois confirme com o pesquisador.
5. **Verifique se houve exploração.** Consulte logs de acesso para procurar uso anterior do endpoint. Se dados pessoais foram expostos, encaminhe o caso às equipes de resposta a incidentes e privacidade, pois podem começar a contar prazos legais de notificação.
6. **Encerre com aprendizados.** Por que os testes não encontraram o problema? Inclua um teste de regressão e uma verificação no pipeline.

### Revisão trimestral do programa

Uma vez por trimestre, o responsável por vulnerabilidades e o diretor de TI analisam a mesma lista breve: cobertura por classe de ativo, os cinco achados críticos mais antigos e seus responsáveis, exceções que vencem em 30 dias, achados recorrentes por causa raiz e a saúde do scanner, como autenticações falhas, plugins antigos e segmentos inacessíveis. As decisões são registradas: prorrogar ou encerrar uma exceção, financiar a reconstrução de uma imagem-base ou alterar um SLA. Revisões sem decisões viram reuniões de status e deixam de ser frequentadas.

### Maturidade do programa

| Nível | Sinais |
| --- | --- |
| Ad hoc | Varreduras ocasionais, sem responsáveis, resultados enviados por e-mail |
| Definido | Política, agenda, responsáveis e SLAs |
| Gerenciado | Métricas, exceções, automação e varredura no pipeline |
| Otimizado | Classificação baseada em risco e inteligência de ameaças, cobertura contínua, feedback para engenharia |

## Erros comuns

- **Examinar sem definir responsáveis.** Achados sem alguém encarregado de corrigir viram decoração do painel.
- **Definir SLAs sem acordo.** Metas impostas somente pela segurança fracassam. Negocie com operações e gerência.
- **Contar achados em vez de riscos.** Uma queda no total pode esconder aumento de itens no KEV.
- **Não controlar exceções.** Exceções permanentes enfraquecem o programa.
- **Ignorar nuvem e ativos de terceiros.** Invasores não respeitam o escopo do scanner.
- **Relatar somente à segurança.** Executivos e responsáveis precisam de visões próprias dos dados.

## Foco do exame

- Descreva as etapas do ciclo de gerenciamento de vulnerabilidades e as responsabilidades de cada equipe.
- Explique políticas, SLAs, exceções e métricas como componentes do programa.
- Trate casos especiais: zero-day, sistemas legados, terceiros, nuvem e OT.
- Escolha métricas que mostrem progresso real.
- Relacione o programa a conceitos de risco e governança.

## Resumo

- Um programa consiste em ciclo, papéis, política, SLAs e métricas, não somente no scanner.
- Responsáveis e prazos acordados determinam se os achados serão corrigidos.
- Casos especiais precisam de tratamento próprio, geralmente isolamento, monitoramento e contato com o fabricante.
- Acompanhe cobertura, tempo para correção, idade do backlog, reincidência e saúde das exceções.
- Revise e melhore o processo regularmente, usando feedback de engenharia e operações.
