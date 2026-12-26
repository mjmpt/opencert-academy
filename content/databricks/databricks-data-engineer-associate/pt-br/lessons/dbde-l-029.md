---
id: dbde-l-029
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-5
lang: pt-br
title: Rastrear falhas de inicialização do compute, bibliotecas e memória
summary: Rastrear falhas de inicialização do compute, bibliotecas e memória.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/compute/troubleshooting
  title: Troubleshoot compute issues
  checked: '2026-12-13'
  expect:
  - topics in this article relate to compute start-up issues
  - library installation errors
  - network configuration must allow compute node instances
- url: https://docs.databricks.com/aws/en/optimizations/spark-ui-guide/spark-memory-issues
  title: Spark memory issues
  checked: '2026-12-13'
  expect:
  - When executors run out of memory
  - doubling the memory per core
  - Too few shuffle partitions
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
Uma equipe de serviços financeiros relata que seu trabalho de reconciliação noturno falhou três vezes. Na segunda-feira, o cluster permaneceu no estado de inicialização; na terça-feira, um pacote Python recém-adicionado falhou ao ser instalado; na quarta-feira, executores desapareceram durante uma agregação ampla. O líder de operações precisa que o engenheiro de dados diferencie um problema de provisionamento de um problema de ambiente e de um problema de memória durante a execução antes de alterar o compute ou tentar novamente o trabalho de produção.
:::

## O que você precisa saber

### Diferenciar falha de inicialização de falha de carga de trabalho

Um cluster que não inicia ainda não chegou ao ponto em que as métricas de tarefas da aplicação podem explicar a falha. Comece pelo registro de eventos do compute, o status do cluster e os detalhes do erro de inicialização. A inicialização do compute pode falhar por causa de capacidade na nuvem, conectividade de rede, configuração da instância ou configuração do ambiente. A documentação de solução de problemas do Databricks agrupa os problemas de inicialização separadamente do diagnóstico de aplicações Spark. Preserve o texto exato do erro, o horário, o identificador do compute e a configuração afetada antes de editar qualquer coisa. Reiniciar repetidamente pode substituir evidências úteis e consumir tempo sem resolver a causa.

Para um problema de inicialização relacionado à rede, verifique se os nós de compute conseguem acessar os serviços necessários do Databricks e os endpoints de artefatos pelo caminho de rede configurado. Uma sessão de navegador bem-sucedida no laptop de um administrador não comprova que os nós de trabalho tenham a mesma rota, o mesmo DNS, a mesma política de firewall ou o mesmo comportamento de proxy. Se a causa for capacidade na nuvem, alterar o código da aplicação ou aumentar a memória do Spark não resolverá o problema. Se o cluster iniciar, mas um trabalho falhar depois que as tarefas começarem, passe para a Spark UI e os logs.

### Diagnosticar falhas na instalação de bibliotecas

Uma falha na instalação de pacote é uma falha de configuração do ambiente. Consulte a página Libraries ou os logs de inicialização para verificar o pacote, a versão, o repositório e o erro subjacente. Determine se o pacote está disponível no repositório configurado e se as regras de rede permitem que os nós acessem esse repositório. Verifique a compatibilidade com o Databricks Runtime escolhido e com outros pacotes fixados. Um conflito de pacote geralmente ocorre após uma alteração nas dependências, então compare o arquivo de lock ou de requisitos atual com o da última implantação bem-sucedida.

Não responda instalando pacotes interativamente em um único cluster de longa duração e supondo que um cluster de trabalho herdará esse estado. Defina uma especificação de dependências repetível e revisada e valide-a primeiro em uma configuração de compute de não produção. Se um único pacote tiver uma incompatibilidade específica, isole a alteração da dependência e teste o caminho real de importação e execução do trabalho. A mensagem “falha na instalação” é um sintoma; a saída detalhada do instalador e o caminho de rede do ambiente são as evidências.

### Diagnosticar pressão de memória nos executores

Quando os executores ficam sem memória, o Spark pode removê-los e tentar novamente suas tarefas. Falhas repetidas podem tornar um estágio mais lento e, por fim, fazer o trabalho falhar. Uma mensagem genérica de perda de executor não basta para concluir que a causa é memória. Verifique os registros de eventos para identificar perda de instâncias na nuvem ou escalabilidade automática e, em seguida, examine as tarefas com falha, os logs dos executores e os avisos do driver. A Spark UI mostra trabalhos, estágios, tarefas e informações dos executores; use o nível que corresponde ao sintoma.

Um teste controlado com mais memória por núcleo pode ajudar a confirmar uma hipótese de falta de memória. Compare formatos de nós de trabalho mantendo constante a carga de trabalho relevante. Se a proporção maior de memória alterar o comportamento da falha, a pressão de memória se torna mais provável, mas o teste não identifica a causa subjacente. Poucas partições de shuffle, um broadcast grande, uma UDF que materializa uma partição, uma janela sem `PARTITION BY`, distorção dos dados e estado de streaming podem aumentar a demanda de memória. Corrija os dados ou o padrão de execução quando forem a causa; um nó maior pode mascarar o problema e elevar o custo.

A memória do driver e a dos executores não são intercambiáveis. O driver coordena a aplicação e pode ficar sob pressão ao coletar grandes resultados ou gerenciar muitos resultados de tarefas. Os executores processam partições. Um problema de coleta no driver não será necessariamente resolvido alterando o tamanho dos nós de trabalho. Verifique qual processo falhou e onde as evidências aparecem antes de redimensionar.

| Sintoma | Primeira evidência | Caminho provável de investigação |
|---|---|---|
| O compute permanece no estado de inicialização | Registro de eventos do compute e erro de inicialização | Rede, capacidade na nuvem, provisionamento de instâncias |
| A instalação do pacote falha antes da execução das tarefas | Detalhes da biblioteca e saída do instalador | Acesso ao repositório, versões de dependências, compatibilidade do runtime |
| Os executores desaparecem durante um estágio | Registro de eventos, tarefas com falha, logs dos executores | Memória, perda de nós, distorção dos dados, shuffle ou formato da carga de trabalho |
| O driver deixa de responder | Logs do driver e Spark UI | Pressão de memória ou CPU no driver, resultados grandes, coleta de lixo prolongada |

## Como funciona na prática

O engenheiro registra os três IDs de execução e inspeciona cada um separadamente. Para segunda-feira, o registro de eventos mostra que o cluster falhou durante a aquisição de nós, antes de a tarefa de reconciliação ser iniciada. A equipe de infraestrutura verifica a capacidade e o status da rede para o período afetado. O engenheiro não altera as configurações de shuffle do trabalho porque essas configurações não podem corrigir o provisionamento de nós.

Para terça-feira, a guia Libraries identifica a nova versão do pacote e mostra um erro de instalação. O engenheiro compara o arquivo de dependências com o da implantação anterior, verifica a disponibilidade do repositório de pacotes pela rede do compute e testa uma versão compatível fixada em um cluster de trabalho de preparação. A equipe promove a alteração de dependência somente após uma instalação e importação bem-sucedidas.

Para quarta-feira, a Spark UI aponta falhas repetidas de tarefas em um estágio de shuffle. O engenheiro verifica o registro de eventos do compute para descartar a recuperação de nós e, em seguida, inspeciona os detalhes das tarefas com falha e os logs dos executores. Uma chave de agregação com dados distorcidos e partições grandes indicam uma carga de trabalho desbalanceada. A equipe testa uma estratégia de particionamento mais adequada e verifica se uma dica de broadcast está forçando uma relação grande demais para a memória. Uma comparação limitada dos formatos de nós de trabalho pode validar se a capacidade de memória contribui para o problema.

O registro de escalonamento inclui as evidências relevantes e evita armazenar credenciais ou linhas de dados de clientes:

```text
run_id: 2026-12-12T02:10Z
phase: executor task failure
stage: 14
failure: executor lost after repeated task retries
checks:
  event_log: no resize or instance-loss event
  failed_tasks: concentrated on one key range
  library_setup: succeeded
next_action: validate skew mitigation on a sampled nonproduction run
```

A equipe executa novamente uma amostra representativa e aprovada, compara a distribuição de tarefas e as métricas de memória e, em seguida, agenda uma nova tentativa controlada em produção. Se as evidências apontarem para um problema no driver, a equipe inspeciona os logs e o uso do driver em vez de dimensionar os nós de trabalho. Cada alteração é associada a uma única causa diagnosticada para que o próximo incidente tenha uma referência útil.

:::predict Três execuções de job falharam de formas diferentes: na segunda-feira, durante a obtenção de nós, antes do início das tarefas; na terça-feira, a guia Libraries mostrou falha na instalação de um pacote; na quarta-feira, após iniciar, houve falhas repetidas em tarefas de um estágio de shuffle, concentradas em um intervalo de chaves. Que resposta deve ser aplicada às três falhas?
Não aplique um único reparo a todas. Investigue a segunda-feira como provisionamento de computação, a terça-feira como instalação de dependência ou acesso ao repositório, e a quarta-feira como execução da carga, usando evidências de eventos, bibliotecas, tarefas e executores de cada execução. Teste a correção suspeita em um ambiente de teste ou amostra aprovada. Mantenha IDs e diagnósticos separados para que um redimensionamento de workers não esconda um problema de pacote ou assimetria.
:::

:::warning Armadilhas comuns
- **Tratar todo erro de cluster como erro de aplicação.** Determine se o compute chegou ao estado em execução antes de examinar o comportamento das tarefas do Spark.
- **Reiniciar às cegas o compute com falha.** Capture os registros de eventos e a saída do instalador antes que as evidências sejam substituídas.
- **Aumentar imediatamente o tamanho de todos os nós.** Confirme a pressão de memória e identifique se os executores ou o driver foram afetados.
- **Ignorar o acesso à rede e aos repositórios para bibliotecas.** Teste pela rede do compute, não apenas pela estação de trabalho de um desenvolvedor.
- **Ler somente a exceção genérica final.** Examine os estágios, as tarefas e os logs dos executores com falha para encontrar a falha original.
:::

:::exam-lens Foco no exame
- Classifique uma falha conforme ocorra durante a inicialização, a configuração do ambiente ou a execução das tarefas.
- Relacione falhas de inicialização aos registros de eventos e às verificações de conectividade da infraestrutura.
- Use os detalhes da instalação de bibliotecas para investigar problemas com pacotes e repositórios.
- Correlacione a perda de executores com tarefas com falha, logs, eventos e o formato da carga de trabalho.
- Diferencie a pressão no driver da pressão de memória nos executores antes de escolher uma correção.
:::

## Resumo

- Falhas de inicialização, configuração de bibliotecas e execução do Spark exigem evidências diferentes.
- Capture os registros de eventos e a saída detalhada de erros antes que novas tentativas alterem o registro.
- Use a Spark UI, os logs do driver e os logs dos executores no nível em que a falha ocorreu.
- O ajuste de memória pode testar uma hipótese, mas causas relacionadas à carga de trabalho, como distorção dos dados e broadcasts grandes demais, ainda precisam ser investigadas.
- Faça uma alteração direcionada, valide-a em uma execução representativa e documente o resultado.
