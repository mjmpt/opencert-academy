---
id: ghactions-l-038
exam: github-actions
objective_ids:
- gha-secure-6
lang: pt-br
title: Fixe ações de terceiros em revisões imutáveis
summary: Reduza o risco da cadeia de fornecimento resolvendo referências de ações para identidades de commits revisadas e mantendo um processo
  de atualização.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Pin references to actions to a commit SHA in your workflow files
  - verify it is from the action's repository and not a repository fork
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You must use a commit's full SHA value, and not an abbreviated value
  - SHAs are immutable and therefore more reliable than tags or branches
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Uma editora de software usa ações da comunidade para empacotar lançamentos e enviar artefatos assinados. Uma pessoa mantenedora percebe que um fluxo de trabalho aponta para uma tag de versão principal que pode mudar, enquanto outra ação é referenciada por meio de sua branch padrão. A pessoa responsável pela segurança precisa de uma política que faça com que o código revisado hoje seja o código executado amanhã, sem deixar as dependências congeladas indefinidamente.
:::

## O que você precisa saber

### Uma referência determina qual código é executado

Uma etapa do fluxo de trabalho que usa `owner/action@ref` solicita ao GitHub que execute a ação identificada por `ref`. Um nome de branch, como `main`, pode mudar sempre que sua pessoa responsável enviar alterações. Uma tag, como `v3`, também é um nome que a pessoa responsável pelo repositório pode alterar ou excluir. Um SHA completo de commit identifica um commit específico do Git e é a referência imutável recomendada pelo GitHub quando um fluxo de trabalho precisa de uma revisão fixa da ação.

Fixar uma referência reduz um dos riscos da cadeia de fornecimento: uma alteração posterior na tag ou branch do repositório da ação não mudará silenciosamente o commit selecionado pelo fluxo de trabalho. Isso não comprova que o código selecionado é seguro. Revise o código-fonte da ação, verifique se o SHA pertence ao repositório pretendido, e não a um fork, avalie suas permissões e seu comportamento de rede e considere suas dependências transitivas. Uma ação fixada ainda pode conter uma vulnerabilidade ou código malicioso se essa revisão não era confiável quando foi aprovada.

As orientações do GitHub sobre uso seguro também descrevem arquivos de bloqueio de dependências como uma forma de registrar e verificar commits de ações, incluindo dependências transitivas, para repositórios que adotam esse mecanismo. Verifique o suporte atual do produto e a política da organização antes de escolher entre um arquivo de bloqueio e referências diretas por SHA. Um arquivo de bloqueio não elimina a necessidade de avaliar a ação e manter o conjunto de dependências bloqueado.

### Tags, branches e SHAs completos

Tags são mais fáceis de ler para as pessoas e podem simplificar as atualizações, mas uma tag é um nome que pode mudar. Uma referência de branch é mais visivelmente dinâmica porque acompanha a ponta da branch. Um SHA completo de commit oferece uma seleção estável, mas não recebe automaticamente as correções upstream. A equipe precisa revisar deliberadamente os novos lançamentos, comparar as alterações, testar a atualização e substituir o SHA antigo.

| Forma da referência | O que o fluxo de trabalho seleciona | Compromisso operacional |
|---|---|---|
| `@main` ou outra branch | Ponta atual da branch | Acompanha alterações automaticamente, inclusive as inesperadas |
| `@v4` ou outra tag | Commit atualmente indicado pela tag | Fácil de ler, mas pode mudar e exige confiança em quem a criou |
| SHA completo de commit | Um commit específico | Seleção estável; as atualizações exigem revisão e alteração no fluxo de trabalho |
| Arquivo de bloqueio de dependências compatível | Commits de ações registrados e, possivelmente, dependências transitivas | Verificação centralizada, sujeita ao suporte atual da plataforma |

Algumas organizações impõem uma política que exige que as ações usem SHAs completos de commit. Essa política também pode abranger ações do GitHub e de repositórios internos. Antes de ativá-la, faça um inventário das referências nos fluxos de trabalho, estabeleça um processo de atualização e entenda quaisquer exceções para arquivos de bloqueio descritas na página atual da política. A imposição só é útil quando as equipes conseguem identificar e corrigir as referências rejeitadas.

### A revisão da cadeia de fornecimento vai além de fixar referências

Revise o repositório da ação, as notas de lançamento, o código-fonte, as permissões e o comportamento relacionado a entradas e segredos. Selos do Marketplace ou popularidade são indícios, não provas de segurança. Uma ação pode acessar os valores disponíveis para o trabalho, portanto mantenha segredos fora dos trabalhos que não precisam deles e use permissões de token de privilégio mínimo. Se uma ação de terceiros receber conteúdo não confiável de uma solicitação de pull, examine como ela trata esse conteúdo e se pode gravar no repositório ou publicar artefatos.

Use uma fonte confiável para resolver o SHA completo. Confirme se o commit está no repositório upstream esperado. Um fork pode ter um nome semelhante e um hash de commit válido, mas conter código diferente. Registre a versão upstream ou o lançamento associado ao SHA em um comentário ou inventário de dependências para que as pessoas mantenedoras possam identificar posteriormente a atualização pretendida. Não confie no comentário como mecanismo de imposição; o SHA é a identidade do código selecionado.

### Política de atualização e resposta a emergências

Fixar referências cria uma obrigação de manutenção. Programe revisões regulares de avisos de segurança e lançamentos upstream. Quando for necessário atualizar uma ação, inspecione as diferenças em relação ao commit atual, confirme se o novo SHA vem do repositório original, execute o fluxo de trabalho em um contexto controlado e integre a referência revisada. Para uma vulnerabilidade urgente, desative ou remova a integração afetada se ainda não houver uma revisão segura disponível. Evite mudar para uma branch flutuante como solução rápida, pois isso remove a seleção estável e aumenta a incerteza.

## Como funciona na prática

Durante a auditoria da editora, as pessoas mantenedoras fazem o inventário de cada entrada `uses:` nos arquivos de fluxo de trabalho e nos fluxos de trabalho reutilizáveis. Elas identificam as ações locais separadamente, pois essas referências apontam para dentro do repositório. Para cada referência de terceiros, verificam a organização proprietária, o repositório, a revisão selecionada e as permissões do trabalho. Em seguida, substituem referências que podem mudar por SHAs completos obtidos no repositório upstream da ação e mantêm um rótulo de lançamento próximo para as pessoas mantenedoras.

```yaml
steps:
  - name: Check out source
    uses: actions/checkout@FULL_40_CHARACTER_COMMIT_SHA # upstream release vX.Y.Z
  - name: Package release
    uses: publisher/package-action@FULL_40_CHARACTER_COMMIT_SHA # upstream release vA.B.C
```

Os marcadores acima indicam que a equipe deve inserir valores completos de commit verificados; eles não são referências válidas para fluxos de trabalho. Não copie um SHA de um exemplo não relacionado, de um fork ou de um trecho de resultado de pesquisa. Em uma alteração real, compare o commit selecionado com o lançamento no repositório upstream e revise as diferenças no código-fonte em relação ao commit aprovado anteriormente.

Em seguida, a equipe adiciona uma verificação de solicitação de pull que rejeita referências de ações que não atendam à política aprovada. Se a organização usar o requisito nativo do GitHub para fixar referências por SHA completo, a administração configura e testa essa política no escopo do repositório ou da organização. As pessoas mantenedoras documentam como atualizar as referências fixadas e quem revisa alterações emergenciais de dependências. Sempre que possível, a implantação começa com um inventário em modo somente relatório e passa à imposição depois que as exceções conhecidas são resolvidas.

Uma pessoa revisora deve conseguir responder a quatro perguntas com base no registro da alteração: qual repositório upstream forneceu o código, qual commit exato é executado, o que mudou em relação à revisão aprovada anteriormente e qual teste cobre o caminho do fluxo de trabalho. Isso cria uma decisão de dependência rastreável sem tratar um hash como uma revisão de segurança.

### Diagnóstico guiado: um pin estável ainda precisa de manutenção

Um SHA completo de commit mantém o workflow apontado para uma revisão de action, mas não elimina a responsabilidade da equipe de revisar atualizações. No inventário do publicador, diferencie actions externas das locais e registre cada repositório upstream, commit exato e release associada. Se um alerta de segurança afetar a revisão fixada, compare a atualização candidata com a atual e confirme que o novo SHA pertence ao repositório upstream pretendido, não a um fork de nome parecido.

Não resolva um pin desatualizado trocando-o por um branch móvel. Isso restaura a movimentação automática, mas também remove a seleção estável que a política pretendia garantir. Teste a atualização revisada em um workflow controlado e mantenha o rótulo da release como contexto legível por pessoas. O comentário não é controle; o SHA identifica o código selecionado.

:::predict Evidência: a action fixada em um SHA completo revisado tem uma correção de segurança upstream, mas a equipe ainda não revisou a nova release. Deve substituir o SHA por @main para obter a correção imediatamente?
Não. Uma referência de branch acompanha uma ponta móvel e remove a seleção estável sem revisar o código. Revise a alteração upstream, confirme que o novo SHA completo está no repositório esperado, teste-o em um contexto controlado e atualize o pin pelo processo de dependências da equipe.
:::

:::warning Erros comuns
- **Usar uma tag principal como se fosse imutável.** Tags são rótulos convenientes, mas a pessoa responsável pela ação pode alterá-las. Fixe um SHA completo quando a política exigir uma seleção estável do código.
- **Copiar um hash abreviado.** As orientações do GitHub exigem o valor completo do SHA. Confirme a identidade completa do commit no repositório upstream.
- **Fixar por engano um fork.** Verifique a organização proprietária do repositório e a origem antes de aprovar o commit.
- **Presumir que uma referência fixada garante segurança.** Revise a revisão selecionada, as permissões, as entradas e o tratamento de segredos.
- **Nunca atualizar uma ação fixada.** Uma referência fixada não recebe automaticamente as correções upstream. Revise os lançamentos e avisos segundo um cronograma definido.
- **Impor referências fixadas antes de inventariar os fluxos de trabalho.** Identifique primeiro todas as dependências e exceções aprovadas e, em seguida, teste o impacto da política antes de impô-la.
:::

:::exam-lens Foco na prova
- Explique por que uma branch ou tag pode apontar para códigos diferentes posteriormente.
- Selecione um SHA completo de commit quando for necessária uma seleção estável do código da ação.
- Identifique a verificação do repositório upstream como parte da revisão da referência fixada.
- Reconheça o compromisso de manutenção: revisões estáveis exigem atualizações de segurança deliberadas.
:::

## Resumo

- Referências de ações podem apontar para branches que mudam, tags que mudam ou commits fixos.
- Um SHA completo de commit é o mecanismo de referência imutável do GitHub para uma revisão de ação.
- Verifique se o SHA pertence ao repositório upstream pretendido e revise o código selecionado.
- Fixar referências limita alterações silenciosas, mas não comprova que o código é seguro.
- Mantenha um processo regular para avaliar e testar commits atualizados de ações.
