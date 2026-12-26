---
id: ghactions-l-029
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-4
lang: pt-br
title: Grupos de executores como limite de acesso
summary: Restrinja os grupos de executores a repositórios aprovados e use o estado e os logs dos executores para isolar falhas de agendamento,
  conectividade e serviço.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access
  title: Managing access to self-hosted runners using groups
  checked: '2026-12-13'
  expect:
  - You can use policies to limit access to self-hosted runners
  - Assign a policy for repository access
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/monitor-and-troubleshoot
  title: Monitoring and troubleshooting self-hosted runners
  checked: '2026-12-13'
  expect:
  - 'Idle: The runner is connected to GitHub and is ready to execute jobs'
  - 'Offline: The runner is not connected to GitHub'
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
Uma empresa de software médico mantém um conjunto de executores auto-hospedados que pode acessar uma rede de testes com registros sintéticos de pacientes. O fluxo de trabalho de um novo repositório permanece na fila, enquanto um desenvolvedor pede para adicionar todos os repositórios ao grupo por conveniência. A equipe da plataforma deve conceder apenas o acesso necessário e, em seguida, distinguir uma negação por política de um executor indisponível.
:::

## O que você precisa saber

### Grupos combinam máquinas e políticas

Um executor auto-hospedado é uma máquina registrada no GitHub Actions. Um grupo de executores oferece um limite administrativo em torno dos executores registrados e define quais repositórios e, em algumas configurações, quais fluxos de trabalho podem usá-los. Um grupo não instala nem repara o aplicativo do executor. Também não concede a um fluxo de trabalho permissão para acessar segredos arbitrários de repositórios. Trate o limite de execução do executor e as permissões do token do fluxo de trabalho como controles separados.

As organizações têm um grupo de executores padrão. Um executor registrado sem um grupo explícito entra nesse grupo padrão, portanto os procedimentos de integração devem verificar o grupo após o registro. Os administradores podem criar um grupo personalizado, aplicar uma política de acesso a repositórios e mover executores para ele. Se uma empresa compartilhar um grupo com uma organização, os dois níveis de acesso devem permitir esse caminho. Um repositório que não consegue ver o grupo pode estar bloqueado pela política da empresa para a organização, mesmo que um administrador do repositório tenha alterado o YAML local do fluxo de trabalho.

A política restrita costuma ser uma lista de repositórios selecionados. Use-a quando somente repositórios de implantação ou integração devem acessar um executor especializado. Uma política para todos os repositórios é mais fácil de manter, mas amplia o conjunto de fluxos de trabalho que podem ser executados nas máquinas. Revise o modelo de confiança antes de ampliar essa lista. O GitHub alerta especificamente que fluxos de trabalho de bifurcações de repositórios públicos podem executar código não confiável em infraestrutura auto-hospedada. Uma máquina com acesso a sistemas internos torna essa preocupação operacional, e não teórica.

### Diagnostique o sintoma na camada correta

Um trabalho na fila que especifica um rótulo de auto-hospedado pode indicar que nenhum executor online tem todos os rótulos solicitados, que o grupo não está acessível ao repositório ou que todos os executores correspondentes estão ocupados. Os rótulos são critérios de correspondência. A expressão `runs-on` deve corresponder ao sistema operacional e aos rótulos personalizados do executor. O acesso ao grupo é um filtro separado. Um trabalho aceito que começa e depois falha é um caso diferente de um trabalho que permanece na fila.

A página de configurações dos executores mostra os nomes, rótulos e estados dos executores registrados. O estado ocioso significa que está conectado e disponível. Ativo significa que está executando um trabalho. Offline significa que o executor não está conectado ao GitHub. Para uma máquina offline, verifique se o host está ligado, se o serviço do executor está em execução e se a comunicação de rede com o GitHub funciona. Para um trabalho que começa e depois falha, use o log do trabalho para localizar a etapa com falha. Não deduza que há uma falha na política do grupo a partir de uma falha em um teste da aplicação.

### O ciclo de vida do grupo tem restrições operacionais

Você pode registrar um executor em um grupo nomeado com o parâmetro `--runnergroup` do script de configuração ou mover um executor existente pelas configurações. Um nome de grupo digitado incorretamente ou inexistente faz o registro falhar. Antes de remover um grupo, mova ou remova seus executores. Renomear um grupo altera seu nome administrativo; após essa alteração, os fluxos de trabalho ainda devem ser verificados quanto ao direcionamento correto do executor e à política de acesso.

| Sintoma | Camada provável a inspecionar | Evidências úteis |
|---|---|---|
| O trabalho aguarda um executor correspondente | Rótulos, disponibilidade, política de repositórios do grupo | Detalhes do trabalho na fila e lista de executores |
| O executor aparece offline | Serviço do host ou caminho de rede | Estado do executor, logs do serviço, verificação de conectividade |
| O trabalho começa e um comando termina com código diferente de zero | Fluxo de trabalho ou etapa da aplicação | Log do trabalho e saída do comando |
| O registro do executor rejeita o grupo | Nome do grupo ou escopo do registro | Saída do comando de configuração e configurações do grupo |

## Como funciona na prática

O responsável pela plataforma recebe uma solicitação de um executor que possa acessar uma sub-rede de integração isolada. O repositório é `octo-org/payments-deploy`; repositórios de compilação gerais não devem acessar esse executor. Primeiro, o responsável cria um grupo de executores da organização chamado `integration-network`. Em Configurações da organização, acessa Actions e, em seguida, Grupos de executores, cria o grupo e define o acesso a repositórios como repositórios selecionados. O responsável seleciona somente o repositório de implantação e salva a política. Se o grupo de executores for gerenciado pela empresa, o responsável da empresa também permite que a organização use o grupo e verifica o escopo do repositório nesse nível.

Em seguida, o administrador do host registra a máquina nesse grupo usando um token de registro de curta duração obtido pelo processo documentado:

```bash
./config.sh --url https://github.com/octo-org --token TOKEN --runnergroup integration-network
```

O espaço reservado para o token não é um valor para confirmar em um commit ou compartilhar. O responsável pela organização verifica o grupo e os rótulos do executor em Configurações. Um fluxo de trabalho pode direcionar rótulos como `self-hosted` e `linux`; ele não deve presumir que especificar um rótulo contorna a política do grupo. A equipe executa um trabalho controlado a partir do repositório aprovado e confirma que o trabalho foi atribuído à máquina pretendida.

Em seguida, um segundo repositório informa que o mesmo fluxo de trabalho está na fila. Antes de alterar o YAML, o responsável verifica a lista de repositórios de `integration-network`. O repositório está ausente, portanto a fila é esperada. O responsável confirma que esse repositório tem uma necessidade comercial aprovada, adiciona-o à lista selecionada e pede ao solicitante que tente novamente. Se a solicitação não for aprovada, o grupo permanece restrito e o trabalho é encaminhado a um conjunto geral de executores sem acesso à rede de integração.

Em outro dia, o trabalho aprovado permanece na fila, embora o repositório esteja listado. O responsável verifica os rótulos dos executores e percebe que a única máquina tem o rótulo personalizado solicitado, mas está offline. A resposta é inspecionar o host do executor, seu serviço e seu caminho de rede, e não adicionar mais repositórios ao grupo. Se o estado for ocioso e o trabalho continuar aguardando, compare todos os requisitos de `runs-on` com os rótulos registrados e verifique se o grupo está disponível no nível da organização do repositório. Registre o estado observado e a alteração feita no chamado do incidente.

### Evidências antes de alterar o acesso

Uma solicitação de runner deve incluir o repositório, o workflow, os rótulos, o alcance da rede e a finalidade de negócio. “O job está na fila” não comprova que a política do grupo está errada. No exemplo, a pessoa responsável pela plataforma verifica separadamente a lista de repositórios selecionados e o estado do runner. Isso evita que uma alteração de política substitua o diagnóstico de um host offline. A pessoa responsável também registra qual nível controla o grupo. O compartilhamento pelo enterprise pode adicionar uma restrição superior que a organização não consegue substituir localmente.

Um ticket útil registra o estado inicial e a alteração pretendida. Inclua o slug do repositório, nome do grupo, política de acesso atual, rótulos solicitados, estado do runner e URL do job. Se o acesso for aprovado, registre quem aprovou e por que esse repositório precisa da rede isolada. Se for negado, indique um pool de runners com limite adequado para que o solicitante ainda possa executar builds comuns. Após uma alteração, verifique tanto o caminho permitido quanto um caminho representativo que deve ser negado. A segunda verificação ajuda a detectar uma configuração acidental para todos os repositórios ou uma política de enterprise mais ampla do que o previsto.

O acesso ao grupo de runners não é um projeto completo de isolamento. Um workflow em um repositório autorizado ainda pode executar código com acesso ao workspace e à rede do runner. Limite o host do runner aos segmentos de rede necessários, evite armazenar nele credenciais sem relação e inclua o acesso de gravação ao repositório na revisão de confiança. Em repositórios públicos, workflows de forks exigem atenção especial porque colaboradores podem propor alterações. O acesso administrativo deve seguir os controles da organização para contribuições confiáveis e infraestrutura self-hosted.

Quando um job estiver na fila, inspecione o valor exato de `runs-on` e compare todos os rótulos solicitados com os rótulos do runner. Depois verifique se o runner está online e ocioso e confirme a autorização do repositório para o grupo. Altere uma condição relevante por vez e tente novamente com um workflow controlado. Essa sequência registra uma causa e uma resolução úteis no incidente, em vez de apenas anotar que o job acabou sendo executado.

:::predict Evidência: `octo-org/payments-deploy` aparece entre os repositórios selecionados para `integration-network`; o único runner correspondente está offline e o job na fila solicita `self-hosted`, `linux` e `integration`. O que a pessoa responsável deve investigar primeiro e que evidência justificaria ampliar o acesso aos repositórios?
Resposta: investigue o serviço do host e o caminho de rede, pois o repositório já está autorizado e o runner correspondente está offline. Amplie o acesso somente se outro repositório tiver uma necessidade aprovada e a política do grupo for o bloqueio observado.
:::

:::warning Erros comuns
- **Tratar rótulos como controles de acesso.** Os rótulos selecionam executores compatíveis, enquanto as políticas dos grupos limitam quais repositórios ou fluxos de trabalho podem usá-los. Verifique ambos.
- **Deixar executores sensíveis no grupo padrão.** O registro pode colocar um executor no grupo padrão quando nenhum grupo é especificado. Revise o posicionamento durante a integração.
- **Conceder acesso a todos os repositórios para esvaziar a fila rapidamente.** Primeiro, identifique o repositório necessário e revise o limite de confiança do código. O acesso amplo aumenta o número de pessoas que podem executar código de fluxo de trabalho na máquina.
- **Depurar o código do fluxo de trabalho enquanto o executor está offline.** Confirme o estado e a conectividade do serviço antes de interpretar um trabalho que nunca começou.
- **Excluir um grupo antes de esvaziá-lo.** Primeiro, mova ou remova os executores registrados e, em seguida, remova o grupo vazio.
:::

:::exam-lens Foco no exame
- Diferencie a política de repositórios do grupo de executores dos rótulos do executor e das permissões do fluxo de trabalho.
- Determine se um trabalho na fila aponta para acesso ao grupo, correspondência de rótulos ou disponibilidade do executor.
- Use o estado do executor e o log do trabalho para separar falhas de conectividade de falhas em etapas.
- Escolha uma política restrita de repositórios selecionados para um conjunto de executores sensível.
:::

## Resumo

- Os grupos de executores reúnem máquinas registradas com uma política de acesso.
- O acesso de um repositório deve ser permitido pelas políticas aplicáveis da organização e da empresa.
- Os rótulos associam um trabalho a um executor; não concedem acesso ao repositório.
- Os estados ocioso, ativo e offline ajudam a localizar a camada da falha.
- Revise a confiança antes de permitir fluxos de trabalho de repositórios públicos em máquinas auto-hospedadas.
