---
id: ghf-l-027
exam: github-foundations
objective_ids:
- ghf-6.2
lang: pt-br
title: Atribua a função correta no repositório e na organização
summary: Ajuste o acesso do GitHub à tarefa, distinguindo as funções de repositório das funções de organização.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/repository-roles-for-an-organization
  title: Repository roles for an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - From least access to most access, the roles for an organization repository are
  - Organization owners can set base permissions that apply to all members
- url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/roles-in-an-organization
  title: Roles in an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Organization-level roles are sets of permissions that can be assigned to individuals or teams
  - Organization owners have complete administrative access to your organization.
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
Uma organização de software para a área de saúde está preparando um repositório público de documentação e um repositório privado de implantação. Um prestador de serviços de documentação precisa fazer a triagem dos problemas recebidos, uma equipe de lançamento precisa enviar alterações revisadas, e uma pessoa responsável pela segurança precisa gerenciar as configurações de segurança em vários repositórios. O proprietário solicita um acesso que atenda a cada tarefa sem tornar todos os colaboradores proprietários.
:::

## O que você precisa saber

### Permissões são ações e funções são conjuntos

Uma permissão concede uma capacidade, como alterar uma configuração de repositório ou enviar commits. Uma função reúne permissões para que uma organização possa atribuir a uma pessoa ou equipe um conjunto prático de capacidades. O acesso existe em diferentes escopos. Uma função de repositório rege um repositório; uma função de organização rege recursos e configurações no nível da organização. Uma pessoa pode precisar de um tipo de acesso sem precisar do outro.

Para repositórios da organização, o GitHub oferece as funções Read, Triage, Moderate, Write, Maintain e Admin, ordenadas do menor para o maior nível de acesso. Read é adequada para pessoas que precisam visualizar ou discutir o trabalho. Triage permite gerenciar problemas, discussões e solicitações de pull sem acesso de gravação. Moderate acrescenta recursos de moderação. Write é adequada para pessoas que enviam alterações ativamente. Maintain permite gerenciar o repositório sem ações confidenciais ou destrutivas. Admin inclui controle total do repositório, incluindo configurações confidenciais e exclusão.

Escolha uma função com base na tarefa. Alguém que precisa classificar e atribuir problemas, mas não deve enviar código, geralmente precisa de Triage. Um colaborador que precisa enviar alterações precisa de Write. Um gerente de projeto que mantém um repositório, mas não deve controlar configurações destrutivas, pode se encaixar em Maintain. Reserve Admin para pessoas que precisam gerenciar o acesso ou as configurações de segurança e aceitam os riscos relacionados.

### As funções de organização têm um escopo mais amplo

As funções no nível da organização podem gerenciar recursos, equipes, configurações ou capacidades específicas da organização. A função de membro é a opção básica usual para quem não é administrador. Os proprietários têm acesso administrativo completo à organização e acesso de administrador a todos os repositórios que ela possui. O GitHub recomenda limitar o número de proprietários, mantendo pelo menos duas pessoas para garantir a continuidade. Uma função de gerente de segurança pode delegar o trabalho com políticas e alertas de segurança sem tornar o responsável um proprietário.

Não confunda uma função no nível da organização com uma função de repositório que por acaso se aplica a muitos repositórios. As funções predefinidas incluem opções de acesso a todos os repositórios, como leitura ou gravação em todos os repositórios, e funções especializadas, como gerente de segurança. Seus escopos e capacidades são diferentes. Consulte a tabela de permissões atual antes de atribuir uma função, principalmente para configurações que possam ter restrições impostas pelo plano ou pela configuração da organização.

### As permissões básicas e as concessões diretas interagem

Os proprietários da organização podem definir permissões básicas para os membros da organização em todos os repositórios. Também podem gerenciar o acesso individual e das equipes a um repositório específico. As equipes oferecem uma maneira fácil de gerenciar a concessão da mesma função de repositório a um grupo. Uma permissão básica estabelece o nível padrão de acesso para os membros; isso não significa que todos os colaboradores externos tenham acesso idêntico. Verifique o acesso efetivo ao repositório e da pessoa ou equipe envolvida.

As revisões de acesso devem incluir equipes, atribuições individuais, colaboradores externos e funções para toda a organização. Remover alguém de uma equipe pode não remover o acesso se outra equipe ou uma atribuição direta ainda o conceder. A documentação das funções de repositório também alerta que a chave privada de uma chave de implantação pode continuar oferecendo acesso ao repositório mesmo depois que um usuário é removido da organização. Portanto, a revogação de credenciais é uma parte separada do processo de desligamento. Registre a data da revisão e quem a aprovou para que a próxima auditoria possa comparar as alterações com uma decisão atribuível a um responsável. Mantenha a matriz de funções aprovada junto com o registro da revisão de acesso para a próxima pessoa responsável pela revisão.

| Necessidade | Opção provável de acesso | Por que não é necessário um acesso mais amplo |
|---|---|---|
| Visualizar ou discutir um repositório | Read | Não é necessário enviar alterações nem administrar o repositório |
| Fazer a triagem de problemas e solicitações de pull | Triage | Permite coordenar sem enviar código |
| Enviar alterações revisadas | Write | Permite contribuir ativamente sem administrar configurações |
| Gerenciar tarefas rotineiras do repositório | Maintain | Evita controles confidenciais e destrutivos |
| Gerenciar todas as configurações da organização | Owner | Uma autoridade ampla exige restrições rigorosas |
| Gerenciar políticas e alertas de segurança | Security manager, quando disponível | Delega o trabalho de segurança sem conceder propriedade total |

## Como funciona na prática

Para o prestador de serviços de documentação, conceda acesso somente ao repositório público de documentação e escolha Triage se ele precisar rotular, atribuir e organizar problemas. Se precisar apenas ler e comentar, Read é suficiente. Não o adicione como proprietário da organização só porque trabalha com a organização como prestador de serviços.

Para a equipe de lançamento, crie ou use uma equipe cuja composição seja mantida pelo processo de acesso da organização. Conceda a essa equipe Write no repositório privado de implantação. Confirme que seus membros podem enviar alterações, mas não precisam gerenciar as configurações do repositório. Se a tarefa de um membro da equipe mudar, ajuste a composição da equipe ou a função de repositório dela em vez de acumular concessões diretas.

Para a pessoa responsável pela segurança, determine se o trabalho necessário consiste em gerenciar políticas e alertas para toda a organização ou apenas as configurações de um repositório. Quando a função de gerente de segurança oferecer os recursos de segurança necessários para toda a organização, atribua essa função em vez de Owner. Se o trabalho exigir uma ação específica de um repositório que a função de gerente de segurança não ofereça, conceda a função de repositório mais restrita para esse repositório e documente o motivo. Verifique as permissões atuais da função antes de atribuí-la.

Para auditar o repositório de implantação, abra as configurações e revise o acesso. Compare as pessoas com acesso direto, as equipes, os colaboradores externos e as permissões herdadas da organização com a lista de acesso aprovada. Verifique a permissão básica da organização e identifique quaisquer funções para todos os repositórios. Em seguida, inspecione separadamente as credenciais de automação, como as chaves de implantação. Ao remover um engenheiro de lançamento que está saindo, remova o acesso da equipe e o acesso direto; depois, altere ou remova todas as chaves e tokens que ele poderia usar.

Por fim, confirme que há um segundo proprietário disponível para garantir a continuidade e evite usar o acesso de proprietário para a triagem rotineira de problemas ou a revisão de código. Um modelo de privilégio mínimo não é uma configuração feita uma única vez. Revise o acesso após mudanças nas equipes, transferências de repositórios e alterações nas responsabilidades.

### Diagnóstico trabalhado: separar o trabalho no repositório da segurança da organização

Associe cada responsabilidade ao escopo mais restrito. Uma pessoa contratada para documentação que faz triagem de issues, mas não deve enviar alterações, se encaixa em Triage no repositório público de documentação. A equipe de lançamento precisa de Write no repositório privado de implantação para enviar alterações revisadas, não de acesso Admin rotineiro. Uma pessoa responsável por segurança que gerencia políticas e alertas de toda a organização pode se encaixar na função de gerente de segurança quando disponível; verifique os recursos atuais e conceda uma função específica do repositório somente para tarefas que essa função não cubra.

Revise o acesso efetivo, não apenas uma atribuição direta. Confira equipes, colaboradores externos, permissões base herdadas, concessões diretas e credenciais de automação, como chaves de implantação. Remover alguém de uma equipe não revoga o acesso concedido em outro lugar, e revogar chaves é uma etapa separada do desligamento. Mantenha pelo menos dois proprietários da organização para continuidade e reserve o acesso de proprietário à administração da organização.

:::predict Evidência: uma pessoa contratada para documentação precisa rotular e atribuir issues, mas não pode enviar código; a equipe de lançamento deve enviar alterações revisadas para um repositório privado de implantação. Quais funções do repositório atendem a essas tarefas, e a pessoa contratada deve receber Owner da organização?
Use Triage para a pessoa contratada no repositório de documentação e Write para a equipe de lançamento no repositório privado de implantação. Não conceda Owner da organização à pessoa contratada; essa função inclui administração ampla da organização e do repositório, além da triagem de issues.
:::

:::warning Erros comuns
- **Tornar todos os colaboradores proprietários.** Use funções de repositório para tarefas do repositório e reserve a propriedade para a administração da organização.
- **Usar Write para a triagem de problemas.** Triage permite gerenciar a colaboração sem acesso para enviar alterações.
- **Supor que as funções de repositório controlam as configurações da organização.** Escolha uma função de organização para o trabalho no nível da organização.
- **Esquecer o acesso herdado e o acesso por equipe.** Ao auditar as permissões efetivas de uma pessoa, revise todas as concessões.
- **Remover um usuário, mas manter as credenciais.** Revogue as chaves de implantação e outras credenciais como parte do processo de desligamento.
:::

:::exam-lens Foco no exame
- Diferencie as funções no nível do repositório das funções no nível da organização.
- Selecione Read, Triage, Write, Maintain ou Admin com base nas ações necessárias.
- Reconheça que os proprietários têm acesso amplo à organização e aos repositórios.
- Considere as permissões básicas, o acesso por equipe e as atribuições diretas durante uma revisão de acesso.
:::

## Resumo

- As permissões descrevem ações; as funções reúnem permissões em um escopo definido.
- As funções de repositório vão de Read a Admin e atendem a diferentes necessidades de trabalho.
- Os proprietários da organização têm amplo acesso administrativo e devem ser limitados.
- As concessões para equipes e as permissões básicas afetam o acesso efetivo aos repositórios.
- O processo de desligamento inclui remover o acesso por credenciais, além das atribuições de funções.
