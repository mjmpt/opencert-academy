---
id: cysa-l-4.1
exam: cysa
lang: pt-br
title: Relatórios e comunicação do gerenciamento de vulnerabilidades
summary: Como relatar achados a públicos diferentes, montar planos de ação, tratar impedimentos à correção, como sistemas legados e restrições do negócio, e usar métricas e SLAs para acompanhar o progresso.
---

## Cenário

A varredura mensal de vulnerabilidades de um hospital produz um PDF de 600 páginas com 14.000 achados. O arquivo é enviado por e-mail a todas as equipes de TI e nada muda: a equipe de servidores diz que a lista é ilegível, a equipe de engenharia clínica diz que seus dispositivos médicos “não podem receber patches” e o CIO faz uma pergunta simples que ninguém consegue responder: “Estamos melhorando ou piorando?”. O responsável pelo gerenciamento de vulnerabilidades precisa transformar dados brutos em relatórios e planos que levem a ações.

## O que você precisa saber

### Conheça o público

| Público | Necessidades |
|---|---|
| Executivos e conselho | Tendência do risco, principais riscos de negócio, conformidade com SLAs e decisões necessárias |
| TI e responsáveis por ativos | Ativos específicos, vulnerabilidades, correções, prazos e responsáveis |
| Equipe de segurança | Achados detalhados, explorabilidade e contexto de inteligência de ameaças |
| Auditores e reguladores | Evidências do processo: política, varreduras, registros de correções e exceções |
| Fabricantes | Vulnerabilidades específicas de produtos e solicitações de correção |

Raramente um relatório atende a todos. Prepare um resumo executivo curto e listas detalhadas, filtradas para cada responsável.

### Conteúdo do relatório

Um relatório útil de vulnerabilidades inclui:

- **Escopo** e datas da varredura, incluindo itens que não foram examinados.
- **Achados priorizados:** severidade (como CVSS), explorabilidade (vulnerabilidades conhecidas como exploradas e disponibilidade de exploit), criticidade do ativo e exposição (internet ou rede interna).
- **Hosts afetados** e seus responsáveis.
- **Ações recomendadas:** aplicar patch, alterar configuração, atualizar ou usar controle compensatório.
- **Tendências:** achados novos, corrigidos e vencidos desde o relatório anterior.
- **Exceções** e riscos aceitos com datas de validade.

### Planos de ação

Um plano transforma achados em trabalho: responsável, ação, prazo, dependências, chamado de mudança e método de verificação. Agrupe correções por patch ou alteração de configuração, não por achado individual. Uma atualização pode resolver centenas de achados.

### Impedimentos à correção

| Impedimento | Exemplo | Resposta |
|---|---|---|
| Sistemas legados | Sistema operacional sem suporte | Isolamento, controles compensatórios e plano de substituição |
| Sistemas proprietários ou controlados pelo fabricante | Dispositivos médicos certificados pelo fabricante | Contato com fabricante, segmentação e monitoramento |
| Interrupção do processo de negócio | Não pode haver indisponibilidade em salas cirúrgicas | Janelas de manutenção planejadas e redundância |
| SLAs e contratos | Contrato com fabricante proíbe mudanças | Revisão do contrato e aceitação de risco pelo responsável |
| Governança organizacional | Aprovações de mudança são lentas | Mudanças padrão pré-aprovadas para patches |
| Perda de funcionalidade | Patch quebra uma aplicação | Testes, correção do fabricante e exceção temporária |

Quando não for possível corrigir, documente uma **aceitação de risco** ou **exceção** assinada pelo responsável do ativo, com controles compensatórios e data de validade.

### Métricas, KPIs e SLAs

- **SLAs de correção:** número máximo de dias para corrigir conforme a severidade, por exemplo, 15 dias para críticas e 30 para altas.
- **Tempo médio para correção (MTTR)** por severidade e equipe.
- **Taxa de conformidade com o SLA:** percentual corrigido dentro do prazo.
- **Achados críticos vencidos** e há quanto tempo estão abertos.
- **Cobertura de varredura:** percentual de ativos examinados, autenticados quando possível.
- **Quantidade de exceções** e quantas passaram da validade.
- **Reincidência:** vulnerabilidades que reaparecem após correção.

**Indicadores-chave de desempenho** mostram se o programa alcança suas metas. Escolha poucos que incentivem o comportamento correto.

### Trabalho com fabricantes e terceiros

Algumas correções dependem de fabricantes: firmware de dispositivos de rede, patches para sistemas médicos ou industriais e atualizações de plataformas SaaS. Acompanhe separadamente achados dependentes do fabricante, com a data prometida. Escale atrasos por gerentes de conta e termos contratuais, e registre controles compensatórios provisórios. Inclua a capacidade de resposta do fabricante nas decisões de compra para reduzir a aquisição de produtos com suporte ruim a patches.

### Automação de relatórios

Plataformas de scanner e chamados podem gerar relatórios por responsável automaticamente: filtrar por tag de ativo, abrir chamados e atualizar status quando novas varreduras confirmarem correções. A automação reduz trabalho manual em planilhas e melhora a pontualidade e a consistência dos relatórios.

## Como funciona na prática

Novo processo de relatórios do hospital:

```text
Executive one-pager (monthly)
  - Critical findings on internet-facing systems: 12 -> 3 (target 0)
  - SLA compliance: critical 71% (target 95%), high 64% (target 90%)
  - Top risks: 4 medical device models on unsupported OS (segmented, vendor plan due Q2)
  - Decision needed: approve weekend maintenance window for imaging servers
Owner reports (weekly, from the scanner, filtered by owner tag)
  - Server team: 38 hosts need the November OS update -> one change ticket closes 4,100 findings
  - Web team: TLS configuration fixes on 6 sites
Exceptions register
  - Infusion pump fleet: vendor-controlled; compensating controls: isolated VLAN,
    allow-list firewall, IDS monitoring; owner: clinical engineering; expires 2027-03-31
```

### Comunicação eficaz

Mantenha os relatórios curtos e consistentes mês a mês para tornar tendências visíveis. Explique o risco em termos de negócio (“um invasor poderia acessar registros de pacientes pela internet”), não somente por notas CVSS. Destaque o progresso junto com os problemas. As equipes respondem melhor ao reconhecimento do que a longas listas de falhas. Combine uma vez as definições, como o que conta como “corrigido” e quais ativos estão no escopo, e mantenha-as estáveis.

### Use resultados para melhorar

Os relatórios devem mudar o próprio programa: achados recorrentes indicam imagens de build fracas ou falta de gerenciamento de configuração; correções lentas indicam problemas de processo; lacunas de varredura indicam falta de agentes ou credenciais. Revise esses padrões trimestralmente com a liderança de TI.

### Revisões trimestrais com responsáveis

Faça uma revisão trimestral curta com cada responsável por ativos principais. Analise achados vencidos, exceções prestes a expirar e problemas recorrentes e combine prioridades para o próximo trimestre. Essas reuniões fortalecem relações entre segurança e TI, o que muitas vezes melhora a velocidade das correções mais do que um relatório. Registre ações acordadas e datas no sistema de chamados e confira-as na reunião seguinte para que os compromissos sejam acompanhados.

Envie um resumo breve de cada revisão ao CIO, destacando prioridades acordadas e decisões que precisam de apoio da liderança.

Mantenha as anotações curtas e objetivas.

Guarde-as com o relatório do responsável para facilitar a consulta ao histórico de acordos.

## Erros comuns

- **Enviar a saída bruta do scanner** a todos.
- **Relatar somente CVSS**, sem explorabilidade e contexto do ativo.
- **Não incluir responsáveis e datas** nos planos de ação.
- **Criar exceções permanentes** sem validade ou controles compensatórios.
- **Usar métricas que recompensam correções fáceis** enquanto achados críticos envelhecem.

## Foco do exame

- Adapte relatórios de vulnerabilidade para executivos, responsáveis, auditores e fabricantes.
- Crie planos de ação com responsáveis, prazos e verificação.
- Identifique impedimentos à correção e escolha respostas, incluindo aceitação de risco.
- Use métricas, KPIs e SLAs, como MTTR e conformidade com SLA.

## Resumo

- Públicos diferentes precisam de relatórios diferentes.
- Priorize por explorabilidade, criticidade e exposição, não somente por CVSS.
- Planos de ação precisam de responsáveis, prazos e verificação.
- Documente exceções com controles compensatórios e datas de validade.
- Acompanhe alguns KPIs claros ao longo do tempo.
