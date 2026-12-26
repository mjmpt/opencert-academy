---
id: ghf-l-022
exam: github-foundations
objective_ids:
- ghf-5.1
lang: pt-br
title: Escolha um layout de Projects adequado à decisão em questão
summary: Combine as visualizações de tabela, quadro e roteiro com a questão de planejamento, mantendo um conjunto compartilhado de itens de trabalho.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects
  title: About Projects (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - adaptable table, board, and roadmap
  - high-density table layout
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/customizing-views-in-your-project
  title: Customizing views in your project (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - kanban board
  - timeline-style roadmap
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
Uma equipe regional de software para saúde está preparando uma versão trimestral. Os engenheiros precisam de uma fila compacta de issues, a pessoa responsável pela entrega quer ver o trabalho avançar pela revisão, e a diretoria precisa de uma visualização da versão orientada por datas. A equipe tem um projeto com as mesmas issues e pull requests, mas cada grupo precisa de uma maneira diferente de analisá-los.
:::

## O que você precisa saber

### Um projeto é uma superfície compartilhada de planejamento

O GitHub Projects é uma ferramenta flexível para planejar e acompanhar o trabalho. Um projeto pode conter referências a issues e pull requests de repositórios do GitHub, além de issues de rascunho criadas diretamente no projeto. Suas visualizações apresentam esse trabalho de maneiras diferentes. Uma visualização muda como a equipe vê e agrupa os itens. Ela não cria uma cópia separada de cada issue para cada público.

Os dados do projeto podem incluir metadados integrados das issues e campos personalizados. As equipes podem acompanhar status, prioridade, data-alvo, iteração ou uma breve nota operacional. Um projeto pode salvar várias visualizações, cada uma com seu próprio layout e filtros. Isso permite oferecer ao grupo de triagem uma visualização do backlog e manter uma visualização separada da versão para planejamento. As alterações nas informações de issues vinculadas podem ser sincronizadas com o projeto, e as edições feitas pelo projeto podem se refletir na issue.

Esse modelo compartilhado é importante durante as transferências de responsabilidade. Se um engenheiro atualizar o status de uma issue, uma visualização que agrupa por status poderá mostrar a nova posição. Um quadro não é um segundo banco de dados de fluxo de trabalho. Trate o item e seus campos como o registro do trabalho, e as visualizações como janelas úteis para esse registro.

### Tabela, quadro e roteiro respondem a perguntas diferentes

Uma tabela é uma grade com alta densidade de informações. Ela é útil quando alguém precisa examinar muitos itens e comparar campos como status, responsável, rótulo, prioridade e data. Ela se parece com uma planilha, mas suas linhas são itens do projeto conectados ao trabalho no GitHub. Funciona bem para triagem, filtragem de um backlog ou verificação de que uma issue tem responsável.

Um quadro organiza os itens em colunas. Uma equipe costuma agrupar as colunas por um campo de status, como Backlog, Pronto, Em andamento e Concluído. Isso oferece uma visão rápida do fluxo e facilita identificar etapas bloqueadas ou sobrecarregadas. Um quadro enfatiza a movimentação entre grupos. É menos adequado que uma tabela quando alguém precisa comparar muitos campos independentes em uma lista extensa.

Um roteiro apresenta os itens em uma linha do tempo. Ele é útil quando a pergunta é como o trabalho planejado se relaciona com datas-alvo ou janelas de lançamento. Pode ajudar a identificar sobreposições e problemas de sequenciamento, mas uma data-alvo é um valor de planejamento, não uma prova de que o trabalho está concluído ou de que uma dependência foi atendida. Mantenha a issue e o status subjacentes atualizados.

| Layout | Melhor uso | Pergunta típica da revisão |
|---|---|---|
| Tabela | Análise detalhada e filtragem | Quais issues urgentes não têm responsável? |
| Quadro | Visibilidade do fluxo de trabalho e das etapas | Onde o trabalho está se acumulando? |
| Roteiro | Planejamento orientado por datas | Quais trabalhos estão planejados para cada janela de lançamento? |

### As visualizações podem ser adaptadas sem dividir o trabalho

As visualizações do projeto podem filtrar, classificar, agrupar e exibir campos selecionados. Uma equipe pode salvar uma visualização da versão que filtre por um marco ou trimestre-alvo, mantendo uma visualização geral do backlog para a triagem diária. A visualização salva pode receber um nome que indique sua finalidade para que os colegas saibam a que pergunta ela responde. Evite criar um novo projeto para cada reunião quando um projeto compartilhado e visualizações com nomes claros forem suficientes.

A visualização deve mostrar as informações necessárias para uma decisão. Um quadro agrupado por status só é útil se os status tiverem significados claros e a equipe os atualizar. Um roteiro com datas pelas quais ninguém é responsável pode gerar falsa confiança. Uma tabela com muitos campos personalizados pode ser difícil de analisar. Escolha um pequeno conjunto de campos e um filtro claro, depois ajuste quando os usuários não conseguirem responder à pergunta pretendida.

Os Projects também podem exibir gráficos por meio de insights. Os gráficos usam os itens do projeto como dados de origem e podem ser filtrados e personalizados. Eles podem resumir o plano atual, mas refletem a qualidade dos dados dos itens. Se as equipes deixarem issues desatualizadas no projeto ou usarem status inconsistentes, um gráfico bem apresentado ainda mostrará um progresso enganoso.

## Como funciona na prática

A pessoa responsável pela versão começa com um projeto que contém issues e pull requests do repositório para uma versão trimestral. Primeiro, cria ou abre uma visualização de tabela e verifica se os campos relevantes dos itens estão visíveis. Um filtro limita a visualização ao trabalho da versão. A classificação por prioridade coloca o trabalho urgente no topo, enquanto o campo de responsável revela lacunas de atribuição. Essa é a melhor visualização para uma reunião de triagem em que os participantes precisam examinar e comparar registros.

Em seguida, a pessoa responsável pela entrega cria uma visualização de quadro para o mesmo projeto e agrupa os itens por Status. A equipe revisa as colunas e concorda sobre o significado de cada status. Uma issue em Pronto significa que os detalhes de aceitação estão claros e alguém pode começar. Em andamento significa que o trabalho está ativo. Em revisão significa que uma alteração aguarda revisão. Concluído é reservado para trabalhos finalizados. Esses significados são acordos locais de trabalho, portanto a descrição do projeto ou a documentação da equipe deve explicá-los.

Por fim, a pessoa responsável adiciona uma visualização de roteiro para a conversa de planejamento da versão. Os itens com datas aparecem na linha do tempo. A equipe procura vários itens grandes de trabalho atribuídos à mesma janela e avalia se o cronograma é plausível. Uma data no roteiro é uma previsão. A pessoa responsável registra explicitamente a incerteza em um campo ou atualização de status, em vez de apresentar a data como um compromisso garantido pelo sistema.

A pessoa responsável pode navegar até o projeto, abrir o menu de visualizações, escolher um layout e configurar os campos e agrupamentos da visualização. Os rótulos exatos dos menus podem mudar à medida que o GitHub evolui, então concentre-se na operação: criar uma visualização, selecionar o layout, escolher os campos e aplicar filtros úteis. Salve a visualização com um nome como “Triagem da versão” ou “Roteiro trimestral”. Compartilhe-a com a equipe para que outros integrantes acessem a mesma perspectiva configurada.

Por exemplo, a tabela pode exibir este instantâneo operacional:

| Item | Status | Prioridade | Responsável | Data-alvo |
|---|---|---|---|---|
| Rotacionar chave de assinatura | Pronto | Alta | Não atribuído | 2026-12-18 |
| Atualizar cliente da API | Em andamento | Média | A. Chen | 2026-12-22 |
| Atualizar manual de operações | Em revisão | Baixa | R. Singh | 2026-12-20 |

A primeira linha revela um problema na transferência de responsabilidade: um trabalho de alta prioridade não tem responsável. O quadro ajuda a equipe a discutir a capacidade por etapa. O roteiro ajuda a pessoa responsável a avaliar se a rotação da chave e a atualização da API podem compartilhar com segurança uma janela de alteração. Cada visualização apoia uma decisão distinta usando os mesmos itens vinculados.

### Diagnóstico trabalhado: fazer cada visualização responder a uma pergunta específica

Use a pergunta do responsável pelo lançamento para escolher o layout. Para localizar itens de alta prioridade sem responsável, uma tabela mostra prioridade e pessoa atribuída ao mesmo tempo, facilitando a leitura e a filtragem. Para discutir onde o trabalho está se acumulando, um quadro agrupado pelo campo de status da equipe torna visível a movimentação entre etapas. Para examinar datas planejadas e janelas de lançamento, um roteiro mostra os itens em uma linha do tempo. São visualizações dos mesmos itens compartilhados do projeto, não cópias separadas do trabalho.

Uma data no roteiro é um valor de planejamento, não prova de que uma dependência foi concluída nem garantia de entrega. Antes da revisão, confirme o significado dos status e mantenha atualizados os campos das issues vinculadas. Se uma visualização não responder à pergunta pretendida, ajuste seus campos ou filtros em vez de criar registros de trabalho duplicados. Salve um nome que indique a finalidade para que os colegas saibam qual decisão a visualização apoia.

:::predict Evidência: a reunião de triagem precisa localizar issues de alta prioridade sem responsável, enquanto a conversa de lançamento deve identificar vários itens grandes planejados para a mesma janela de datas. Quais visualizações atendem melhor a essas duas decisões?
Use uma tabela que mostre e ordene prioridade e pessoa atribuída para expor lacunas de responsabilidade. Use um roteiro para a conversa de lançamento orientada a datas. Um quadro pode mostrar etapas do fluxo de trabalho, mas não substitui a comparação densa de campos da tabela nem a linha do tempo do roteiro.
:::

```oca-lab
{
  "id": "ghf-022-project-view-choice",
  "type": "branch",
  "title": "Escolher visualizações do projeto para triagem e planejamento",
  "prompt": "Reunião de lançamento sintética: o grupo de triagem precisa localizar issues de alta prioridade sem responsável. A diretoria precisa ver quais itens grandes compartilham uma janela de data-alvo. Os dois grupos trabalham com os mesmos itens vinculados do projeto. Escolha uma visualização para cada decisão.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Qual visualização expõe melhor lacunas urgentes de responsabilidade?",
      "choices": [
        {
          "label": "Uma tabela que mostre prioridade e pessoa atribuída, ordenada ou filtrada para itens de alta prioridade sem responsável.",
          "verdict": "best",
          "outcome": "A tabela mostra os dois campos juntos para leitura e filtragem detalhadas.",
          "explain": "Use uma visualização que coloque os campos da decisão lado a lado.",
          "next": "second"
        },
        {
          "label": "Um roteiro com datas, mas sem o campo de pessoa atribuída.",
          "verdict": "avoid",
          "outcome": "A linha do tempo não responde quais itens urgentes estão sem responsável.",
          "explain": "Associe o layout à pergunta."
        }
      ]
    },
    "second": {
      "prompt": "Qual visualização atende melhor à conversa da diretoria sobre a janela de datas?",
      "choices": [
        {
          "label": "Outra tabela ordenada apenas por prioridade.",
          "verdict": "avoid",
          "outcome": "Isso não mostra como o trabalho planejado se sobrepõe na linha do tempo.",
          "explain": "Use uma visualização orientada a datas para planejar a janela de lançamento."
        },
        {
          "label": "Um roteiro que mostre itens em relação às datas-alvo.",
          "verdict": "best",
          "outcome": "A linha do tempo revela sobreposições para discussão, mas as datas continuam sendo valores de planejamento.",
          "explain": "Um roteiro não garante conclusão nem prontidão das dependências."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar uma visualização como uma lista de tarefas separada.** As visualizações exibem itens do projeto. Mantenha a issue ou o pull request de origem atualizado para que todas as perspectivas estejam alinhadas.
- **Escolher um quadro para todas as perguntas.** Um quadro é indicado para visualizar o fluxo, enquanto uma tabela é melhor para examinar muitos campos e um roteiro para datas.
- **Interpretar uma data do roteiro como garantia.** As datas expressam um plano. Confirme dependências, responsáveis e riscos separadamente.
- **Criar visualizações sem especificar o público.** Dê a cada visualização salva um nome que indique sua finalidade e remova os campos que não ajudam aquele público a decidir.
- **Confiar em um gráfico criado com registros desatualizados.** Revise o escopo dos itens e a consistência dos campos antes de apresentar os insights do projeto.
:::

:::exam-lens Foco no exame
- Selecione uma tabela quando a tarefa exigir revisão detalhada, classificação ou comparação dos campos dos itens.
- Selecione um quadro quando a equipe precisar de uma visualização dos estágios do fluxo de trabalho.
- Selecione um roteiro quando a questão de planejamento se concentrar em datas e sequenciamento.
- Explique que várias visualizações podem apresentar o trabalho compartilhado do projeto por diferentes ângulos.
:::

## Resumo

- O GitHub Projects conecta visualizações de planejamento a issues, pull requests e campos do projeto.
- Os layouts de tabela, quadro e roteiro apoiam decisões diferentes.
- As visualizações salvas podem filtrar e organizar o trabalho compartilhado sem duplicá-lo.
- Datas e gráficos só são úteis quando os registros subjacentes permanecem precisos.
- Combine o layout com a questão imediata de planejamento do público.
