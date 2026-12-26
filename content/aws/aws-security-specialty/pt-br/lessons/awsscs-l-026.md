---
id: awsscs-l-026
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.1
lang: pt-br
title: Autentique workloads sem chaves AWS de longa duração
summary: Selecione credenciais de função, federação OIDC ou assunção de função entre contas para identidades de máquina.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_switch-role-ec2.html
  title: Use an IAM role to grant permissions to applications running on Amazon EC2 instances
  checked: '2026-12-13'
  expect:
  - use an IAM role to manage temporary credentials
  - role credentials are temporary and updated automatically
  - instance profile
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_oidc.html
  title: OIDC federation
  checked: '2026-12-13'
  expect:
  - do not store AWS credentials long-term
  - JSON Web Token (JWT)
  - map to an IAM role
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_temp.html
  title: Temporary security credentials in IAM
  checked: '2026-12-13'
  expect:
  - generated dynamically
  - limited lifetime
  - AWS Security Token Service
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
Uma empresa de software executa um processador de documentos no Amazon EC2, implanta infraestrutura a partir de um sistema de CI hospedado e opera um serviço de relatórios em uma conta AWS separada. Uma antiga chave de implantação foi copiada para uma variável de compilação e continuou ativa depois que o projeto mudou de equipe. A equipe de segurança precisa que cada workload comprove sua identidade sem armazenar chaves de acesso IAM reutilizáveis no código ou em arquivos de imagem.
:::

## O que você precisa saber

### Workloads devem usar funções como identidade

Uma função do IAM é uma identidade com permissões que um principal confiável pode assumir. Diferentemente de um usuário do IAM com uma chave de acesso de longa duração, uma função fornece credenciais temporárias por meio do AWS STS ou de um mecanismo de credenciais integrado ao serviço. As credenciais temporárias contêm um ID de chave de acesso, uma chave de acesso secreta e um token de sessão, além de terem um prazo de expiração. Os provedores de credenciais do AWS SDK podem obter e renovar credenciais compatíveis para muitos ambientes de computação sem que o código da aplicação incorpore as chaves.

No Amazon EC2, anexe uma função por meio de um perfil de instância. Ele disponibiliza a função por meio dos metadados da instância, onde as credenciais são temporárias e atualizadas antes de expirarem. As aplicações devem usar um AWS SDK ou provedor de credenciais compatível que renove as credenciais, em vez de copiá-las para um arquivo. Os processos em uma mesma instância compartilham sua função. Portanto, use uma função separada no nível do serviço ou um limite de implantação quando os workloads precisarem de permissões distintas. Um processo não confiável com acesso às credenciais da instância pode usar essa função.

### Use OIDC para workloads externos compatíveis

A federação OpenID Connect (OIDC) permite que um workload externo apresente um JSON Web Token (JWT) de um provedor de identidade configurado. A AWS valida o token de acordo com a relação de confiança configurada e retorna credenciais temporárias para uma função. Isso é útil para workflows de CI/CD, scripts automatizados e outros ambientes compatíveis em que o provedor de identidade do workload pode emitir o token esperado. O pipeline não precisa de um segredo AWS permanente armazenado como variável de repositório ou organização.

A política de confiança da função é essencial. Ela deve confiar no provedor OIDC pretendido e restringir as declarações que identificam o workload, como o repositório, público-alvo, branch ou ambiente esperado, quando essas declarações estiverem disponíveis e forem apropriadas para o provedor. Uma política de confiança que aceite qualquer token de um provedor amplo pode permitir que outro workload obtenha a função. A política de permissões da função limita então as ações que o workload pode executar. A política de confiança responde quem pode assumir a função. A política de permissões responde o que a sessão resultante pode fazer.

Não trate um JWT como uma credencial AWS nem como prova de que qualquer função AWS seja apropriada. A AWS avalia o provedor configurado e as condições de confiança da função. O token deve ter o emissor, o público-alvo e as declarações de assunto relevantes esperados. Uma implantação deve solicitar o token apenas para um job protegido, e a função deve permitir somente os recursos e as operações de API necessários para esse job. Use uma função separada para diferentes pipelines ou ambientes quando as permissões ou os limites de confiança forem distintos.

### Escolha o caminho de credenciais adequado

Escolha a estratégia de autenticação com base na localização do workload e no controle de identidade. O EC2 pode usar uma função de instância. Um sistema de compilação hospedado compatível pode usar OIDC. Workloads entre contas podem assumir uma função de destino confiável quando o principal de origem pode chamar o STS. Desenvolvedores podem obter credenciais temporárias de função por meio de um perfil local aprovado.

Chaves IAM de longa duração são difíceis de inventariar e rotacionar e podem vazar por imagens, logs ou saída de compilação. Se uma integração legada ainda não puder usar federação, armazene o segredo em um sistema de segredos aprovado, restrinja e monitore o acesso, faça a rotação e acompanhe sua remoção.

As credenciais temporárias expiram, mas não presuma que a expiração seja o único controle de resposta a incidentes. A AWS avalia as permissões em cada solicitação, portanto, alterar as permissões da função pode restringir credenciais já emitidas. Registre os nomes das sessões de função e o contexto de identidade do workload para que as investigações possam distinguir jobs de implantação e serviços.

### Separe a autenticação do workload da autorização

A autenticação comprova qual workload fez uma solicitação. A autorização decorre das permissões da função e das políticas aplicáveis de recursos e da organização. Assumir uma função com sucesso confirma a confiança, mas não comprova que a política do S3 ou a política de uma chave KMS permita o acesso solicitado.

Para acesso entre contas, a política de confiança da função de destino deve permitir o principal de origem, e o principal de origem precisa de permissão para chamar `sts:AssumeRole` para essa função. Ambas as contas participam do projeto de confiança. Alguns acordos com terceiros também usam um ID externo para lidar com o problema do deputado confuso, mas ele não substitui um principal validado nem permissões com escopo restrito.

| Localização do workload | Caminho de identidade preferencial | Tratamento das credenciais |
|---|---|---|
| Aplicação no Amazon EC2 | Perfil de instância com uma função do IAM | O SDK recupera e renova credenciais temporárias |
| Sistema de CI/CD hospedado com suporte a OIDC | Provedor OIDC e confiança da função com escopo restrito | O job troca um token de identidade por credenciais temporárias |
| Workload em outra conta AWS | Função da conta de destino assumida pela função de origem autorizada | Sessão do STS limitada pela confiança e pelas permissões |
| Sistema legado sem suporte à federação | Segredo gerenciado como controle transitório | Limitar, monitorar, rotacionar e planejar a remoção |

## Como funciona na prática

Para o processador de documentos, crie uma função que confie no serviço EC2 e conceda a ela somente as ações necessárias sobre objetos no prefixo do bucket da aplicação. Anexe a função à instância por meio de um perfil de instância. Configure a aplicação para usar a cadeia normal de provedores de credenciais do SDK. Não defina `AWS_ACCESS_KEY_ID` e `AWS_SECRET_ACCESS_KEY` na imagem. Durante uma implantação, confirme que o processo consegue ler os objetos necessários e não consegue listar buckets sem relação com a tarefa nem gravar em prefixos protegidos.

Para um workflow de CI, crie ou valide um provedor OIDC do IAM para o emissor do CI. Crie uma função de implantação cuja política de confiança especifique esse provedor e condicione o público-alvo e o assunto permitidos ao repositório e ao contexto de implantação pretendidos. O job de CI solicita um token de identidade, chama o STS para trocá-lo por credenciais temporárias e executa os comandos de implantação com essa função. Mantenha separadas as funções de produção e de teste se as identidades ou os privilégios dos jobs forem distintos. Revise a política de confiança renderizada e teste tanto um job permitido quanto um job de um repositório ou branch não autorizado.

Para o serviço de relatórios em uma conta separada, permita que sua função de execução assuma uma função de destino na conta de dados. A função de origem precisa de permissão para solicitar essa função específica. A política de confiança da função de destino identifica a conta ou função de origem e quaisquer condições necessárias. A política de permissões da função de destino concede somente acesso de leitura aos dados necessários para os relatórios. Teste também as políticas de recursos e de chaves da conta de dados. Um `AssumeRole` bem-sucedido não contorna uma política de recursos ou uma política de chave KMS restritiva.

Ao diagnosticar uma falha, analise separadamente a obtenção do token, a assunção da função, a renovação de credenciais e a autorização do serviço. Um token OIDC expirado ou rejeitado aponta para o emissor, o público-alvo, o assunto ou a configuração do job. Uma resposta de acesso negado do STS aponta para a confiança ou as permissões de origem. Credenciais que funcionam inicialmente e falham depois podem indicar que a aplicação as armazenou em cache, em vez de usar um provedor que as renova. Uma negação de acesso no nível do serviço após a assunção da função exige a revisão das políticas de identidade, das políticas de recursos, dos limites de permissões e dos controles da organização.

:::predict Verificação de evidências: Um executor de compilação armazena atualmente uma chave de acesso do IAM na configuração, e a carga de trabalho oferece suporte à federação OIDC. Qual forma de obter credenciais deve substituir a chave armazenada?
Configure a carga de trabalho para obter credenciais temporárias de função por meio da relação de confiança OIDC compatível. Restrinja a confiança da função às declarações de identidade esperadas e conceda somente as ações de compilação necessárias. Valide a emissão de credenciais e as permissões. Depois, revogue e remova a chave de longa duração da configuração do executor.
:::

:::warning Armadilhas comuns
- **Incorporar uma chave de acesso IAM em uma imagem de contêiner.** Use uma função ou um fluxo OIDC para que o workload obtenha credenciais temporárias em tempo de execução.
- **Conceder à função do EC2 permissões para todos os processos em um host compartilhado.** Separe os workloads ou use funções no nível do serviço quando disponíveis.
- **Confiar em um emissor OIDC sem condições para as declarações.** Restrinja quais identidades de workload podem trocar seus tokens pela função.
- **Presumir que a política de confiança da função concede permissões ao serviço.** A confiança controla a assunção; as políticas de permissões controlam as ações.
- **Armazenar credenciais temporárias em cache além do prazo de expiração.** Use um provedor compatível que as renove e trate os erros de renovação.
- **Presumir que assumir uma função garante acesso a um recurso.** Verifique também as políticas de recursos, as políticas de chaves KMS e os controles da organização.
:::

:::exam-lens Foco no exame
- Substitua chaves incorporadas de longa duração por funções de workload e credenciais temporárias.
- Associe aplicações EC2 a um perfil de instância e à entrega de credenciais baseada em função.
- Use federação OIDC para automação externa compatível sem segredos AWS armazenados.
- Avalie tanto a autoridade do chamador para assumir uma função quanto a política de confiança da função de destino.
- Solucione falhas de autenticação separadamente das falhas de autorização.
:::

## Resumo

- Prefira credenciais temporárias de função para pessoas e workloads que acessam a AWS.
- Aplicações EC2 podem receber credenciais de função por meio de um perfil de instância e dos metadados.
- OIDC permite que um workload externo compatível troque um JWT por credenciais de função.
- As condições de confiança identificam quem pode assumir uma função; as políticas de permissões limitam as ações da sessão.
- O acesso entre contas e a recursos deve satisfazer os controles em ambos os lados da solicitação.
