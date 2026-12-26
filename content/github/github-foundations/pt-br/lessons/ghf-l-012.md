---
id: ghf-l-012
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.5
lang: pt-br
title: Mantenha um repositório utilizável à medida que ele muda
summary: Mantenha uma superfície de colaboração clara e segura.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
  title: Archiving repositories (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can archive a repository to make it read-only for all users
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can make an existing repository a template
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
Um grupo de ciência de dados concluiu um projeto-piloto e está se preparando para transferir seu repositório à equipe central de engenharia. O projeto ainda tem problemas em aberto, instruções de configuração desatualizadas e uma ramificação que não deve mais receber alterações. A equipe precisa preservar o histórico útil, esclarecer a responsabilidade e evitar tornar um projeto ativo somente leitura por engano.
:::

## O que você precisa saber

### A manutenção é uma tarefa operacional recorrente

A manutenção de um repositório envolve mais do que remover arquivos antigos. Inclui responsabilidade clara, informações atuais de configuração e suporte, problemas que permitam tomar providências, acesso apropriado e uma decisão sobre a continuidade do desenvolvimento. Um repositório que continua visível, mas não tem um responsável conhecido, gera incerteza para os usuários. Uma revisão de manutenção deve identificar uma equipe responsável, a ramificação ou versão com suporte e como os usuários podem relatar problemas.

Boas práticas de manutenção dependem da finalidade do repositório. Um repositório de modelo deve ter escopo claro e conteúdo inicial que possa ser copiado com segurança. A equipe deve revisar os arquivos do modelo quando o processo de compilação ou a linha de base de segurança mudar. Um repositório com configuração reutilizável deve evitar instruções desatualizadas que incentivem padrões inseguros. Antes de arquivar um projeto concluído, atualize o README e a descrição e encerre ou resolva problemas e solicitações de pull, quando apropriado.

### Modelos, forks e repositórios ativos são diferentes

Um repositório de modelo oferece um ponto de partida para criar novos repositórios com uma estrutura conhecida. É útil quando as equipes precisam de um conjunto consistente de pastas, fluxos de trabalho e documentação. Um fork é uma cópia separada conectada a um repositório upstream, geralmente usada para propor contribuições ou experimentar de forma independente. Um repositório ativo comum é o local oficial onde seus responsáveis gerenciam o trabalho em andamento. Essas são relações diferentes e devem ser escolhidas intencionalmente.

Um modelo não é um mecanismo de sincronização. Alterações no modelo original não atualizam automaticamente os repositórios criados anteriormente a partir dele. Um fork também não equivale automaticamente a um modelo: ele mantém uma relação com um projeto upstream e é geralmente usado em fluxos de trabalho de contribuição. Documente qual repositório é responsável pelas versões e qual local recebe alterações.

### Arquive somente quando a intenção for torná-lo somente leitura

Arquivar um repositório torna-o somente leitura para todos os usuários e indica que ele não recebe mais manutenção ativa. Depois de arquivado, seu código, problemas, solicitações de pull, rótulos, marcos, projetos, wiki, versões, commits, tags, ramificações, reações, alertas da verificação de código, comentários e permissões tornam-se somente leitura. Colaboradores com acesso podem apenas criar forks ou adicionar estrelas ao projeto. Não é possível adicionar ou remover colaboradores ou equipes enquanto ele estiver arquivado. Para fazer alterações, primeiro é necessário desarquivá-lo.

Antes de arquivar, o GitHub recomenda encerrar problemas e solicitações de pull e atualizar o README e a descrição do repositório. Essa etapa também serve para comunicar informações, além de organizar o repositório. Informe aos usuários se existe uma substituição, se o software continuará disponível e para onde devem ser enviados os relatos de segurança. Arquivar não significa excluir. Os usuários ainda podem pesquisar repositórios arquivados, problemas e solicitações de pull.

A decisão deve levar em conta obrigações e dependências. Se os consumidores ainda precisarem de versões ou suporte, uma transferência ou um modo de manutenção pode ser mais adequado. Se o repositório contiver um modelo reutilizável, certifique-se de que os usuários entendam sua situação antes de arquivá-lo. Se a decisão puder ser revertida, registre quem pode desarquivá-lo e como uma solicitação de alteração será tratada.

### Selecione a ação que corresponda à intenção

| Necessidade | Abordagem adequada | Limitação importante |
|---|---|---|
| Iniciar um projeto novo com arquivos padrão | Usar um repositório de modelo | As cópias existentes não são sincronizadas |
| Contribuir para um projeto upstream | Criar um fork e propor uma alteração | O fork é uma cópia separada com suas próprias alterações |
| Continuar o desenvolvimento ativo | Manter ativo o repositório oficial | Manter a responsabilidade, o acesso e o processo de revisão |
| Preservar um projeto concluído como registro | Arquivar após os avisos e a limpeza | O conteúdo e as configurações do repositório tornam-se somente leitura |
| Retomar o trabalho em um arquivo | Desarquivar pelas configurações do repositório | Confirmar primeiro a responsabilidade e o acesso pretendido |

## Como funciona na prática

O grupo de ciência de dados primeiro verifica se a equipe central de engenharia fará a manutenção do projeto-piloto. A equipe aceita a responsabilidade e identifica o repositório como a futura fonte de versões. Antes da transferência, o grupo atualiza o README com a versão com suporte, as etapas de configuração, as limitações conhecidas e o novo canal de contato. A equipe revisa os problemas e as solicitações de pull em aberto com seus responsáveis, em vez de encerrá-los sem explicação.

Em seguida, a equipe verifica se o projeto-piloto deve se tornar um modelo. Ele contém uma estrutura genérica de projeto e arquivos de fluxo de trabalho aprovados, então a engenharia cria um modelo separado, mantido pela equipe, após remover dados específicos do projeto e segredos. A equipe valida que o fluxo de trabalho do modelo não presume acesso aos ambientes do projeto-piloto original. Novos projetos podem usar o modelo, enquanto os projetos existentes continuam sendo cópias independentes que precisam de suas próprias atualizações.

O repositório antigo do projeto-piloto contém notebooks experimentais que devem continuar disponíveis para auditoria, mas não devem mais aceitar alterações. A equipe confirma que não há compromissos de suporte pendentes, atualiza o README e a descrição com o local substituto e a situação e encerra ou transfere o trabalho pendente com observações claras. Um administrador navega até **Settings** do repositório, abre **Danger Zone**, seleciona **Archive this repository**, lê os avisos, digita o nome do repositório e confirma a ação.

Após arquivar, a equipe testa o resultado visível para o usuário acessando o repositório como um colaborador comum. O conteúdo continua legível, mas não é possível editá-lo. Se surgir posteriormente uma correção necessária, um administrador deve primeiro desarquivar o repositório, fazer a alteração aprovada e então decidir se deve arquivá-lo novamente. A equipe não promete que os colaboradores poderão alterar permissões ou adicionar colaboradores enquanto ele permanecer arquivado.

### Mantenha os limites claros após a transferência

A equipe central registra qual local é oficial e quem é responsável pelos relatos de segurança. Periodicamente, ela revisa se o modelo ainda reflete as práticas atuais de compilação e acesso. Se houver um link para o repositório original em um painel, o responsável pelo painel atualiza o link para apontar ao substituto. Essas pequenas etapas de acompanhamento evitam que os usuários encontrem um arquivo preservado e o confundam com o projeto mantido ativamente.

Em um repositório ativo, a manutenção inclui revisar as permissões e as verificações obrigatórias quando a responsabilidade muda. Remova o acesso somente pelo processo normal da organização e preserve o contexto de auditoria necessário. Mantenha os modelos de problemas e as instruções de contribuição alinhados às expectativas atuais de suporte. Um repositório pode permitir gravação tecnicamente e ainda assim ser mal mantido se as solicitações não forem triadas. O objetivo é deixar clara a situação e o caminho para tomar providências.

:::predict Um repositório aposentado precisa continuar disponível para consulta histórica. Um projeto sucessor já aceita novas contribuições. O que o responsável deve verificar antes de arquivar o original?
Confirme que nenhum trabalho restante exige gravações, transfira ou resolva tarefas abertas e encaminhe os leitores ao sucessor. Verifique se tornar o original somente leitura está de acordo com o plano de retenção.
:::

```oca-lab
{
  "id": "ghf-012-review",
  "type": "branch",
  "title": "Aposentar um projeto com segurança",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A biblioteca antiga receberá uma última correção na próxima semana. Depois disso, a equipe quer manter um registro somente leitura. Quando o responsável deve arquivá-la?",
      "choices": [
        {
          "label": "Conclua e verifique a última correção antes de arquivar.",
          "verdict": "best",
          "outcome": "A alteração planejada ainda pode passar por revisão.",
          "explain": "O arquivamento torna o repositório somente leitura enquanto ele permanecer arquivado.",
          "next": "second"
        },
        {
          "label": "Arquive agora e espere que os colaboradores mesclem a correção normalmente.",
          "verdict": "avoid",
          "outcome": "A mesclagem planejada não pode prosseguir como esperado.",
          "explain": "O estado somente leitura entra em conflito com a atualização pendente."
        }
      ]
    },
    "second": {
      "prompt": "A correção foi publicada. Os usuários ainda chegam por favoritos antigos. Qual etapa de transição os ajuda a encontrar suporte?",
      "choices": [
        {
          "label": "Atualize o README antigo com o projeto substituto e o canal de suporte antes de arquivar.",
          "verdict": "best",
          "outcome": "Leitores que chegam pelos favoritos têm um destino claro.",
          "explain": "A visão geral mantida pode explicar para onde foi a manutenção ativa."
        },
        {
          "label": "Exclua o projeto antigo e confie que os usuários encontrarão um substituto.",
          "verdict": "avoid",
          "outcome": "Links históricos perdem o destino pretendido.",
          "explain": "A exclusão entra em conflito com o requisito de manter o registro."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Arquivar para ocultar um projeto inacabado.** Resolva a responsabilidade e comunique a situação antes de torná-lo somente leitura.
- **Presumir que arquivar significa excluir.** Os repositórios arquivados continuam pesquisáveis e preservam seu conteúdo.
- **Esperar que um modelo atualize cópias existentes.** Planeje como os consumidores receberão alterações futuras.
- **Usar um fork como cópia oficial mantida sem informar isso.** Esclareça quem é responsável pelo upstream e pelas versões.
- **Deixar problemas e instruções desatualizados durante a transferência.** Atualize as orientações do repositório e encaminhe deliberadamente o trabalho em aberto.
:::

:::exam-lens Foco do exame
- Diferenciar um modelo, um fork, um repositório ativo e um repositório arquivado.
- Identificar o efeito do arquivamento sobre o conteúdo, a colaboração e as permissões.
- Reconhecer as etapas de comunicação e limpeza recomendadas antes de arquivar.
- Escolher ações de manutenção que esclareçam a responsabilidade e a situação para os usuários.
:::

## Resumo

- A manutenção exige responsabilidade clara, instruções atuais e triagem de problemas.
- Os modelos criam um ponto de partida; eles não sincronizam cópias existentes.
- Os forks mantêm uma relação com um repositório upstream e permitem trabalho separado.
- O arquivamento preserva um repositório pesquisável enquanto torna seu conteúdo somente leitura.
- Atualize as informações de situação e suporte antes de encerrar a colaboração ativa.
