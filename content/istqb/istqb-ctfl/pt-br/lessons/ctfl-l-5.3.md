---
id: ctfl-l-5.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.3]
lang: pt-br
title: "Monitoramento, controle, conclusão de teste, métricas e relatórios"
summary: "Conecte dados de monitoramento de teste a diretrizes de controle, recorde as sete categorias de métricas de teste, compare relatórios de progresso com relatórios de conclusão de teste e escolha canais de comunicação eficazes para cada público."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão geral do Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://docs.gitlab.com/ci/testing/unit_test_reports/
    title: "Relatórios de testes unitários (GitLab Docs)"
    checked: '2026-12-30'
    expect: ["unit test", "junit", "pipeline", "report"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Distorção de sinais no meio da sprint em uma equipe SaaS de folha de pagamento
Na metade de uma sprint de duas semanas, uma equipe de plataforma de folha de pagamento vê seu gráfico de execução automatizada subir de 40% para 75%. A liderança presume que o lançamento está confortavelmente adiantado. Enquanto isso, o painel de CI exibe 14 novos defeitos de alta severidade em cálculos de impostos aguardando triagem, dois ambientes de teste bloqueantes falharam durante a noite e nenhum dos scripts de alto risco de tributação estadual foi executado ainda, porque os testadores priorizaram verificações rápidas de caminho feliz. O percentual bruto de execução parecia tranquilizador, mas a escolha ruim de métricas e relatórios fracos esconderam o risco real do lançamento até o final da sprint.
:::

## Fechando o ciclo: monitoramento, controle e conclusão

Três atividades gerenciais interligadas mantêm o teste alinhado aos objetivos do projeto ao longo do ciclo de vida:

- **Monitoramento de teste** coleta continuamente dados factuais sobre progresso de teste, qualidade do produto, riscos, defeitos e uso de recursos. Seu objetivo é comparar o teste real com o plano de teste e verificar se os critérios de saída (como cobertura de risco, cobertura de requisitos ou metas de critérios de aceitação) estão sendo atendidos.
- **Controle de teste** age sobre os dados de monitoramento emitindo **diretrizes de controle**: orientações específicas ou ajustes corretivos que redirecionam o teste para resultados eficazes e eficientes. Exemplos incluem repriorizar testes quando um risco identificado se torna um problema ativo, reavaliar se um item de teste ainda atende aos critérios de entrada após retrabalho repetido, ajustar o cronograma porque um ambiente atrasou, alocar testadores especialistas para destravar um gargalo ou solicitar à liderança a revisão dos critérios de saída se o escopo realmente mudou.
- **Conclusão de teste** ocorre ao final de um marco, iteração, nível de teste ou projeto. Ela coleta e arquiva o testware, confirma que os defeitos foram tratados ou adiados adequadamente, registra lições aprendidas para lançamentos futuros, avalia o teste em comparação ao plano original e gera o relatório resumido final.

Sem monitoramento, o controle vira adivinhação. Sem controle, o monitoramento se reduz à produção de gráficos que ninguém transforma em ação.

## Métricas usadas em teste

Para monitorar de forma objetiva, as equipes coletam **métricas de teste** quantitativas em vez de depender apenas de intuição (FL-5.3.1, K1). O CTFL v4.0 destaca sete famílias principais de métricas, cada uma respondendo a uma pergunta gerencial distinta:

| Categoria de métrica | Pergunta principal respondida | Exemplos típicos |
|---|---|---|
| **Métricas de progresso do projeto** | O trabalho geral do projeto está avançando conforme o plano? | Taxa de conclusão de tarefas, uso de recursos, esforço consumido versus orçamento planejado |
| **Métricas de progresso do teste** | Quão adiantadas estão as atividades de teste planejadas? | Percentual de casos de teste executados, contagens de aprovados, reprovados e bloqueados, percentual de testes planejados automatizados |
| **Métricas de qualidade do produto** | Quão bem o software atende às metas de qualidade? | Disponibilidade, tempo médio de resposta, índices de confiabilidade, tempo médio entre falhas |
| **Métricas de defeitos** | Qual é o volume, a tendência e a eficácia de detecção de defeitos? | Número de defeitos encontrados versus corrigidos, densidade de defeitos (defeitos por KLOC ou story point), percentual de detecção de defeitos (DDP), defeitos abertos por severidade |
| **Métricas de risco** | Quanto risco de produto ainda não foi tratado? | Nível de risco residual, quantidade de áreas de alto risco ainda não testadas, percentual de riscos críticos mitigados |
| **Métricas de cobertura** | Com que profundidade exercitamos a base de teste ou o código? | Cobertura de requisitos, cobertura de histórias de usuário ou critérios de aceitação, cobertura de comando, cobertura de ramificação |
| **Métricas de custo** | Estamos investindo o orçamento de teste de modo econômico? | Custo total do teste, custo por defeito detectado, custo organizacional da qualidade (prevenção, avaliação, falha interna e externa) |

Uma armadilha comum aparece diretamente no cenário de folha de pagamento acima: apoiar-se em uma **única métrica de vaidade**. Executar 75% dos casos de teste diz quase nada às partes interessadas se esses 75% cobrem telas de baixo risco enquanto zero testes de cálculo tributário estadual foram executados. Combinar métricas de progresso do teste com **métricas de risco**, **métricas de defeitos** e **métricas de cobertura** fornece uma visão equilibrada. Da mesma forma, contar "bugs encontrados" brutos sem considerar a severidade ou o **percentual de detecção de defeitos** (a parcela do total de defeitos capturada antes do lançamento em comparação com os encontrados por clientes) incentiva o registro de erros triviais de digitação enquanto oculta falhas graves em produção.

:::predict Uma equipe afirma com orgulho que os testes unitários automatizados em CI atingiram 92% de cobertura de comandos de código, mas os clientes continuam relatando descontos incorretos na folha todos os meses. Quais duas perspectivas de métricas ausentes explicam melhor esse ponto cego?
Primeiro, a **cobertura de requisitos e de riscos** pode estar incompleta se ramificações ou casos extremos de regras tributárias nunca foram escritos nas especificações ou nos testes. Segundo, **métricas de defeitos** como percentual de detecção de defeitos (DDP) e defeitos escapados em produção mostram se os testes realmente capturam falhas relevantes em vez de apenas executar linhas de código com asserções fracas.
:::

## Relatórios de progresso de teste versus relatórios de conclusão de teste

Os relatórios de teste transformam métricas brutas em narrativas estruturadas adaptadas a decisões humanas (FL-5.3.2, K2). O CTFL v4.0 distingue dois tipos principais de relatório (refletidos na ISO/IEC/IEEE 29119-3, onde os relatórios de progresso são chamados de *relatórios de status de teste*).

| Atributo | Relatório de progresso de teste | Relatório de conclusão de teste |
|---|---|---|
| **Quando é produzido** | Periodicamente durante o monitoramento e controle de teste ativos (diário, por sprint ou semanal) | Uma vez, durante a conclusão de teste, quando um projeto, lançamento, nível ou ciclo de teste termina (idealmente após atender aos critérios de saída) |
| **Propósito principal** | Apoiar o **controle de teste** contínuo: sinalizar desvios cedo para que as equipes ajustem cronogramas, alocação, escopo ou planos | Resumir um esforço de teste concluído, avaliar a qualidade em relação aos objetivos e critérios de saída originais e informar ciclos futuros |
| **Fontes de dados** | Ferramentas atuais de acompanhamento, painéis de CI, rastreadores de defeitos, registros diários de ambiente | Relatórios de progresso consolidados, backlog final de defeitos, retratos de cobertura, notas de retrospectiva |
| **Conteúdo central** | Período reportado; progresso versus plano e desvios relevantes; impedimentos ativos e contornos; métricas atuais de teste; riscos novos ou alterados; testes planejados para o próximo período | Resumo executivo dos testes; avaliação da qualidade e dos testes frente ao plano original (objetivos e critérios de saída); desvios de cronograma, duração e esforço planejados; impedimentos e contornos; métricas consolidadas; riscos não mitigados e defeitos não corrigidos; **lições aprendidas** |
| **Formalidade e cadência típicas** | Frequente, muitas vezes leve ou informal dentro da mesma equipe ágil (ou resumo conciso e formatado para gestores) | Modelo formalizado, produzido uma vez por marco, arquivado para auditoria e estimativas históricas |

Ambos os relatórios compartilham vários blocos básicos (métricas, impedimentos e contornos, desvios), razão pela qual questões de prova costumam testar os **diferenciadores exclusivos**. Apenas o **relatório de progresso de teste** traz uma seção voltada ao futuro descrevendo os testes planejados para o *próximo período*, orientando diretrizes imediatas de controle. Por outro lado, apenas o **relatório de conclusão de teste** avalia o atingimento final dos critérios de saída em todo o ciclo, lista riscos não mitigados e defeitos não corrigidos que seguem em aberto e registra **lições aprendidas** para aprimorar estimativas e processos futuros.

## Adaptando a comunicação de status ao público

Mesmo um relatório preciso falha se chegar no formato errado, na frequência inadequada ou soterrado em jargão que o leitor ignora (FL-5.3.3, K2). As equipes comunicam o status do teste por cinco canais principais:

1. **Comunicação verbal:** Reuniões diárias, pareamento rápido, alinhamentos curtos e revisões de sprint. Rápida, interativa e ótima para esclarecer nuances, embora fácil de esquecer se as decisões-chave não forem registradas depois.
2. **Painéis (dashboards):** Visões ao vivo de pipelines de CI/CD, widgets de relatório de testes unitários JUnit, quadros Kanban e gráficos de burn-down da sprint. Excelentes para transparência contínua e identificação de regressões súbitas, desde que todos compreendam o significado de verde e vermelho.
3. **Canais eletrônicos:** Threads de chat, mensagens instantâneas e resumos por e-mail. Eficazes para atualizações assíncronas entre turnos ou escalonamento rápido de bloqueios, mas ruidosos quando não são bem organizados.
4. **Documentação online:** Wikis compartilhadas, resumos de teste versionados e páginas de prontidão para lançamento. Boa fonte única da verdade ligando defeitos, decisões de risco e evidências de teste.
5. **Relatórios formais de teste:** Documentos estruturados de progresso e conclusão alinhados à ISO/IEC/IEEE 29119-3 ou a modelos de setores regulados (saúde, finanças, automotivo).

A escolha do canal e do nível de detalhe depende das **necessidades do público**, da estratégia organizacional de teste, das obrigações regulatórias e da estrutura da equipe:

- **Colegas de equipe (desenvolvedores e outros testadores)** se beneficiam de painéis de CI em tempo real, atualizações verbais curtas e links diretos para logs de falha, permitindo corrigir causas raiz em minutos.
- **Product owners e partes interessadas de negócio** se importam com a prontidão de funcionalidades, defeitos abertos que afetam o usuário, risco residual de produto e aprovação dos critérios de aceitação, e não com stack traces brutos ou contagem de testes unitários.
- **Executivos e comitês de governança de lançamento** precisam de visões concisas de tendência: status de aprovação frente aos critérios de saída, desvios de custo e cronograma, riscos críticos não mitigados e evidências de conformidade regulatória.
- **Equipes distribuídas ou em múltiplos fusos horários** dependem mais de resumos eletrônicos escritos, documentação online estruturada e relatórios formais do que equipes presenciais, pois conversas informais de corredor não alcançam colegas dormindo em outro fuso.

:::warning Mantenha as métricas diagnósticas, nunca punitivas
Quando as empresas vinculam bônus ou avaliações de desempenho diretamente à contagem de defeitos ou à velocidade de execução de testes, o comportamento se distorce imediatamente: desenvolvedores param de registrar defeitos abertamente e testadores dividem fluxos simples em suítes infladas para aumentar o número de aprovações. Apresente cada métrica reportada como evidência de apoio à decisão para reduzir riscos e melhorar o sistema de entrega.
:::

## Reescrevendo a atualização da sprint de folha de pagamento

Aplicado à equipe SaaS de folha de pagamento, um relatório honesto de progresso no meio da sprint substitui o título enganoso "75% executado" por dados acionáveis:

- **Status versus plano:** A execução geral está em 75% por contagem de testes, mas **atrasada no escopo de alto risco**, porque os scripts de tributação estadual (0% executados) dependem de dois ambientes bloqueados.
- **Métricas principais:** 14 novos defeitos de alta severidade em impostos abertos; tempo médio de correção em 36 horas; cobertura de requisitos para cálculos centrais de impostos em 22%.
- **Impedimentos e contornos:** Jobs de sincronização do banco de homologação falharam durante a noite; DevOps está restaurando um snapshot até 13h00 enquanto os testadores executam verificações sem estado localmente.
- **Riscos novos ou alterados:** O atraso nos testes de tributação estadual aumenta o risco de retenções trimestrais incorretas; a mitigação requer recuperação imediata do ambiente e repriorização dos testes.
- **Planejado para o próximo período e diretriz de controle:** Congelar verificações de interface de baixo risco, realocar dois testadores para a verificação tributária estadual assim que a homologação voltar e reavaliar a prontidão de lançamento 48 horas antes da virada.

Essa atualização de meia página oferece à liderança a evidência exata necessária para aprovar uma diretriz de controle, em vez de avançar às cegas até o dia do lançamento.

:::exam-lens Distinções-chave para observar na Seção 5.3
As questões do CTFL v4.0 costumam combinar **monitoramento de teste** (coletar informações) com **controle de teste** (emitir diretrizes corretivas). Se uma alternativa descreve mudar a ordem de testes, adicionar recursos ou revisar critérios de saída, trata-se de **controle de teste**, e não de monitoramento. Ao comparar relatórios, procure por **testes planejados para o próximo período** (relatório de progresso) versus **lições aprendidas e avaliação frente aos critérios de saída** (relatório de conclusão). Em questões de comunicação (FL-5.3.3), prefira respostas que adaptem canal, formalidade e granularidade das métricas ao **público e à distribuição geográfica**.
:::
