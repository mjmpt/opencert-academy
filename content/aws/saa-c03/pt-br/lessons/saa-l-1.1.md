---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: pt-br
title: "Acesso seguro aos recursos da AWS: identidades IAM, políticas e lógica de avaliação"
summary: "Projete uma função da AWS com privilégio mínimo, valide sua política de identidade e verifique tanto as operações permitidas quanto as negadas."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-23
    expect: ["temporary credentials", "least-privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_testing-policies.html
    title: "IAM policy testing with the IAM policy simulator"
    checked: 2026-12-23
    expect: ["policy simulator", "live aws environment"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html
    title: "IAM Access Analyzer examples using AWS CLI"
    checked: 2026-12-23
    expect: ["validate-policy", "policy-document"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A auditoria pergunta quem pode baixar os relatórios financeiros
Uma empresa de mídia encontra credenciais permanentes da AWS em laptops de desenvolvedores e nenhum responsável claro para acessos legados. A equipe financeira pede para conceder a um executor de conciliação acesso de leitura aos relatórios aprovados e manter os demais dados restritos. Também é preciso demonstrar que os funcionários usam sessões temporárias e que novas cargas de trabalho recebem apenas as permissões descritas em seus tickets de suporte.
:::

## Escolha a identidade antes de escrever as permissões

Use o usuário raiz da conta da AWS para tarefas em nível de conta que o exijam. Proteja seu login, exija MFA e remova quaisquer chaves de acesso raiz. Mantenha um procedimento autorizado de recuperação para a conta. Em uma organização que gerencia centralmente o acesso raiz das contas membro, examine a abordagem da organização para credenciais raiz de membros e tarefas privilegiadas. A administração de rotina pertence a uma função administrativa atribuída separadamente, com sessões identificáveis e registro em log.

Use federação, como o IAM Identity Center, para funcionários que acessam a AWS. Eles fazem login pelo provedor de identidade configurado e obtêm sessões temporárias com o acesso aprovado. Associe a MFA ao fluxo de login configurado e faça testes com uma identidade de teste dedicada. Um usuário do IAM é uma identidade persistente e pode ser necessário para uma ferramenta legada documentada, mas aplique privilégio mínimo e um plano revisado pelo responsável para quaisquer credenciais necessárias. Um grupo do IAM reúne usuários do IAM para atribuição de permissões. Ele não pode, por si só, ser um principal em uma política de recursos.

As cargas de trabalho recebem permissões por meio de uma função do IAM compatível com seu serviço de computação. A função tem uma política de confiança que determina quem ou o que pode assumi-la e uma política de permissões que determina quais ações a sessão resultante pode executar. Mantenha a função da aplicação separada da pessoa que faz a implantação, para que cada um tenha apenas as permissões necessárias. No ticket financeiro, o trabalho de conciliação precisa ler os relatórios armazenados. Quem implanta pode precisar de permissões distintas de compilação e implantação sem reter também permissão para ler os relatórios.

## Aplique a avaliação de políticas a uma solicitação concreta

| Política | Finalidade | Pergunta a verificar |
|---|---|---|
| Política baseada em identidade | Concede permissões selecionadas a um usuário, grupo ou função | A ação solicitada é permitida para o recurso exato? |
| Política baseada em recursos | Controla quais principais podem acessar um recurso compatível | O recurso confia na identidade ou na conta pretendida? |
| Permissions boundary | Limita as permissões baseadas em identidade que um usuário ou função pode receber | A identidade delegada está restrita ao conjunto aprovado de permissões? |
| Service control policy | Define um limite máximo de permissões para as contas abrangidas em uma organização | O controle permite a atividade nessa conta membro? |
| Resource control policy | Define as permissões disponíveis nos recursos abrangidos em uma organização | O controle do lado do recurso permite a operação solicitada? |
| Política de sessão | Limita as permissões de uma sessão temporária | A ação cabe no escopo da sessão atual? |

Comece pela solicitação exata. Registre o principal, a ação, o recurso e quaisquer valores de condição usados pela política. As solicitações não têm permissão por padrão. Uma negação explícita aplicável se sobrepõe a uma permissão. Para uma identidade permitida por uma política de identidade, avalie também seu permissions boundary e os controles organizacionais aplicáveis, além dessa política. Em uma configuração real, uma política de recursos ou confiança entre contas e um requisito de autorização específico do serviço também podem afetar o resultado. Use a documentação de avaliação para saber quais políticas se aplicam a esse principal e recurso em vez de tratar um pequeno exercício como um simulador completo de políticas da AWS.

Ao delegar a criação de funções, exija um permissions boundary aprovado quando aplicável e limite quem pode alterar o limite ou a relação de confiança. Um permissions boundary sozinho não concede permissão. Se a função precisar de um novo caminho de dados, revise a solicitação de permissão em relação à carga de trabalho esperada e preserve a versão funcional anterior da política. Avalie a reutilização e o escopo de uma política gerenciada pelo cliente antes de anexar uma política gerenciada ampla a todo um grupo.

## Adapte o exemplo de política do S3 do fornecedor

Os [exemplos de políticas baseadas em identidade do Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) mostram permissões de objetos restritas a um prefixo. Esta adaptação é para o executor de tarefas que recupera objetos com chaves conhecidas no prefixo de treinamento aprovado. Salve-a como `reports-read.json` em um diretório de prática. O nome do bucket é ilustrativo. A listagem de um bucket do S3 usa um ARN de bucket e a ação `s3:ListBucket`. Já a leitura de um objeto conhecido usa `s3:GetObject` e um ARN de objeto. O ticket do executor exige leituras de objetos sem uma operação separada de listagem.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadApprovedReports",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::finance-training/approved/*"
    }
  ]
}
```

O [exemplo de validação de políticas da AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html) usa o comando `validate-policy` do IAM Access Analyzer. Esta variante seleciona explicitamente `IDENTITY_POLICY` porque o exemplo se destina às permissões de uma função. Execute com uma identidade autorizada da AWS CLI v2 em um ambiente isolado. O comando analisa o documento local e não o anexa nem concede permissão.

```bash
aws accessanalyzer validate-policy --region eu-west-1 \
  --policy-type IDENTITY_POLICY --policy-document file://reports-read.json
```

Examine os resultados da validação e compare a ação permitida e o ARN com o ticket da tarefa. A validação verifica o documento em relação à gramática e às práticas recomendadas das políticas do IAM. Verifique o acesso real separadamente porque o resultado não representa todas as políticas e condições de acesso de uma conta implantada. Em um ambiente isolado com relatórios sintéticos, assuma a função de treinamento e leia um objeto conhecido em `approved/`. Tente um objeto conhecido em outro prefixo de teste e verifique se o acesso é negado. Confirme também que uma operação de gravação permanece fora das ações permitidas. Se a leitura aprovada falhar, examine o principal exato e o contexto da solicitação, as permissões da função e os controles do bucket. Registre os resultados observados sem expor o conteúdo dos relatórios.

Mantenha atualizadas as evidências de permissões da tarefa. O responsável pela função revisa a lista de ações aprovadas e remove privilégios quando a tarefa muda. Descobertas do IAM Access Analyzer, atividades do CloudTrail e dados de último acesso podem apoiar a revisão. Algumas operações são pouco frequentes, como a recuperação periódica. Verifique esses casos de uso com a equipe responsável antes de decidir se uma permissão aparentemente sem uso pode ser removida com segurança. Uma revisão distingue o acesso necessário nas operações de rotina do acesso de emergência regido por um fluxo separado.

:::exam-lens Associe o tipo de política à decisão de acesso
Identifique o ator e a solicitação exata. Uma política de confiança controla quem pode assumir uma função. Políticas de identidade ou de recursos fornecem permissões, e limites e controles da organização restringem o escopo quando aplicável. Um projeto verificado de privilégio mínimo inclui o acesso esperado bem-sucedido e a evidência de que ações fora do escopo são recusadas.
:::

## Faça novos testes quando a carga de trabalho ou o caminho mudar

Execute a verificação de política com a mesma função que a carga de trabalho usará. Um desenvolvedor executando um comando com um perfil administrativo exercita um conjunto diferente de permissões e não pode verificar a implantação. Configure dois objetos no mesmo bucket de treinamento. Coloque um dentro do prefixo aprovado e outro ao lado dele. A leitura permitida deve retornar o objeto aprovado. A leitura adjacente deve retornar um erro de autorização. Registre o ARN da função, o bucket e a chave do objeto para cada teste. Mantenha o conteúdo dos objetos fora do ticket.

O responsável pela mudança pode então revisar um acompanhamento comum. A carga de trabalho precisa encontrar relatórios usando um prefixo de data. Adicionar `s3:ListBucket` ao bucket aprovado é uma mudança distinta de adicionar `s3:GetObject` a um ARN de objeto. Avalie o filtro de prefixo pretendido e inclua uma tentativa de listagem contra um prefixo vizinho no próximo teste. Mantenha as permissões do caminho de leitura implantado anteriormente durante todo o teste.
