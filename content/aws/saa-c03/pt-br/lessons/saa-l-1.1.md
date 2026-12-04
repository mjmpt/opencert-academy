---
id: saa-l-1.1
exam: saa-c03
lang: pt-br
title: "Proteger o acesso aos recursos da AWS: identidades, políticas e lógica de avaliação do IAM"
summary: "Defina quem e o que pode acessar os recursos da AWS: usuário root, usuários do IAM, grupos, políticas, MFA e como a AWS decide permitir ou negar."
---

## Cenário

Uma empresa de mídia usa 14 contas da AWS. Os desenvolvedores mantêm chaves de acesso de longo prazo nos seus notebooks. Um engenheiro de suporte tem a senha do usuário root da conta principal em uma planilha compartilhada. Uma nova regra de conformidade diz que ninguém pode ter mais acesso do que o trabalho exige, que todo usuário humano precisa usar MFA e que um desenvolvedor que pode criar funções do IAM não pode conceder a si mesmo direitos de administrador. Você foi chamado para redesenhar o modelo de autorização antes da próxima auditoria.

## O que você precisa saber

### As identidades em uma conta

Toda conta da AWS começa com um **usuário root**, a identidade vinculada ao endereço de e-mail usado para criar a conta. Ele tem acesso total e irrestrito, e algumas tarefas só ele pode fazer, como encerrar a conta ou mudar o plano de suporte. Trate-o como uma identidade de emergência. Ative o MFA nele, remova as chaves de acesso que ele tiver, guarde as credenciais em um cofre e não o use para o trabalho do dia a dia.

Um **usuário do IAM** é uma identidade de longo prazo com um nome e credenciais (uma senha de console, chaves de acesso ou as duas). A prática recomendada pela AWS é evitar usuários do IAM para pessoas e usar federação com credenciais temporárias. Os usuários do IAM continuam existindo para ferramentas legadas que não conseguem assumir uma função. Um **grupo do IAM** é um conjunto de usuários do IAM. Você anexa políticas ao grupo, e cada membro herda essas políticas. Um grupo não pode ser um principal em uma política baseada em recurso, e grupos não podem conter outros grupos.

Uma **função do IAM** é uma identidade com permissões, mas sem credenciais permanentes. Quem for autorizado a assumi-la recebe credenciais temporárias. As funções são tratadas na próxima lição. Por enquanto, lembre que as pessoas devem acessar a AWS por meio de uma função ou do IAM Identity Center, e que as cargas de trabalho devem usar funções.

### Políticas: a linguagem das permissões

Uma política é um documento JSON formado por instruções (statements). Cada instrução tem um `Effect` (Allow ou Deny), `Action`, `Resource` e, opcionalmente, `Principal` e `Condition`. A AWS define vários tipos de política, e o exame espera que você saiba qual deles resolve cada problema de projeto.

| Tipo de política | Anexada a | O que faz |
|---|---|---|
| Política baseada em identidade | Usuário, grupo ou função | Concede permissões a essa identidade. Existem variantes gerenciadas pela AWS, gerenciadas pelo cliente e embutidas (inline). |
| Política baseada em recurso | Um recurso, como um bucket do S3, uma fila do SQS ou uma chave do KMS | Concede permissões aos principais listados, inclusive principais de outras contas. |
| Limite de permissões (permissions boundary) | Usuário ou função | Define o número máximo de permissões que uma política baseada em identidade pode conceder a essa identidade. Sozinho, não concede nada. |
| Política de controle de serviço (SCP) | Raiz da organização, UO ou conta | Define o número máximo de permissões para as contas de uma organização do AWS Organizations. Sozinha, não concede nada. |
| Política de sessão | Uma sessão de função ou uma sessão federada | Limita ainda mais as permissões de uma sessão temporária específica. |

As políticas gerenciadas pela AWS são um bom ponto de partida. As políticas gerenciadas pelo cliente são melhores para produção, porque você controla o conteúdo e as versões delas e pode anexá-las a muitas identidades. As políticas embutidas pertencem a uma única identidade e desaparecem junto com ela. Use-as apenas quando a ligação estrita um a um for o objetivo.

### Como a AWS avalia uma requisição

Quando um principal faz uma requisição, a AWS monta um contexto da requisição (quem, qual ação, qual recurso, quais condições) e avalia todas as políticas aplicáveis. A lógica é curta e vale a pena memorizar:

1. Por padrão, toda requisição é negada. Isso é o **negação implícita** (implicit deny).
2. Uma **negação explícita** (explicit deny) em qualquer política aplicável encerra a avaliação. A negação sempre prevalece.
3. Caso contrário, a requisição precisa de uma permissão de Allow. Dentro de uma conta, um Allow em uma política baseada em identidade ou em uma política baseada em recurso basta, desde que nenhum limite, SCP ou política de sessão a bloqueie.
4. Se a identidade tiver um limite de permissões, ou se a conta estiver sob uma SCP, a ação também precisa ser permitida por essas políticas. A permissão efetiva é a interseção.

As condições refinam as instruções. Chaves de condição comuns são `aws:SourceIp`, `aws:MultiFactorAuthPresent`, `aws:PrincipalOrgID`, `aws:RequestedRegion` e `aws:SecureTransport`. Uma condição permite dizer "permita isto somente a partir da faixa corporativa, somente com MFA, somente dentro da nossa organização".

### Autenticação multifator

O MFA adiciona uma segunda prova de identidade. A AWS aceita passkeys e chaves de segurança FIDO, aplicativos autenticadores virtuais e tokens TOTP de hardware. Para o usuário root e para qualquer pessoa com acesso ao console, o MFA é a base mínima. Você pode forçar o MFA com uma política que nega todas as ações, exceto as necessárias para configurar um dispositivo, quando `aws:MultiFactorAuthPresent` for falso.

### Privilégio mínimo na prática

Privilégio mínimo significa conceder apenas as permissões necessárias para a tarefa. No primeiro dia, você raramente sabe quais são exatamente. O caminho usual é começar com uma política gerenciada pela AWS para a função do trabalho, observar o que é realmente usado e ir apertando. O IAM Access Analyzer pode gerar uma política a partir da atividade do CloudTrail, informar acessos não utilizados e sinalizar recursos compartilhados fora da sua conta ou da sua organização. Revise as informações de último uso de usuários, funções e chaves de acesso, e remova o que estiver obsoleto.

### Limites de permissões para administração delegada

Suponha que você queira que os desenvolvedores criem suas próprias funções para funções do Lambda sem conseguir escalar para administrador. Dê aos desenvolvedores uma política que permita `iam:CreateRole` e `iam:AttachRolePolicy` somente quando a requisição definir um limite de permissões específico, usando a chave de condição `iam:PermissionsBoundary`. Qualquer função que eles criarem fica então limitada por esse limite, independentemente das políticas que anexarem.

## Como funciona na prática

Esta é uma política que nega tudo, exceto a autoconfiguração do MFA, quando o usuário não tem MFA. Ela é anexada a um grupo chamado `Developers`, além da política de permissão normal do grupo.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyAllExceptMfaSetupWithoutMfa",
      "Effect": "Deny",
      "NotAction": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ListMFADevices",
        "iam:ResyncMFADevice",
        "sts:GetSessionToken"
      ],
      "Resource": "*",
      "Condition": {
        "BoolIfExists": { "aws:MultiFactorAuthPresent": "false" }
      }
    }
  ]
}
```

Passos para aplicar o redesenho do cenário:

1. Crie o MFA para o usuário root em todas as contas, exclua as chaves de acesso do root e guarde as credenciais em um cofre com dois responsáveis nomeados.
2. Substitua os usuários do IAM por acesso federado (nas próximas lições). Quando uma ferramenta legada ainda precisar de um usuário do IAM, dê a ela uma política restrita e faça a rotação das chaves.
3. Coloque as pessoas em grupos por função de trabalho e anexe políticas gerenciadas pelo cliente aos grupos.
4. Adicione a política que impõe o MFA, mostrada acima, a todos os grupos de pessoas.
5. Crie uma política de limite de permissões que liste os serviços que os desenvolvedores podem usar. Permita que o grupo `Developers` crie funções somente com esse limite anexado.
6. Ative o IAM Access Analyzer. Revise os achados sobre acesso externo e permissões não utilizadas todo mês.

Você pode testar uma política antes de depender dela com o simulador de políticas do IAM ou com a CLI:

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:user/dev1 \
  --action-names s3:GetObject \
  --resource-arns arn:aws:s3:::reports-bucket/q3.csv
```

## Armadilhas comuns

- **Usar o usuário root para tarefas de rotina.** Crie uma função de administrador ou um conjunto de permissões no Identity Center e reserve o usuário root para as poucas tarefas que precisam dele.
- **Acreditar que um limite ou uma SCP concede acesso.** Eles apenas limitam. Uma identidade ainda precisa de um Allow nas próprias políticas.
- **Esquecer que a negação explícita vence o Allow.** Uma negação ampla em uma SCP ou em um limite não pode ser anulada por um Allow restrito em outro lugar.
- **Incluir chaves de acesso em código ou em AMIs.** Use funções para as cargas de trabalho. As chaves vazam por meio de repositórios, logs e imagens.
- **Ações e recursos com curingas.** `"Action": "*", "Resource": "*"` é o oposto do privilégio mínimo. Use ações, ARNs e condições específicos.
- **Nunca revisar os dados de último uso.** Usuários e chaves sem uso são acesso gratuito para um atacante. Remova-os.

## Foco do exame

- Escolha a identidade certa para uma pessoa, para uma carga de trabalho e para uma ferramenta legada, e justifique por que evitar chaves de longo prazo.
- Aplique o endurecimento do usuário root e do MFA como primeira resposta nas perguntas sobre proteção de conta.
- Decida entre políticas baseadas em identidade e baseadas em recurso, e use limites para delegar a criação de funções com segurança.
- Percorra a lógica de avaliação: negação implícita, negação explícita, interseção com limites e SCPs.
- Escolha as ferramentas de privilégio mínimo: IAM Access Analyzer, informações de último uso e o simulador de políticas.

## Resumo

- O usuário root serve apenas para tarefas de emergência, protegido por MFA e sem chaves de acesso.
- As pessoas usam federação e funções. As cargas de trabalho usam funções. Usuários do IAM com chaves são a exceção.
- Políticas baseadas em identidade concedem, políticas baseadas em recurso concedem entre contas, e limites e SCPs apenas limitam.
- A negação explícita sempre vence. O padrão é a negação implícita.
- Condições como MFA, IP de origem e ID da organização tornam as permissões precisas.
- Use o Access Analyzer e os dados de último uso para manter as permissões no mínimo.
