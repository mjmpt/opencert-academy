---
id: awsscs-l-014
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: pt-br
title: Responda ao uso suspeito de credenciais da AWS
summary: Investigue uma chave de acesso ou sessão de função exposta, contenha seu acesso e verifique o que ela alcançou.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/guardduty/latest/ug/compromised-creds.html
  title: Remediating potentially compromised AWS credentials
  checked: '2026-12-13'
  expect:
  - Identify the potentially compromised IAM entity and the API call used
  - This type of key is a long term customer-managed credential
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_revoke-sessions.html
  title: Revoke IAM role temporary security credentials
  checked: '2026-12-13'
  expect:
  - Revoke active sessions
  - all users with current sessions created by assuming the role are denied access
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
Um analista de segurança na nuvem recebe uma descoberta do GuardDuty indicando que uma chave de API foi usada de uma rede desconhecida para criar recursos de computação. A chave pertence a uma função de automação usada por um pipeline de implantação, portanto desativar o acesso sem verificar as dependências poderia interromper as versões. A equipe de resposta a incidentes precisa identificar o tipo de credencial, interromper o uso não autorizado e determinar quais recursos e dados podem ter sido afetados.
:::

## O que você precisa saber

### Identifique a credencial e a entidade principal

Comece pelos detalhes da descoberta. Registre o ID da chave de acesso, a entidade do IAM, a operação de API, o horário do evento, o endereço de origem, a Região e os recursos afetados. A AWS distingue chaves de acesso de longo prazo gerenciadas pelo cliente, que geralmente começam com `AKIA`, de credenciais temporárias geradas pelo AWS Security Token Service, que geralmente começam com `ASIA`. Uma chave temporária não pode ser gerenciada de forma independente no console do IAM. Se ela veio de uma função assumida, use as informações de `sessionIssuer` do CloudTrail e o contexto de sessão associado para rastrear a função e a sessão que a produziram.

Não trate o prefixo da chave como a investigação completa. Confirme a entidade principal e a origem da credencial usando o CloudTrail, a carga de trabalho ou o provedor de identidade que solicitou as credenciais e o proprietário da automação. Uma chamada de API inesperada pode ser uma implantação legítima ou uma sessão comprometida. Peça ao proprietário que confirme a operação, o horário e a origem. Se o evento não puder ser validado prontamente, contenha o acesso enquanto prossegue com a investigação. Uma chave legítima pode ser usada indevidamente depois de ser copiada de um log de compilação, repositório, host ou máquina de desenvolvedor.

### Interrompa o acesso futuro e invalide as sessões ativas

Para uma chave de acesso de usuário do IAM de longo prazo, desative prontamente a chave exposta e, em seguida, substitua-a pelo processo aprovado de rotação de credenciais se o aplicativo ainda precisar de acesso programático. Antes de excluir a chave, pesquise consumidores na configuração de implantação e nos repositórios de segredos. A desativação é uma etapa de contenção, não o fim da resposta. Verifique se novas solicitações que a utilizem falham e identifique outras credenciais que possam ter sido expostas junto com ela.

Uma sessão de função exige outro tratamento. O AWS IAM oferece uma ação para revogar sessões que anexa uma política de negação em linha à função. A política bloqueia sessões da função criadas antes do horário selecionado. Isso pode interromper credenciais ativas antes de sua expiração natural, mas afeta todos os usuários com sessões atuais para essa função. O efeito é intencionalmente amplo. Avalie as dependências de produção e identifique o proprietário da função, mas não permita que preocupações com a continuidade do serviço mantenham ativa uma sessão confirmada de um invasor sem uma decisão explícita sobre o risco.

As sessões de conjuntos de permissões do IAM Identity Center usam seu próprio fluxo de revogação. Uma função criada pelo IAM Identity Center não pode ser editada como uma função comum do IAM. Siga o procedimento do Identity Center para remover sessões ativas e acesso. Desativar apenas um usuário nem sempre é suficiente para encerrar credenciais já emitidas. A sequência de bloquear a autorização, remover sessões e desativar o acesso é importante. Siga o procedimento atual específico do serviço em vez de aplicar uma política genérica de função a uma função gerenciada.

Verifique a contenção por meio de um teste controlado e revise os eventos subsequentes do CloudTrail. Um cache local da AWS CLI pode apresentar credenciais desatualizadas a um operador, mas isso não prova que uma credencial desativada no servidor continue válida. Nunca copie um segredo suspeito para um chamado para testá-lo.

### Determine o escopo do que a credencial fez

Crie uma linha do tempo em torno do primeiro uso suspeito e prossiga até a contenção. Pesquise no CloudTrail atividades pela chave de acesso, pela entidade principal da sessão e pelo endereço de origem relacionado. Inspecione as ações bem-sucedidas e as negadas. Liste recursos criados ou modificados, políticas alteradas, novos usuários ou chaves, atualizações de confiança de funções, snapshots, acessos a objetos e alterações de configuração compatíveis com o período observado. Quando eventos de dados estiverem habilitados, inclua-os para recursos relevantes, como o S3. Os eventos de gerenciamento, por si só, não descrevem todas as ações em nível de objeto.

Acompanhe a cadeia de autorização. Determine como a função foi assumida, qual política de confiança permitiu isso e se o chamador podia assumir outras funções. Revise políticas anexadas e em linha, limites de permissões, políticas de recursos e controles da organização. Preserve as evidências antes de restringir as permissões.

### Restabeleça a confiança e reduza a recorrência

Depois de conter o acesso, identifique o caminho da exposição. Remova o segredo de sua origem, revogue-o ou faça sua rotação, inspecione artefatos e logs de compilação e corrija o processo que permitiu a divulgação. Se uma sessão de função foi assumida por meio de uma identidade de carga de trabalho, revise a política de confiança e o ambiente de execução da carga de trabalho. Fazer a rotação de um segredo sem corrigir sua origem pode expor o substituto pelo mesmo canal.

Restabeleça somente o acesso necessário para um proprietário ou uma carga de trabalho verificados. Valide a política da função e o chamador, contabilize os recursos criados durante o incidente e monitore atividades suspeitas de API recorrentes. Registre os detalhes da entidade principal no caso, nunca os valores secretos.

| Situação da credencial | Controle imediato | Escopo e contrapartida |
|---|---|---|
| Chave de acesso de longo prazo de usuário do IAM | Desative a chave identificada e, em seguida, faça a rotação se necessário | Encontre os aplicativos consumidores antes de remover a credencial |
| Sessão de função comum do IAM | Revogue as sessões antigas da função | As sessões atuais dessa função são amplamente negadas |
| Sessão de conjunto de permissões do Identity Center | Revogue pelo IAM Identity Center | A função gerenciada exige o fluxo de trabalho de sessão específico do serviço |
| Origem de credencial desconhecida | Rastreie a chave de acesso e o emissor da sessão no CloudTrail | Não presuma que desativar um usuário encerra todas as sessões emitidas |

## Como funciona na prática

O analista abre a descoberta e registra uma chave de acesso que começa com `ASIA`, a chamada de API `RunInstances`, seu carimbo de data e hora e o endereço de origem. O CloudTrail mostra que o emissor da sessão é a função `BuildRelease`. O gerente de versões confirma que não houve implantação naquele horário. O líder de segurança classifica o uso como não autorizado e pede ao proprietário do pipeline que pause novas implantações enquanto a contenção é aplicada.

O operador verifica se `BuildRelease` é uma função comum do IAM ou uma função provisionada pelo IAM Identity Center. É uma função comum. A equipe escolhe Revogar sessões ativas para essa função, ciente de que a ação afeta todas as sessões atuais criadas ao assumi-la. O pipeline está pausado, portanto essa interrupção ampla é aceitável. O operador registra o horário da ação e confirma que a política está presente. Uma solicitação controlada de uma sessão antiga é negada; uma solicitação usando uma sessão recém-emitida é avaliada segundo a política atual da função.

Em seguida, os responsáveis pela resposta consultam o histórico de eventos em torno da chamada suspeita. Eles encontram duas instâncias e um grupo de segurança alterado em uma Região inesperada. Inspecionam as chamadas de API posteriores e determinam que a sessão não acessou o bucket de artefatos de versão. A equipe isola as novas instâncias, preserva o grupo de segurança alterado e os logs relevantes e verifica se a função podia alterar sua própria relação de confiança. Eles removem os recursos não autorizados somente depois de reter as evidências e confirmar que nenhuma dependência de produção precisa deles.

Em seguida, a equipe revisa a origem do pipeline de versões. Um artefato de compilação continha uma saída de depuração com credenciais. A equipe remove o artefato, altera o pipeline para evitar a exposição de material de credenciais, faz a rotação de qualquer chave de longo prazo encontrada no mesmo artefato e adiciona uma verificação para impedir a publicação de saídas que contenham segredos. Antes de retomar a implantação, o proprietário testa uma nova sessão de função com as ações necessárias e confirma que ações administrativas sem relação com a tarefa continuam sendo negadas.

Uma consulta concisa de eventos deve usar a identidade da credencial e o intervalo de tempo, em vez de apenas o IP suspeito. Por exemplo, uma anotação da investigação pode identificar a entidade principal, os nomes dos eventos de API, os IDs dos recursos e as Regiões relacionadas, com as definições da consulta armazenadas no sistema de evidências aprovado. Evite exclusões automatizadas amplas até que a equipe tenha revisado as dependências e os requisitos de evidência.

:::predict O CloudTrail mostra uma origem desconhecida criando recursos de computação com uma sessão de função de pipeline, enquanto as versões agendadas ainda dependem dessa função. Qual é a primeira decisão segura?
Trate a sessão como potencialmente não autorizada, identifique o tipo de credencial subjacente e a sessão da função, e coordene uma decisão imediata de contenção com a pessoa responsável pelo pipeline. Não conclua que a chave IAM de longa duração é a única credencial envolvida. Para credenciais temporárias de função, revogue as sessões ativas pertinentes pelo mecanismo compatível; para uma chave de acesso persistente, desative a chave específica depois de confirmar as dependências e um caminho alternativo de implantação. Preserve os detalhes do evento, inventarie os recursos criados pela sessão e verifique se a nova atividade não autorizada foi interrompida antes de retomar as versões normais.
:::

```oca-lab
{
  "id": "awsscs-014-credential-branch",
  "type": "branch",
  "title": "Conter uma sessão de função de pipeline",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O CloudTrail associa a criação desconhecida de recursos a uma sessão de função de pipeline. As versões ainda dependem dessa função. O que a equipe de resposta deve determinar antes de escolher a contenção?",
      "choices": [
        {
          "label": "Identifique o tipo de credencial, a sessão, as ações afetadas e a pessoa responsável pelo pipeline.",
          "verdict": "best",
          "outcome": "A equipe pode escolher uma resposta direcionada e preservar o contexto das versões.",
          "explain": "O tipo de credencial determina qual ação compatível de revogação ou desativação se aplica.",
          "next": "second"
        },
        {
          "label": "Desative imediatamente todas as identidades de implantação da conta.",
          "verdict": "avoid",
          "outcome": "Versões sem relação com o incidente podem parar sem comprovar que a atividade foi contida.",
          "explain": "Uma interrupção ampla obscurece a identidade específica e suas dependências."
        }
      ]
    },
    "second": {
      "prompt": "A sessão da função foi confirmada como não autorizada. O que a liderança do incidente deve fazer em seguida?",
      "choices": [
        {
          "label": "Revogue as sessões ativas pertinentes, inventarie os recursos criados e verifique se a atividade parou.",
          "verdict": "best",
          "outcome": "A resposta se concentra na sessão e verifica se o impacto continua.",
          "explain": "A revogação da sessão e as evidências de acompanhamento tratam das credenciais temporárias ativas."
        },
        {
          "label": "Presuma que desativar a chave do usuário IAM encerra todas as sessões de função.",
          "verdict": "avoid",
          "outcome": "As credenciais temporárias de função e suas sessões exigem tratamento específico.",
          "explain": "A sessão observada da função pode não usar a mesma credencial que uma chave de usuário de longa duração."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tratar uma chave temporária `ASIA` como uma chave de usuário do IAM.** Rastreie a sessão da função e revogue as sessões ativas relevantes.
- **Desativar a identidade humana ou da carga de trabalho e deixar ativas as sessões já emitidas.** Aplique o procedimento de revogação de sessões correspondente ao tipo de identidade.
- **Revogar uma função compartilhada sem avaliar o impacto.** A ação pode negar as sessões atuais de todos os usuários dessa função; coordene ou registre uma decisão de emergência.
- **Fazer a rotação de um segredo antes de encontrar seus consumidores e o caminho da exposição.** Contenha primeiro e, em seguida, corrija todas as origens que possam revelar o substituto.
- **Pesquisar somente eventos de gerenciamento.** Habilite e revise os eventos de dados relevantes quando o escopo incluir acesso em nível de objeto.
- **Excluir recursos suspeitos antes de preservar os registros.** Retenha o histórico de eventos e a configuração dos recursos necessários para determinar o escopo do incidente.
:::

:::exam-lens Foco no exame
- Diferencie chaves de longo prazo do IAM de credenciais temporárias do STS e rastreie sessões de função.
- Selecione uma ação de contenção de credenciais adequada ao tipo de entidade principal.
- Reconheça o amplo efeito da revogação de sessões ativas de uma função compartilhada.
- Use o CloudTrail e o contexto dos recursos para avaliar as atividades e determinar o escopo dos ativos afetados.
- Faça a rotação de segredos expostos somente depois de corrigir o processo que os vazou.
:::

## Resumo

- O ID da chave, a entidade principal, a API, o horário e a origem da descoberta orientam as primeiras etapas da investigação.
- Chaves de longo prazo e credenciais temporárias de função exigem ações de contenção diferentes.
- Revogue sessões ativas de função quando houver possibilidade de comprometimento das credenciais temporárias atuais.
- Pesquise as atividades resultantes em todas as contas, regiões, recursos e tipos de evento.
- Corrija o caminho da exposição antes de restabelecer o acesso normal.
