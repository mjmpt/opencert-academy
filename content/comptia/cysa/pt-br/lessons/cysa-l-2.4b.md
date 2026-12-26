---
id: cysa-l-2.4b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.4
lang: pt-br
title: Construção de um programa de gerenciamento de vulnerabilidades
summary: Ciclo de vida, papéis, políticas, métricas e tratamento de casos especiais que transformam varreduras em um programa funcional.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (CIS)
  checked: 2026-11-23
  expect:
  - controls
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-23
  expect:
  - risk assessments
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
Há dois anos, a empresa comprou um scanner. Hoje, a ferramenta gera um relatório mensal que vai para uma caixa compartilhada que ninguém lê. O auditor pergunta quem é responsável pelas correções, quais são as metas e como a organização sabe se a quantidade de achados críticos está diminuindo. Há uma ferramenta, mas não há um programa. Esta lição explica como transformar varreduras em um programa de gerenciamento de vulnerabilidades: funções, políticas, ciclo, métricas e tratamento de casos difíceis.
:::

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
- Inventário: reconciliar descoberta de rede, CMDB, contas de nuvem e gerenciamento de endpoints.
  Resultado: 4,820 ativos, 3,970 na CMDB, 850 adicionados; 61 sem proprietário -> escalar.
- Política v1: aprovada pelo CISO e CIO.
- Funções: proprietário do sistema nomeado para cada um dos 40 serviços de negócio.
- Scanner: perfis com credenciais criados por classe de ativo; cobertura de referência medida em 71 por cento.
```

**Dias 31 a 60: operação.**

```text
- Ciclo semanal de varredura; achados P1 e P2 abertos automaticamente como chamados e atribuídos pelo proprietário do ativo.
- Tabela de SLA publicada:
    P1 48 horas   P2 7 dias   P3 14 dias   P4 30 dias   P5 90 dias
- Revisão semanal de 30 minutos com operações de TI sobre itens P1 e P2.
- Processo de exceção ativo: formulário, aprovador, expiração e controles compensatórios obrigatórios.
```

**Dias 61 a 90: melhoria.**

```text
- Painel: cobertura 93 por cento, SLA P1 cumprido em 88 por cento, 14 exceções expiradas.
- Causa raiz: 60 por cento dos achados recorrentes vêm de duas imagens base; corrigido no pipeline de build.
- Relatório executivo: backlog de críticos caiu de 410 para 126; exposição a KEV caiu para 2 itens com exceções aprovadas.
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

### Exemplo resolvido: diagnosticar uma melhoria enganosa

Na revisão trimestral, o gerente de segurança percebe que as constatações em aberto caíram em um terço. O painel sugere progresso, mas a equipe de endpoints mudou recentemente o método de autenticação e duas contas de nuvem foram excluídas durante uma migração. O gerente compara os resultados da varredura com o inventário de ativos aprovado e nota que a cobertura caiu ao mesmo tempo que a contagem de constatações. A primeira tarefa é determinar se os ativos ausentes foram desativados, movidos ou simplesmente deixaram de ser avaliados.

Os responsáveis pelos ativos confirmam que um segmento de teste antigo foi desativado. A equipe da plataforma em nuvem informa que as duas contas ainda hospedam cargas de produção, portanto sua ausência é uma lacuna de cobertura. O gerente designa alguém para restaurar o acesso do scanner pelo processo aprovado de credenciais e registra as datas em que as contas ficaram invisíveis. As constatações dos sistemas cobertos continuam válidas, mas o total não pode ser comparado diretamente com o trimestre anterior antes de entender o escopo. O relatório apresenta a mudança real de cobertura junto à tendência das constatações.

Em seguida, o programa verifica as demais etapas do ciclo de vida. A descoberta de ativos identifica o que existe. Uma política define a frequência das avaliações e os responsáveis. A varredura produz observações que os analistas validam e priorizam. As equipes de correção aplicam patches ou controles aprovados. Uma nova varredura comparável verifica o resultado, enquanto a governança revisa itens atrasados e exceções. Se alguma etapa ficar sem responsável, o processo pode parar mesmo com as ferramentas de varredura em execução.

Para as contas restauradas, a equipe de segurança valida uma pequena amostra autorizada antes de agendar a avaliação completa. O responsável pela nuvem revisa as constatações e confirma o contexto do serviço. Cada item aceito recebe um chamado, prazo baseado em risco e responsável pela correção. Após as mudanças, a equipe verifica os mesmos recursos novamente e registra se a constatação original foi eliminada. Se persistir, o responsável e o analista investigam juntos a configuração e as evidências do scanner, em vez de encerrar e reabrir o chamado repetidamente.

O resumo trimestral separa cobertura, novas constatações, encerramentos validados, idade do trabalho atrasado, recorrências e exceções próximas da expiração. O gerente explica que a queda inicial foi causada em parte pela falta de visibilidade e, depois, informa a melhoria observada após a recuperação da cobertura. Isso oferece à liderança um relato mais confiável e estabelece uma linha de base clara para a próxima revisão. Agora a equipe pode avaliar se a correção está ficando mais rápida sem ocultar sistemas que precisam de atenção.

:::predict Uma varredura mensal mostra menos constatações, mas várias unidades de negócio deixaram de informar ativos ao scanner. O programa de vulnerabilidades melhorou?
Não há evidências suficientes para essa conclusão. Compare a cobertura da varredura com o inventário, identifique segmentos e responsáveis ausentes e restaure a cobertura autorizada antes de interpretar a contagem menor. Informe tanto a tendência das constatações quanto a porcentagem de ativos conhecidos avaliados. Um total menor pode refletir perda de visibilidade, não redução de risco; portanto, acompanhe a cobertura junto ao tempo de correção e às constatações recorrentes.
:::

:::warning Erros comuns
- **Examinar sem definir responsáveis.** Achados sem alguém encarregado de corrigir viram decoração do painel.
- **Definir SLAs sem acordo.** Metas impostas somente pela segurança fracassam. Negocie com operações e gerência.
- **Contar achados em vez de riscos.** Uma queda no total pode esconder aumento de itens no KEV.
- **Não controlar exceções.** Exceções permanentes enfraquecem o programa.
- **Ignorar nuvem e ativos de terceiros.** Invasores não respeitam o escopo do scanner.
- **Relatar somente à segurança.** Executivos e responsáveis precisam de visões próprias dos dados.
:::

:::exam-lens Foco do exame
- Descreva as etapas do ciclo de gerenciamento de vulnerabilidades e as responsabilidades de cada equipe.
- Explique políticas, SLAs, exceções e métricas como componentes do programa.
- Trate casos especiais: zero-day, sistemas legados, terceiros, nuvem e OT.
- Escolha métricas que mostrem progresso real.
- Relacione o programa a conceitos de risco e governança.
:::

## Resumo

- Um programa consiste em ciclo, papéis, política, SLAs e métricas, não somente no scanner.
- Responsáveis e prazos acordados determinam se os achados serão corrigidos.
- Casos especiais precisam de tratamento próprio, geralmente isolamento, monitoramento e contato com o fabricante.
- Acompanhe cobertura, tempo para correção, idade do backlog, reincidência e saúde das exceções.
- Revise e melhore o processo regularmente, usando feedback de engenharia e operações.
