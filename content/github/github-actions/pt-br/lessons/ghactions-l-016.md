---
id: ghactions-l-016
exam: github-actions
objective_ids:
- gha-consume-4
lang: pt-br
title: Diagnosticar execuções de fluxos de trabalho, registros e artefatos
summary: Navegue de um resumo de execução até os registros de trabalhos e etapas e, em seguida, recupere e avalie artefatos considerando a execução
  e o contexto de retenção.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs
  title: Using workflow run logs
  checked: '2026-12-13'
  expect:
  - view, search, and download the logs for each job
  - If the run failed, you can view and search the build logs
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts
  title: Downloading workflow artifacts
  checked: '2026-12-13'
  expect:
  - You can download archived artifacts before they automatically expire
  - By default, GitHub stores build logs and artifacts for 90 days
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Uma equipe de aplicativos financeiros recebe um relato de que seu fluxo de trabalho noturno falhou depois de produzir um pacote de teste assinado. O engenheiro de plantão precisa localizar a etapa que falhou, distinguir a tentativa atual das tentativas anteriores e recuperar o pacote para uma investigação de lançamento. O repositório tem vários fluxos de trabalho com nomes semelhantes, portanto identificar a execução correta é importante antes de compartilhar registros ou artefatos.
:::

## O que você precisa saber

### Comece pelo repositório e pelo fluxo de trabalho

A guia Actions apresenta os fluxos de trabalho e suas execuções. Escolha o fluxo de trabalho cujo gatilho e finalidade correspondam ao incidente e, em seguida, selecione a execução com a ramificação, o commit, o evento e o horário pertinentes. Uma execução recente na ramificação padrão pode não ser a mesma execução que uma verificação de solicitação de pull. Verifique o identificador do commit e os detalhes do evento antes de tirar conclusões.

O resumo da execução informa se ela está em andamento ou concluída e, quando concluída, apresenta o resultado. Uma execução de fluxo de trabalho contém trabalhos, e cada trabalho contém etapas. O gráfico visual ajuda a localizar um trabalho que falhou ou uma dependência que não foi iniciada. Abra o trabalho para ver o status e os registros das etapas. Um trabalho ignorado não equivale a um trabalho com falha; inspecione suas dependências e condições.

Os controles de acesso do repositório determinam a visibilidade. Mesmo os dados de Actions de um repositório público exigem uma conta do GitHub conectada para acessar informações das execuções. É necessário ter acesso de leitura para visualizar registros e baixar artefatos. Se um colega não conseguir abrir a execução, verifique o acesso ao repositório antes de presumir que o GitHub descartou a execução.

### Leia os registros a partir do ponto mais específico que seja útil

O GitHub expande automaticamente as etapas com falha na visualização dos registros do trabalho. Comece pela primeira etapa com falha e, em seguida, leia a saída anterior necessária para identificar entradas e configurações. Falhas posteriores podem ser consequências. As entradas `Set up job` e `Complete job` são adicionadas ao redor das etapas configuradas. A entrada de configuração pode mostrar informações sobre a imagem do executor hospedado, enquanto o registro de conclusão indica o fim do trabalho.

É possível pesquisar nos registros, mas somente as etapas expandidas participam dos resultados da pesquisa. Expanda primeiro as etapas relevantes. Pesquisar uma mensagem de erro característica no trabalho pode localizar mensagens repetidas mais rapidamente do que percorrer os registros. Copiar um link para uma linha específica do registro oferece a um colega um ponto de partida útil, mas essa pessoa ainda precisa de acesso de leitura ao repositório.

A visualização da execução do fluxo de trabalho também permite baixar arquivos compactados de registros. Quando somente trabalhos selecionados são executados novamente, o arquivo compactado dessa nova execução parcial inclui os trabalhos dessa tentativa. Para reconstruir todos os registros do histórico completo, recupere também os arquivos compactados das tentativas anteriores. Preserve o contexto da tentativa ao reunir evidências do incidente.

A CLI do GitHub pode listar e inspecionar execuções de fluxos de trabalho e baixar registros. Use os identificadores do repositório e da execução para evitar escolher um fluxo de trabalho com nome semelhante. Os comandos da CLI podem ser úteis durante um incidente, mas não contornam as permissões da conta. Um comando bem-sucedido deve estar vinculado a um repositório e a um ID de execução conhecidos, em vez de depender da execução recente selecionada por um prompt interativo.

### Diferencie registros de artefatos

Os registros explicam a execução. Artefatos são arquivos enviados por um fluxo de trabalho, como um relatório de teste, um pacote ou um conjunto de diagnósticos. Um artefato só existe se uma etapa do fluxo de trabalho o enviar e a execução chegar a essa etapa com sucesso. Um fluxo de trabalho com falha ainda pode ter artefatos de trabalhos ou etapas anteriores que foram concluídos com sucesso. Da mesma forma, uma execução aprovada pode não ter artefatos se nenhum tiver sido enviado.

No resumo da execução, localize a seção Artifacts e selecione o artefato necessário. A CLI do GitHub pode baixar todos os artefatos de uma execução ou um artefato com nome específico. Quando vários artefatos são baixados, a CLI os coloca em diretórios com base nos nomes dos artefatos. Registre o ID da execução, o nome do artefato e o commit nas notas do incidente para que o arquivo possa ser rastreado até sua origem.

Os artefatos e registros expiram de acordo com as configurações de retenção. O GitHub documenta um período de retenção padrão de 90 dias, que pode ser personalizado dependendo do tipo de repositório. A configuração de retenção pode ser menor. Se um artefato estiver ausente, verifique se expirou, se o envio ocorreu e se o visualizador tem acesso de leitura. Não presuma que o fluxo de trabalho não o produziu até verificar essas possibilidades.

| Evidência | O que esclarece | O que não comprova |
|---|---|---|
| Resumo da execução | Resultado, evento, ramificação, commit e identidade da execução | Causa raiz de um comando com falha |
| Registros do trabalho e da etapa | Qual etapa falhou e o que ela exibiu | Que um arquivo enviado não foi modificado após o download |
| Entrada do artefato | Quais arquivos o fluxo de trabalho reteve para download | Que o resultado do fluxo de trabalho foi bem-sucedido |
| Tentativa de nova execução | Resultado da repetição do trabalho selecionado | Registros de trabalhos que não foram executados novamente no arquivo compactado dessa tentativa |
| Configurações de retenção | Por quanto tempo os registros e artefatos podem permanecer disponíveis | Se uma etapa específica de envio realmente foi executada |

## Como funciona na prática

Um engenheiro de plantão recebe o ID de execução `8123456789` de um alerta de lançamento. Na guia Actions do repositório, o engenheiro abre o fluxo de trabalho correspondente e verifica o commit e a ramificação da execução. O resumo mostra uma execução com falha e identifica `package` como o trabalho com falha. O engenheiro abre esse trabalho e lê a primeira etapa com falha, em vez de começar pelo último item vermelho no gráfico.

O registro da etapa informa que a assinatura do pacote não conseguiu ler um arquivo necessário. A etapa de compilação anterior foi aprovada. O engenheiro verifica se o artefato de relatório esperado existe e, em seguida, usa a CLI do GitHub para recuperar esse artefato pelo nome em um diretório de trabalho controlado:

```sh
gh run download 8123456789 -n test-report
```

A CLI extrai um único artefato selecionado no diretório atual. Para vários artefatos, ela cria diretórios separados com o nome de cada artefato. O engenheiro verifica o nome do artefato e o commit da execução antes de usar o relatório como evidência do incidente. Se a execução contiver uma nova execução parcial, o engenheiro também baixa os registros da tentativa anterior para os trabalhos que não foram executados novamente.

Para a triagem pela interface, o caminho é repositório, Actions, fluxo de trabalho, execução, trabalho e etapa com falha. Pesquise na etapa expandida depois de abri-la. Se a mesma mensagem aparecer em vários trabalhos, compare se eles usam o mesmo comando ou a mesma dependência. Um erro compartilhado pode indicar uma configuração comum. Um erro isolado em um executor pode refletir um comportamento específico da plataforma, mas o registro deve demonstrar essa relação.

Se a seção de artefatos estiver vazia, o engenheiro verifica o arquivo do fluxo de trabalho para localizar a etapa de envio e confirmar se as condições permitiam sua execução. Também inspeciona as dependências do trabalho e o status das etapas. Uma compilação com falha que pare antes do envio não deixa nenhum pacote para baixar. Se o envio tiver sido concluído antes, mas o artefato não estiver mais listado, o engenheiro verifica a política de retenção e a idade da execução. Essas verificações distinguem uma falha de produção de um armazenamento expirado.

Ao compartilhar evidências, o engenheiro copia um link permanente para a linha do registro com falha e anota o ID da execução, o trabalho, a tentativa, o commit e o nome do artefato. Um link pode agilizar a análise, mas não concede acesso. Para um revisor externo do incidente, a equipe segue seu processo de acesso em vez de colocar registros brutos ou pacotes em um local público não aprovado. Os registros podem conter detalhes operacionais, portanto o escopo do compartilhamento deve corresponder ao público do incidente.

### Diagnóstico guiado: preservar o limite entre tentativas

O alerta de release identifica a execução 8123456789, o job package e um erro de assinatura porque não foi possível ler um arquivo obrigatório. A etapa de build anterior passou. Comece por essa execução exata e pela primeira etapa com falha; não escolha o workflow mais recente com nome parecido. Confirme branch, evento, commit, job e tentativa para que o relatório se refira à mesma execução que produziu o pacote.

Um artefato de relatório de teste não comprova que a assinatura foi concluída. Verifique se o envio ocorreu, registre o nome do artefato e o commit e mantenha-o separado dos logs. Se apenas jobs selecionados foram reexecutados, o arquivo da tentativa mais recente pode não incluir jobs executados em tentativas anteriores. Recupere os logs anteriores conforme necessário e preserve o contexto de cada tentativa. Um link permanente para a linha com falha ajuda um colega a iniciar a revisão, mas ainda é necessário ter acesso de leitura ao repositório.

:::predict Evidência: a execução 8123456789 mostra que a etapa de build passou e a assinatura do pacote falhou porque não foi possível ler um arquivo obrigatório; há um artefato de relatório de teste de uma etapa anterior. O artefato comprova que existe um pacote de release assinado? O que a pessoa de plantão deve inspecionar em seguida?
Não. O artefato é um relatório de teste e não comprova que a assinatura foi concluída. Inspecione a etapa de assinatura com falha e a configuração anterior, confirme o nome do artefato e o commit da execução e verifique se o envio realmente ocorreu. Se houve uma reexecução parcial, inclua os logs de tentativas anteriores antes de reconstruir o histórico completo.
:::

```oca-lab
{
  "id": "gha-016-run-artifact-boundary",
  "type": "branch",
  "title": "Rastreie uma execução de release com falha e seu artefato",
  "prompt": "Evidência sintética do incidente: a execução 8123456789 falhou no job package durante a assinatura porque não foi possível ler um arquivo obrigatório. A etapa de build passou e há um artefato de relatório de teste. Escolha primeiro o que inspecionar e depois como lidar com uma reexecução parcial.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Qual é a primeira etapa útil da investigação?",
      "choices": [
        {
          "label": "Abrir o workflow mais recente com nome parecido e baixar todos os artefatos.",
          "verdict": "avoid",
          "outcome": "Uma execução mais recente com nome parecido pode ter outro commit e não explica a falha de assinatura relatada.",
          "explain": "Primeiro confira o repositório, o ID da execução, o evento, o commit, o job e a tentativa."
        },
        {
          "label": "Abrir a execução exata, confirmar seu commit e tentativa e inspecionar a primeira etapa de assinatura com falha e a configuração anterior.",
          "verdict": "best",
          "outcome": "Isso segue as evidências da execução identificada até a primeira falha relevante sem presumir que o pacote foi assinado.",
          "explain": "A identidade da execução e a evidência da primeira falha estabelecem qual execução está sendo revisada.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Apenas alguns jobs foram reexecutados, então o arquivo mais recente não tem outros jobs. O que o registro do incidente deve incluir?",
      "choices": [
        {
          "label": "Tratar o arquivo mais recente como histórico completo porque o workflow já terminou.",
          "verdict": "avoid",
          "outcome": "Um arquivo de reexecução parcial pode omitir jobs de tentativas anteriores.",
          "explain": "Preserve os limites entre tentativas ao reconstruir os logs."
        },
        {
          "label": "Recupere logs de tentativas anteriores quando necessário e registre o ID da execução, o nome do artefato, o commit e a tentativa.",
          "verdict": "best",
          "outcome": "Isso rastreia o artefato do relatório de teste e recupera o contexto de log ausente sem afirmar que se trata de um pacote assinado.",
          "explain": "Os logs explicam a execução; o nome do artefato e o commit identificam o arquivo retido."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Abrir a execução mais recente sem verificar o commit pode levar à análise de uma alteração diferente. Compare a ramificação, o evento, o commit e o horário com o alerta.
- Pesquisar nos registros antes de expandir a etapa relevante pode não retornar resultados. Expanda a etapa e pesquise novamente.
- Tratar todo item vermelho como a causa raiz ignora falhas posteriores. Comece pela primeira etapa com falha no trabalho.
- Esperar que o arquivo compactado de uma nova execução parcial inclua o histórico de todos os trabalhos deixa de fora tentativas anteriores. Baixe também os arquivos compactados das outras tentativas.
- Presumir que um artefato está ausente porque o fluxo de trabalho falhou ignora a possibilidade de que o envio não tenha sido executado, a retenção tenha expirado ou o acesso esteja ausente.
- Compartilhar um link permanente para um registro não concede acesso ao repositório. Confirme as permissões de leitura do destinatário.
:::

:::exam-lens Foco do exame
- Navegar da guia Actions de um repositório até uma execução, um trabalho e uma etapa específicos.
- Usar os registros das etapas expandidas e o status de falha para identificar onde a execução foi interrompida.
- Explicar por que o arquivo compactado de registros de uma nova execução parcial pode não conter os registros de outros trabalhos.
- Diferenciar os registros de execução dos artefatos enviados pelo fluxo de trabalho.
- Verificar a presença do artefato, as permissões e a retenção antes de concluir que a saída nunca foi produzida.
:::

## Resumo

- Verifique a identidade da execução pelo commit, evento, ramificação e horário.
- Inspecione o trabalho com falha e comece pela primeira etapa com falha.
- Expanda as etapas antes de pesquisar em seus registros e use links para linhas específicas ao compartilhar um local preciso.
- Os registros descrevem a execução; os artefatos são arquivos enviados associados a uma execução.
- Novas execuções parciais têm registros específicos de cada tentativa, portanto também podem ser necessárias tentativas anteriores.
- A retenção e o acesso ao repositório afetam a disponibilidade dos artefatos.
