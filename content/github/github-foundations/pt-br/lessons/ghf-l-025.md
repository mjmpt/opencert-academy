---
exam: github-foundations
lang: pt-br
id: ghf-l-025
title: Leia os insights do projeto como evidências operacionais
summary: Crie e interprete gráficos atuais e históricos para acompanhar o progresso do projeto e localizar gargalos.
---

## Cenário

Uma equipe regional de software não atingiu duas metas de lançamento, e seu diretor pergunta se a causa é o aumento do escopo ou a lentidão nas revisões. A equipe acompanha issues e pull requests em um GitHub Project, mas a visualização de quadro mostra apenas a fila atual. Você vai configurar gráficos úteis, explicar o que os dados deles podem comprovar e identificar o que ainda exige uma conversa com a equipe.

## O que você precisa saber

### Os insights do projeto resumem os itens do projeto

Os insights do GitHub Projects permitem que quem visualiza o projeto crie gráficos a partir dos itens desse projeto. Um gráfico pode facilitar a comparação de um campo como responsável, status, iteração, rótulo ou estimativa numérica. O projeto continua contendo os registros de trabalho subjacentes. Um gráfico é uma visualização desses registros, não uma fonte de verdade separada nem uma medição de toda atividade na organização de engenharia.

Comece com uma pergunta. “Quantos itens abertos estão atribuídos a cada equipe?” sugere um gráfico atual agrupado por responsável ou pelo campo da equipe, com um filtro para status aberto. “O trabalho concluído está acompanhando o trabalho recebido?” pede uma visualização histórica ao longo do tempo. Escolher um gráfico antes de definir a pergunta costuma produzir resultados atraentes, mas irrelevantes.

### Gráficos atuais e históricos respondem a perguntas diferentes

Gráficos atuais mostram os dados atuais dos itens do projeto. Eles podem agrupar os itens atuais por campos e aplicar filtros. Por exemplo, um gráfico pode mostrar issues por iteração e empilhá-las por rótulo. O gráfico reflete os valores atuais desses itens. Se uma issue passar para outra iteração, o gráfico atual mudará com ela. Isso é útil para conversas sobre capacidade e alocação, mas não preserva a atribuição anterior como uma série temporal.

Gráficos históricos mostram mudanças no estado dos itens ao longo do tempo. O GitHub documenta estados que incluem aberto, concluído, pull requests fechados e não planejado. Um gráfico burn up pode mostrar o trabalho concluído e o trabalho restante durante um período. Gráficos históricos ajudam a responder se o volume de conclusões está aumentando ou se o trabalho aberto está se acumulando. Uma tendência é uma evidência para investigação, não uma prova da causa da tendência.

### Os campos determinam o que um gráfico pode dizer

Os campos do projeto moldam a análise. Um campo de status precisa ter valores consistentes se a equipe quiser um gráfico de status útil. Campos de iteração tornam os períodos de trabalho visíveis. Rótulos podem agrupar o trabalho por categoria, desde que a equipe os aplique de forma consistente. Campos numéricos podem ser agregados com operações como soma, média, mínimo ou máximo quando a configuração do gráfico oferece suporte a elas. Essas operações têm significados diferentes. Somar estimativas pode descrever o total de trabalho estimado, enquanto uma média pode ocultar um pequeno número de itens excepcionalmente grandes.

Os filtros restringem os dados do gráfico. Um filtro por rótulo pode isolar o trabalho de segurança; um filtro por responsável pode se concentrar em um rodízio de suporte. Os filtros também restringem a conclusão. Um gráfico filtrado para uma única iteração não pode sustentar uma conclusão sobre todo o roadmap. Ao compartilhar um gráfico em uma revisão, registre as condições do filtro para que o público entenda seu escopo.

### A visibilidade e os limites dos dados são importantes

Os gráficos salvos ficam disponíveis para as pessoas que podem visualizar o projeto. Trate um gráfico como informação do projeto e verifique a visibilidade do projeto antes de compartilhá-lo fora do público a que se destina. Os insights não acompanham itens arquivados ou excluídos. Se uma equipe arquivar o trabalho concluído de forma agressiva, o projeto atual talvez já não contenha os registros necessários para uma análise histórica ou de conclusão. Decida como o ciclo de vida do projeto deve preservar as evidências antes de confiar nos gráficos para uma métrica de longo prazo.

Os gráficos também herdam a qualidade dos dados que os alimentam. Estimativas ausentes, rótulos inconsistentes, valores de status desatualizados e itens mantidos fora do projeto podem distorcer uma conclusão. Um gráfico não pode mostrar trabalho que nunca foi adicionado ao projeto. Antes de comparar equipes, confirme que elas usam os mesmos campos do projeto e as mesmas convenções de fluxo de trabalho.

### Comparação

| Abordagem do gráfico | Melhor pergunta | Principal limitação |
|---|---|---|
| Gráfico atual por responsável | Quem é responsável pela fila atual? | Não mostra a responsabilidade anterior |
| Gráfico atual por iteração | Que trabalho está atribuído a cada período? | Depende de atribuições de iteração consistentes |
| Gráfico histórico burn up | Como os itens abertos e concluídos estão mudando ao longo do tempo? | Mostra a tendência, não o motivo dela |
| Gráfico filtrado por rótulo | Quanto trabalho visível tem um rótulo escolhido? | Não inclui itens sem o rótulo |

## Como funciona na prática

A equipe de lançamento quer uma revisão semanal com duas perguntas: quanto trabalho está atribuído à próxima iteração e se as conclusões estão acompanhando o trabalho recebido. Primeiro, confirme que todas as issues e os pull requests do lançamento estão incluídos no projeto. Verifique se o projeto usa um campo de status mantido e se os valores de iteração têm um limite de tempo claro. Peça à equipe que aplique o rótulo `release-blocker` de forma consistente, pois um gráfico não consegue inferir esse significado pelo título de uma issue.

Abra o projeto e escolha Insights nos controles do projeto no canto superior direito. Selecione um gráfico existente ou crie um gráfico para a fila atual. Na configuração do gráfico, escolha um layout adequado à comparação. Defina o eixo X como Iteração e agrupe por Status se a equipe precisar distinguir o trabalho planejado, ativo e concluído. Adicione um filtro para o rótulo de lançamento somente se a pergunta tratar especificamente do trabalho com esse rótulo. Salve o gráfico com um título que indique seu escopo, como “Itens de lançamento por iteração e status”.

Para a segunda pergunta, configure um gráfico histórico. Defina o eixo X como Tempo e selecione um layout de gráfico histórico, como a visualização burn up. Revise o intervalo de tempo do projeto e as categorias de estado exibidas. A equipe pode comparar como o trabalho aberto e concluído mudou durante o período de lançamento. Se a tendência mudar depois de uma alteração na política de revisão, esse momento pode justificar uma análise mais detalhada, mas não comprova que a política causou a mudança.

Na revisão, o diretor vê que o número de itens concluídos aumentou enquanto a fila aberta também cresceu. O gráfico dá suporte a uma pergunta de acompanhamento precisa: compare o volume de trabalho recebido, o tempo de espera por revisão e a capacidade da equipe para o mesmo período. Essas medições podem exigir campos adicionais, visualizações salvas ou um sistema operacional separado. Não chame o gráfico de “gargalo de revisão” a menos que ele meça diretamente o atraso na revisão.

Mantenha a configuração do gráfico reproduzível. Anote o projeto, o intervalo de tempo, os filtros, o eixo, o agrupamento e a agregação. Quando um gráfico mudar depois que a equipe atualizar o fluxo de trabalho, registre essa mudança. Se um item for arquivado ou excluído, lembre-se de que os insights não o acompanham. Retenha os registros do projeto de acordo com as necessidades de geração de relatórios da equipe, em vez de presumir que um gráfico preserva todos os itens anteriores.

## Armadilhas comuns

- **Tratar um gráfico atual como histórico.** Gráficos atuais refletem os campos atuais; use um gráfico histórico para mudanças ao longo do tempo.
- **Interpretar correlação como causa.** Uma tendência sugere uma pergunta a investigar, não uma explicação.
- **Ignorar os filtros ao apresentar resultados.** Informe o filtro e o período para que os revisores possam avaliar o escopo.
- **Comparar equipes inconsistentes.** Alinhe os valores dos campos, os rótulos e a inclusão de itens antes de comparar resultados.
- **Presumir que itens arquivados continuam nos insights.** Planeje a retenção e o arquivamento de acordo com as evidências de que o projeto precisa.

## Foco do exame

- Diferencie gráficos atuais de gráficos históricos pela pergunta que cada um responde.
- Escolha campos, filtros e layouts de gráfico que correspondam à pergunta sobre o projeto.
- Explique por que os resultados do gráfico dependem de dados completos e consistentes do projeto.
- Interprete uma tendência como evidência para investigação, não como prova de uma causa.

## Resumo

- Os insights do projeto visualizam itens já adicionados a um projeto.
- Gráficos atuais descrevem os valores atuais dos itens; gráficos históricos mostram mudanças de estado ao longo do tempo.
- Os filtros e a qualidade dos campos limitam o escopo e a confiabilidade de um gráfico.
- Os insights não acompanham itens arquivados ou excluídos.
- Um gráfico ajuda a direcionar a investigação, mas não explica a causa por si só.
