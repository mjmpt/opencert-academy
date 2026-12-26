---
id: sap-l-2.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.1
lang: pt-br
title: Avaliação de políticas, limites e políticas de controle de serviço em profundidade
summary: A negação explícita sempre vence qualquer permissão. Limites e SCPs limitam permissões, nunca as concedem. O acesso entre contas geralmente
  precisa de permissões dos dois lados. Condições podem transformar uma permissão correspondente em uma negação. Barreiras precisam de testes
  e caminhos de exceção protegidos.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-10
  expect:
  - policy evaluation logic
  - explicit deny
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities (AWS)
  checked: 2026-12-10
  expect:
  - permissions boundaries
  - permissions boundary
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: 2026-12-10
  expect:
  - service control polic
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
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
Dois incidentes confundem uma equipe de plataforma. Um desenvolvedor com uma política de Allow ainda recebe AccessDenied em uma conta de produção, e um membro da equipe de segurança muda uma política de função esperando um acesso mais amplo, sem efeito. Separadamente, a liderança se preocupa que um administrador de uma conta de carga de trabalho possa desativar o logging. Você precisa explicar como políticas de identidade, políticas de recurso, limites, políticas de sessão e políticas de controle de serviço se combinam, e projetar barreiras que limitem contas sem conceder acesso.
:::

## O que você precisa saber

### Como uma requisição é avaliada

A AWS avalia toda política aplicável a uma requisição. A avaliação começa de uma negação implícita: sem nenhuma permissão, a requisição é negada. Uma negação explícita em qualquer política aplicável vence toda permissão. Dentro de uma conta, uma permissão em uma política baseada em identidade ou em uma política baseada em recurso que nomeia o principal pode satisfazer o requisito de permissão, sujeita a limites. Entre contas, em geral os dois lados devem permitir: a política de identidade do principal na conta dele e uma política de recurso na conta do recurso, a menos que a política de recurso nomeie o principal diretamente no contexto da própria conta. Condições estreitam as instruções por IP de origem, presença de MFA, ID da organização, região, horário e tags de recurso.

Limites se interseccionam em vez de se somarem. Um limite de permissões sobre um usuário ou função define as permissões máximas que políticas baseadas em identidade podem conceder, mesmo quando a política de identidade permite mais. Uma política de sessão estreita ainda mais uma sessão temporária. Uma política de controle de serviço anexada à raiz da organização, a uma unidade organizacional ou a uma conta define as permissões máximas disponíveis aos principais naquela conta, incluindo o usuário root da conta para a maioria dos serviços, com uma política padrão de acesso completo à AWS que deve ser substituída com cuidado. Nenhuma dessas políticas de limite concede nada por si só. O AccessDenied do cenário com uma permissão presente é geralmente um limite, uma negação explícita, uma permissão ausente do lado do recurso em uma chamada entre contas, ou uma condição avaliada como falsa.

Um padrão trabalhado de diagnóstico ajuda a corrigir intuições. Suponha que uma sessão de função funcione em uma conta sandbox e falhe em produção com a mesma política de identidade anexada. A diferença quase nunca é a instrução de permissão, porque a permissão é idêntica. A diferença mora nos limites acima do principal: a produção está sob uma unidade organizacional com uma SCP de restrição de região ou um limite adicionado pelo conjunto de permissões do Identity Center, enquanto o sandbox não está. Ler a avaliação da raiz da organização para baixo, depois o limite sobre o principal, depois as permissões de identidade e de recurso, depois as condições, localiza a camada que negou em minutos. A mesma ordem explica o caso oposto, em que uma sessão inesperadamente tem sucesso: uma política baseada em recurso na mesma conta permitiu a ação mesmo que a política de identidade não permitisse, o que é correto dentro de uma conta e uma fonte comum de confusão em projetos entre contas, onde em geral os dois lados devem permitir. Registrar qual camada produziu cada resultado no chamado do incidente transforma a depuração de políticas de adivinhação em evidência, e a correção é então aplicada apenas à camada que causou a negação, nunca adicionando uma permissão ampla em outro lugar da pilha.

### Projetar limites e SCPs como barreiras

Um projeto de política de controle de serviço começa do que nunca deve acontecer em contas de carga de trabalho: sair da organização, desativar o logging obrigatório, excluir a trilha central, desanexar a SCP, ou criar recursos fora de Regions aprovadas. SCPs negam essas ações para escopos organizacionais enquanto operações completas continuam dentro da barreira. Teste os efeitos das SCPs primeiro em uma unidade organizacional sandbox, porque uma SCP que nega uma ação de serviço exigida cria uma interrupção sem substituição local. SCPs não se aplicam da mesma forma na conta de gerenciamento da organização, razão pela qual as credenciais da conta de gerenciamento precisam da proteção mais estrita.

Limites de permissões servem a um escopo diferente: limitam um principal dentro de uma conta. Administradores delegados que criam funções para desenvolvedores recebem um limite que permite apenas ações de carga de trabalho sobre recursos marcados com tags, e a condição iam:PermissionsBoundary força esse limite sobre as funções criadas. Juntos, SCPs limitam contas a partir da organização, limites limitam principais dentro da conta, e políticas de identidade concedem o trabalho real. Políticas de recurso sobre recursos-chave como chaves KMS, buckets S3 e filas SQS adicionam o lado do recurso das concessões entre contas e podem exigir condições de organização. O exame espera que candidatos apliquem essas camadas corretamente em vez de escrever políticas de permissão cada vez maiores.

### Diagnosticar acesso negado sistematicamente

Uma requisição negada produz evidência. O CloudTrail registra o evento, o principal, a ação e frequentemente o contexto do motivo. A simulação de políticas do IAM e o Access Analyzer explicam qual política contribuiu. A ordem diagnóstica é fixa: verifique uma negação explícita em qualquer lugar, depois verifique cada limite no caminho da SCP no nível da organização pelo limite sobre o principal até a política de sessão, depois verifique uma permissão do lado da identidade e, para chamadas entre contas, do lado do recurso, depois avalie condições como MFA, IP de origem e organização. Pular para adicionar uma política de administrador é o movimento errado clássico, porque uma permissão não pode anular uma negação explícita nem um limite.

O projeto de SCPs também interage com a incorporação de serviços. Serviços e recursos novos podem ser negados por uma SCP no estilo lista de permissões até serem testados. SCPs de restrição de região usando aws:RequestedRegion são uma barreira comum, combinadas com exceções para serviços globais que relatam uma Region de origem. Negar iam:CreatePolicyVersion e ações de saída da organização protege a própria barreira. Toda barreira precisa de um dono, uma conta de teste e um caminho de emergência documentado, porque uma barreira sem um processo controlado de exceção se torna um gargalo em incidentes. Projetos profissionais declaram juntos o limite, a concessão e o caminho de evidência.

## Como funciona na prática

Escreva a barreira como uma SCP que nega sair da organização e adulterar o logging central, depois teste o efeito dela por simulação. O bloco de comandos simula um principal limitado por limite.

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::1111222233334444:user/boundary-test \
  --action-names organizations:LeaveOrganization,cloudtrail:StopLogging \
  --resource-arns '*'
```

Passo 1: mapeie o caminho de avaliação para o desenvolvedor confuso: SCPs da organização, OU da conta, política de identidade, limite e política de recurso. Registre qual camada negou, porque a correção pertence apenas a essa camada.

Passo 2: rascunhe SCPs que neguem sair da organização, desanexar SCP, adulteração da trilha central do CloudTrail e Regions não aprovadas para OUs de carga de trabalho. Anexe-as a uma OU sandbox e execute cargas representativas antes da anexação em produção.

Passo 3: defina limites de permissões para administradores delegados e para caminhos de criação de funções vinculadas a serviços, com a condição iam:PermissionsBoundary nas políticas de criação de funções.

Passo 4: remova a permissão ampla que foi adicionada durante o incidente, mantenha a permissão precisa, e adicione uma revisão do Access Analyzer e um alerta do CloudTrail sobre mudanças nas barreiras, para que a próxima negação seja diagnosticada a partir de evidência em minutos.

### Comparação

| Camada de política | Anexada a | Concede ou limita |
| --- | --- | --- |
| Política baseada em identidade | Usuário, grupo ou função | Concede as permissões reais para o trabalho |
| Política baseada em recurso | Bucket, fila, chave ou outro recurso | Concede a principais nomeados, permite acesso entre contas |
| Limite de permissões | Usuário ou função | Limita as concessões baseadas em identidade desse principal |
| Política de controle de serviço | Organização, OU ou conta | Limita todos os principais no escopo da conta |
| Política de sessão | Uma sessão temporária | Estreita essa sessão abaixo do máximo da função |

:::predict Uma função de implantação pode gravar em um único bucket de artefatos, mas sua política de confiança aceita sessões de uma organização externa inteira. O que a revisão deve alterar primeiro?
Restrinja a política de confiança à identidade da carga de trabalho pretendida e a um contexto verificável, como o repositório aprovado e a ramificação de implantação. Depois, teste a sessão da função resultante antes da implantação. A política de permissões já limita a ação de destino, mas não determina qual carga de trabalho externa pode assumir a função. Revise os dois lados de forma independente: a política de confiança determina quem pode entrar, enquanto a política de permissões determina o que a sessão pode fazer. Mantenha a função válida por pouco tempo, registre a assunção e o uso pelo CloudTrail e atribua um responsável pelas alterações em cada política. Se o sistema externo não puder fornecer as declarações exigidas, documente a exceção e use um caminho de integração separado e restrito, em vez de ampliar todas as funções de implantação.
:::

:::warning Armadilhas comuns
- Adicionar uma política de Allow para corrigir uma negação causada por uma negação explícita ou por um limite, o que não pode ajudar.
- Tratar uma SCP ou um limite como uma concessão e se perguntar por que ninguém consegue agir.
- Anexar uma SCP que nega tudo à produção sem um teste em sandbox, criando uma interrupção.
- Esquecer a permissão do lado do recurso para acesso entre contas a um bucket ou chave.
- Permitir que administradores de cargas modifiquem as barreiras que os limitam.
:::

:::exam-lens Foco do exame
- Percorra a avaliação em ordem: negação implícita, negação explícita, limites, depois permissões e condições.
- Use SCPs para limitar contas e limites para limitar principais, políticas de identidade para conceder.
- Exija que os dois lados permitam na maioria das chamadas entre contas.
- Teste SCPs em uma OU sandbox antes da produção e proteja as ações da barreira.
- Diagnostique negações a partir da evidência do CloudTrail e da simulação, camada por camada.
:::

## Resumo

- A negação explícita sempre vence qualquer permissão.
- Limites e SCPs limitam permissões, nunca as concedem.
- O acesso entre contas geralmente precisa de permissões dos dois lados.
- Condições podem transformar uma permissão correspondente em uma negação.
- Barreiras precisam de testes e caminhos de exceção protegidos.
