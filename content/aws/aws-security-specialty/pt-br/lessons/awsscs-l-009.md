---
id: awsscs-l-009
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: pt-br
title: Diagnosticar lacunas nos alarmes do CloudWatch e falsa confiança
summary: Rastreie um alerta desde a entrada de métricas ou logs, passando pelo estado do alarme, até a configuração da ação.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Analyze the functionality, permissions, and configuration of resources
  - Create metrics, alerts, and dashboards
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Alarms.html
  title: Using Amazon CloudWatch alarms
  checked: '2026-12-13'
  expect:
  - A metric alarm watches a single CloudWatch metric
  - A log alarm monitors the results of a CloudWatch Logs Insights query
  - CloudWatch doesn’t test or validate the actions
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
Um centro de operações de segurança não recebe notificações quando as falhas de autenticação aumentam bruscamente em um aplicativo. O painel do CloudWatch mostra um gráfico, mas os responsáveis pela resposta não conseguem determinar se o alarme avaliou os dados pretendidos, entrou no estado ALARM ou falhou ao invocar sua ação. O responsável pelo serviço precisa de uma sequência de diagnóstico que preserve a distinção entre detecção e notificação.
:::

## O que você precisa saber

### Siga a cadeia do alerta

Um alarme do CloudWatch é uma cadeia de dependências. Um alarme de métrica avalia uma métrica ou uma expressão de matemática de métricas em relação a um limite ao longo de períodos de avaliação. Um alarme de logs avalia os resultados de uma consulta agendada do CloudWatch Logs Insights. Um alarme composto avalia os estados de outros alarmes. Em seguida, o alarme pode invocar ações configuradas, como publicar em um tópico do SNS ou criar uma investigação ou um incidente. Um gráfico no painel não comprova que toda essa cadeia funciona.

Quando falta uma notificação, primeiro inspecione o estado e o histórico do alarme. Se ele nunca entrou no estado ALARM, investigue a entrada, as dimensões, a consulta, o limite, o período ou o tratamento de dados ausentes. Se entrou no estado ALARM, mas nenhuma notificação chegou, inspecione a ação configurada e o destino. O CloudWatch não valida se as ações configuradas existem, e a AWS alerta que não detecta certos erros resultantes de ações do SNS ou do EC2. Portanto, um alarme pode ser avaliado corretamente enquanto sua rota subsequente está com defeito.

Um alarme de métrica identifica uma métrica ou expressão específica. As dimensões fazem parte da identidade da métrica. Uma métrica personalizada com o namespace e o nome corretos, mas sem as dimensões necessárias, pode não representar a carga de trabalho pretendida. Em um alarme de logs, a consulta agendada do Logs Insights deve retornar o resultado agregado esperado. Confirme a seleção de grupos de logs, o intervalo de tempo, as premissas de análise e os campos retornados pela consulta antes de alterar o limite do alarme. Caso contrário, a resposta pode ocultar um defeito de ingestão ou de consulta ao facilitar que o limite seja atingido.

### Interprete os estados dos alarmes com cuidado

`OK` significa que os dados avaliados não violam o limite segundo a regra configurada. `ALARM` significa que a regra foi violada. `INSUFFICIENT_DATA` significa que o alarme não tem dados suficientes para avaliar conforme a configuração; isso pode ocorrer quando um recurso não emite métricas em determinadas condições ou quando não há dados de métricas. A AWS documenta que alguns recursos não emitem dados de métricas em estados específicos e que cada alarme pode especificar como os dados ausentes devem ser tratados. Não presuma que todo estado `INSUFFICIENT_DATA` signifique um ataque ou uma falha do serviço de alarmes.

Alarmes compostos podem reduzir o ruído ao exigir uma combinação de estados dos alarmes subjacentes. Esse filtro também cria uma dependência: um alarme composto que permanece em OK pode refletir uma condição falsa em um dos alarmes filhos. Rastreie cada alarme filho e verifique seu estado, sua entrada e seu histórico de avaliação. Alarmes compostos podem enviar notificações e criar determinados registros operacionais, mas não podem executar ações do EC2 ou do Auto Scaling. Selecione ações que correspondam ao tipo de alarme e à resposta pretendida.

As ações dos alarmes ocorrem quando há mudanças de estado, com uma exceção documentada para ações do Auto Scaling. Um teste que define manualmente o estado de um alarme é temporário até a próxima comparação. Uma notificação de teste ou mudança de estado não deve ser confundida com prova de que a métrica subjacente ou a consulta de logs está correta. Mantenha os testes de produção sob controle e registre qual etapa cada teste exercitou.

## Como funciona na prática

Para um alerta de falha de autenticação, comece com um intervalo de tempo conhecido e um evento de teste inofensivo. Confirme que o log de origem chegou ao grupo de logs pretendido. Execute a consulta do Logs Insights diretamente e verifique se ela retorna a contagem que o alarme deve avaliar. Em seguida, inspecione o histórico de estado do alarme e o destino da ação configurada.

```text
Entrada: eventos de autenticação da aplicação
Consulta: contar falhas correspondentes por janela de avaliação
Alarme: comparação do limite nos períodos configurados
Ação: tópico SNS ou fluxo de incidente aprovado
```

Para um alarme de métrica, inspecione o namespace, o nome da métrica, as dimensões, a estatística, o limite e os períodos de avaliação. Para um alarme de logs, inspecione a consulta, o agendamento, os grupos selecionados e a saída agregada. Para um alarme composto, rastreie a expressão da regra e cada alarme referenciado. Não ajuste as três camadas de uma só vez. Corrija um defeito identificado, execute o teste novamente e registre se o alarme mudou de estado e se o destino da ação o recebeu.

Uma tabela de investigação prática no registro do incidente pode acompanhar o horário, as evidências do produtor, o resultado da entrada do alarme, o estado do alarme e o resultado da ação. Se o evento de log nunca chegou, corrija os registros do produtor antes de modificar o alarme. Se o resultado da consulta for zero apesar da presença do evento, inspecione a análise e os filtros. Se o alarme entrar no estado ALARM, mas o assinante do SNS não receber nada, valide o ARN do tópico, a política do tópico, as assinaturas e qualquer status de entrega relevante. Se a ação do alarme for inválida, corrija esse destino e teste-o separadamente.

Por fim, verifique o caminho de recuperação. Um alarme que entra uma vez no estado ALARM, mas não retorna a OK, pode ter uma entrada desatualizada, comportamento relacionado a dados ausentes ou um limite inadequado ao padrão operacional. O objetivo é diagnosticar a solução completa de monitoramento de segurança, não apenas fazer um bloco colorido aparecer no painel. Preserve evidências suficientes para demonstrar qual etapa foi testada e o que mudou.

### Comparação diagnóstica

| Etapa do alarme | Evidências a inspecionar | Falha comum |
|---|---|---|
| Produtor e ingestão | Evento de log ou métrica na conta, Região e intervalo de tempo esperados | Dados de origem ausentes ou escopo incorreto |
| Entrada do alarme | Dimensões da métrica ou resultado do Logs Insights | Identidade da métrica, consulta ou filtro incorretos |
| Avaliação | Estado e histórico do alarme | Limite, períodos ou comportamento de dados ausentes |
| Regra composta | Estados dos alarmes filhos e expressão da regra | Uma dependência nunca atinge o estado exigido |
| Ação | Destino configurado e evidências de entrega | Destino de SNS ou incidente inválido ou sem autorização |

### Revisão de diagnóstico: preserve a distinção entre detecção e resposta

Comece pela métrica exata, pelo namespace, pelas dimensões e pelo intervalo de tempo exibidos no painel. Confirme se o alarme avalia a mesma série, e não um gráfico semelhante, e examine o histórico de estado no período do aumento. Se não ocorreu uma transição para ALARM, investigue o limite, os períodos de avaliação, a estatística e a configuração de dados ausentes antes de alterar o destino da notificação. Se o alarme entrou em ALARM, examine a configuração e o histórico das ações, confirme o ARN do tópico SNS e as permissões de publicação e verifique se a entrega chegou ao assinante. Mesmo a entrega confirmada de uma notificação não prova que a pessoa responsável a viu ou confirmou o recebimento. Por isso, inclua um teste de recebimento pela pessoa de plantão no exercício de resposta. Mantenha alinhados os horários do evento e do alarme, pois a publicação atrasada de métricas pode alterar o momento da avaliação. Use um sinal de teste controlado e uma pessoa responsável identificada para validar toda a sequência sem criar um alarme de produção sem limites. Registre em que ponto a sequência parou, faça então a correção pontual e repita a mesma verificação das evidências.

:::predict As falhas de autenticação aumentam bruscamente e o painel exibe um gráfico, mas nenhuma pessoa responsável recebeu um aviso. Que sequência comprova se houve falha na detecção ou na notificação?
Primeiro, examine a métrica e as dimensões do alarme, o limite, o período de avaliação, o histórico de estado e o tratamento de dados ausentes. Se ele entrou em ALARM, verifique a ação configurada, o ARN do tópico, a permissão de publicação e o registro de entrega usando um teste controlado. Um gráfico, por si só, não comprova a avaliação nem a notificação.
:::
```oca-lab
{
  "id": "awsscs-009-alarm-to-notification",
  "type": "branch",
  "title": "Descubra em que ponto a sequência do alerta de autenticação parou",
  "start": "evaluate",
  "nodes": {
    "evaluate": {
      "prompt": "As falhas de autenticação aumentam bruscamente e o painel mostra a métrica em um gráfico, mas ninguém responsável recebe o aviso. Qual é a primeira separação diagnóstica?",
      "choices": [
        {
          "label": "Substitua imediatamente o tópico SNS, pois todo alerta silencioso deve indicar uma falha de notificação.",
          "verdict": "avoid",
          "outcome": "Uma possível incompatibilidade na métrica ou na avaliação fica sem análise, e talvez o destino nem seja o problema.",
          "explain": "Primeiro, determine se o alarme entrou em ALARM. Se não entrou, investigue a série avaliada e as configurações antes de examinar o caminho da ação."
        },
        {
          "label": "Examine as dimensões exatas da métrica do alarme e o histórico de estado para determinar se ele entrou em ALARM.",
          "verdict": "best",
          "outcome": "A próxima verificação é escolhida conforme a detecção tenha avaliado a série pretendida e alterado o estado.",
          "explain": "Um gráfico não comprova a avaliação do alarme. A métrica, as dimensões, o limite e o histórico de estado demonstram se houve detecção.",
          "next": "notify"
        }
      ]
    },
    "notify": {
      "prompt": "O histórico do alarme confirma uma transição para ALARM, mas ninguém responsável recebeu a mensagem. O que a pessoa responsável deve verificar?",
      "choices": [
        {
          "label": "Reduza ainda mais o limite do alarme e aguarde outro pico de falhas de autenticação.",
          "verdict": "avoid",
          "outcome": "Alterar o limite de detecção não acrescenta evidências sobre a falha na ação de notificação.",
          "explain": "O alarme já entrou em ALARM. Examine a ação configurada e os registros de entrega, depois faça um teste com uma pessoa responsável presente."
        },
        {
          "label": "Verifique o ARN do tópico configurado, a autorização para publicar, o histórico da ação e a entrega ao assinante usando um teste controlado.",
          "verdict": "best",
          "outcome": "A pessoa responsável pode identificar se a falha ocorreu na ação, na permissão do tópico ou na entrega final.",
          "explain": "Depois de confirmar a detecção, rastreie a sequência de notificação e confirme o recebimento. Um gráfico válido ou o estado do alarme, por si só, não comprova a entrega."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar um gráfico do painel como teste do alarme.** Verifique separadamente a entrada e o histórico de estado do alarme.
- **Reduzir o limite antes de validar a consulta.** Confirme que o evento foi ingerido e que a consulta retorna a contagem pretendida.
- **Interpretar `INSUFFICIENT_DATA` como sinal de ataque.** Verifique se o recurso monitorado emite dados nesse estado e analise o tratamento de dados ausentes.
- **Presumir que o CloudWatch validou uma ação do SNS.** Verifique se o destino existe e pode receber a ação.
- **Ignorar os alarmes filhos em um alarme composto.** Rastreie todas as condições da regra composta.
- **Usar uma mudança manual de estado como prova de ponta a ponta.** Ela testa um estado temporário, não o caminho do produtor ou da consulta.
:::

:::exam-lens Foco no exame
- Diferencie as entradas de alarmes de métrica, de logs e compostos.
- Rastreie falhas desde os dados do produtor, passando pela avaliação do alarme, até a entrega da ação.
- Interprete `INSUFFICIENT_DATA` considerando os dados ausentes e o comportamento dos recursos.
- Valide dimensões, resultados de consultas, histórico de estado e destinos das ações configuradas.
- Reconheça que alarmes compostos podem reduzir o ruído, mas dependem da correção dos alarmes filhos.
:::

## Resumo

- Um gráfico funcional não comprova que uma ação do alarme funciona.
- As dimensões da métrica e os resultados das consultas do Logs Insights determinam o que o alarme avalia.
- O histórico de estado separa problemas de entrada e avaliação dos problemas de entrega da ação.
- O CloudWatch não valida se todos os destinos de ação configurados podem ser usados.
- A verificação de ponta a ponta deve testar cada etapa com um evento controlado.
