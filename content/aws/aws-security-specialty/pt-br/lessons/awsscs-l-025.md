---
id: awsscs-l-025
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.1
lang: pt-br
title: Centralize o acesso da força de trabalho com federação
summary: Escolha um padrão de federação de identidade para usuários da força de trabalho e trace o caminho de autenticação até as contas da AWS.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center?
  checked: '2026-12-13'
  expect:
  - connect your existing identity provider
  - permission sets
  - AWS access portal
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_saml.html
  title: SAML 2.0 federation
  checked: '2026-12-13'
  expect:
  - without you having to create an IAM user
  - AssumeRoleWithSAML
  - temporary security credentials
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
  title: AWS Multi-factor authentication in IAM
  checked: '2026-12-13'
  expect:
  - phishing-resistant MFA
  - Passkeys and security keys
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
Um banco regional tem doze contas da AWS e uma força de trabalho composta por engenheiros, analistas e auditores. Cada conta contém usuários locais do IAM, e os funcionários mantêm o acesso depois de mudar de equipe porque os responsáveis pelas contas atualizam os usuários em momentos diferentes. A equipe de segurança quer um único acesso para a força de trabalho, acesso às contas atribuído centralmente e uma maneira confiável de remover o acesso quando alguém sai da empresa.
:::

## O que você precisa saber

### Autenticação e acesso às contas são decisões separadas

A autenticação estabelece quem entrou. A autorização decide o que essa identidade pode fazer. Um provedor de identidade externo (IdP) pode autenticar um funcionário com o diretório, o logon único e a autenticação multifator existentes no banco. A AWS ainda precisa de um caminho definido que transforme essa identidade autenticada em uma sessão com permissões em uma conta da AWS de destino. Tratar as duas etapas separadamente facilita a solução de problemas: um acesso corporativo bem-sucedido não comprova que o usuário tenha uma atribuição de conta da AWS ou permissão para executar uma ação.

O IAM Identity Center conecta usuários da força de trabalho a contas da AWS e a aplicações compatíveis. Ele pode sincronizar usuários e grupos de uma fonte de identidade existente ou gerenciar usuários em seu próprio armazenamento. Com uma instância organizacional, os administradores criam conjuntos de permissões para funções profissionais, provisionam esses conjuntos em várias contas e os atribuem a pessoas ou grupos. Os conjuntos de permissões tornam-se funções do IAM nas contas atribuídas. O portal de acesso da AWS apresenta essas contas e aplicações aos usuários.

O banco pode incluir engenheiros em um grupo sincronizado, atribuir a esse grupo um conjunto de permissões para contas selecionadas e remover um usuário do grupo na fonte de identidade. Os administradores ainda precisam entender a sincronização e revisar o escopo das permissões. A centralização não torna seguro um conjunto de permissões excessivamente amplo.

### Federação com funções do IAM

A federação SAML 2.0 é outra maneira de um IdP da organização fornecer acesso à AWS. O IdP autentica o usuário e emite uma declaração SAML assinada. O IAM da AWS tem uma configuração de provedor de identidade SAML que representa o IdP confiável. Uma política de confiança da função identifica o provedor e a ação de federação permitida. O AWS Security Token Service (STS) valida a declaração por meio da relação de confiança configurada e retorna credenciais temporárias para a função. A política de permissões da função determina as ações permitidas na AWS.

Nesse fluxo, os funcionários não precisam de um usuário individual do IAM em cada conta da AWS. Isso reduz a duplicação de senhas e chaves de acesso. Também torna importante configurar a relação de confiança. Uma entrada de provedor SAML, uma política de confiança da função, atributos da declaração e uma política de permissões da função resolvem partes diferentes do caminho. Se os usuários se autenticarem com êxito, mas não conseguirem assumir uma função, verifique o provedor e a relação de confiança da função antes de editar a política de permissões da função. Se os usuários assumirem a função, mas receberem acesso negado, examine as permissões efetivas e as políticas de recursos.

O IAM Identity Center e a federação SAML direta do IAM são padrões relacionados para a força de trabalho, mas não são nomes intercambiáveis para a mesma configuração. O Identity Center oferece atribuições centralizadas de contas e um portal de acesso. A federação SAML direta do IAM pode se adequar a um portal de acesso existente da organização ou a uma integração de federação específica que assume funções. Selecione o padrão que se ajusta à forma como as contas e os usuários são administrados e documente onde os grupos, as atribuições de funções e o desprovisionamento são controlados.

### Reforce a etapa de acesso

A autenticação multifator (MFA) adiciona um fator de autenticação. O IdP da organização pode exigir MFA antes de emitir uma resposta de federação. O IAM Identity Center também tem recursos de MFA, dependendo da fonte de identidade e da política configuradas. Evite presumir que habilitar MFA em um ponto de entrada cubra automaticamente todos os caminhos alternativos de acesso. Faça inventários separados do usuário raiz, das identidades de emergência, da federação da força de trabalho e de quaisquer usuários do IAM restantes.

A AWS recomenda fatores resistentes a phishing, como chaves de acesso e chaves de segurança, quando possível. Um aplicativo de senha de uso único baseada em tempo (TOTP) ainda é um segundo fator, mas o código pode ser inserido em uma página de acesso fraudulenta. Uma credencial FIDO está vinculada à parte confiável legítima e ajuda a resistir a esse tipo de phishing. Mantenha procedimentos de recuperação e substituição para os autenticadores, pois uma MFA robusta sem um caminho operacional de recuperação pode criar um problema de disponibilidade durante um incidente.

### Confiança, permissões e ciclo de vida

Para cada caminho de federação, confirme a entidade principal confiável, os atributos ou as atribuições que determinam a função e as permissões que limitam a sessão. Restrinja a relação de confiança, limite o escopo das permissões às contas e aos recursos necessários e remova as atribuições quando terminar a necessidade profissional de uma pessoa.

As sessões federadas são temporárias. Credenciais temporárias reduzem a dependência de chaves de usuário do IAM de longa duração, mas continuam sendo confidenciais enquanto forem válidas. Não copie chaves de sessão para chamados, histórico do shell ou repositórios de código-fonte. Use ferramentas de credenciais compatíveis e sessões de curta duração adequadas ao fluxo de trabalho. O monitoramento deve reter contexto de identidade suficiente para vincular uma ação na AWS à identidade original da força de trabalho, à conta selecionada e à função assumida.

## Como funciona na prática

Para o banco, comece com um inventário de contas e grupos. Associe cada grupo da força de trabalho a um pequeno conjunto de funções profissionais e, em seguida, associe essas funções a conjuntos de permissões e contas específicas. Evite atribuir todos os funcionários a todas as contas só porque o portal facilita a exibição delas. Use um grupo piloto e uma conta de não produção para confirmar o acesso, a atribuição, a sessão da função e o ciclo de remoção antes de ampliar a implantação.

Um administrador configura a instância organizacional no IAM Identity Center, seleciona a fonte de identidade existente e verifica se os usuários e grupos esperados estão presentes. O administrador cria um conjunto de permissões para a função de engenharia, provisiona-o nas contas de desenvolvimento necessárias e atribui o grupo de engenharia. Um usuário acessa o portal de acesso da AWS e seleciona uma conta e uma função atribuídas. A sessão de console resultante é uma sessão de função nessa conta, não um acesso com usuário local do IAM.

Para uma integração direta de função SAML, a sequência operacional é diferente. Registre a AWS como provedor de serviços no IdP, configure o provedor SAML do IAM a partir de metadados confiáveis e crie uma função cuja política de confiança identifique esse provedor. Configure o IdP para enviar as informações de função esperadas e verifique os atributos da declaração. Teste primeiro com uma função de baixo privilégio. Confirme a identidade da sessão da função na AWS e verifique os eventos do CloudTrail para garantir que a identidade federada esperada possa ser atribuída.

Quando um prestador de serviços sai da empresa, desative-o ou remova-o do sistema de identidade de origem e remova quaisquer atribuições diretas que não sejam derivadas de grupos. Em seguida, teste se um novo acesso falha e revise as sessões existentes conforme o procedimento de resposta. A expiração limita o uso futuro, mas não presuma que remover um usuário de um grupo invalide imediatamente as credenciais já emitidas. Um incidente de segurança pode exigir etapas adicionais para restringir as permissões da função ou tratar sessões ativas.

| Padrão | Fonte de autenticação | Atribuição de conta da AWS | Adequação |
|---|---|---|---|
| Instância organizacional do IAM Identity Center | Armazenamento do Identity Center ou fonte de identidade conectada | Conjuntos de permissões e atribuições centralizados | Acesso da força de trabalho a várias contas da organização |
| Federação SAML direta para funções do IAM | IdP SAML da organização | Relação de confiança da função e seleção de função pelo IdP | Portal SAML existente ou integração de federação direta definida |
| Usuários individuais do IAM | Credenciais de usuário do IAM em cada conta | Políticas e grupos locais do IAM | Casos limitados que exigem especificamente uma identidade de usuário do IAM |

:::predict Verificação de evidências: Um engenheiro muda de equipe, mas ainda há usuários locais do IAM em várias contas e a remoção de acesso ocorre em cronogramas diferentes. Qual controle resolve a lacuna no ciclo de vida?
Centralize a autenticação da força de trabalho com o provedor de identidade da organização e atribua o acesso às contas por federação gerenciada centralmente. Remova a atribuição do funcionário desligado no provedor e confirme a revogação do acesso às contas. Revise também os usuários do IAM provisionados separadamente, pois a federação não remove essas identidades automaticamente.
:::

:::warning Erros comuns
- **Tratar um acesso bem-sucedido ao IdP como prova de autorização na AWS.** Verifique a atribuição da conta, a relação de confiança da função e as permissões da função como etapas separadas.
- **Manter um usuário do IAM por funcionário em cada conta.** Prefira um caminho de federação da força de trabalho para reduzir credenciais duplicadas de longa duração e atualizações de ciclo de vida dispersas.
- **Conceder um conjunto de permissões amplo porque ele é gerenciado centralmente.** O provisionamento central pode distribuir acesso excessivo com a mesma eficiência que distribui acesso adequado.
- **Confundir um provedor SAML com uma política de permissões da função.** O provedor e a política de confiança estabelecem quem pode assumir uma função; a política da função concede ações.
- **Presumir que a remoção de um grupo cancela imediatamente as sessões emitidas.** Siga o processo de incidente para credenciais temporárias ativas e valide o comportamento do desprovisionamento.
- **Usar um único caminho de recuperação fraco para acesso privilegiado.** Proteja identidades de alto impacto com MFA robusta e teste a recuperação sem enfraquecer o controle normal.
:::

:::exam-lens Foco no exame
- Diferencie a autenticação da força de trabalho da autorização de funções da AWS.
- Escolha atribuições centralizadas do IAM Identity Center para o acesso da força de trabalho entre contas.
- Trace a autenticação SAML por um IdP, uma função confiável do IAM, o STS e credenciais temporárias.
- Diagnostique se uma falha está na fonte de identidade, na atribuição da conta, na relação de confiança da função ou nas permissões.
- Selecione controles de MFA e de ciclo de vida que preservem um acesso seguro e atribuível.
:::

## Resumo

- A federação permite que usuários da força de trabalho acessem a AWS sem uma conta de usuário separada do IAM em cada conta.
- O IAM Identity Center centraliza as atribuições de contas da força de trabalho por meio de conjuntos de permissões e de um portal de acesso.
- A federação SAML direta usa um provedor confiável, uma política de confiança da função e credenciais temporárias do STS.
- Autenticação, confiança, permissões e ciclo de vida do usuário são pontos de controle distintos.
- A MFA protege o acesso, enquanto o monitoramento de sessões e o desprovisionamento completam o projeto operacional.
