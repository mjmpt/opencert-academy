---
id: ghactions-l-021
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-2
lang: pt-br
title: Diagnostique falhas em ações personalizadas começando pelo executor
summary: Rastreie uma ação personalizada com falha por metadados, configuração do ambiente de execução, entradas, execução e logs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/troubleshoot-workflows
  title: Troubleshooting workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Each workflow run generates activity logs
  - workflow execution involves any issues seen after the workflow was triggered
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/enable-debug-logging
  title: Enabling debug logging (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Step debug logging increases the verbosity
  - runner diagnostic logging provides additional log files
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
Uma equipe de lançamento adiciona uma ação JavaScript que marca uma compilação e publica um resumo. Ela funciona em um repositório de teste, mas a execução de produção falha. O engenheiro de plantão precisa identificar se o GitHub carregou a ação, iniciou seu ambiente de execução ou recebeu um erro do código, mantendo o token de publicação fora dos logs.
:::

## O que você precisa saber

### Primeiro, encontre o limite da falha

Uma ação personalizada é uma etapa dentro de um trabalho, mas a falha pode ocorrer antes de o código ser executado. Comece pelo resumo da execução do fluxo de trabalho. Confirme o evento que a acionou, o fluxo de trabalho selecionado, o trabalho, o executor e a etapa exata com falha. Se não houver execução, pode haver um problema no acionador ou na política. Um trabalho na fila aponta para disponibilidade do executor ou rótulos. Uma etapa da ação em vermelho não prova que o ponto de entrada foi iniciado.

Abra a etapa com falha e leia o primeiro erro, não apenas a linha final de falha. Em seguida, compare as etapas anteriores. Pode faltar o checkout para uma ação local. Uma referência a uma ação pública pode apontar para um repositório ou uma referência indisponível. Os metadados podem selecionar um ambiente de execução sem suporte no executor. Um arquivo de entrada JavaScript pode estar ausente do pacote da ação. Esses casos aparecem de formas diferentes nos logs, por isso é importante preservar o primeiro erro. As orientações de solução de problemas do GitHub distinguem problemas de acionamento de problemas de execução e recomendam usar os logs da execução como primeira fonte de evidências.

Registre a URL da execução, o evento, o SHA do commit, o rótulo do executor, a referência da ação e a etapa com falha. Compartilhe um trecho curto com dados confidenciais ocultados, em vez de copiar um despejo do ambiente que pode conter credenciais.

### Verifique os metadados e o pacote

Toda ação personalizada precisa de um arquivo de metadados chamado `action.yml` ou `action.yaml`. Os metadados declaram as entradas e como a ação é executada. Para uma ação JavaScript, `runs.using` seleciona o ambiente de execução Node e `runs.main` identifica o arquivo de entrada. Verifique a grafia e as maiúsculas e minúsculas do caminho e confirme se o arquivo referenciado está realmente incluído no pacote da ação. Um arquivo-fonte em `src/` não atende a uma referência nos metadados para `dist/index.js`, a menos que o arquivo de distribuição seja gerado e incluído.

O arquivo de metadados também é onde a ação declara as entradas. As chaves de `with` do fluxo de trabalho devem corresponder exatamente aos IDs das entradas, incluindo hífens e sublinhados. Os metadados obrigatórios definem um contrato voltado ao usuário, mas não presuma que `required: true` garante a rejeição automática em tempo de execução quando quem chama omite a entrada. O código da ação deve validar os valores dos quais depende e retornar um erro que identifique a entrada ausente sem imprimir valores confidenciais. Ações compostas acessam as entradas declaradas pelo contexto `inputs`, em vez de receberem as mesmas variáveis de ambiente automáticas para entradas que ações JavaScript e Docker recebem.

As dependências criam outro limite de empacotamento. O GitHub baixa e executa uma ação JavaScript como uma unidade empacotada. Se o código em tempo de execução importar pacotes que não estejam presentes na distribuição, a ação poderá falhar com um erro de resolução de módulo. Uma ação compilada geralmente inclui um arquivo de entrada empacotado e metadados do pacote. O diretório `node_modules` não substitui um pacote de lançamento documentado. Verifique se a referência exata usada pelo fluxo de trabalho contém os arquivos indicados pelos metadados.

### Leia os logs em sequência

Trate os logs como uma linha do tempo. Erros de configuração ocorrem antes do código principal da ação. Erros de entrada ocorrem quando os argumentos são lidos ou validados. Erros de ambiente de execução ocorrem enquanto o arquivo de entrada é executado. Uma etapa subsequente pode falhar depois que a ação é concluída com êxito, por exemplo, quando espera uma saída com o nome errado. O resumo da etapa e o grafo do trabalho ajudam a identificar qual limite falhou; o log expandido fornece detalhes.

Quando os logs normais não tiverem detalhes suficientes, ative o registro de depuração das etapas definindo `ACTIONS_STEP_DEBUG` como `true`, como segredo ou variável no repositório que contém o fluxo de trabalho. Isso aumenta o nível de detalhes nos logs das etapas. O registro de diagnóstico do executor usa `ACTIONS_RUNNER_DEBUG` e adiciona ao arquivo baixado com os logs os logs dos processos do executor e do agente de trabalho. Esses logs ajudam com problemas de coordenação e configuração que os logs do código da ação não conseguem explicar. Ambas as configurações podem expor mais detalhes operacionais, portanto restrinja o acesso à execução e desative as configurações temporárias de diagnóstico depois da coleta.

Não comece ativando todos os modos de diagnóstico em cada repositório. Primeiro, capture os logs normais das etapas e identifique o que está faltando. Se a ação iniciar e imprimir um erro específico de validação, é improvável que o diagnóstico do executor ajude. Se um executor hospedado ou auto-hospedado nunca iniciar o trabalho, o registro dentro da ação não ajudará porque ela não foi executada. Escolha diagnósticos que correspondam ao limite suspeito.

## Como funciona na prática

Uma equipe mantém uma ação local em `.github/actions/publish-tag`. O fluxo de trabalho que a chama faz o checkout do repositório antes de invocar o diretório. A ação declara `action.yml`, exige `tag-name` e aponta para um arquivo de entrada Node empacotado. Uma execução de produção falha com “Cannot find module” antes de a etapa imprimir sua primeira mensagem da aplicação. O engenheiro segue uma ordem fixa.

1. Abra a execução e confirme que a etapa com falha usa `./.github/actions/publish-tag` no commit esperado.
2. Confirme que o checkout foi concluído com êxito no mesmo trabalho. Uma ação local é lida do espaço de trabalho com checkout.
3. Abra `action.yml`. Compare `runs.using` com o ambiente de execução pretendido e inspecione o caminho `runs.main`.
4. Inspecione a árvore do commit em busca do arquivo de entrada exato. Confirme que o processo de compilação o gerou e que o commit o inclui.
5. Verifique as importações do arquivo de entrada. Se ele importar pacotes, confirme que estão empacotados ou disponíveis de outra forma no pacote enviado.
6. Execute novamente depois de corrigir o pacote. Se a configuração ainda não estiver clara, ative o diagnóstico do executor para uma única nova execução controlada.

Um arquivo de metadados de ação JavaScript declara seu ambiente de execução e ponto de entrada. Por exemplo:

```yaml
name: Publish tag
description: Create a release tag after validation
inputs:
  tag-name:
    description: Tag to publish
    required: true
runs:
  using: node24
  main: dist/index.js
```

Se o primeiro erro disser que o nome da tag está vazio, o ponto de entrada provavelmente foi iniciado. Inspecione o mapeamento `with` de quem chama e a leitura da entrada pela ação. Se uma etapa posterior não encontrar `steps.publish.outputs.tag`, compare o identificador de saída declarado ou definido pela ação com a referência de quem a chama. Depure cada transferência no produtor antes de alterar o consumidor.

Para uma ação remota com falha, inspecione a referência `uses` e a disponibilidade do repositório. Confirme que a referência selecionada existe e contém os metadados da ação e os arquivos do ambiente de execução. Um teste temporário de ramificação pode distinguir um problema de empacotamento do lançamento upstream de um problema no fluxo de trabalho que chama a ação. Não troque silenciosamente por uma ramificação móvel como solução alternativa em um fluxo de trabalho de lançamento, pois isso altera o código executado.

### Evidências a coletar

| Sintoma | Limite provável | Primeira evidência a inspecionar |
|---|---|---|
| O fluxo de trabalho não tem execução | Acionador ou política | Condições do evento, ramificação padrão, verificações ignoradas |
| O trabalho não inicia | Atribuição do executor | Estado da fila, rótulos, disponibilidade do executor |
| A ação não pode ser carregada | Referência ou metadados | Caminho `uses`, referência, nome do arquivo de metadados da ação |
| O arquivo de entrada não pode ser carregado | Pacote ou ambiente de execução | `runs.main`, arquivos incluídos no commit, importações de módulos |
| A entrada está vazia | Contrato de quem chama ou validação | Chaves `with`, ID da entrada, validação da ação |
| Uma etapa posterior não tem um valor | Transferência de saída | ID da saída, resultado da ação, referência ao ID da etapa |

### Diagnóstico guiado: diferenciar o carregamento do pacote da falha no código da action

O primeiro erro localiza o limite provável. Se o log diz Cannot find module antes de a action imprimir sua primeira mensagem da aplicação, compare runs.main com o pacote enviado e verifique se as dependências estão empacotadas. Se a action imprime um erro de validação dizendo que o nome da tag está vazio, o ponto de entrada provavelmente iniciou; inspecione o mapeamento with do chamador e o ID exato da entrada. Se uma etapa posterior não encontra uma saída, compare o identificador de saída do produtor com a referência do consumidor antes de alterar o runtime.

Registre a execução exata, o commit, o runner, a referência da action e a primeira linha com falha. Oculte os segredos em vez de compartilhar um despejo amplo do ambiente. Habilite diagnósticos de etapa ou runner somente quando os logs comuns deixarem uma lacuna específica: uma mensagem de validação da action pede inspeção do código ou da entrada, enquanto um job que nem inicia requer evidências do runner. As configurações de diagnóstico aumentam os detalhes operacionais; limite o acesso e desative as configurações temporárias depois da coleta.

:::predict Evidência: a etapa publish-tag falha com Cannot find module antes da primeira mensagem da aplicação, e os metadados apontam runs.main para dist/index.js. Qual limite deve ser verificado primeiro e que observação apontaria, em vez disso, para validação de entrada?
Verifique se o pacote exato da action incluído no commit contém dist/index.js e se as dependências importadas estão empacotadas ou disponíveis. Uma mensagem de validação informando que o nome da tag está vazio indicaria que o ponto de entrada provavelmente iniciou; nesse caso, compare a chave with do chamador com a leitura da entrada pela action.
:::

:::warning Armadilhas comuns
- **Ler apenas a última linha vermelha.** A causa raiz costuma aparecer antes. Comece pelo primeiro erro e preserve o contexto ao redor.
- **Presumir que o código da ação foi executado.** Um erro de carregamento ou configuração do ambiente de execução pode ocorrer antes do ponto de entrada. Procure um marcador de log da aplicação antes de depurar a lógica de negócio.
- **Alterar o fluxo de trabalho e a ação ao mesmo tempo.** Altere um limite por vez para que a nova execução teste uma hipótese clara.
- **Imprimir todo o ambiente.** Isso pode revelar segredos. Registre apenas o nome ou estado específico e não confidencial da entrada necessário para diagnosticar o defeito.
- **Ativar o diagnóstico do executor para um erro de digitação na entrada.** Use logs que correspondam à camada suspeita. Os logs dos processos do executor servem para investigar o comportamento do executor.
- **Tratar um teste local bem-sucedido como prova do pacote publicado.** Verifique se a referência real contém os arquivos do ambiente de execução e as dependências usados na integração contínua.
:::

:::exam-lens Foco do exame
- Diferencie falhas de acionamento, atribuição do executor, carregamento da ação, ambiente de execução, entrada e saída subsequente.
- Localize os campos de metadados que selecionam um ambiente de execução JavaScript e um arquivo de entrada.
- Escolha o registro de depuração das etapas ou o diagnóstico do executor de acordo com o limite da falha.
- Use os logs da execução como evidência, protegendo os segredos e restringindo a alteração investigada.
:::

## Resumo

- O primeiro erro e o limite do fluxo de trabalho indicam onde investigar.
- Os metadados da ação personalizada e o pacote incluído no commit devem concordar quanto aos nomes dos arquivos e ao ambiente de execução.
- Valide as entradas obrigatórias no código da ação e compare as chaves de quem chama com os IDs dos metadados.
- Ative os logs de depuração das etapas ou do executor apenas quando os logs normais deixarem uma lacuna específica.
- Oculte dados confidenciais nos logs e evite despejos amplos do ambiente durante o tratamento de incidentes.
