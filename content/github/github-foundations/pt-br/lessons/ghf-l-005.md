---
id: ghf-l-005
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.5
lang: pt-br
title: Use o GitHub Flow para integrar com segurança uma alteração revisada
summary: Acompanhe uma alteração desde sua branch até a revisão, as verificações obrigatórias e o merge, mantendo conectados os contextos da issue
  e do pull request.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-github/github-flow
  title: GitHub flow
  checked: '2026-12-13'
  expect:
  - By creating a branch, you create a space to work without affecting the default branch
  - Create a pull request to ask collaborators for feedback
- url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests
  title: Collaborating with pull requests
  checked: '2026-12-13'
  expect:
  - Discover how to create, review, and merge pull requests
  - Use pull requests to propose, discuss, and merge changes on GitHub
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
Uma equipe de software para a área de saúde precisa atualizar uma verificação de implantação após uma versão ter falhado. A branch padrão precisa continuar utilizável enquanto a alteração é preparada, revisada e testada. O gerente de lançamento pede ao autor que mostre como o GitHub Flow oferece uma área de trabalho isolada e um caminho rastreável até o merge.
:::

## O que você precisa saber


### Uma branch isola um fluxo de trabalho

O GitHub Flow é um Ao criar uma branch, você cria um espaço para trabalhar sem afetar a branch padrão. Uma branch oferece um local para fazer alterações sem modificar a branch padrão. Um nome conciso, como `fix-deploy-check`, torna o trabalho visível. Use uma branch separada para trabalhos sem relação entre si, para que a revisão e a reversão continuem compreensíveis.

### Commits descrevem o progresso

Na branch, edite arquivos e crie commits com mensagens descritivas. Um commit registra uma alteração no histórico do repositório. Envie a branch para que os colaboradores possam inspecioná-la e para que o trabalho tenha um backup remoto. Um commit não solicita uma revisão nem integra a alteração à branch padrão por si só.

### Um pull request solicita colaboração

Um pull request apresenta as alterações propostas e oferece um espaço para resumo, discussão, revisão e verificações. Vincule uma issue relacionada para que as partes interessadas possam navegar entre o problema e a solução proposta. Um pull request em rascunho é útil quando se deseja obter feedback antecipado antes de o autor considerar o trabalho pronto. Os repositórios podem exigir aprovações de revisões ou verificações aprovadas antes do merge.

### Comentários da revisão levam a mais commits na branch

Os revisores podem comentar no pull request ou em linhas específicas. O autor pode fazer mais alterações, criar commits e enviar para a mesma branch. O pull request é atualizado conforme a branch muda. Isso cria uma discussão visível vinculada à alteração proposta exata, em vez de uma conversa separada, desvinculada do código.

### O merge conclui o caminho de colaboração

Após a aprovação e as verificações obrigatórias, um colaborador faz o merge do pull request. As alterações passam então a aparecer na branch padrão, de acordo com as configurações do repositório. Resolva eventuais conflitos antes do merge. Exclua a branch de recurso após o merge para indicar que o trabalho foi concluído; o histórico do pull request e dos commits continua disponível.

## Como funciona na prática

Para o ticket de verificação de implantação, use uma branch pequena e mantenha a alteração focada. Um exemplo de linha de comando poderia ser assim:

```sh
git switch -c fix-deploy-check
# edit the check and its test
git add deploy/check.sh deploy/check_test.sh
git commit -m "Fix deployment health check"
git push -u origin fix-deploy-check
```

Em seguida, crie um pull request no repositório. Descreva a falha observada, o comportamento alterado e como o teste a cobre. Adicione um link para a issue usando uma palavra-chave de fechamento apropriada se o merge deve fechar essa issue. Revise as diferenças e as verificações de status no pull request. Quando o feedback solicitar uma alteração, edite na mesma branch, crie um commit e envie novamente. O pull request é atualizado; não é necessário abrir um segundo pull request para a mesma alteração. Antes do merge, confirme que as aprovações e verificações obrigatórias foram satisfeitas. Se houver conflitos entre a branch e a base, resolva-os e execute novamente as verificações. Após o merge, remova a branch pela interface do pull request ou pelo Git. O GitHub Flow pode ser concluído usando a interface web, a linha de comando, o GitHub CLI ou o GitHub Desktop; as etapas de colaboração permanecem as mesmas.

O fluxo de trabalho é um padrão de colaboração, não uma garantia de que uma alteração esteja correta ou seja segura. Um pull request pode apresentar diferenças limpas mesmo que a alteração se baseie em uma suposição incorreta. Os revisores devem comparar a implementação com a issue, considerar os usuários afetados e inspecionar as verificações relevantes. As verificações automatizadas fornecem evidências somente para as condições que testam. Se uma verificação for instável ou não cobrir o comportamento alterado, um resultado positivo não substitui uma revisão direcionada. Da mesma forma, uma aprovação registra uma decisão de revisão segundo as regras configuradas no repositório; ela não transfere a responsabilidade operacional do autor ou dos responsáveis pela manutenção. Após o merge, as equipes podem implantar automaticamente ou por meio de um processo de lançamento separado. O GitHub Flow descreve como uma alteração é proposta e integrada, enquanto a política de implantação determina quando ela chega à produção. A equipe deve deixar essa distinção clara na descrição do pull request e no manual de operações. Assim, quem estiver respondendo poderá identificar se “merged” significa integrado à branch padrão ou já lançado para os usuários.

 Essa divisão também ajuda na resposta a incidentes. A equipe pode identificar a proposta exata, a discussão da revisão, os resultados das verificações e o commit de merge antes de decidir se é necessária uma ação de implantação separada.



## Comparação

Uma equipe de software hospitalar recebe um ticket para corrigir uma verificação de implantação. O autor cria `fix-deploy-check` a partir da branch padrão do repositório, altera a verificação, cria um commit com a atualização isolada e envia a branch. Um pull request resume o impacto da interrupção e inclui um link para o ticket. As verificações automatizadas são executadas e um revisor solicita uma asserção de timeout. O autor cria um commit com esse ajuste e envia novamente. O revisor aprova, as verificações obrigatórias são aprovadas e um colega autorizado faz o merge do pull request. A equipe então exclui a branch concluída. A branch padrão não foi alterada durante a elaboração, e o ticket, a revisão, os commits, as verificações e o merge estão conectados em um único registro de colaboração.

| Etapa | Ação do GitHub Flow | Finalidade operacional |
|---|---|---|
| Isolar | Criar uma branch descritiva | Manter o trabalho inacabado fora da branch padrão |
| Alterar | Editar, criar commits e enviar | Preservar um histórico revisável e compartilhar o progresso |
| Solicitar | Abrir um pull request com resumo e link para a issue | Solicitar feedback e conectar o trabalho à sua justificativa |
| Refinar | Atender aos comentários e atualizar a branch | Manter a proposta atualizada durante a revisão |
| Integrar | Fazer o merge após a aprovação e as verificações obrigatórias | Colocar o trabalho aceito na branch padrão |
| Limpar | Excluir a branch integrada | Marcar o fluxo de trabalho como concluído |

:::predict Um revisor aprovou um pull request ontem. Depois, a pessoa autora alterou a implementação e uma verificação obrigatória falhou. O que deve acontecer antes da mesclagem?
Investigue a verificação com falha na revisão atual, atualize a branch e confirme novamente os requisitos aplicáveis de revisão e verificações. A aprovação anterior descreve um estado diferente da alteração.
:::

:::warning Erros comuns
- Criar commits diretamente na branch padrão enquanto a alteração ainda está em revisão. Trabalhe em uma branch para isolar a proposta.
- Combinar alterações sem relação entre si em uma única branch. Separe-as para que o revisor possa avaliar cada alteração e adiamento.
- Abrir um pull request sem resumo ou contexto da issue. Explique o problema e inclua um link para a issue relevante.
- Tratar um comentário de revisão como aprovação do merge. Confira os requisitos de revisão e as verificações de status efetivamente configurados no repositório.
- Criar um segundo pull request para cada revisão. Atualize a branch original para que o pull request existente reflita o novo commit.
- Manter branches desatualizadas indefinidamente após o merge. Exclua as branches concluídas e preserve o histórico dos pull requests.
:::

:::exam-lens Foco do exame
- Descrever o GitHub Flow como um fluxo de trabalho leve baseado em branches.
- Explicar como uma branch separa as alterações propostas da branch padrão.
- Identificar o pull request como a solicitação de feedback e revisão.
- Acompanhar como comentários, commits e verificações atualizam um pull request.
- Reconhecer o merge e a exclusão da branch como as etapas de conclusão e limpeza.
:::

## Resumo

- Uma branch isola o trabalho proposto da branch padrão.
- Commits e envios compartilham um histórico de alterações que pode ser revisado.
- Pull requests oferecem um espaço para resumo, links para issues, comentários e verificações.
- O mesmo pull request é atualizado quando o autor envia revisões.
- O merge ocorre após a aprovação e o cumprimento dos requisitos do repositório; excluir a branch não apaga o histórico.
