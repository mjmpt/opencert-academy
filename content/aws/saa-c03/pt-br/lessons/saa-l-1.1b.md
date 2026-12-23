---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: pt-br
title: "Funções, STS e acesso entre contas: controle de acesso baseado em funções"
summary: "Configure a confiança de função entre contas, limite a sessão temporária resultante e verifique o acesso com uma função de teste autorizada."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html
    title: "Delegate access across AWS accounts using IAM roles"
    checked: 2026-12-23
    expect: ["destination account", "originating account"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_common-scenarios_third-party.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-12-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-23
    expect: ["iam:passrole", "iam:passedtoservice"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html
    title: "AWS CLI reference: sts assume-role"
    checked: 2026-12-23
    expect: ["assumedroleuser", "role chaining", "durationseconds"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/get-caller-identity.html
    title: "AWS CLI reference: sts get-caller-identity"
    checked: 2026-12-23
    expect: ["account", "arn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Um executor de relatórios precisa de acesso entre duas contas
Uma empresa de mídia executa relatórios com uma função de carga de trabalho em uma conta de operações. Os relatórios mensais consolidados ficam em uma conta financeira separada. A equipe precisa que o executor leia os relatórios aprovados e mantenha dados brutos e uploads fora da concessão de acesso. A equipe de segurança também pergunta como distinguir a atividade do executor da atividade de um funcionário com uma função não relacionada na conta de operações.
:::

## Defina separadamente a entrada na função e o acesso subsequente

Uma função do IAM tem uma política de confiança que define quem ou o que pode assumi-la. Suas políticas de permissões ajudam a determinar o que a sessão resultante pode fazer. As credenciais temporárias emitidas pelo AWS Security Token Service representam a sessão de função assumida. A aplicação subjacente deve usar um provedor de credenciais compatível para obter e renovar credenciais temporárias. Funcionários podem obter sessões temporárias de função por meio de federação de identidades. Cargas de trabalho recebem uma função apropriada do serviço que as executa, como um perfil de instância do EC2, uma função de tarefa do ECS ou uma função de execução do Lambda.

Para acesso entre contas por meio de uma função, a conta de origem autoriza o chamador a invocar `sts:AssumeRole` na função de destino pretendida. A política de confiança da função de destino permite que o principal de origem a assuma sujeito a quaisquer condições. Depois que a chamada é bem-sucedida, a AWS avalia as tentativas de acesso que usam a sessão da função de destino. A política de confiança não concede acesso a dados por si só. Revise as permissões da função, a política de recursos, os requisitos do serviço e os controles de conta aplicáveis.

| Pergunta | Configuração a inspecionar | Observação do ensaio |
|---|---|---|
| O executor de operações pode iniciar uma sessão de função financeira? | Permissão de origem para assumir a função financeira específica e confiança de destino | A chamada retorna a identidade de sessão de função pretendida |
| Essa sessão financeira pode ler o objeto do S3 aprovado? | Ação solicitada e escopo de recurso da função de destino, mais regras de recurso aplicáveis | O relatório de treinamento conhecido abre com sucesso |
| A sessão pode ler um relatório de treinamento não aprovado ou fazer upload de um? | Restrições de privilégio mínimo e controles do lado do recurso | O serviço rejeita as solicitações fora do escopo |
| Um funcionário fora do grupo de atores aprovado pode usar o mesmo caminho? | Configuração de origem e destino para a função real do funcionário | A tentativa de assumir a função é recusada |

O STS retorna um token de sessão e uma expiração junto com as credenciais temporárias de acesso. As aplicações precisam de todos os itens exigidos e de um plano de renovação antes que expirem. Mantenha credenciais temporárias fora de logs de suporte e capturas de tela. Quando uma sessão de função já assume outra função, o encadeamento de funções na CLI e na API limita a próxima sessão a uma hora. Um trabalho que pode durar mais precisa de um mecanismo aprovado de renovação ou de outro caminho designado de credenciais.

## Adapte o exemplo de função confiável do fornecedor

O [tutorial de delegação entre contas da AWS](https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html) descreve um ator de origem que assume uma função em uma conta de destino para acessar o S3. Este exemplo confia em uma função de carga de trabalho nomeada da conta de origem. O ID da conta e o nome da função são marcadores de posição. A política de confiança pertence à função de destino. Uma política de permissões de destino separada deve permitir as leituras específicas de objetos aprovados.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::111122223333:role/ReportRunnerTraining"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

Peça à equipe proprietária da conta para conceder à função `ReportRunnerTraining` permissão de `sts:AssumeRole` para o ARN da função de destino pretendida. Vincule as permissões na conta de destino aos relatórios sintéticos e defina então a duração máxima de sessão da função de acordo com a tarefa. Evite confiança ampla para uma equipe quando a solicitação nomeia uma única função de automação. Para rastreabilidade, revise o evento de origem e a identidade de sessão de destino no CloudTrail. Use um nome de sessão consistente ou um esquema compatível de identidade de origem para ajudar os operadores a ligar a atividade à tarefa que a acionou.

Em um ambiente isolado autorizado com duas contas, use o [comando STS assume-role](https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html) com o perfil de origem. Este exemplo solicita uma sessão curta e exibe apenas seu identificador de função. É uma verificação de assunção, separada de um teste de ações em recursos. Se a função estiver configurada em um perfil de credenciais aprovado da AWS CLI, execute verificações de recursos com esse perfil em vez de exibir ou copiar manualmente credenciais temporárias.

```bash
aws sts assume-role --profile operations-training \
  --role-arn arn:aws:iam::444455556666:role/ApprovedReportReaderTraining \
  --role-session-name reconciliation-test \
  --duration-seconds 900 \
  --query 'AssumedRoleUser.Arn' --output text
```

Antes de testar recursos, execute `aws sts get-caller-identity` usando o perfil da função de destino e verifique a conta e o ARN da sessão de função. Em seguida, leia um objeto de treinamento aprovado e tente a leitura ou gravação fora do escopo usando o mesmo perfil. Uma assunção de função bem-sucedida por si só não comprova que a leitura do objeto está autorizada. Um problema de renovação de credenciais também pode interromper uma tarefa mesmo que as políticas estejam corretas. Inclua um teste após o fim da primeira sessão curta e confirme que a carga de trabalho segue o caminho de renovação esperado.

## Mantenha o acesso de terceiros e a passagem de função no escopo da tarefa

Quando um serviço de terceiros assume funções de clientes em nome de vários clientes, use o design de external ID da AWS com um valor exclusivo para o relacionamento com o cliente. Configure a política de confiança para o principal esperado do provedor e o external ID. O valor identifica o relacionamento para a verificação de confiança. Trate a autenticação do IAM e as permissões limitadas da função como os controles que protegem os dados. Peça ao provedor um teste de treinamento bem-sucedido usando o ID atribuído e verifique a recusa quando o ID obrigatório estiver ausente no ambiente isolado. No desligamento, remova a entrada de confiança e revise quaisquer permissões independentes em recursos.

Passar uma função para um serviço da AWS é uma operação diferente. Uma função de implantação pode precisar da permissão `iam:PassRole` para escolher a função de execução de uma função Lambda. Restrinja essa permissão aos ARNs de função aprovados e ao serviço da AWS de destino quando compatível. O serviço Lambda assume a função de execução conforme sua política de confiança. A pessoa que implanta a função não precisa das permissões de execução da função em sua própria sessão. Inclua o ARN da função de execução aprovada e o serviço receptor na revisão de implantação.

:::exam-lens Acompanhe o principal em cada transferência
Verifique quem pode assumir a função, qual sessão a AWS cria e o que a sessão pode fazer. Para delegação a terceiros, verifique o external ID esperado do lado da confiança. Para implantações de serviços, identifique a função que quem implanta pode passar e o serviço que a usará.
:::

## Revise o chamador e o destino juntos

Durante o ensaio, o operador da conta de origem verifica a identidade ativa antes de tentar a troca de função. A equipe de destino possui a política de confiança e confirma o ARN do chamador. Registre o ARN retornado pela chamada de assunção de função e use em seguida um perfil de treinamento aprovado configurado para assumir a função em uma verificação de destino separada e somente leitura. Um ARN de função retornado prova que o caminho de confiança funcionou. A leitura do objeto prova a autorização subsequente da API da AWS para esse objeto. Revise os dois resultados de forma independente.

Agende um segundo ensaio com uma função que o destino nunca aprovou. O resultado esperado é uma falha na assunção de função. Preserve a negação esperada junto com o teste bem-sucedido e a decisão de implantação. Se o fornecedor externo alternar para uma nova função da AWS, atualize as condições de confiança pelo processo de aprovação e repita ambos os testes. Quando o contrato terminar, remova a entrada de confiança e revise também quaisquer concessões permanentes de política de recursos ao fornecedor. Uma alteração apenas na confiança da função deixa outros caminhos de acesso aprovados para revisar.
