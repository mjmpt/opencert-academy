---
id: cysa-l-4.1
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-4.1
lang: pt-br
title: Relatórios e comunicação do gerenciamento de vulnerabilidades
summary: Como relatar achados a públicos diferentes, montar planos de ação, tratar impedimentos à correção, como sistemas legados e restrições
  do negócio, e usar métricas e SLAs para acompanhar o progresso.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/service_level_agreement
  title: Service level agreement (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - service level agreement
- url: https://csrc.nist.gov/glossary/term/key_performance_indicator
  title: Key performance indicator (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - performance
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-11-24
  expect:
  - patch management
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
A varredura mensal de vulnerabilidades de um hospital produz um PDF de 600 páginas com 14.000 achados. O arquivo é enviado por e-mail a todas as equipes de TI e nada muda: a equipe de servidores diz que a lista é ilegível, a equipe de engenharia clínica diz que seus dispositivos médicos “não podem receber patches” e o CIO faz uma pergunta simples que ninguém consegue responder: “Estamos melhorando ou piorando?”. O responsável pelo gerenciamento de vulnerabilidades precisa transformar dados brutos em relatórios e planos que levem a ações.
:::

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
Resumo executivo de uma página (mensal)
  - Achados críticos em sistemas expostos à Internet: 12 -> 3 (meta 0)
  - Cumprimento de SLA: crítico 71% (meta 95%), alto 64% (meta 90%)
  - Principais riscos: 4 modelos de dispositivos médicos em SO sem suporte (segmentados, plano do fornecedor previsto para T2)
  - Decisão necessária: aprovar janela de manutenção no fim de semana para servidores de imagem
Relatórios dos responsáveis (semanais, do scanner, filtrados pela tag de responsável)
  - Equipe de servidores: 38 hosts precisam da atualização de SO de novembro -> um chamado de mudança encerra 4,100 achados
  - Equipe Web: correções de configuração TLS em 6 sites
Registro de exceções
  - Frota de bombas de infusão: controlada pelo fornecedor; controles compensatórios: VLAN isolada,
    firewall com lista de permissões, monitoramento IDS; responsável: engenharia clínica; expira em 2027-03-31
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

### Exemplo resolvido: transformar a saída da varredura em plano de ação

Um relatório de vulnerabilidades de hospital contém detecções duplicadas, nomes antigos de hosts e constatações de sistemas clínicos com diferentes janelas de manutenção. Primeiro, o analista de segurança valida se cada ativo continua ativo e identifica o responsável atual. Registros duplicados só são agrupados quando se referem ao mesmo problema subjacente no mesmo ativo. O analista preserva a exportação de origem para que o resumo possa ser rastreado até as evidências da varredura.

O responsável por operações precisa de trabalho que possa ser agendado. O analista agrupa constatações confirmadas por responsável e identifica quais estão voltadas à Internet, quais afetam serviços sensíveis e quais têm restrições operacionais conhecidas registradas no inventário. Cada ação inclui o host verificado, identificador da constatação, data de detecção, link da evidência, correção ou etapa de avaliação proposta e prazo solicitado conforme o processo de risco aprovado. Quando o resultado do scanner precisa de validação manual, isso é indicado como tarefa de validação, não como exposição confirmada.

A visão executiva usa poucas medidas estáveis: constatações críticas por serviço de negócio, itens de alto risco atrasados, lacunas de cobertura e exceções próximas da expiração. Ela explica mudanças de escopo, como a inclusão de uma nova clínica ou classe de ativos desde o mês anterior. A liderança vê a decisão necessária, como uma janela de manutenção ou escalonamento ao fornecedor, enquanto os responsáveis técnicos recebem os detalhes necessários para agir.

O analista acompanha cada resposta no sistema de chamados. Um chamado encerrado não conta como resolvido até que a verificação acordada confirme que a constatação desapareceu ou que a exceção tenha sido aprovada formalmente. O próximo relatório mostra o que mudou, o que permanece e quem é responsável pela próxima etapa. Assim, o relatório se torna um ciclo de controle, não apenas uma fotografia mensal.

:::predict O relatório mensal mostra 18 constatações críticas, mas seis pertencem a um grupo de ativos desativados e quatro têm exceções aprovadas. O que o analista deve enviar ao responsável por operações?
Primeiro concilie o escopo e o estado das exceções; depois envie ao responsável uma lista breve de constatações verificadas e acionáveis, com ativo afetado, data da evidência, relevância para o negócio, próxima etapa recomendada e prazo. Mantenha o resumo executivo focado no risco restante e nas decisões necessárias. Não remova registros silenciosamente: explique como ativos desativados e exceções foram tratados para manter os totais rastreáveis. Peça ao responsável pelo ativo que confirme a propriedade de sistemas incertos e encaminhe a aceitação de risco ao aprovador autorizado. Um relatório deve ajudar o leitor a decidir, não obrigá-lo a interpretar linhas brutas do scanner.
:::

:::warning Erros comuns
- **Enviar a saída bruta do scanner** a todos.
- **Relatar somente CVSS**, sem explorabilidade e contexto do ativo.
- **Não incluir responsáveis e datas** nos planos de ação.
- **Criar exceções permanentes** sem validade ou controles compensatórios.
- **Usar métricas que recompensam correções fáceis** enquanto achados críticos envelhecem.
:::

:::exam-lens Foco do exame
- Adapte relatórios de vulnerabilidade para executivos, responsáveis, auditores e fabricantes.
- Crie planos de ação com responsáveis, prazos e verificação.
- Identifique impedimentos à correção e escolha respostas, incluindo aceitação de risco.
- Use métricas, KPIs e SLAs, como MTTR e conformidade com SLA.
:::

## Resumo

- Públicos diferentes precisam de relatórios diferentes.
- Priorize por explorabilidade, criticidade e exposição, não somente por CVSS.
- Planos de ação precisam de responsáveis, prazos e verificação.
- Documente exceções com controles compensatórios e datas de validade.
- Acompanhe alguns KPIs claros ao longo do tempo.
