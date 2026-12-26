---
id: ghf-l-030
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.5
lang: pt-br
title: Administrar configurações, equipes e funções da organização
summary: Use as permissões padrão da organização, as equipes e as funções com escopo definido para conceder acesso suficiente ao trabalho e limitar
  o alcance administrativo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/roles-in-an-organization
  title: Roles in an organization
  checked: '2026-12-13'
  expect:
  - sets of permissions
  - Organization owners have complete administrative access
- url: https://docs.github.com/en/organizations/organizing-members-into-teams
  title: Organizing members into teams
  checked: '2026-12-13'
  expect:
  - cascading access permissions
  - team maintainer role
- url: https://docs.github.com/en/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/setting-base-permissions-for-an-organization
  title: Setting base permissions for an organization
  checked: '2026-12-13'
  expect:
  - apply to all members
  - do not apply to outside collaborators
- url: https://docs.github.com/en/organizations/managing-organization-settings/restricting-repository-creation-in-your-organization
  title: Restricting repository creation in your organization
  checked: '2026-12-13'
  expect:
  - Organization owners can always create
  - does not prevent changing the visibility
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
Uma fabricante adicionou várias equipes de produto à sua organização do GitHub. Os engenheiros precisam de acesso de gravação aos próprios repositórios, os coordenadores de lançamento precisam gerenciar issues e pull requests, e um pequeno grupo de plataforma administra as configurações da organização. A configuração atual concede a todos os membros da organização amplo acesso básico e permite a criação irrestrita de repositórios.
:::

## O que você precisa saber

### As funções agrupam permissões em diferentes escopos

Uma permissão é a capacidade de executar uma ação. Uma função é um conjunto de permissões atribuído a uma pessoa ou equipe. O GitHub tem funções no nível da organização para gerenciar recursos da organização, funções no nível da equipe para gerenciar equipes e funções no nível do repositório para o trabalho dentro de um repositório. O escopo da função é importante: o acesso de gravação a um repositório não torna alguém proprietário da organização, e a manutenção de uma equipe não concede automaticamente administração completa da organização.

Os proprietários da organização têm acesso administrativo completo à organização e a seus repositórios. O GitHub recomenda limitar essa função e manter pelo menos dois proprietários para garantir a continuidade. Os membros têm uma função padrão não administrativa e podem ter capacidades básicas, como criar repositórios ou projetos, dependendo das configurações da organização. Funções predefinidas adicionais ou funções personalizadas podem conceder atribuições mais específicas na organização. As funções personalizadas da organização estão disponíveis apenas no GitHub Enterprise Cloud.

As funções de repositório oferecem acesso mais granular ao trabalho. A função Read é adequada para pessoas que precisam visualizar ou discutir. A função Triage permite gerenciar issues, discussões e pull requests sem acesso de gravação ao código. A função Write é destinada a colaboradores ativos. A função Maintain permite administrar o projeto sem ações confidenciais ou destrutivas. A função Admin inclui controle total do repositório, inclusive configurações confidenciais e exclusão. Em geral, é mais fácil revisar e auditar a função menos poderosa que ainda permita realizar a tarefa.

### As equipes representam a associação a grupos e o acesso

As equipes agrupam membros da organização conforme a forma como o trabalho é organizado. Uma equipe pode receber acesso a repositórios, e equipes aninhadas podem refletir uma hierarquia. As permissões de acesso em cascata permitem que equipes filhas herdem o acesso associado às equipes pai. Isso pode reduzir atribuições duplicadas, mas a hierarquia deve refletir os limites reais de acesso. Uma árvore de equipes criada apenas para espelhar a estrutura hierárquica de gestão pode tornar as permissões menos previsíveis sem querer.

Os mantenedores da equipe podem gerenciar a associação e as configurações da equipe sem se tornarem proprietários da organização. Os proprietários e os mantenedores da equipe podem adicionar membros a uma equipe. Os proprietários também podem convidar não membros para participar de uma equipe e da organização. A visibilidade da equipe pode ser visível ou secreta. A visibilidade da equipe determina se ela pode ser descoberta; não substitui as verificações de acesso ao repositório.

Quando uma pessoa muda de função, remova as associações a equipes que se tornaram desnecessárias e verifique também as concessões diretas de acesso aos repositórios. Um usuário pode receber acesso a um repositório por meio de uma equipe, de uma permissão básica ou de uma atribuição direta. Remover uma dessas vias não necessariamente remove as outras. As revisões de acesso devem examinar o acesso efetivo, em vez de apenas uma lista de associações.

### As configurações da organização definem padrões e restrições

Os proprietários da organização configuram os privilégios dos membros, a criação de repositórios, as permissões básicas de repositório e outras configurações administrativas. As permissões básicas se aplicam aos membros da organização em todos os repositórios, enquanto os colaboradores externos não são abrangidos por essas permissões. Uma permissão de repositório mais alta concedida por um administrador substitui a permissão básica para aquele repositório. As alterações nas permissões básicas afetam membros novos e existentes, portanto, mudar um padrão pode ter um efeito amplo.

As configurações de criação de repositórios controlam se os membros e os GitHub Apps podem criar repositórios e quais níveis de visibilidade podem escolher. Os proprietários da organização sempre podem criar repositórios. No GitHub Enterprise Cloud, os administradores podem restringir os membros à criação de repositórios privados. Essa configuração rege as opções de criação; por si só, ela não impede que um repositório existente mude de visibilidade. Controles separados regem as alterações de visibilidade de repositórios existentes.

Os padrões são eficientes quando correspondem ao caso mais comum. Um padrão amplo pode ser perigoso quando uma empresa tem repositórios com níveis de confidencialidade muito diferentes. Use uma linha de base conservadora e concessões explícitas de acesso a equipes ou repositórios para as exceções. Em seguida, documente quem pode aprovar uma exceção e como ela será revisada. As configurações devem reduzir o trabalho administrativo rotineiro sem ocultar o caminho de acesso efetivo.

## Como funciona na prática

A fabricante começa identificando as atribuições recorrentes. Os engenheiros de produto precisam de acesso de gravação aos repositórios dos produtos que lhes foram atribuídos. Os coordenadores de lançamento precisam das capacidades de triagem ou manutenção, dependendo de precisarem alterar as configurações do repositório. Os administradores da plataforma são responsáveis pelas políticas da organização. A empresa cria equipes para essas funções e concede a elas acesso somente aos repositórios que atendem.

Um proprietário abre **Settings** da organização e revisa **Member privileges**. O proprietário seleciona uma permissão básica que corresponda à linha de base de privilégio mínimo da organização e, em seguida, define separadamente quais funções de membro podem criar repositórios. Se a organização exigir que todos os repositórios novos sejam privados inicialmente e o plano oferecer essa opção, a configuração será definida ali. O proprietário não presume que isso impeça alterações posteriores de visibilidade, então uma política separada para alterações de visibilidade também é revisada.

```text
Organization: factory-platform
Base repository permission: read
Repository creation: limited to approved member roles

Teams:
  product-line-a: write on product-a and product-a-docs
  release-coordinators: triage on assigned product repositories
  platform-admins: organization owner role, two named continuity owners

Quarterly review:
  compare team membership, direct grants, and effective repository roles
```

Os nomes e valores são um exemplo de planejamento, não padrões do produto. Em particular, o acesso de proprietário deve ser concedido a um grupo pequeno e responsável, com pelo menos dois proprietários para que a organização não dependa de uma única conta. As equipes recebem funções de repositório por meio das configurações de acesso do repositório. Para equipes aninhadas, os administradores revisam as concessões às equipes pai, pois elas podem ser herdadas pelas equipes filhas.

Ao integrar um coordenador de lançamento, o proprietário adiciona a pessoa à equipe apropriada e verifica o acesso resultante em cada repositório necessário. Se a pessoa precisar apenas tratar issues e pull requests, a função Triage pode ser suficiente. Se precisar gerenciar as configurações do repositório sem autoridade destrutiva, a função Maintain pode ser adequada. O proprietário evita conceder a função Admin apenas porque o nome da função parece operacionalmente conveniente.

A revisão trimestral compara três vias: permissões básicas da organização, concessões a equipes e concessões diretas a repositórios. Ela também verifica os colaboradores externos separadamente, pois eles não são abrangidos pela permissão básica dos membros. Uma alteração na configuração básica é tratada como uma mudança que afeta toda a organização e é revisada quanto ao efeito sobre os membros existentes e futuros.

| Escopo | Exemplo de função ou configuração | Use para | Limite a lembrar |
|---|---|---|---|
| Organização | Owner, member ou função personalizada da organização | Administração de toda a organização ou uma atribuição específica na organização | Os proprietários têm amplo controle administrativo; as funções personalizadas exigem o Enterprise Cloud. |
| Equipe | Mantenedor da equipe | Gerenciar a associação e as configurações da equipe | Isso não equivale a ser proprietário da organização. |
| Repositório | Read, triage, write, maintain, admin | Atribuir acesso de trabalho a uma pessoa ou grupo | Concessões mais altas no repositório podem superar a permissão básica da organização. |
| Padrão da organização | Permissões básicas e criação de repositórios | Definir a linha de base para membros e novos repositórios | A permissão básica exclui colaboradores externos; as regras de criação não regem alterações posteriores de visibilidade. |

:::predict Evidência: engenheiros de produto precisam escrever código nos repositórios atribuídos, coordenadores de lançamento gerenciam issues e pull requests, mas não alteram configurações do repositório, e a equipe de plataforma administra as configurações da organização. Qual desenho de acesso mantém as responsabilidades delimitadas?
Resposta: conceda aos engenheiros acesso de escrita ao repositório por meio das equipes pertinentes, dê aos coordenadores a função de repositório menos poderosa que atenda ao trabalho com issues e pull requests e reserve Owner da organização para administradores da plataforma com cobertura de continuidade.
:::

:::warning Armadilhas comuns
- **Conceder a função Owner a todos que gerenciam um projeto.** Atribua uma função de repositório ou uma função específica da organização quando a pessoa não precisar de controle administrativo completo.
- **Presumir que mantenedor da equipe significa proprietário da organização.** Use essa função para administrar a equipe e conceda as atribuições da organização separadamente.
- **Remover um usuário de uma equipe e presumir que o acesso foi removido.** Verifique as concessões diretas, outras equipes, as permissões básicas e todos os repositórios afetados.
- **Definir uma permissão básica ampla por conveniência.** Lembre-se de que ela afeta membros existentes e novos em todos os repositórios.
- **Usar restrições de criação de repositórios como controles de alteração de visibilidade.** As configurações de criação não impedem que um repositório existente mude de visibilidade.
- **Esquecer os colaboradores externos durante uma alteração de permissão básica.** O acesso deles é gerenciado por meio das atribuições aos repositórios, não pela permissão básica dos membros.
:::

:::exam-lens Foco do exame
- Distinguir os escopos das funções de organização, equipe e repositório.
- Selecionar funções de repositório conforme a tarefa exija visualização, triagem, gravação de código, manutenção ou administração completa.
- Explicar como as equipes agrupam membros e podem conceder acesso em cascata aos repositórios.
- Identificar quais configurações da organização regem os padrões, os privilégios dos membros e a criação de repositórios.
- Reconhecer os efeitos das permissões básicas sobre membros existentes e novos e a exclusão dos colaboradores externos.
:::

## Resumo

- As funções são conjuntos de permissões, e o nível em que uma função se aplica é essencial.
- Os proprietários da organização administram a organização; os mantenedores da equipe administram as configurações e a associação à equipe.
- As equipes podem conceder acesso a repositórios, inclusive por meio de estruturas aninhadas.
- As permissões básicas se aplicam aos membros da organização e podem afetar tanto os membros atuais quanto os futuros.
- As restrições de criação de repositórios não impedem alterações posteriores de visibilidade em repositórios existentes.
- Revise o acesso efetivo considerando os padrões, as equipes e as concessões diretas.
