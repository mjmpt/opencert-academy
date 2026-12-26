---
id: ghf-l-023
exam: github-foundations
objective_ids:
- ghf-5.2
lang: pt-br
title: Configure campos do projeto, marcos e fluxos de trabalho
summary: Use metadados consistentes e fluxos de trabalho integrados com escopo restrito para manter um projeto útil à medida que o trabalho muda.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects
  title: About Projects (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - custom fields to track metadata
  - You can use up to 50 fields
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/automating-your-project/using-the-built-in-automations
  title: Using the built-in automations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - automatically set the status to Todo
  - When issues or pull requests in your project are closed
- url: https://docs.github.com/en/issues/using-labels-and-milestones-to-track-work/about-milestones
  title: About milestones (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - track progress on groups of issues or pull requests
  - milestone's completion percentage
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Cenário
Um departamento municipal de TI acompanha no GitHub uma atualização de identidade realizada por várias equipes. O projeto tem nomes de status inconsistentes, rótulos duplicados e issues que continuam em andamento depois que seus pull requests são mesclados. O coordenador da mudança precisa de metadados confiáveis para as revisões e de um pequeno conjunto de automações que reduza a limpeza rotineira sem ocultar decisões importantes.
:::

## O que você precisa saber

### Os campos descrevem o trabalho de maneira consistente

O GitHub Projects pode usar metadados integrados e campos personalizados. Os dados integrados incluem informações associadas a issues e pull requests vinculados, como responsáveis, rótulos e marcos. Os campos personalizados adicionam metadados específicos da equipe, por exemplo, uma data-alvo, uma seleção de prioridade, uma estimativa numérica ou uma nota curta em texto. Um campo bem escolhido ajuda as pessoas a filtrar, agrupar, classificar ou comparar o trabalho.

Antes de adicionar um campo, defina qual decisão ele apoia e quem mantém seu valor. Um campo de prioridade com seleção única só funciona se a equipe concordar sobre o significado de cada opção. Uma data-alvo é valiosa quando alguém a revisa à medida que as circunstâncias mudam. Um campo de texto livre pode ajudar a registrar o contexto, mas textos inconsistentes são mais difíceis de agrupar do que um pequeno conjunto controlado de valores. Atualmente, os projetos permitem até 50 campos, incluindo metadados integrados e campos personalizados. Portanto, use essa capacidade de forma deliberada, sem tratá-la como uma meta.

Rótulos são metadados de issues do repositório usados para categorizar e filtrar issues e pull requests. Uma equipe pode usar rótulos para área, gravidade ou status de contribuição. Os rótulos são úteis quando essa classificação pertence à issue e deve ser pesquisável nas listas de issues do repositório. Um campo do projeto é útil quando um valor de planejamento pertence à visão do projeto sobre o trabalho, como uma data de entrega ou uma prioridade específica do projeto. Evite manter o mesmo conceito em um rótulo e em um campo do projeto, a menos que haja um motivo claro e alguém responsável pela sincronização.

### Os marcos agrupam o trabalho do repositório em torno de uma meta

Um marco agrupa issues e pull requests de um repositório em torno de uma meta, como uma versão de manutenção ou uma etapa de migração de identidade. Sua página resume o trabalho aberto e fechado, uma data de vencimento e a porcentagem de conclusão. Assim, os marcos podem responder a perguntas sobre o trabalho agrupado de um repositório. Eles são diferentes de uma visualização do projeto: o projeto é uma área flexível de planejamento que pode abranger itens de trabalho, enquanto um marco é um agrupamento de acompanhamento de issues dentro de um repositório.

Os marcos não comprovam automaticamente que uma versão está pronta. A porcentagem de conclusão contabiliza o trabalho associado de acordo com seu estado aberto ou fechado. Se a equipe não tiver criado issues para tarefas operacionais importantes, a porcentagem pode parecer boa enquanto a versão continua insegura. Mantenha o escopo explícito, inclua as issues e os pull requests adequados e trate as datas de vencimento como informações de planejamento que precisam ser revisadas.

### Os fluxos de trabalho integrados automatizam transições específicas

O Projects inclui fluxos de trabalho integrados que podem definir o Status de um item com base em eventos. Os exemplos incluem definir itens recém-adicionados como Todo e definir um item como Done quando sua issue é fechada ou seu pull request é mesclado. Dois fluxos de trabalho são habilitados por padrão quando um projeto é inicializado: fechar uma issue ou um pull request define seu status como Done, e mesclar um pull request define seu status como Done.

Outros fluxos de trabalho integrados podem adicionar automaticamente itens do repositório que correspondam a um filtro ou arquivar itens que atendam aos critérios configurados. Essas automações cuidam da manutenção repetitiva do projeto. Elas não substituem a revisão do próprio trabalho pela equipe. Antes de habilitar a adição automática, avalie conceitualmente o filtro em relação ao repositório e aos rótulos pretendidos. Um filtro amplo pode incluir issues sem relação com o projeto e distorcer os relatórios.

A sincronização do status das issues é uma configuração separada. Quando habilitada, o status da issue e o campo Status de um projeto podem afetar um ao outro conforme os itens mudam. Ela fica desativada por padrão em projetos sem uma configuração salva. Ativá-la não reescreve imediatamente todos os itens; a sincronização começa quando uma issue ou um item muda, ou quando um fluxo de trabalho define o Status. Entenda essa relação antes de usar a movimentação no projeto para alterar o status da issue, especialmente quando várias equipes dependem do estado da issue para notificações ou triagem.

| Ferramenta | Escopo | Exemplo de uso |
|---|---|---|
| Rótulo | Issue ou pull request do repositório | Encontrar trabalho relacionado à identidade |
| Marco | Grupo de issues e pull requests do repositório | Acompanhar uma etapa da migração e sua data de vencimento |
| Campo do projeto | Metadados do item do projeto | Classificar o trabalho do projeto por data-alvo |
| Fluxo de trabalho integrado | Evento do projeto ou condição configurada | Marcar como Done um pull request mesclado |

## Como funciona na prática

Primeiro, o coordenador anota as perguntas mínimas que o projeto precisa responder: em que etapa está cada item, qual equipe é responsável por ele e para qual janela de migração está previsto. O Status já está disponível, então o coordenador padroniza suas opções em vez de adicionar outro campo de status. Um campo personalizado do projeto registra a janela de migração usando uma data ou um valor de seleção única, dependendo de como a equipe planeja. Os rótulos do repositório distinguem o trabalho de identidade de outros trabalhos, para que os engenheiros possam encontrar a mesma categoria fora do projeto.

Em seguida, o coordenador cria um marco do repositório com o nome da etapa da migração e adiciona suas issues e seus pull requests. A descrição do marco explica o resultado pretendido e inclui as equipes responsáveis. A data de vencimento é definida somente depois que a janela da mudança é acordada. A página do marco oferece aos revisores uma visão direta dos itens associados, abertos e fechados, e da porcentagem de conclusão. O projeto continua oferecendo uma visão de planejamento entre equipes, enquanto o marco organiza o trabalho do repositório.

O coordenador abre o menu do projeto e seleciona Workflows. Primeiro, revisa os fluxos de trabalho padrão de fechamento e mesclagem. Se a equipe quiser que os itens recém-adicionados comecem em Todo, o coordenador habilita ou configura esse fluxo de trabalho. Para uma issue fechada fora do projeto, o status deve se tornar Done de acordo com o fluxo de trabalho correspondente. Antes de depender desse comportamento em uma revisão de versão, a equipe testa mudanças representativas com uma issue não crítica.

Suponha que o repositório já tenha centenas de issues e a equipe queira adicionar automaticamente as novas issues de identidade relevantes. O coordenador cria um filtro restrito usando um rótulo dedicado, verifica se o rótulo é aplicado de forma consistente e habilita o fluxo de trabalho de adição automática. Em seguida, a equipe verifica a associação ao projeto depois que algumas issues correspondentes forem incluídas. Se aparecer trabalho sem relação com o projeto, pause o fluxo de trabalho e restrinja o filtro. O arquivamento automático também depende de critérios explícitos; confirme o comportamento pretendido de retenção e visibilidade antes de habilitá-lo.

A sincronização do status das issues merece uma decisão própria. Se a equipe quiser que mover um item entre os status do projeto atualize o status da issue, ela pode habilitar a sincronização na área Workflows. O coordenador explica que as mudanças se propagam conforme ocorrem eventos futuros e valida o mapeamento esperado. Se o Status do projeto for apenas um campo de planejamento interno, mantenha a sincronização desativada para que mover um item não altere inesperadamente o status da issue usado por outros processos do repositório.

A configuração está pronta quando um novo item aparece na visualização correta, recebe um status significativo e pode ser encontrado pelo rótulo ou marco esperado. Revise os resultados da automação durante a triagem normal. Um fluxo de trabalho faz parte das operações, então seu responsável deve saber como editá-lo ou desabilitá-lo quando o processo da equipe mudar.

### Diagnóstico trabalhado: verificar a transição exata da automação do projeto

A equipe de atualização de identidade informa que uma issue continua Em andamento depois que seu pull request é mesclado. Não comece adicionando outro nome de status. Examine os valores do campo de status do projeto, o gatilho e a condição do workflow e a relação entre o item e o pull request avaliada pela automação. Uma regra só pode aplicar o status pretendido se o evento chegar até ela e sua condição corresponder ao item correto do projeto. Compare um exemplo mesclado com um exemplo ainda aberto para identificar qual etapa difere.

Mantenha pequenas e explícitas as convenções de metadados. Rótulos duplicados ou nomes de status quase idênticos dificultam a interpretação de filtros e relatórios. Defina as transições pretendidas com as equipes que as usam e teste a automação com itens representativos antes de aplicá-la amplamente. Um workflow que altera metadados do projeto não prova que a issue subjacente foi concluída; preserve a distinção da equipe entre código mesclado, acompanhamento restante e trabalho finalizado.

:::predict Evidência: uma issue continua Em andamento depois que seu pull request é mesclado. O projeto tem um campo de status, mas a pessoa coordenadora ainda não verificou se o gatilho do workflow foi executado ou se a condição correspondeu à issue vinculada. O que deve ser examinado primeiro?
Confira a execução do workflow ou o histórico da automação, seu gatilho e condição, e o valor atual do status da issue vinculada. Compare o exemplo mesclado com um item representativo em que a transição funcionou. Só então altere a regra; adicionar outro rótulo de status sem localizar a transição perdida pode manter o defeito.
:::

:::warning Erros comuns
- **Criar campos sem ter uma decisão em mente.** Todo campo precisa de um propósito e de uma pessoa claramente responsável pelas atualizações.
- **Usar rótulos e campos personalizados como se fossem intercambiáveis.** Escolha metadados do repositório ou metadados de planejamento do projeto conforme o local em que o valor deve ser usado.
- **Presumir que um marco significa que a versão está pronta.** Ele resume as issues e os pull requests associados, não o trabalho não registrado nem os riscos operacionais.
- **Adicionar itens automaticamente com um filtro amplo.** Restrinja os critérios e verifique quais itens se qualificam antes de confiar nos relatórios do projeto.
- **Habilitar a sincronização de status sem verificar o mapeamento.** A movimentação no projeto pode afetar o status da issue depois que a sincronização é habilitada.
- **Tratar um fluxo de trabalho padrão como uma etapa de aprovação.** As atualizações de status automatizam o acompanhamento; elas não autorizam a implantação nem validam uma mudança.
:::

:::exam-lens Foco no exame
- Diferencie rótulos, marcos, campos do projeto e fluxos de trabalho de acordo com sua finalidade.
- Explique como os fluxos de trabalho integrados atualizam o Status em resposta a eventos.
- Reconheça o comportamento padrão de definir como Done issues fechadas e pull requests mesclados.
- Identifique quando a sincronização do status das issues pode fazer com que mudanças no projeto afetem o estado da issue.
:::

## Resumo

- Use um conjunto pequeno e definido de campos que apoie decisões reais de planejamento.
- Os rótulos classificam o trabalho do repositório, enquanto os marcos o agrupam em torno de uma meta.
- Os fluxos de trabalho do projeto podem automatizar mudanças de status, adição de itens e arquivamento.
- A sincronização do status das issues é separada e deve corresponder ao processo da equipe.
- Verifique os itens resultantes e o comportamento dos status antes de depender da automação.
