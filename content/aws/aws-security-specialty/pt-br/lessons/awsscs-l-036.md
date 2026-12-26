---
id: awsscs-l-036
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.1
lang: pt-br
title: Provisione contas com controles organizacionais testados
summary: Aplique o provisionamento de contas, as políticas da organização e as integrações com serviços confiáveis sem interromper as operações
  necessárias.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_accounts_create.html
  title: Creating a member account in an organization with AWS Organizations (AWS)
  checked: '2026-12-13'
  expect:
  - OrganizationAccountAccessRole
  - Member accounts can only be created in the root
  - Policies attached to the root immediately apply
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (SCPs) (AWS)
  checked: '2026-12-13'
  expect:
  - do not grant permissions
  - maximum available permissions
  - thoroughly testing the impact
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_integrate_services.html
  title: Using AWS Organizations with other AWS services (AWS)
  checked: '2026-12-13'
  expect:
  - trusted access
  - service-linked role
  - using only the trusted service's console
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
Uma empresa de logística está abrindo uma nova conta de produção para um serviço de rastreamento de remessas. A equipe de plataforma precisa de uma configuração básica de conta repetível, a equipe de segurança exige visibilidade no nível da organização e a equipe de serviço precisa de acesso suficiente para implantar. Uma implantação apressada de SCP bloqueou anteriormente uma função de implantação que precisava ler um valor de configuração. Por isso, a nova conta deve ser provisionada e testada com seus controles herdados em vista.
:::

## O que você precisa saber

### O processo de criação da conta

O AWS Organizations pode criar contas-membro a partir da conta de gerenciamento. A AWS cria automaticamente a `OrganizationAccountAccessRole` em uma nova conta, a menos que outro nome de função seja especificado. Essa função permite que usuários e funções na conta de gerenciamento exerçam controle administrativo na conta-membro, sujeito às SCPs aplicáveis. A conta é criada primeiro na raiz da organização e depois pode ser movida para uma OU.

As políticas anexadas à raiz se aplicam imediatamente à nova conta-membro. Por isso, o posicionamento da conta e a revisão das políticas herdadas fazem parte do provisionamento, e não de uma tarefa de limpeza posterior. Se a organização for gerenciada pelo AWS Control Tower, a AWS recomenda criar contas-membro pelo Account Factory ou pelas APIs do Control Tower. Criar uma conta diretamente com o Organizations não a inscreve automaticamente no Control Tower.

O provisionamento de contas é o processo de transformar uma solicitação aprovada em uma conta configurada. Uma solicitação identifica o proprietário, a finalidade, o ambiente, a classificação dos dados, o centro de custos e as dependências do serviço. Um modelo padroniza os contatos, as funções básicas, as tags, o registro em log e o posicionamento na OU. Registre as exceções com um responsável e uma data de revisão.

### Guardrails são limites, não concessões

Uma SCP define o máximo de ações disponíveis para usuários e funções do IAM em contas-membro. Ela não pode conceder uma ação. Uma função de implantação precisa de uma política do IAM que permita suas tarefas de implantação, e as SCPs da organização devem deixar essas ações disponíveis. Se uma OU pai bloquear uma ação, um administrador no nível da conta não poderá restaurá-la com uma política de identidade que conceda amplo acesso.

Isso significa que a solução de problemas exige examinar as duas camadas de políticas. Um evento de acesso negado pode decorrer de uma política de identidade, uma política de recursos, um limite de permissões, uma política de sessão ou uma restrição da organização. Inspecione a ação, o principal, a conta e o caminho das políticas. Não responda anexando AdministratorAccess antes de saber qual camada é responsável. Uma SCP é um limite para toda a organização, não um substituto para o projeto de funções da aplicação.

Em projetos com lista de negação, uma política pode negar explicitamente ações que devem continuar proibidas. Em projetos com lista de permissão, as ações permitidas precisam estar presentes no caminho de políticas aplicável. Em ambos os modelos, inspecione o efeito combinado na raiz, nas OUs pai, nas OUs filhas e na conta. Uma negação herdada de um nível superior não pode ser cancelada por uma política filha mais permissiva. Mantenha o comportamento da conta de gerenciamento separado na análise, pois as SCPs não afetam suas identidades.

### Acesso confiável e administração delegada

O acesso confiável permite que um serviço da AWS compatível execute tarefas documentadas em uma organização e em suas contas em nome da organização. O serviço pode criar funções vinculadas ao serviço conforme necessário. Essa é uma integração de serviço, não uma concessão de acesso irrestrito a todos os usuários do serviço. As permissões e a documentação do serviço integrado definem suas operações.

Quando disponível, habilite ou desabilite o acesso confiável pelo console, pela CLI ou pela API do serviço integrado. Esse fluxo específico do serviço pode inicializar ou limpar recursos. Desabilitar o acesso confiável diretamente no Organizations pode impedir operações em contas novas e interromper parte da agregação, deixando para trás configurações ou recursos históricos. Entenda os efeitos antes de alterar uma integração durante a resposta a incidentes ou a desativação de um serviço.

Um administrador delegado é uma conta-membro designada para administrar um serviço compatível para a organização. Isso separa a administração do serviço da conta de gerenciamento. Não elimina a necessidade de permissões do IAM com escopo restrito, logs de auditoria ou um caminho de recuperação testado. Confirme o suporte do serviço e os pré-requisitos necessários antes de designar uma conta de segurança como administrador delegado.

### Compare controles e componentes de provisionamento

| Componente | Finalidade | O que não faz |
|---|---|---|
| Account Factory | Provisionar e inscrever contas usando modelos configurados | Substituir a revisão das necessidades de acesso específicas da carga de trabalho |
| SCP | Definir permissões máximas para identidades de contas-membro | Conceder permissões a usuários ou funções do IAM |
| Política do IAM | Conceder permissões de identidade dentro do próprio escopo | Sobrepor uma restrição de SCP aplicável |
| Acesso confiável | Permitir que um serviço compatível execute tarefas documentadas na organização | Tornar todos os usuários do serviço administradores |
| Administrador delegado | Designar uma conta-membro para administrar um serviço compatível | Tornar-se a conta de gerenciamento da organização |

## Como funciona na prática

A equipe da plataforma de logística envia uma solicitação de conta. O arquiteto de segurança verifica se a organização usa todos os recursos, confirma a OU de produção e suas políticas atuais, e verifica se as integrações de serviço solicitadas foram aprovadas. O modelo da conta fornece os dados de contato padrão, as tags do proprietário, as funções básicas e a OU pretendida. Uma exceção aprovada, como o acesso temporário a uma região adicional, é registrada separadamente com uma data de expiração e um responsável identificado.

Antes do provisionamento, a equipe lista as operações esperadas: implantação da aplicação, leitura de um parâmetro, gravação de logs e assunção da função de resposta a incidentes. A equipe identifica as permissões do IAM necessárias para cada função e as compara com os guardrails efetivos da organização. A equipe testa as políticas relevantes em uma conta piloto. Para uma alteração ampla de SCP, a AWS recomenda usar uma OU de teste ou mover contas em pequenos grupos e verificar o uso dos serviços antes de expandir.

Em uma organização do Control Tower, o administrador da nuvem usa o Account Factory para criar a conta. A conta é provisionada na raiz da organização e depois associada à OU configurada pelo fluxo de trabalho do Control Tower. A nova conta recebe os controles de governança configurados pela landing zone. A equipe verifica no painel do Control Tower a conta e os controles preventivos e de detecção habilitados.

Em uma organização que usa o Organizations diretamente, um administrador autorizado cria a conta pela conta de gerenciamento e registra a função de acesso gerada. Inicialmente, a conta herda as políticas da raiz. Em seguida, o administrador a move para a OU de destino. A equipe verifica o evento do CloudTrail e confirma que a conta aparece na organização. Mover uma conta não elimina a necessidade de testar o acesso e as integrações depois que as políticas herdadas mudarem.

Uma tabela de revisão de políticas pode registrar o caminho de permissões pretendido:

| Função | Concessão necessária | Verificação da organização | Evidência do teste |
|---|---|---|---|
| Função de implantação | Atualizar recursos aprovados da aplicação | Nenhuma negação herdada nas APIs necessárias | Implantação do pipeline na conta piloto |
| Função de execução | Ler a configuração nomeada e gravar logs | As ações de registro em log continuam disponíveis | Integridade da aplicação e chegada dos logs centralizados |
| Função de resposta a incidentes | Ler evidências e isolar recursos da carga de trabalho | As ações de emergência não são bloqueadas inadvertidamente | Exercício controlado de simulação |

Após a criação da conta, valide a visibilidade central. Configure o serviço de segurança compatível por meio do próprio fluxo de integração, habilite o acesso confiável se necessário e designe o administrador delegado, se houver suporte. Verifique a criação das funções vinculadas ao serviço e o status do serviço nas contas-membro. Documente o responsável pela integração e o processo de remoção documentado pelo fabricante. Evite remover manualmente as funções geradas como atalho. Primeiro, entenda qual integração é responsável por elas.

Por fim, teste com identidades representativas. Confirme que a função de implantação pode executar a ação limitada pretendida e não pode ultrapassar o limite definido. Confirme que a função de resposta a incidentes continua utilizável e que os logs necessários chegam à conta central. Revise as chamadas negadas em busca de um controle herdado inesperado. Mantenha juntos o modelo aprovado, a versão da política, os resultados dos testes e o proprietário da conta para que investigadores futuros possam determinar o que se pretendia no momento da criação.

:::predict Uma nova conta de produção herda uma SCP que antes impedia uma função de implantação de ler um valor de configuração necessário. O que deve fazer parte do controle de liberação?
Revise as políticas herdadas e as concessões IAM necessárias. Em seguida, teste a configuração básica da conta e a função de implantação na unidade organizacional de destino antes de iniciar a carga de trabalho.
:::

:::warning Erros comuns
- Presumir que uma conta nova não tem restrições organizacionais ignora as políticas anexadas à raiz. Revise o caminho herdado antes de criá-la.
- Criar uma conta pelo Organizations em um ambiente do Control Tower pode deixá-la sem inscrição. Use o Account Factory ou a API compatível do Control Tower.
- Uma permissão ampla de IAM não supera uma restrição de SCP. Identifique e ajuste a camada correta de política por meio de revisão.
- Remover FullAWSAccess sem substituí-la em um projeto com lista de permissão pode bloquear todas as ações na conta-membro. Modele o caminho completo das políticas antes de anexá-las.
- Desabilitar o acesso confiável diretamente pelo Organizations pode ignorar a limpeza do serviço. Quando disponível, use o próprio fluxo de desativação do serviço.
- Considerar um resultado verde de provisionamento da conta como prova de prontidão ignora falhas de registro em log e operacionais. Teste os caminhos da carga de trabalho, de segurança e de recuperação.
:::

:::exam-lens Foco no exame
- Escolha um fluxo central de provisionamento de contas que corresponda ao modelo de governança da organização.
- Preveja o efeito das políticas herdadas da raiz e das OUs sobre uma nova conta-membro.
- Diagnostique a diferença entre concessões de IAM ausentes e uma restrição de SCP.
- Explique em alto nível o que o acesso confiável e as funções vinculadas ao serviço permitem.
- Planeje uma implantação segura que teste as políticas da organização antes de anexá-las amplamente.
:::

## Resumo

- As contas-membro são criadas na raiz da organização e depois podem ser movidas para OUs.
- As políticas da raiz se aplicam imediatamente. Portanto, verifique os controles herdados durante o provisionamento.
- Use o Account Factory ou as APIs do Control Tower em uma organização gerenciada pelo Control Tower.
- As SCPs limitam as permissões em contas-membro e nunca fornecem as concessões necessárias para uma função.
- O acesso confiável habilita uma integração de serviço documentada que pode criar funções vinculadas ao serviço.
- Prefira o próprio fluxo do serviço integrado ao habilitar ou desabilitar o acesso confiável.
- Valide o acesso à conta, o registro em log, a integração de segurança e a recuperação antes de declarar a conta pronta.
