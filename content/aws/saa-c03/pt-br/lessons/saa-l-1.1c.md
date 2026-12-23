---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: pt-br
title: "Segurança multicontas: Organizations, SCPs, Control Tower, Identity Center e federação"
summary: "Separe os controles de conta do acesso de usuários e verifique os controles herdados ao longo de uma hierarquia do AWS Organizations."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Duas contas da AWS adquiridas precisam seguir os controles de produção
Uma empresa adquire um serviço que usa duas contas da AWS. Os recursos de produção devem entrar no projeto existente de registro em log e acesso. Os desenvolvedores precisam de permissões mais amplas para experimentação em um ambiente isolado dedicado. O auditor pergunta como saber se uma restrição é herdada de uma unidade organizacional, se os engenheiros corretos têm acesso à conta e se uma implantação foi bloqueada ou apenas sinalizada.
:::

## Defina os limites e responsabilidades das contas

O AWS Organizations agrupa contas em unidades organizacionais (OUs). Comece com grupos baseados em requisitos compartilhados, como produção e ambiente isolado. Uma conta separa a propriedade de recursos e cria um limite para muitas cotas de serviço e permissões. Uma OU agrupa contas para gerenciamento comum de políticas. Mantenha contas separadas para responsabilidades como arquivamento de logs e auditoria quando a organização precisar de operadores distintos e separação mais rígida. Determine onde ocorrem a criação de contas, as alterações de políticas e a administração delegada.

Use o AWS Control Tower quando a equipe precisar de uma configuração gerenciada de landing zone e integração repetível de contas. O Account Factory dá suporte ao provisionamento padronizado de contas. Defina quais recursos básicos, funções autorizadas e configurações de registro em log devem existir antes de uma equipe receber sua conta. Ao integrar uma conta existente, compare seus recursos e configurações atuais com os requisitos da landing zone e verifique a compatibilidade. Registre a OU exata e os controles antes de movê-la. Algumas aplicações dependem de uma permissão permitida em uma OU e restrita em outra, então teste primeiro seus caminhos documentados.

| Pergunta | Mecanismo | Evidência |
|---|---|---|
| O que um principal abrangido nesta conta membro pode tentar no máximo? | Service control policy | SCPs diretas e herdadas e uma solicitação verificada com o principal pretendido |
| Quais permissões permanecem possíveis em um recurso abrangido da organização? | Resource control policy | Escopo de serviços compatíveis e controles do lado do recurso |
| Quais funcionários podem iniciar uma sessão de conta com uma função atribuída? | Permission set e atribuição do IAM Identity Center | Associação a grupos, atribuição de conta e login esperado bem-sucedido |
| Um recurso compatível provisionado por modelo pode passar em uma linha de base antes da criação? | Controle proativo do Control Tower | Resultado do provisionamento do CloudFormation para o modelo testado |
| Os recursos já implantados cumprem uma regra? | Controle detetivo | Uma descoberta ou resultado de conformidade com responsável registrado |

## Separe o controle da concessão real

Uma SCP limita as permissões máximas possíveis dos principais afetados em contas membro. Ela não concede essas permissões. Por exemplo, um permission set do Identity Center pode fornecer permissão para descrever instâncias EC2 enquanto uma política de OU restringe ações fora do projeto de implantação aprovado. Usuários e funções na conta de gerenciamento do Organizations não são afetados por SCPs. Use identidades de prática cuidadosamente delimitadas em uma conta membro para testar o controle e reserve a conta de gerenciamento para o trabalho organizacional necessário.

Uma RCP define as permissões máximas disponíveis nos recursos compatíveis da organização. RCPs são um tipo de política separado para o lado do recurso no acesso. Verifique a lista atual de serviços compatíveis antes de depender de uma. Uma RCP sozinha não concede acesso a um engenheiro. Revise alterações de autorização de recursos junto com as políticas do IAM que concedem permissões e os controles de conta aplicáveis. Uma política copiada com escopo amplo de recursos pode afetar aplicações não listadas no ticket de mudança original. Comece com uma OU de ambiente isolado e teste o caminho aprovado da aplicação e uma solicitação recusada.

Os permission sets do IAM Identity Center são conjuntos reutilizáveis de políticas para acesso às contas da AWS atribuídas. Atribua um grupo de negócios específico às contas pretendidas com o permission set relevante. Para a aquisição, conceda à equipe operacional seu acesso esperado de leitura em produção separadamente da implantação no ambiente isolado. Um logon único bem-sucedido prova apenas que o provedor de identidade admite o usuário. Confirme que a sessão atribuída está disponível para a conta pretendida e que outra conta está fora da atribuição. Verifique a sincronização de grupos do provedor de identidade e a saúde da MFA conforme o procedimento de login aprovado.

## Inspecione políticas diretas e herdadas durante a movimentação

A [referência da AWS CLI do Organizations](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples) inclui um exemplo que recupera SCPs anexadas diretamente a uma conta. Esta versão somente leitura usa um ID de conta membro ilustrativo e seleciona identificadores e nomes. Execute-a em uma sessão autorizada de administração da organização em um ambiente isolado.

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

Uma lista direta pode estar vazia ou conter apenas uma política básica enquanto mais restrições são herdadas. Inspecione a OU pai da conta e cada ancestral até a raiz da organização. Use o mesmo comando com o ID da OU ou da raiz para inspecionar anexos diretos nesses níveis. Leia as regras e condições aplicáveis em cada política. Um nome de política anexada sozinho não demonstra quais operações ela permite. Preserve a hierarquia, os IDs de políticas diretas e as operações exatas verificadas no registro de mudança.

Por exemplo, a OU de produção permite um fluxo de auditoria somente leitura em uma Região aprovada, e a OU de ambiente isolado tem uma linha de base diferente. Ao mover a conta adquirida, inspecione quais políticas pai mudarão e use então uma implantação ou leitura sintética aprovada para verificar o resultado nessa conta. Compare o permission set usado pelo usuário com a identidade da sessão de função no registro da solicitação. Se a operação for negada, mantenha tanto a declaração de permissão do IAM quanto a referência da política organizacional aplicável na revisão. Não dependa da reprodução a partir da conta de gerenciamento para determinar se uma SCP de conta membro se aplica.

## Escolha um comportamento do Control Tower para o requisito de garantia

Controles preventivos restringem operações selecionadas. Controles detetivos podem identificar recursos implantados cuja configuração viola uma regra e fornecer evidências para a equipe investigar. Controles proativos podem verificar declarações de recursos compatíveis antes do provisionamento por meio do CloudFormation. Verifique como o controle selecionado é implementado e quais contas e Regiões ele cobre. Se um engenheiro criar um recurso por outro caminho, um controle proativo para CloudFormation não valida sozinho esse caminho de implantação.

Registre em log a primeira implantação de produção da conta e verifique se o destino central de logs esperado recebe seu registro. Atribua um responsável para agir em um resultado detetivo e um responsável para aprovar uma exceção temporária. Ensaie como a equipe retornará a conta ao estado aprovado anterior se a integração ou uma movimentação de OU alterar inesperadamente as permissões necessárias. Uma conta com um rótulo correto ainda pode ter desvio ou uma atribuição de grupo ausente. Feche o ticket com o comportamento observado da aplicação e os controles da conta.

:::exam-lens Localize as concessões de permissão e os limites organizacionais
O Organizations fornece a hierarquia. SCPs e RCPs definem limites em seu escopo compatível, o Identity Center atribui usuários e grupos a permission sets e o Control Tower fornece controles de landing zone. Verifique o caminho da política herdada e a sessão real da conta antes de julgar o acesso resultante.
:::

## Registre a movimentação como uma mudança

Faça o inventário da conta antes da movimentação e registre os anexos de políticas em ambos os caminhos de OU. Peça ao responsável pela carga de trabalho para executar uma verificação somente leitura em produção e sua implantação de teste normal na conta de testes apropriada. O responsável pela aplicação pode identificar uma falha causada pelo novo controle antes que outras contas sigam o mesmo caminho.
