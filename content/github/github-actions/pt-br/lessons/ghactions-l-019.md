---
id: ghactions-l-019
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-7
lang: pt-br
title: Pausar um fluxo de trabalho sem perder sua definição
summary: Desative um fluxo de trabalho para interromper novos acionamentos, mantendo seu arquivo e histórico no repositório.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows
  title: Disabling and enabling a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - stop a workflow from being triggered
  - doesn't cancel its existing runs
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow
  title: Manually running a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_dispatch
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
Uma varejista regional descobre que seu fluxo de trabalho noturno de inventário está enviando atualizações duplicadas a um fornecedor após uma alteração na API. O arquivo do fluxo também contém o procedimento de recuperação aprovado, e a equipe espera restaurar a automação depois que o fornecedor confirmar a correção. A pessoa responsável pelo incidente precisa interromper novos acionamentos hoje, preservando a definição para análise e reativação posterior.
:::

## O que você precisa saber

### Um fluxo de trabalho tem uma definição e um estado de ativação

A definição de um fluxo de trabalho é um arquivo YAML armazenado no repositório em `.github/workflows`. Ele especifica eventos, trabalhos, permissões e etapas. Desativar um fluxo de trabalho altera se o GitHub vai acioná-lo. Isso não remove o arquivo YAML do branch. Por isso, desativá-lo é útil durante um incidente quando a equipe espera retomar a mesma automação após corrigir uma dependência ou validar um serviço externo.

O GitHub oferece controles na interface do Actions, na API REST e na GitHub CLI para desativar ou reativar um fluxo de trabalho. Na interface, o operador abre a guia Actions do repositório, seleciona o fluxo de trabalho na barra lateral esquerda, abre o menu de opções e escolhe Disable workflow. A forma de linha de comando é `gh workflow disable WORKFLOW`, em que o valor pode ser o nome do fluxo de trabalho, o ID numérico ou o nome do arquivo. Se nenhum fluxo de trabalho for especificado, a CLI apresenta um menu de seleção.

Desativar é um controle operacional, não uma alteração de conteúdo. O YAML continua disponível para inspeção, e o histórico do repositório ainda mostra quem alterou sua definição e quando. Assim, um arquivo de fluxo de trabalho pode permanecer sujeito aos processos normais de revisão de código e controle de versão enquanto um administrador do repositório suspende temporariamente sua execução. Uma reativação posterior restaura os acionamentos sem precisar reconstruir o arquivo a partir de um commit antigo.

### As execuções existentes são uma questão separada

Desativar um fluxo de trabalho não cancela as execuções que já começaram. Um trabalho em execução pode continuar e ainda chamar sistemas externos. A pessoa responsável pelo incidente deve inspecionar a lista de execuções e decidir separadamente se alguma execução ativa deve ser cancelada. O GitHub também impede a repetição de uma execução existente ou de um de seus trabalhos enquanto o fluxo de trabalho permanecer desativado. Reative o fluxo de trabalho primeiro se for necessário repetir uma execução.

Esses detalhes são importantes quando a causa é uma implantação incorreta ou uma integração que está gerando excesso de atividade. Desativar novos acionamentos reduz o trabalho adicional, mas não reverte uma chamada de API já feita nem garante que os trabalhos em andamento tenham parado. Trate a resposta como uma sequência: desative a origem de novas execuções, inspecione as existentes, cancele execuções específicas se for apropriado e verifique o estado dos sistemas subsequentes com a pessoa responsável pelo serviço.

### Desativar e excluir têm consequências diferentes

Excluir um fluxo de trabalho significa remover o arquivo do repositório. Essa é uma alteração no código-fonte, normalmente revisada e enviada em um commit como qualquer outro código. Quando o arquivo deixa de existir no branch ativo, a definição do fluxo de trabalho não fica mais disponível ali para inspeção ou simples reativação. Ela ainda pode existir no histórico do repositório, mas restaurá-la exige uma alteração no código-fonte, como reintroduzir o arquivo.

Desativar preserva a definição e sua localização atual no branch. É a melhor escolha operacional quando a equipe espera uma pausa temporária. Excluir pode fazer sentido quando a automação foi aposentada e os responsáveis confirmaram que nenhum processo depende dela. Não é uma maneira mais rápida de desativar, pois altera o conteúdo do repositório e pode complicar a auditoria ou a recuperação.

| Decisão | Desativar fluxo de trabalho | Excluir arquivo do fluxo de trabalho |
|---|---|---|
| Interrompe novos acionamentos | Sim | Sim, porque a definição não está presente |
| Mantém o arquivo no branch atual | Sim | Não |
| Permite reativar sem restaurar o código-fonte | Sim | Não |
| Interrompe automaticamente um trabalho já em execução | Não | Não presuma que sim; inspecione o estado da execução |
| Uso típico | Pausa temporária durante um incidente | Aposentar uma automação obsoleta |

### Os acionadores e agendamentos exigem acompanhamento

Um fluxo de trabalho pode responder a eventos de push, pull request, agendamento, execução manual ou outros eventos configurados. Desativá-lo impede que seja acionado. Os fluxos de trabalho agendados têm um comportamento relacionado: o GitHub pode desativar agendamentos automaticamente em casos específicos, incluindo configurações padrão de forks públicos e longos períodos sem atividade no repositório. Administradores devem verificar o estado atual do fluxo de trabalho, em vez de inferi-lo apenas pelo bloco YAML `on`.

Se a equipe precisar de um teste controlado após a correção, confirme que o fluxo de trabalho oferece suporte a `workflow_dispatch` e que a pessoa que o aciona tem o acesso necessário. A execução manual não substitui a reativação de um fluxo de trabalho desativado: o GitHub exige que ele esteja ativado antes de permitir novas execuções, e o fluxo de trabalho precisa estar disponível para ser executado. Use a interface ou a CLI para reativá-lo e, em seguida, inicie uma execução manual intencional se esse for o caminho de validação aprovado.

## Como funciona na prática

A pessoa responsável pelo incidente na varejista identifica `supplier-sync.yml` a partir da execução com falha. Antes de alterar o estado, registra no chamado do incidente a URL da execução, o tipo de acionador, o commit e o código de resposta do fornecedor. Abre o Actions, seleciona o fluxo de trabalho pelo nome e o desativa. A próxima ocorrência agendada não deve criar uma nova execução, mas a pessoa responsável não presume que isso tenha interrompido uma execução já em andamento.

A pessoa engenheira de plantão verifica a lista de execuções do fluxo de trabalho em busca de trabalhos na fila ou em andamento. Se algum trabalho ainda estiver em execução, avalia a etapa e os efeitos colaterais externos. Cancela apenas as execuções cujas etapas restantes possam repetir a atualização incorreta. A pessoa responsável pela API do fornecedor confirma que o comportamento de atualização duplicada foi interrompido, e a pessoa responsável pelo repositório analisa a alteração necessária no fluxo de trabalho para tornar as novas tentativas seguras.

Para responder pela CLI, primeiro inspecione os nomes e identificadores dos fluxos de trabalho disponíveis com `gh workflow list`. Em seguida, desative o fluxo de trabalho exato usando um identificador estável:

```sh
gh workflow disable supplier-sync.yml
gh workflow list
```

O segundo comando verifica o estado, mas, por si só, não comprova que não há nenhuma execução ativa. Abra os detalhes das execuções e inspecione o estado delas. Quando a correção tiver sido aprovada e a pessoa responsável pela integração autorizar um teste controlado, reative o fluxo de trabalho:

```sh
gh workflow enable supplier-sync.yml
```

Se o fluxo de trabalho incluir `workflow_dispatch`, um operador autorizado poderá iniciar uma execução deliberada de validação pela interface ou com `gh workflow run supplier-sync.yml`. Registre o commit e as entradas usados. Acompanhe a execução até a conclusão, confirme que o fornecedor recebeu uma atualização e verifique se o próximo acionamento agendado normal funciona como esperado.

### Registro para transferência do incidente

O chamado deve informar qual fluxo de trabalho foi desativado, quem fez a alteração, por que novos acionamentos não eram seguros e qual condição permite reativá-lo. Registre separadamente as decisões sobre execuções ativas. Isso evita uma transferência ambígua em que uma equipe presume que o fluxo de trabalho está parado enquanto outra vê um trabalho ainda publicando dados.

### Diagnóstico guiado: separar a desativação do cancelamento

Desativar supplier-sync.yml impede novos gatilhos, mas não comprova por si só que um job já enfileirado ou em execução parou. Durante o incidente, registre o workflow, a execução, o commit e a resposta do fornecedor antes de alterar o estado. Depois, verifique a lista de execuções ativas e considere os efeitos colaterais restantes. Cancele somente execuções cujas etapas restantes possam repetir a atualização incorreta. Mantenha essa decisão separada da definição do workflow, que continua disponível para revisão e recuperação posterior.

A reativação também requer uma condição controlada. O responsável pela API do fornecedor deve confirmar que o comportamento de atualização duplicada foi corrigido e a alteração do workflow deve passar por revisão antes de a equipe agendar uma validação deliberada. Se workflow_dispatch estiver disponível e o operador tiver autorização, registre o commit e as entradas, acompanhe a execução até o fim e confirme uma atualização. O estado desativado não comprova que uma solicitação já em andamento foi desfeita.

:::predict Evidência: supplier-sync.yml está desativado após atualizações duplicadas, mas a lista de execuções ainda mostra um job em andamento na etapa de atualização do fornecedor. Desativar o workflow confirma que essa atualização parou? O que a pessoa responsável pelo incidente deve fazer?
Não. Desativar impede novos gatilhos, mas não estabelece que uma execução ativa foi interrompida. Inspecione as etapas restantes do job e os efeitos colaterais externos; cancele-o se continuar puder repetir a atualização. Registre separadamente a decisão sobre a execução ativa e não reative até confirmar a correção do fornecedor e as condições de recuperação controlada.
:::

:::warning Erros comuns
- **Presumir que desativar cancela o trabalho em execução.** Inspecione o estado das execuções e cancele as específicas quando as etapas restantes forem inseguras.
- **Excluir um arquivo para pausar um incidente breve.** Use o controle do fluxo de trabalho quando for importante preservar a definição e facilitar a recuperação.
- **Tentar repetir uma execução enquanto o fluxo está desativado.** Reative o fluxo de trabalho antes de repetir uma execução ou um trabalho.
- **Tratar a ausência de uma execução agendada como prova de desativação.** Verifique o estado do fluxo de trabalho, pois os agendamentos podem ser desativados automaticamente em casos documentados.
- **Reativar sem uma pessoa responsável pela validação.** Combine a condição de recuperação e monitore a primeira execução com a pessoa responsável pelo serviço externo.
:::

:::exam-lens Foco no exame
- Diferencie o estado de ativação de um fluxo de trabalho da presença de sua definição YAML.
- Escolha desativar para uma pausa temporária quando houver expectativa de reativação posterior.
- Lembre-se de que desativar não cancela as execuções existentes.
- Saiba que é necessário reativar o fluxo de trabalho antes de repetir uma execução.
- Identifique a interface, a API REST e a GitHub CLI como meios de gerenciamento compatíveis.
:::

## Resumo

- Desativar impede novos acionamentos do fluxo de trabalho e preserva o arquivo no repositório.
- Excluir remove o arquivo do branch atual e exige uma alteração no código-fonte para restaurá-lo.
- Um fluxo de trabalho desativado ainda pode ter execuções existentes que exigem ações separadas.
- Ative o fluxo de trabalho antes de tentar repetir uma de suas execuções ou trabalhos.
- Registre no chamado do incidente o motivo da pausa, a decisão sobre execuções ativas e a condição para reativação.
