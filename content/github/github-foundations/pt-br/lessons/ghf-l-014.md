---
id: ghf-l-014
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.2
lang: pt-br
title: Conecte o trabalho a referências de issues, modelos, filtros e atribuições
summary: Mantenha o trabalho do repositório fácil de encontrar conectando pull requests a issues e adotando práticas consistentes de recebimento,
  pesquisa e atribuição de responsabilidade.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/filtering-and-searching-issues-and-pull-requests
  title: Filtering and searching issues and pull requests (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - filter, sort, and search issues and pull requests
  - issues and pull requests that are assigned to you
- url: https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/configuring-issue-templates-for-your-repository
  title: Configuring issue templates for your repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - issue templates for your repository
  - customize the templates that are available for contributors to use when they open new issues
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/assigning-issues-and-pull-requests-to-other-github-users
  title: Assigning issues and pull requests to other GitHub users (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Assignees clarify who is working on specific issues and pull requests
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
Uma empresa regional de software recebe relatórios de bugs, correções de documentação e solicitações de recursos em um único repositório. A fila de issues contém relatórios incompletos e muitas tarefas sem responsável. Os revisores frequentemente não conseguem identificar qual ticket um pull request aborda, e os engenheiros pesquisam repetidamente a mesma lista à mão. Os responsáveis pela manutenção do repositório querem um recebimento consistente e um caminho claro do relatório à implementação, sem transformar cada recurso de conveniência em um processo rígido.
:::

## O que você precisa saber

### Vincule a alteração ao item de trabalho

Uma issue descreve o trabalho a ser acompanhado. Um pull request (PR) propõe alterações em uma branch para revisão. Vincular os dois permite que um revisor e um responsável pela manutenção posteriormente naveguem entre a solicitação original e a alteração no código. Um PR pode mencionar o número de uma issue em sua descrição ou conversa. Palavras-chave de fechamento compatíveis também podem fechar uma issue mencionada quando o PR é mesclado à branch padrão do repositório. O vínculo documenta uma relação; não garante que a implementação atenda à solicitação.

Uma issue útil tem um título específico, detalhes reproduzíveis quando apropriado e contexto suficiente para avaliar o impacto. O PR deve declarar seu objetivo, descrever as escolhas de implementação relevantes e identificar a validação. Para um PR destinado a resolver uma tarefa, use uma referência explícita de fechamento, como `Fixes #42`. Verifique se o número da issue está correto e se refere ao mesmo repositório ou a um repositório especificado deliberadamente. Uma referência incorreta pode fechar um trabalho sem relação ou deixar a issue pretendida sem solução.

Alguns trabalhos estão relacionados sem serem totalmente concluídos por um PR. Nesse caso, use uma referência normal, como `Related to #42`, na descrição em vez de uma palavra-chave de fechamento. Isso indica o contexto e mantém a issue aberta. As equipes devem distinguir dependência, acompanhamento e resolução na redação. Se um PR abordar várias tarefas, liste cada relação claramente e evite sugerir que uma alteração parcial conclui todos os itens.

### Modelos melhoram o recebimento

Um modelo de issue solicita que as pessoas forneçam informações úteis no momento da criação. Um modelo de bug pode solicitar etapas para reproduzir, comportamento esperado, comportamento real, ambiente e detalhes de diagnóstico seguros. Um modelo de solicitação de recurso pode perguntar sobre o problema do usuário, o resultado proposto e as restrições. Os modelos podem ser configurados em arquivos do repositório ou pelas configurações de modelo compatíveis do repositório. O formulário deve solicitar informações que ajudem na triagem e evitar a coleta de segredos ou dados pessoais desnecessários.

Os modelos padronizam o ponto de partida, não a qualidade do relatório enviado. Quando disponível, os usuários podem escolher uma issue em branco, e um modelo não pode validar todas as afirmações nem garantir uma reprodução completa. Mantenha as instruções curtas, explique por que os dados solicitados são relevantes e forneça instruções para relatórios de segurança confidenciais. Revise os modelos quando o produto ou o processo de suporte mudar. Instruções desatualizadas podem gerar relatórios ruidosos ou direcionar os usuários a etiquetas e fluxos de trabalho obsoletos.

### Filtros e pesquisas salvas reduzem o atrito na fila

O GitHub oferece filtros padrão para visualizações comuns, como itens abertos, itens criados pelo usuário atual, itens atribuídos ao usuário atual e itens em que o usuário foi mencionado. Os filtros restringem uma lista de acordo com campos ou qualificadores de pesquisa. A ordenação altera a ordem de exibição; não altera o status nem a atribuição de responsabilidade da issue. A sintaxe de pesquisa pode combinar condições para encontrar um subconjunto útil de issues e PRs.

Por exemplo, um responsável pela manutenção pode procurar bugs abertos com a etiqueta `bug`, atribuídos a ele ou criados durante uma semana de lançamento. Os termos de pesquisa e qualificadores permitem que o usuário reproduza essa visualização posteriormente. Um filtro pode não mostrar todos os conceitos de negócio no processo da equipe. Se a equipe tiver campos de projeto personalizados, use a visualização de projeto relevante para esses campos. Não trate um resultado de pesquisa vazio como prova de que não existe trabalho relacionado; verifique a ortografia, o escopo do repositório, o estado e as permissões.

### As atribuições indicam a responsabilidade atual

Os responsáveis ajudam a esclarecer quem está trabalhando em uma issue ou PR. A atribuição pode ser útil quando alguém aceitou a tarefa ou deve dar um próximo passo concreto. Ela não equivale a solicitar uma revisão, inscrever-se para receber atualizações ou conceder permissão no repositório. Uma pessoa atribuída a um item não recebe automaticamente autoridade para mesclar código. As permissões do repositório continuam sendo regidas pelo modelo de acesso do repositório ou da organização.

Evite atribuir todos os itens abertos a um único coordenador só para fazer a lista parecer organizada. Isso cria um sinal falso de responsabilidade. As equipes podem deixar trabalhos ainda não triados sem responsável, usar campos de projeto para indicar um status geral da fila ou atribuir um responsável pela triagem cuja responsabilidade seja explícita. Reavalie as atribuições quando as prioridades mudarem. O GitHub aceita vários responsáveis até um limite documentado, mas a equipe deve usar apenas o número necessário para deixar claras as responsabilidades.

| Recurso | Função principal | Pergunta operacional respondida |
|---|---|---|
| Referência de issue em um PR | Vincular a implementação ao trabalho | Qual solicitação esta alteração aborda? |
| Modelo de issue | Coletar informações padronizadas de recebimento | Quais informações quem relata deve fornecer? |
| Filtro ou pesquisa | Encontrar um subconjunto de registros | Quais itens precisam da minha atenção agora? |
| Responsável | Indicar uma pessoa responsável | Quem aceitou o trabalho neste item? |

## Como funciona na prática

Um responsável pela manutenção configura um formulário de relatório de bug com campos para versão, etapas, resultado esperado, resultado real e se a issue pode ser reproduzida com uma configuração mínima. O modelo instrui os usuários a não colar tokens, credenciais ou dados de clientes. Um modelo separado para solicitação de recurso pergunta qual problema resolver e qual fluxo de trabalho é afetado. A equipe testa cada modelo com um relatório de exemplo e revisa qualquer instrução que produza respostas ambíguas.

Quando chega um relatório de bug válido, um responsável pela manutenção verifica se há duplicatas e aplica etiquetas de acordo com a convenção do repositório. Quem relatou fornece uma reprodução segura. Um engenheiro concorda em assumir a correção e recebe a atribuição. O engenheiro cria uma branch e abre um PR com um teste. No corpo do PR, `Fixes #42` vincula a alteração ao ticket. O revisor confirma que `#42` é a issue pretendida, verifica o diff e as evidências de teste e solicita alterações se a implementação estiver incompleta. Se o código for mesclado à branch padrão, a issue poderá ser fechada por meio dessa palavra-chave compatível. Se o PR for abandonado, a equipe reavalia a issue em vez de presumir que foi resolvida.

Na triagem diária, um responsável pela manutenção abre a visualização Issues do repositório e aplica um filtro para itens abertos atribuídos a ele. Para encontrar todos os relatórios de bug abertos, pode pesquisar usando um qualificador de etiqueta, por exemplo `is:issue is:open label:bug`. A disponibilidade dos qualificadores e os resultados dependem dos dados e das permissões do repositório. Se uma equipe usar um projeto para acompanhar prioridades ou lançamentos, o responsável pela manutenção muda para a visualização desse projeto para consultar esses campos, em vez de presumir que os filtros comuns de issues representem todo o plano.

Use uma regra operacional breve: crie uma issue para o trabalho, adicione uma referência ao PR, atribua somente a quem aceitou a responsabilidade e use filtros para a próxima ação de triagem. Essa regra deixa a fila clara e permite que as equipes adaptem etiquetas e fluxos de trabalho de projetos. Revise os registros vinculados durante a transferência de responsabilidade para manter o ticket, a revisão de código e o status resultante consistentes.

### Verifique a relação após a mesclagem

Após a mesclagem, confirme que a issue pretendida mudou de estado e que o PR mostra a branch base esperada. Se um PR tiver como destino uma branch de lançamento em vez da branch padrão, não presuma que o comportamento de fechamento será igual ao de um PR mesclado à branch padrão. Quando uma tarefa permanecer parcialmente concluída, crie uma issue de acompanhamento e faça referência ao contexto original. Isso mantém o fechamento significativo para pesquisas e auditorias futuras.

:::predict Uma issue foi atribuída a Priya, mas o revisor não consegue saber qual alteração proposta a atende. O que a pessoa autora deve acrescentar ao pull request?
Faça referência à issue no pull request e explique quais critérios de aceitação a alteração cobre. A atribuição identifica uma pessoa responsável, mas não identifica a implementação.
:::

```oca-lab
{
  "id": "ghf-014-review",
  "type": "branch",
  "title": "Vincular uma correção a um relato",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Três relatos de issue trazem detalhes diferentes sobre a mesma falha. O que pode melhorar a coleta futura?",
      "choices": [
        {
          "label": "Atribua todas as issues à mesma pessoa sem alterar o formulário.",
          "verdict": "avoid",
          "outcome": "Os relatos ainda podem omitir detalhes essenciais.",
          "explain": "A atribuição de responsabilidade não fornece dados de reprodução ausentes."
        },
        {
          "label": "Adicione um modelo que solicite a versão afetada, as etapas de reprodução e o resultado observado.",
          "verdict": "best",
          "outcome": "Relatos futuros solicitarão detalhes comparáveis.",
          "explain": "Um modelo pode pedir evidências no momento em que o colaborador abre um relato.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Uma correção proposta resolve apenas uma das duas tarefas restantes na issue. Como a pessoa autora deve descrevê-la?",
      "choices": [
        {
          "label": "Use uma palavra-chave de encerramento e descreva a issue inteira como resolvida.",
          "verdict": "avoid",
          "outcome": "A tarefa restante corre o risco de desaparecer do acompanhamento ativo.",
          "explain": "A alteração proposta cobre apenas parte do trabalho declarado."
        },
        {
          "label": "Vincule a issue e informe qual tarefa continua aberta.",
          "verdict": "best",
          "outcome": "Os revisores conseguem distinguir progresso de conclusão.",
          "explain": "Uma referência dá contexto sem alegar que todos os requisitos foram concluídos."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Usar uma palavra-chave de fechamento para uma dependência.** Use uma referência simples quando a issue precisar permanecer aberta.
- **Presumir que o vínculo verifica a correção.** Revise separadamente o resultado solicitado, o diff e a validação.
- **Criar modelos longos demais.** Solicite somente informações que alterem a triagem ou a investigação.
- **Atribuir o trabalho antes que alguém o aceite.** Mantenha o recebimento sem responsável ou designe um responsável pela triagem com escopo claramente definido.
- **Confundir filtros com alterações de status.** A pesquisa e a ordenação alteram a visualização, não o estado subjacente do trabalho.
- **Tratar uma referência de PR como concessão de permissão.** As regras de acesso ao repositório determinam quem pode revisar ou mesclar.
:::

:::exam-lens Foco do exame
- Explique como um PR pode fazer referência a uma issue ou fechá-la.
- Associe os modelos ao recebimento consistente de issues e os filtros à localização de registros relevantes.
- Diferencie um responsável de um revisor, assinante ou colaborador com permissão.
- Reconheça que os resultados da pesquisa dependem da consulta e do escopo do repositório.
:::

## Resumo

- Vincule a implementação à issue que ela aborda e use palavras-chave de fechamento somente quando o trabalho resolver essa issue.
- Os modelos coletam informações padronizadas, mas não garantem relatórios precisos.
- Os filtros e a pesquisa tornam repetíveis as visualizações comuns da fila.
- As atribuições indicam responsabilidade e não concedem permissões no repositório.
- Revise os vínculos e o status após uma mesclagem ou um PR abandonado.
