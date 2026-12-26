---
id: awsscs-l-027
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.2
lang: pt-br
title: Criar autorização a partir de camadas de políticas e confiança explícita
summary: Rastreie como as políticas de identidade, recurso, limite, sessão e organização se combinam e, em seguida, diagnostique uma falha de
  acesso a uma função entre contas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: 2026-12-13
  expect:
  - resource-based policies
  - identity-based policies
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic
  checked: 2026-12-13
  expect:
  - explicit deny
  - intersection
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities
  checked: 2026-12-13
  expect:
  - maximum permissions
  - does not provide permissions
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
Uma empresa de mídia armazena pacotes de lançamento aprovados em uma conta central do S3. Uma função de compilação em uma conta de produção separada precisa ler um prefixo, enquanto os desenvolvedores não devem obter o mesmo acesso. Uma implantação é bem-sucedida no ambiente de preparação, mas a produção recebe `AccessDenied`. O engenheiro de segurança precisa identificar a camada de autorização ausente sem ampliar o acesso ao bucket para funções de todas as contas.
:::

## O que você precisa saber

### Uma solicitação é avaliada com base em vários tipos de política

A autenticação estabelece qual principal fez uma solicitação. Em seguida, a autorização avalia os documentos de política aplicáveis considerando a ação, o recurso, o principal e o contexto da solicitação. Um principal que assume uma função com sucesso ainda pode não ter permissão para chamar o S3. A confiança da função controla quem pode assumi-la. As permissões da função controlam o que uma sessão assumida pode fazer. Essas políticas respondem a perguntas diferentes e devem ser analisadas separadamente.

As políticas baseadas em identidade são anexadas a usuários, grupos ou funções. Elas descrevem as ações permitidas nos recursos e podem incluir condições. As políticas baseadas em recursos são anexadas a recursos, como um bucket do S3, e especificam o principal que pode acessar esse recurso. Uma política de bucket pode autorizar um principal de outra conta, mas o acesso entre contas geralmente precisa de autorização dos dois lados: a conta do recurso confia no principal ou lhe concede acesso, e a conta do principal concede à identidade permissão para fazer a solicitação.

Uma função do IAM é uma identidade e também um recurso. Sua política de confiança é uma política baseada em recursos que descreve quais principais podem chamar `sts:AssumeRole`. Sua política de permissões é baseada em identidade e descreve o que a sessão resultante da função pode fazer. Uma política de confiança que especifica a função de compilação não permite, por si só, a leitura de um objeto. Da mesma forma, uma permissão do S3 anexada a uma função não permite que essa função seja assumida.

### Concessões e proteções têm funções diferentes

As políticas de identidade e de recursos podem conceder acesso. Vários outros tipos de política limitam o máximo de acesso efetivo. Um limite de permissões define o máximo de permissões que as políticas de identidade podem conceder a um usuário ou função. Ele não concede permissões por conta própria. Uma política de sessão pode restringir ainda mais o que uma sessão específica de função assumida pode fazer. As políticas de controle de serviço (SCPs) definem o máximo de permissões disponíveis para usuários e funções do IAM em contas-membro da organização. As SCPs não concedem acesso. As políticas de controle de recursos (RCPs) do AWS Organizations restringem as permissões disponíveis para recursos em uma organização.

Para muitas combinações de políticas, pense em termos de uma interseção: uma ação precisa ser permitida por cada proteção aplicável e por uma política que conceda acesso. Uma negação explícita prevalece sobre uma permissão. As políticas baseadas em identidade e em recursos na mesma conta podem contribuir com uma união de concessões, sujeita a negações explícitas e a outros tipos de política aplicáveis. Por isso, dizer “a função tem acesso ao S3” é incompleto. É preciso inspecionar todas as políticas aplicáveis ao principal e à solicitação específicos.

| Camada de política | Finalidade principal | O que ela não faz por si só |
|---|---|---|
| Política de confiança da função | Controla quem pode assumir a função | Conceder acesso a objetos do S3 |
| Política de identidade | Concede ações a uma identidade | Sobrepor uma negação explícita ou o limite máximo |
| Política de bucket | Concede ou nega acesso aos recursos do bucket | Substituir a concessão da conta do chamador no acesso entre contas |
| Limite de permissões | Limita as permissões das políticas de identidade | Conceder as ações listadas no limite |
| Política de sessão | Restringe uma sessão temporária | Adicionar permissões à função |
| SCP | Define o máximo de permissões da organização para contas-membro | Conceder uma ação a uma identidade |

### As condições tornam a autorização contextual

As condições permitem que uma política faça uma concessão depender dos atributos da solicitação. Padrões comuns incluem limitar o acesso a um prefixo de recurso específico, exigir uma condição de transporte ou comparar tags de principais e recursos para controle de acesso baseado em atributos (ABAC). As tags podem ajudar a ampliar um projeto baseado em funções quando a propriedade dos recursos muda com frequência, mas as permissões para gravar tags tornam-se sensíveis do ponto de vista da segurança. Se um operador puder alterar uma tag confiável, poderá influenciar quais recursos uma condição considera elegíveis.

Use o conjunto mais restrito de ações, recursos e condições que atenda à tarefa. Evite curingas amplos quando houver suporte a permissões no nível do recurso. Algumas ações exigem `Resource: "*"`; documente por que isso é necessário e, sempre que possível, restrinja a solicitação com condições ou funções separadas. Não copie uma política de outra ação de serviço sem verificar o suporte dessa ação a recursos e condições.

## Como funciona na prática

Suponha que a conta `111122223333` seja proprietária da função de compilação e que a conta `444455556666` seja proprietária do bucket. O bucket tem um prefixo de lançamentos. A confiança da função permite que a função de compilação especificada a assuma, enquanto as permissões da função e a política do bucket permitem somente leituras de objetos nesse prefixo. Uma declaração resumida de bucket poderia ter esta aparência:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadReleaseObjects",
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ReleaseBuild"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::central-artifacts/releases/*"
  }]
}
```

A política de identidade da função também precisa permitir `s3:GetObject` no mesmo ARN de objeto. A política de confiança da função precisa permitir que o principal de origem pretendido assuma `ReleaseBuild`. A SCP da conta e qualquer limite de permissões anexado não devem excluir o S3. Se o bucket usar uma política de endpoint para solicitações feitas por meio de um endpoint de VPC, essa política será outra possível restrição para esse caminho de tráfego.

Investigue a solicitação com falha em uma ordem fixa. Primeiro, registre o ARN do chamador, a ação exata, o ARN do objeto e o contexto da solicitação obtidos da falha e do evento do CloudTrail. Confirme se o aplicativo assumiu a função esperada, e não uma função de desenvolvedor ou uma credencial expirada. Em seguida, se a tentativa de assumir a função falhou, inspecione a política de confiança. Se a função foi assumida, compare a política de identidade da função e a política do bucket com o ARN exato do objeto. Depois, inspecione os limites, os parâmetros da política de sessão, as SCPs, as RCPs e a política de endpoint, conforme aplicável. Um teste com curingas não é um diagnóstico e pode ocultar a declaração realmente ausente.

O Simulador de Políticas do IAM pode testar muitos efeitos de políticas de identidade e condições selecionadas. Ele é útil para isolar uma ação e um recurso candidatos, mas não modela todos os contextos de solicitações reais nem todos os comportamentos de políticas de recursos. Use-o como uma fonte de evidências e, em seguida, verifique o principal real, as políticas e o recurso na conta afetada. O IAM Access Analyzer pode identificar acesso externo e validar resultados de políticas. As descobertas ajudam a localizar concessões não intencionais, mas não comprovam que todas as solicitações desejadas serão bem-sucedidas.

Para uma análise de privilégio mínimo, anote a tupla de acesso antes de criar a política: principal, ação, recurso e condições necessárias. Para essa carga de trabalho, ela é composta pela função de compilação assumida, `s3:GetObject`, pelo padrão de ARN do objeto de lançamento e por qualquer contexto exigido pela empresa. Não inclua `s3:ListBucket`, a menos que a compilação realmente liste as chaves. Se a listagem for necessária, conceda essa permissão separadamente no ARN do bucket e restrinja o prefixo com a condição apropriada. Os ARNs de objetos e de buckets têm formatos de recurso diferentes.

:::predict Verificação de evidências: A função de compilação de produção tem uma política de identidade que permite leituras no S3, mas o bucket central rejeita o acesso e sua política menciona outra função. Qual camada de autorização precisa de atenção?
Verifique todo o caminho de autorização entre contas. O chamador precisa de uma política de identidade que permita a solicitação, e a política de recursos do bucket deve autorizar a função ou entidade principal de produção pretendida. Depois, verifique os limites de permissões, as políticas de sessão e os controles da organização para encontrar restrições explícitas. Preserve o escopo do prefixo em vez de ampliar o acesso a todas as funções.
:::

```oca-lab
{
  "id": "awsscs-027-cross-account-policy",
  "type": "branch",
  "title": "Revisar o acesso ao S3 entre contas",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Uma função de compilação de produção tem uma permissão de identidade para um prefixo do S3, mas a política do bucket menciona somente a função de preparação. O que deve ser corrigido?",
      "choices": [
        {
          "label": "Autorizar a função de produção pretendida na política do bucket, preservando a restrição ao prefixo.",
          "verdict": "best",
          "outcome": "A política de recursos agora menciona o chamador de produção sem ampliar o escopo dos dados.",
          "explain": "O acesso entre contas exige as camadas pertinentes de autorização do chamador e do recurso.",
          "next": "second"
        },
        {
          "label": "Adicionar novamente a mesma permissão de prefixo à política de identidade de produção.",
          "verdict": "avoid",
          "outcome": "A política do bucket continua mencionando somente a preparação.",
          "explain": "Duplicar uma permissão de identidade não supre a autorização ausente na conta do recurso."
        }
      ]
    },
    "second": {
      "prompt": "A solicitação atualizada ainda é negada, e a função tem um limite de permissões. Quais evidências o engenheiro deve inspecionar?",
      "choices": [
        {
          "label": "Verificar o limite e quaisquer controles de sessão, organização ou negação explícita em relação à ação solicitada.",
          "verdict": "best",
          "outcome": "O engenheiro pode identificar uma camada de política limitadora antes de alterar as permissões.",
          "explain": "Uma permissão de identidade não prevalece sobre restrições explícitas nem sobre um limite que exclua a ação."
        },
        {
          "label": "Remover a restrição ao prefixo da política do bucket e tentar novamente.",
          "verdict": "avoid",
          "outcome": "A concessão no recurso fica mais ampla sem explicar a negação.",
          "explain": "Alterar o escopo do recurso não determina se o limite ou outra política restringe esta solicitação."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Confundir autenticação com autorização.** Assumir uma função com sucesso comprova que a relação de confiança funcionou. Isso não comprova que a função pode ler o objeto solicitado.
- **Tratar um limite como concessão de permissão.** Um limite pode restringir as permissões de identidade de uma função, mas outra política aplicável precisa conceder a ação solicitada.
- **Supor que SCPs concedem acesso.** Uma permissão em uma SCP apenas mantém uma ação disponível dentro do máximo da organização. A identidade ainda precisa de uma concessão de permissão.
- **Usar uma política de confiança da função como concessão do S3.** A confiança controla `AssumeRole`; as políticas de permissão da função e do bucket regem as solicitações de objetos.
- **Testar somente o caminho do console.** O console pode fazer chamadas adicionais de API. Reproduza a ação de API e o recurso que falharam em vez de tratar o sucesso no console como comprovação.
- **Usar um curinga amplo para eliminar a negação.** Determine se a divergência está no principal, na ação, no ARN do recurso, na condição ou na proteção e, em seguida, corrija somente essa camada.
:::

:::exam-lens Foco do exame
- Separe a confiança da função das permissões concedidas a uma sessão da função.
- Identifique quando o acesso entre contas precisa de autorização tanto do lado do recurso quanto do lado da identidade.
- Diferencie uma concessão de um limite de permissões, uma política de sessão, uma SCP ou uma RCP.
- Aplique a precedência da negação explícita e entenda os casos de união e interseção.
- Use o Simulador de Políticas do IAM e o Access Analyzer como auxiliares de diagnóstico e, em seguida, verifique o contexto real das políticas.
:::

## Resumo

- O IAM avalia uma solicitação usando seu principal, ação, recurso e contexto.
- As políticas de confiança determinam quem pode assumir uma função; as políticas de permissões determinam o que a sessão pode fazer.
- O acesso entre contas geralmente exige autorização tanto na conta do principal quanto na conta do recurso.
- Limites, políticas de sessão, SCPs e RCPs restringem o acesso e não funcionam como concessões.
- A negação explícita prevalece, e as camadas de política precisam ser inspecionadas para a solicitação específica que falhou.
- Use ferramentas de simulação e análise para direcionar a investigação e, em seguida, confirme o caminho das políticas em vigor.
