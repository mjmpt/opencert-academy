---
id: ghs-l-2.3
exam: github-advanced-security
lang: pt-br
title: "Ciclo de vida de alertas, remediação e fluxos de descarte no Secret Protection"
summary: "Execute a resposta a incidentes de segredos ponta a ponta da revogação de credenciais à limpeza do histórico Git, escolha motivos precisos de resolução de alertas e conduza a redução do backlog com Security campaigns."
---

:::brief Escalonamento de vazamento de credenciais na segunda-feira de manhã
Um engenheiro de operações de segurança descobre dois alertas abertos de secret scanning em um repositório compartilhado de analytics. O Alerta #41 aponta uma chave de acesso `active` do AWS IAM enviada há quatro meses na `main` e ainda presente em três branches de release. O Alerta #42 aponta um client secret OAuth de exemplo dentro de `tests/fixtures/oauth_sample.json`. O líder de engenharia pergunta se apagar os dois arquivos em um novo pull request fechará ambos os alertas automaticamente e atenderá aos requisitos de auditoria.
:::

## Por que a remediação de segredos começa com revogação, não com commits Git

Quando um segredo entra em um repositório Git remoto, apagar a linha em um commit posterior **não** neutraliza o vazamento. Qualquer pessoa com acesso de leitura ao repositório (ou qualquer runner de CI, fork, espelho ou clone local de desenvolvedor que tenha feito fetch da branch) já possui o objeto de commit com a credencial em texto claro. Mesmo reescrever o histórico do Git com `git filter-repo` não apaga cópias já clonadas em estações de trabalho ou armazenadas em caches de pull request.

Portanto, a resposta a incidentes do Secret Protection segue uma sequência operacional estrita:

1. **Confirme a validade e inspecione todas as localizações**: Abra o alerta para verificar seu **status de validade** (`active`, `inactive` ou `unknown`) e expanda **locations** para ver cada SHA de commit, branch, issue, pull request ou página wiki que contém a credencial.
2. **Revogue e rotacione no provedor emissor PRIMEIRO**: Desative ou exclua a chave comprometida no AWS IAM, Azure, GitHub, Stripe ou servidor interno de autenticação e emita uma credencial substituta armazenada em um cofre de segredos ou **GitHub Actions secrets**.
3. **Audite os logs de acesso do provedor**: Verifique se a credencial vazada foi usada a partir de endereços IP ou user agents inesperados durante a janela de exposição.
4. **Remova do código atual e opcionalmente limpe o histórico Git**: Remova qualquer referência restante nas branches ativas. Se a conformidade ou política da empresa exigir remover o blob do histórico do repositório, execute `git filter-repo` e faça force-push das branches reescritas, coordenando novos clones da equipe e acionando o Suporte do GitHub se referências em cache de pull requests precisarem ser limpas.
5. **Resolva o alerta do GitHub com o motivo preciso**: Atualize o estado do alerta para `resolved` com o motivo de resolução correspondente (`revoked`, `false_positive`, `wont_fix` ou `used_in_tests`).

## Escolhendo o estado de resolução e o motivo de descarte corretos

O GitHub rastreia dois estados para alertas do Secret Protection: **`open`** e **`resolved`**. Diferente de alertas do Dependabot ou de code scanning, alertas do Secret Protection nunca mudam para `fixed` automaticamente quando o código muda na `main`. Todo alerta resolvido carrega um de quatro motivos de resolução, registrados permanentemente na linha do tempo do repositório e no audit log da organização:

| Motivo de resolução | Significado e caso de uso legítimo | Auditoria e acompanhamento operacional |
|---|---|---|
| **`revoked`** | O segredo era real e foi desativado ou rotacionado no provedor emissor | Verifique se a validade exibe `inactive` (quando suportado) e confirme que a revisão de logs foi concluída |
| **`used_in_tests`** | A string detectada é um mock sintético, credencial fictícia ou fixture apenas de teste sem acesso a ambientes reais | Garanta que o fixture use valores claramente não produtivos; avalie excluir a pasta de fixtures via `secret_scanning.yml` |
| **`false_positive`** | A string casou com um padrão regex por coincidência (como um hash, UUID ou exemplo de documentação) e não é um segredo | Repasse aos responsáveis pelos padrões para refinar padrões personalizados ou exclusões |
| **`wont_fix`** | A organização aceita o risco ou não consegue rotacionar um identificador estático legado | Exige aprovação documentada de exceção; evite usar para credenciais ativas |

:::exam-lens Comportamento de reabertura e governança de descarte
Na GH-500, lembre-se de duas nuances sobre alertas resolvidos. Primeiro, se uma organização habilita **alert dismissal requests** ou restringe o descarte via permissões granulares (`Dismiss secret scanning alerts`), desenvolvedores comuns não conseguem fechar alertas unilateralmente; precisam enviar uma solicitação de descarte para revisão por um security manager ou aprovador designado. Segundo, se alguém resolver um alerta prematuramente e exatamente o mesmo segredo for enviado depois em um **novo** commit ou localização sem exclusão, equipes podem reabrir o alerta ou revisar novas localizações registradas conforme a configuração, enquanto alertas `revoked` existentes permanecem auditáveis no Security Overview.
:::

## Coordenando a redução do backlog com Security campaigns

Quando uma grande organização habilita o Secret Protection em centenas de repositórios existentes, as equipes frequentemente enfrentam um backlog inicial de centenas de alertas históricos. Corrigir alertas repositório por repositório por meio de planilhas é lento e difícil de acompanhar. As **Security campaigns** permitem que security managers agrupem alertas relacionados (sejam alertas de code scanning ou de secret scanning) em uma iniciativa focada de remediação com data limite clara:

- **Foco da campanha**: Security campaigns separam **code campaigns** (agrupando alertas do CodeQL por regra ou severidade) de **secret campaigns** (agrupando alertas de secret scanning para que credenciais expostas sejam rotacionadas dentro do SLA).
- **Visibilidade para desenvolvedores**: Criar uma campanha notifica os mantenedores do repositório e exibe o banner da campanha diretamente dentro da aba **Security** do repositório e nas visões de alerta, mostrando o progresso até a data limite da campanha.
- **Limites de papéis**: Organization owners e **security managers** criam e gerenciam campanhas entre repositórios, enquanto as equipes dos repositórios executam as correções e fecham ou enviam solicitações de resolução para os alertas atribuídos.

:::warning Nunca reescreva histórico Git antes de rotacionar
Executar `git filter-repo` e fazer force-push antes de revogar a chave no provedor desperdiça minutos críticos de resposta enquanto a chave vazada continua utilizável, e arrisca quebrar pull requests abertos nos clones distribuídos dos desenvolvedores enquanto um invasor ainda consegue autenticar com o token antigo. Sempre **revogue primeiro**, valide a continuidade do serviço com a nova credencial e só então limpe o histórico do Git se necessário.
:::

## Gerenciando alertas de segredos pela GitHub CLI

Pipelines de automação de segurança inspecionam detalhes de alertas, verificam a validade e fecham alertas programaticamente assim que um fluxo de rotação de credenciais termina:

```bash
# Inspect details of alert #41 including secret type, validity, and resolution state
gh api repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  --jq '{number: .number, state: .state, validity: .validity, type: .secret_type, push_protection_bypassed: .push_protection_bypassed}'

# Resolve alert #41 as revoked after AWS IAM key deactivation
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  -f state=resolved \
  -f resolution=revoked \
  -f 'resolution_comment=IAM access key deactivated in AWS account 111122223333; CloudTrail verified clean.'

# Resolve alert #42 as used_in_tests for synthetic OAuth fixture
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/42 \
  -f state=resolved \
  -f resolution=used_in_tests \
  -f 'resolution_comment=Verified synthetic fixture in tests/fixtures/oauth_sample.json; never issued in IdP.'
```

Observe o campo `resolution_comment`: adicionar IDs de chamados, notas de verificação da conta em nuvem ou carimbos de data e hora da rotação cria evidências claras para auditores SOC 2 e ISO 27001 ao inspecionar alertas fechados.

:::predict Preveja antes de conferir: um desenvolvedor fecha o Alerta #41 (chave `active` do AWS IAM) no GitHub como `revoked` pela interface web, mas esquece de desativar a chave no AWS IAM. Se verificações automáticas de validade rodarem novamente ou um analista clicar em **Check validity**, o que o GitHub vai relatar?
O GitHub consulta o endpoint de validação do parceiro AWS e continua relatando **`active`**, porque marcar um alerta como `revoked` no GitHub **não** revoga a credencial dentro do AWS IAM (salvo quando o provedor revoga automaticamente credenciais vazadas em repositórios públicos por meio de notificação de parceiro). A equipe precisa desativar a chave diretamente dentro da AWS.
:::

## Laboratório de decisão: triando alertas mistos de secret scanning

Percorra a árvore de decisão de incidentes abaixo para tratar tanto o Alerta #41 quanto o Alerta #42 na sequência correta sem deixar credenciais expostas nem classificar achados incorretamente.

```oca-lab
{
  "id": "ghs-l-2-3-secret-incident",
  "type": "branch",
  "title": "Triagem de resposta a incidentes de secret scanning",
  "prompt": "Defina a sequência adequada de resposta para uma chave AWS ativa no histórico Git e um segredo OAuth sintético em fixtures de teste.",
  "trademark": "Fluxo ilustrativo de resposta a incidentes baseado na documentação do GitHub. GitHub é uma marca comercial da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "start": "alert-41-first",
  "nodes": {
    "alert-41-first": {
      "prompt": "O Alerta #41 relata uma chave ativa do AWS IAM enviada há quatro meses em três branches. Qual é a sua PRIMEIRA ação?",
      "choices": [
        {
          "label": "Executar git filter-repo para limpar o commit da main e de três branches de release antes de mexer no AWS IAM.",
          "verdict": "avoid",
          "outcome": "A credencial ativa permanece explorável durante a reescrita de histórico",
          "explain": "Cópias já podem existir em clones ou caches, e reescrever o histórico leva tempo enquanto a chave continua válida na AWS."
        },
        {
          "label": "Desativar e rotacionar a chave no AWS IAM, inspecionar logs do CloudTrail, depois remover referências e resolver o Alerta #41 como revoked.",
          "verdict": "best",
          "outcome": "Exposição neutralizada imediatamente",
          "explain": "Revogar no provedor corta o acesso não autorizado de imediato; depois você limpa o código/histórico e fecha o alerta como revoked.",
          "next": "alert-42-next"
        }
      ]
    },
    "alert-42-next": {
      "prompt": "O Alerta #42 sinaliza um segredo OAuth fictício em tests/fixtures/oauth_sample.json sem entrada correspondente em nenhum provedor de identidade. Como você deve tratar o Alerta #42?",
      "choices": [
        {
          "label": "Confirmar que é estritamente sintético, resolver o Alerta #42 como used_in_tests com um comentário e avaliar a exclusão de tests/fixtures/ em .github/secret_scanning.yml se fixtures se repetirem.",
          "verdict": "best",
          "outcome": "Classificação precisa e redução de ruído",
          "explain": "Resolver como used_in_tests preserva a precisão da auditoria, e secret_scanning.yml evita ruído repetido em caminhos aprovados de mock fixtures."
        },
        {
          "label": "Fechar o alerta como false_positive para que a contagem do painel de segurança caia para zero.",
          "verdict": "avoid",
          "outcome": "Registro de auditoria impreciso",
          "explain": "O padrão correspondeu a uma credencial de teste com formato válido, e não a uma string que não é segredo; used_in_tests é o motivo de resolução correto."
        }
      ]
    }
  }
}
```

## Resolvendo o escalonamento da segunda-feira

Para responder claramente ao líder de engenharia:

- **Apagar arquivos em um novo PR não fecha o Alerta #41 nem o Alerta #42**: O GitHub mantém os alertas de secret scanning abertos porque commits históricos ainda guardam os valores.
- **Alerta #41 (chave AWS `active`)**: Rotacione e desative a chave dentro do AWS IAM primeiro, confira os logs do CloudTrail, substitua o segredo por uma variável de ambiente ou Actions secret, limpe o histórico Git se a política da empresa exigir e resolva o alerta como **`revoked`**.
- **Alerta #42 (fixture de teste)**: Confirme que o valor é estritamente sintético, resolva o alerta como **`used_in_tests`** e exclua `tests/fixtures/**` via `.github/secret_scanning.yml` caso as equipes mantenham intencionalmente fixtures de teste inativos ali.
