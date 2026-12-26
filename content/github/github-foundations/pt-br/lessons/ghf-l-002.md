---
id: ghf-l-002
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.2
lang: pt-br
title: Distinguir Git de GitHub em um fluxo de trabalho de equipe
summary: Identifique Git como um software de controle de versão e GitHub como uma plataforma hospedada que adiciona ferramentas de colaboração
  em repositórios e de projetos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-github
  title: GitHub FAQ
  checked: '2026-12-13'
  expect:
  - You can discuss specific projects and changes
  - You can discuss specific projects and changes
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - GitHub hosts Git repositories
  - git commit saves the snapshot to the project history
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
Uma equipe de software dá suporte a uma ferramenta interna de inventário usada pela equipe do armazém. Um novo desenvolvedor diz: "Fiz o commit da correção no GitHub", mas o commit existe apenas no laptop do desenvolvedor e o restante da equipe não consegue vê-lo. O líder da equipe precisa esclarecer qual parte do fluxo de trabalho é tratada pelo Git e qual depende do GitHub.
:::

## O que você precisa saber

### Git é um software de controle de versão

Git é um sistema distribuído de controle de versão. Ele registra alterações em arquivos em um repositório e permite comparar versões, criar ramificações, fazer commits e combinar linhas de desenvolvimento. Essas operações estão disponíveis em um computador local por meio de comandos do Git ou de um aplicativo cliente que usa Git. Um repositório local pode ter um histórico útil mesmo quando o computador está temporariamente sem conexão.

Git não exige GitHub. As equipes podem usar Git com outro serviço de hospedagem, um remoto autogerenciado ou apenas repositórios locais. Git fornece o modelo de dados e os comandos para registrar e combinar alterações. Por si só, ele não fornece um site hospedado com discussões sobre problemas, páginas de revisão de pull requests, associação à organização, quadros de projeto ou um local centralizado para a equipe visualizar o trabalho compartilhado.

### GitHub é uma plataforma construída em torno do Git

GitHub hospeda repositórios Git e adiciona ferramentas para colaboração e trabalho com software. Uma página de repositório pode mostrar arquivos e histórico. Issues ajudam a acompanhar tarefas ou defeitos. Pull requests permitem que colaboradores proponham alterações e conversem sobre elas antes de serem mescladas. As equipes também podem usar GitHub para verificações automatizadas, lançamentos, acompanhamento de projetos, recursos de segurança e documentação, dependendo da configuração e do plano.

Esses recursos são relacionados, mas distintos. Um pull request é um objeto de colaboração do GitHub que compara ramificações e permite discussões. Os commits e as ramificações comparados são dados do Git. GitHub fornece uma interface web e um fluxo de trabalho em torno deles. Se uma equipe usar outro serviço de hospedagem Git, ainda poderá criar ramificações e commits com Git, embora a interface de revisão e colaboração seja diferente.

| Atividade | Função do Git | Função do GitHub |
|---|---|---|
| Registrar uma alteração localmente | Cria um commit no histórico do repositório local | Não é necessário para o commit local |
| Compartilhar trabalho com colegas de equipe | Envia ou busca commits usando as operações remotas do Git | Hospeda o repositório compartilhado e exibe suas ramificações |
| Propor uma alteração para revisão | Fornece o histórico da ramificação e as diferenças | Fornece a discussão do pull request e o fluxo de trabalho de revisão |
| Acompanhar um bug | Não define um rastreador de issues | Fornece issues e ferramentas de projeto relacionadas |

### Os estados local e remoto são separados

Desenvolvedores costumam clonar um repositório do GitHub. O clone é um repositório local com arquivos e histórico. Depois de editar um arquivo, o desenvolvedor prepara e faz commit da alteração localmente. Nesse momento, o commit faz parte do histórico da ramificação local. Ele não necessariamente chegou ao GitHub. Um push envia commits locais para uma ramificação remota, desde que haja acesso à rede e permissão suficiente.

A direção inversa também é importante. Se um colega de equipe fizer push de um commit, outro desenvolvedor talvez precise buscar ou puxar as atualizações antes que sua cópia local reflita esse trabalho. Um comando de status local ajuda a distinguir as alterações locais atuais das informações de acompanhamento remoto, mas a pessoa ainda deve confirmar a ramificação e o remoto pretendidos antes de compartilhar. Uma mensagem de commit bem-sucedida não comprova que o push foi bem-sucedido.

GitHub também não torna automaticamente toda alteração pronta para produção. Um repositório pode hospedar código que ainda não foi revisado. As equipes decidem quem pode gravar, quais revisões são necessárias, se as verificações precisam passar e como ocorre a implantação. Os recursos podem impor partes desse processo, mas os administradores precisam configurá-los para atender aos requisitos da organização.

Essa distinção é útil ao atribuir responsabilidades de suporte. Um problema do Git pode ser reproduzido na estação de trabalho de um desenvolvedor, enquanto um problema de acesso ao GitHub pode afetar apenas um repositório hospedado ou uma conta. Pergunte onde a ação ocorreu, qual comando ou página foi usado e se a alteração é local ou remota. Essa triagem rápida evita que as equipes tratem um erro de permissão como um defeito no histórico de versões ou uma falha de comando local como um incidente no serviço GitHub.

### A distinção ajuda na solução de problemas

Quando um comando falhar, primeiro identifique a camada envolvida. Se `git commit` indicar que não há nada preparado, o fluxo de trabalho local do Git precisa de atenção. Se um push for rejeitado porque a ramificação remota mudou, o desenvolvedor precisará integrar o histórico remoto. Se não for possível mesclar um pull request porque uma verificação obrigatória falhou, o status da revisão ou da automação do GitHub é relevante. Essa distinção evita um erro comum de suporte: procurar configurações do GitHub para resolver um problema de commit local ou presumir que um comando Git criou uma revisão online.

## Como funciona na prática

O novo desenvolvedor fez e commitou uma pequena correção. O líder pede que o desenvolvedor verifique o estado local e a ramificação e, em seguida, compartilhe o trabalho com o remoto correto. Uma sequência típica de comandos é:

```text
git status
git branch --show-current
git remote -v
git push --set-upstream origin fix/inventory-label
```

O primeiro comando informa as alterações locais e o status da ramificação. O próximo confirma o nome da ramificação atual. A listagem de remotos ajuda a verificar se `origin` aponta para o repositório GitHub pretendido, e não para um fork ou projeto sem relação. O push publica a ramificação e define sua relação de acompanhamento upstream. Em seguida, o desenvolvedor pode abrir um pull request no GitHub para comparar a ramificação proposta com a ramificação de destino e solicitar uma revisão.

Se o commit já estiver na ramificação remota, talvez o problema seja simplesmente que a pessoa responsável pela revisão está olhando para outra ramificação ou outro repositório. Se o push tiver sido rejeitado porque o remoto contém trabalho novo, o desenvolvedor deverá inspecionar e integrar essas alterações usando o procedimento da equipe e, depois, tentar o push novamente. Evite forçar o envio sobre trabalho compartilhado, a menos que a política do repositório e os colaboradores apoiem isso explicitamente.

O líder da equipe pode explicar o resultado de forma clara: Git criou o commit local e gerencia seu histórico. O push usou Git para transferir esse commit para GitHub. Agora, GitHub hospeda a ramificação e fornece a interface de pull request usada para revisão. A ramificação só poderá ser mesclada após as verificações e aprovações acordadas, e a implantação é uma etapa posterior controlada pelo processo de lançamento da equipe.

:::predict Uma colega consegue ver um novo commit no laptop enquanto está offline. O repositório compartilhado ainda mostra a revisão anterior. Onde a alteração foi registrada e o que ela deve verificar antes de pedir uma revisão?
O Git registrou o commit localmente. Quando voltar a ter conexão, ela deve conferir o remoto e a branch pretendidos, enviar a branch e verificar o commit no GitHub antes de pedir que os revisores o analisem.
:::

```oca-lab
{
  "id": "ghf-002-review",
  "type": "branch",
  "title": "Rastrear uma revisão ausente",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O histórico local contém um commit de documentação. A equipe não consegue encontrá-lo na branch remota. O que a pessoa autora deve verificar primeiro?",
      "choices": [
        {
          "label": "Compare a branch local e seu destino com a branch que a equipe está consultando.",
          "verdict": "best",
          "outcome": "A pessoa autora consegue identificar uma alteração ainda não publicada ou enviada para o destino errado.",
          "explain": "Um commit local do Git não significa que a branch compartilhada avançou.",
          "next": "second"
        },
        {
          "label": "Peça a um colega que recrie a alteração em um comentário de issue.",
          "verdict": "avoid",
          "outcome": "O histórico do repositório continua sem a revisão.",
          "explain": "Uma issue pode descrever o trabalho, mas não publica um commit existente."
        }
      ]
    },
    "second": {
      "prompt": "A pessoa autora envia a branch correta. Agora, um mantenedor consegue ver o commit, mas quer uma discussão vinculada às alterações propostas. Que ação atende a isso?",
      "choices": [
        {
          "label": "Envie apenas a mensagem do commit em um chat.",
          "verdict": "avoid",
          "outcome": "O revisor não tem uma comparação compartilhada no repositório.",
          "explain": "Uma mensagem pode chamar atenção para uma alteração sem criar a revisão solicitada."
        },
        {
          "label": "Abra um pull request direcionado à branch base pretendida.",
          "verdict": "best",
          "outcome": "Os revisores podem examinar a diferença e discuti-la.",
          "explain": "O pull request conecta as alterações propostas na branch ao processo de revisão."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Usar "Git" e "GitHub" como sinônimos.** Identifique com precisão a ação local de controle de versão ou o recurso da plataforma de hospedagem.
- **Presumir que um commit local está online.** Verifique o status do push e a ramificação remota antes de dizer a uma pessoa revisora que o trabalho está pronto.
- **Presumir que GitHub controla todos os repositórios Git.** Git pode ser usado com outros serviços de hospedagem ou sem um serviço hospedado.
- **Presumir que GitHub aprova ou implanta código automaticamente.** Os requisitos de revisão e a automação de implantação precisam ser configurados.
- **Fazer push para um remoto não verificado.** Confirme o URL do repositório e a ramificação antes de publicar o trabalho.
:::

:::exam-lens Foco do exame
- Afirme que Git acompanha e combina alterações do projeto como software de controle de versão.
- Afirme que GitHub hospeda repositórios Git e adiciona ferramentas de colaboração e de projetos.
- Diferencie um commit local de um push e de um pull request do GitHub.
:::

## Resumo

- Git é um software distribuído de controle de versão, não um serviço de hospedagem.
- Git pode ser usado sem GitHub, e GitHub pode hospedar repositórios Git compartilhados.
- Um commit local registra um instantâneo no histórico local.
- Um push compartilha commits com um repositório remoto hospedado no GitHub ou em outro serviço.
- Issues, pull requests, páginas de revisão e ferramentas de projeto são recursos da plataforma que complementam os fluxos de trabalho do Git.
