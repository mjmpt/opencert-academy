---
id: awsscs-l-033
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: pt-br
title: Controles do ciclo de vida de segredos para credenciais de aplicações
summary: Selecione um armazenamento gerenciado de segredos, restrinja o acesso à recuperação, faça a rotação das credenciais e evite a divulgação
  por meio dos caminhos de implantação e registro em logs.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/best-practices.html
  title: AWS Secrets Manager best practices
  checked: '2026-12-13'
  expect:
  - Store credentials and other sensitive information in AWS Secrets Manager
  - Rotate your secrets
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/what-is-a-parameter.html
  title: Parameter Store reference
  checked: '2026-12-13'
  expect:
  - For secrets such as database credentials, API keys, or tokens, we recommend AWS Secrets Manager
  - Only the parameter value is encrypted
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: '2026-12-13'
  expect:
  - Rotation is the process of periodically updating a secret.
  - Rotation is the process of periodically updating a secret.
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
Um varejista regional recebe uma constatação de auditoria depois que uma senha de banco de dados aparece em um repositório de implantação. A equipe de aplicações também compartilha um único login de banco de dados entre um trabalho em lote e dois serviços Web. Você precisa mover a credencial para um armazenamento controlado, limitar quais cargas de trabalho podem recuperá-la e estabelecer um processo de rotação que não cause uma interrupção evitável.
:::

## O que você precisa saber

### Escolha o armazenamento conforme a necessidade do ciclo de vida

Um segredo é um dado confidencial que concede acesso ou permite operações criptográficas. Entre os exemplos estão senhas de banco de dados, tokens de API, chaves privadas e credenciais de terceiros. Um valor não se torna seguro simplesmente por ser colocado em um arquivo de configuração ou codificado em Base64. Trate a credencial como comprometida se ela tiver sido enviada ao repositório, colada em um chamado ou registrada em um log. Remova o caminho de exposição, faça a rotação do valor e avalie onde podem existir cópias anteriores.

O AWS Secrets Manager foi projetado para credenciais e outros segredos. Seus recursos de ciclo de vida incluem versões gerenciadas, integração de rotação, controles de acesso refinados e replicação. O Systems Manager Parameter Store é útil para configuração centralizada e também oferece suporte a parâmetros criptografados `SecureString`. A AWS recomenda o Secrets Manager para credenciais que exigem rotação automática, acesso entre contas ou controles de auditoria detalhados. Um `SecureString` ainda é adequado para alguns valores de configuração criptografados, mas não fornece, por si só, um fluxo de trabalho de rotação.

Use o requisito operacional para decidir. Um endpoint estático ou um valor de configuração criptografado que não passa por rotação pode ser adequado ao Parameter Store. Uma senha de banco de dados que precisa ser alterada em uma programação deve usar o Secrets Manager com um projeto de rotação testado. Isso não significa que um serviço seja universalmente mais seguro. Ambos dependem de permissões do IAM e do KMS, e uma entidade principal autorizada a recuperar texto simples ainda pode divulgá-lo.

### Os direitos de recuperação são separados do armazenamento

Uma carga de trabalho deve recuperar apenas o segredo de que precisa. Atribua à aplicação uma função do IAM e permita a ação de leitura específica no ARN do segredo específico. Evite políticas amplas, como acesso a todos os segredos de uma conta. Separe as credenciais de produção e não produção e evite usar chaves de acesso de longa duração de um administrador humano em um serviço. A identidade usada pela carga de trabalho deve ter duração curta e ser obtida pelo mecanismo de função da AWS compatível com ela.

Um caminho de recuperação bem-sucedido depende de mais de uma permissão. O chamador precisa de permissão para a operação do Secrets Manager. Se o segredo usar uma chave do KMS gerenciada pelo cliente, o chamador também precisará da autorização aplicável do KMS, sujeita à avaliação das políticas do IAM e da chave. Políticas de recursos podem oferecer suporte ao acesso entre contas quando configuradas com as permissões necessárias do KMS. Uma negação em uma política de chave ou controle organizacional ainda pode bloquear a descriptografia. Depure a cadeia de autorização usando o ARN do segredo, a identidade do chamador, a região e a chave do KMS, em vez de ampliar o acesso para toda a conta.

### A rotação altera os dois lados de uma credencial

A rotação é uma atualização coordenada: o armazenamento de segredos recebe um novo valor e o banco de dados ou serviço de destino aceita esse valor. Uma função de rotação executa as operações específicas do serviço. Para credenciais de banco de dados, um fluxo de trabalho pode criar uma credencial pendente, testá-la e então defini-la como atual depois que o banco de dados a aceitar. As operações exatas dependem do mecanismo do banco de dados e da estratégia de rotação. Não presuma que apenas habilitar uma programação garanta um resultado seguro.

Antes de habilitar a rotação, confirme a conectividade de rede entre a função de rotação e o banco de dados, a permissão para ler e atualizar o segredo e a permissão para atualizar a credencial de destino. Verifique se a aplicação recupera valores atuais em vez de armazenar indefinidamente em cache um valor obsoleto. Se um cliente armazenar segredos em cache, defina um intervalo de atualização limitado e determine como ele reagirá a uma falha de autenticação. Teste o caminho completo em um ambiente de não produção, incluindo reversão e alertas. A rotação pode revelar defeitos da aplicação que as credenciais estáticas ocultavam.

### Reduza a exposição secundária

Os valores dos segredos podem vazar por meio do histórico de comandos, argumentos de processos, logs de depuração, relatórios de falhas, saída de compilação e pacotes de suporte. Evite passar credenciais literais na linha de comando. Use uma API de recuperação segura em tempo de execução, mantenha o valor na memória apenas pelo tempo necessário e garanta que a aplicação nunca registre em logs objetos de solicitação que o contenham. Não coloque valores de segredos em nomes de recursos, etiquetas, descrições ou nomes de parâmetros. O Parameter Store criptografa apenas o valor `SecureString`; os metadados permanecem visíveis para entidades principais com acesso a metadados.

Para o trabalho local, use uma credencial de desenvolvimento separada com acesso limitado aos dados. Não copie segredos de produção para o ambiente de um desenvolvedor. As verificações de repositório podem encontrar exposições, mas não conseguem apagar cópias existentes; portanto, faça a rotação dos valores expostos e siga o processo de resposta a incidentes.

### Compare as opções de armazenamento gerenciado

| Necessidade | Secrets Manager | Parameter Store |
|---|---|---|
| Credencial com rotação programada | Integração de rotação desenvolvida especificamente para esse fim | `SecureString` criptografa um valor, mas não fornece rotação automática |
| Configuração centralizada não secreta | Pode armazenar valores secretos, mas isso pode ser desnecessário | `String` ou `StringList` é adequado à configuração comum |
| Valor criptografado com KMS | Valor do segredo criptografado com criptografia de envelope baseada no KMS | Valor `SecureString` criptografado com o KMS |
| Projeto de acesso | IAM, políticas de recursos e autorização do KMS | Acesso a parâmetros pelo IAM e, para `SecureString`, autorização do KMS |
| Confidencialidade dos metadados | Nomes, descrições, etiquetas e configurações de rotação não são secretos | Nomes e descrições dos parâmetros não são criptografados |

## Como funciona na prática

O varejista cria um segredo para cada limite de aplicação, como `prod/orders/database`. A carga de trabalho é executada com uma função do IAM restrita a esse segredo. Uma função de operações separada pode configurar a rotação, enquanto a função da aplicação não pode alterar o segredo nem sua programação. Primeiro, a equipe testa a recuperação e a rotação em um banco de dados de preparação. Em seguida, implanta a alteração de recuperação em tempo de execução, confirma que as conexões com o banco de dados estão funcionando e programa a rotação de produção para um período observado de baixo tráfego.

Uma instrução de política ilustrativa para a função da aplicação é intencionalmente restrita. Substitua a conta, a região e o ARN de exemplo pelos identificadores reais do recurso. A política concede apenas acesso de leitura; ela não permite criar ou excluir segredos nem configurar a rotação.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["secretsmanager:GetSecretValue"],
    "Resource": "arn:aws:secretsmanager:us-east-1:111122223333:secret:prod/orders/database-AbCdEf"
  }]
}
```

A chave de criptografia do segredo e sua política de recursos também podem ser relevantes, especialmente no caso de uma chave gerenciada pelo cliente ou de uso entre contas. Teste com a função real da aplicação. Não teste apenas com uma identidade de administrador, pois os direitos amplos dela podem ocultar permissões ausentes para a carga de trabalho. Use o CloudTrail e os logs do serviço para confirmar que a entidade principal esperada acessou o segredo, garantindo que os logs da aplicação registrem apenas um sinal de sucesso ou falha, e não o valor retornado.

Planeje a rotação com verificações mensuráveis. Registre o estado sem copiar a credencial para um chamado. Verifique se a função consegue se conectar ao banco de dados e tem as permissões de função necessárias. Teste uma nova conexão autenticada, a reinicialização da aplicação, a atualização do cache e a resposta a uma credencial rejeitada. Uma conexão aberta antiga não comprova que novas conexões possam ser autenticadas.

Após a implantação, monitore falhas de rotação e erros de autenticação. Direcione os alertas a um responsável que consiga distinguir uma falha de rotação de uma interrupção da aplicação. Se a rotação falhar antes que o destino aceite o novo valor, mantenha o serviço disponível e investigue a etapa que falhou. Se o destino tiver sido alterado, mas o armazenamento de segredos não avançar para a versão esperada, siga o procedimento de recuperação documentado para essa estratégia de rotação. Nunca resolva um incidente de rotação imprimindo o valor em uma transcrição de terminal compartilhada.

:::predict Uma senha de banco de dados foi enviada para um repositório de implantação, e três cargas de trabalho a compartilham. O que o responsável pelo incidente deve fazer primeiro?
Trate a credencial como exposta, troque-a no banco de dados, armazene o novo valor no repositório de segredos aprovado e migre as cargas de trabalho para acessos distintos com privilégio mínimo.
:::

:::warning Erros comuns
- **Tratar o armazenamento criptografado como rotação automática.** `SecureString` protege um valor em repouso, mas um processo separado precisa alterar a credencial de destino e o valor armazenado.
- **Conceder acesso de leitura a toda a conta.** Restrinja a função ao segredo de que ela precisa e, em seguida, adicione permissões do KMS apenas quando a chave selecionada exigir.
- **Fazer a rotação sem testar os consumidores.** Valide novas conexões, caches, conjuntos de conexões e o comportamento na reinicialização antes de programar a rotação em produção.
- **Colocar credenciais em argumentos de comandos.** O histórico do shell, a inspeção de processos e os logs de automação podem expor valores literais.
- **Acreditar que os metadados do segredo são confidenciais.** Não inclua senhas, tokens nem detalhes confidenciais de clientes em nomes e descrições.
- **Presumir que uma recuperação bem-sucedida significa tratamento seguro.** Revise os logs, os rastreamentos e os relatórios de erros da aplicação para impedir que os valores recuperados sejam expostos.
:::

:::exam-lens Foco no exame
- Escolha o Secrets Manager quando as credenciais precisarem de rotação gerenciada ou de outros controles do ciclo de vida de segredos.
- Diferencie o armazenamento de segredos das permissões do IAM e do KMS necessárias para recuperar texto simples.
- Projete o acesso da carga de trabalho com uma função e um recurso de segredo de escopo restrito.
- Identifique caminhos de metadados, linha de comando e registro em logs que podem revelar valores confidenciais.
- Trate a rotação como uma alteração coordenada no armazenamento, no sistema de destino e nos consumidores da aplicação.
:::

## Resumo

- O Secrets Manager foi projetado para credenciais e necessidades do ciclo de vida, como rotação.
- O Parameter Store `SecureString` criptografa seu valor, mas não faz a rotação de uma credencial por conta própria.
- A recuperação depende das permissões do serviço da entidade principal e da autorização aplicável do KMS.
- A rotação precisa funcionar tanto para o armazenamento de credenciais quanto para o banco de dados ou serviço de destino.
- Nomes, logs, históricos de comandos e artefatos copiados podem expor informações mesmo quando o valor está criptografado em repouso.
