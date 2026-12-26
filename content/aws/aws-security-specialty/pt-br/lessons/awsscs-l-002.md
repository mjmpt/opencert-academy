---
id: awsscs-l-002
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.1
lang: pt-br
title: Encaminhar descobertas de segurança para fluxos de trabalho acionáveis
summary: Use regras e destinos do EventBridge para encaminhar descobertas do GuardDuty aos responsáveis, preservando o contexto útil e a retenção.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Aggregate security and monitoring events
  - Create metrics, alerts, and dashboards to detect anomalous data and events
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
  - create an EventBridge rule and a target for GuardDuty
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-bus.html
  title: Amazon EventBridge event bus (AWS)
  checked: '2026-12-13'
  expect:
  - EventBridge then evaluates the event against each rule defined for that event bus
  - EventBridge then sends the event to the targets specified for that rule.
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
A equipe de segurança de uma plataforma de pagamentos recebe descobertas do GuardDuty em vários consoles de contas, mas o engenheiro de plantão vê apenas resumos por e-mail, sem link para o recurso afetado. Durante uma resposta, os analistas descobrem que uma descoberta suprimida automaticamente nunca chegou ao fluxo de trabalho de notificação. A equipe precisa encaminhar eventos selecionados de forma centralizada, reter dados de investigação e definir o que a supressão significa para o fluxo de trabalho.
:::

## O que você precisa saber

### O EventBridge é uma camada de roteamento

O GuardDuty publica automaticamente as descobertas como eventos no Amazon EventBridge. O EventBridge avalia os eventos recebidos em relação às regras de um barramento de eventos. Uma regra correspondente envia um evento para um ou mais destinos configurados. Os destinos podem incluir serviços como Amazon SNS, Lambda e Kinesis. O padrão da regra seleciona os campos relevantes, enquanto o destino determina o que acontece em seguida.

Essa separação é importante na operação. Um detector pode produzir uma descoberta enquanto uma regra com defeito ou restritiva demais impede o envio ao responsável. Por outro lado, uma regra abrangente demais pode causar fadiga de alertas. Trate a detecção, a correspondência, as permissões do destino e a resposta humana como pontos de verificação separados. Uma correspondência bem-sucedida com a regra não prova que o destino aceitou o evento nem que a pessoa certa agiu com base nele.

As descobertas do GuardDuty usam um evento do EventBridge com um `source` de `aws.guardduty` e um `detail-type` de `GuardDuty Finding`. O evento inclui a conta, a Região, o identificador do evento e os detalhes da descoberta. Em geral, é mais claro fazer a correspondência com campos externos estáveis e valores selecionados dos detalhes do que tentar codificar todos os possíveis subtipos de ameaças em uma única regra. Mantenha o contexto original do evento disponível para os investigadores, mesmo que a mensagem de notificação seja abreviada.

### Descobertas, agregação e supressão

O GuardDuty cria um evento do EventBridge para cada descoberta, com um ID de descoberta exclusivo. Ocorrências posteriores do mesmo tipo de descoberta podem ser agregadas. Novas descobertas exclusivas são enviadas quase em tempo real. As ocorrências subsequentes são agrupadas de acordo com a frequência de notificação, que um administrador pode definir como 15 minutos, uma hora ou o padrão de seis horas. Isso afeta as notificações repetidas, não o comportamento inicial de novas descobertas.

As descobertas do GuardDuty são armazenadas por 90 dias. Se investigações ou necessidades de conformidade exigirem retenção por mais tempo, envie os eventos de descoberta para uma plataforma de armazenamento, como o Amazon S3. Alinhe a decisão de retenção aos controles de acesso, à política de ciclo de vida e aos requisitos de evidências de incidentes. Uma caixa de entrada de notificações não é um arquivo de evidências.

Descobertas arquivadas manualmente e descobertas suprimidas por regras de supressão se comportam de maneira diferente no envio ao EventBridge. A documentação do GuardDuty informa que as descobertas arquivadas automaticamente por regras de supressão não são enviadas ao EventBridge, inclusive ocorrências subsequentes após a supressão. Portanto, uma regra de supressão pode remover um evento de um fluxo de trabalho subsequente. Use a supressão somente quando esse resultado for intencional e documentado. Se as equipes precisarem do registro para análise de tendências, verifique se outra visualização ou exportação compatível atende a essa necessidade.

### Selecione um destino de acordo com as necessidades de resposta

O SNS pode distribuir uma notificação para vários assinantes. O Lambda pode enriquecer um evento ou criar um tíquete por meio de uma integração controlada. O Kinesis pode alimentar o processamento subsequente. Cada componente adicional introduz permissões, comportamento de novas tentativas, responsabilidade operacional e modos de falha. Escolha o caminho mais simples que atenda aos requisitos de resposta e auditoria.

Para uma notificação humana, inclua contexto suficiente para a triagem: conta, Região, gravidade, tipo de descoberta, identificador do recurso e um link ou referência ao registro de origem. Evite incluir segredos ou dados pessoais desnecessários no e-mail. Para remediação automatizada, exija um padrão de evento restrito, uma ação limitada e um plano de recuperação. Em geral, ações de grande impacto devem exigir revisão humana, a menos que a organização tenha aprovado explicitamente essa automação.

| Escolha de projeto | Adequado para | Verifique antes de confiar |
|---|---|---|
| EventBridge para SNS | Notificar um grupo de resposta ou um endpoint inscrito | Política do tópico, confirmação da inscrição, responsabilidade pelos destinatários |
| EventBridge para Lambda | Enriquecer, eliminar duplicatas ou abrir um tíquete | Função de execução, erros, idempotência e retenção do evento de origem |
| EventBridge para fluxo ou fluxo de trabalho de armazenamento | Análises de longo prazo ou processamento subsequente | Monitoramento de entrega, particionamento, retenção e controles de acesso |
| Somente console do GuardDuty | Equipe pequena que faz análise direta | Frequência de análise, visibilidade das contas e cobertura de escalonamento |

## Como funciona na prática

A plataforma de pagamentos quer receber uma notificação para descobertas do GuardDuty de alta gravidade nas contas de produção. A conta de segurança é proprietária da regra receptora e do tópico SNS. Primeiro, a equipe verifica se o fluxo de eventos do administrador relevante do GuardDuty e das contas-membro está configurado. Em seguida, cria um padrão de evento limitado a eventos de descoberta do GuardDuty e ao limite de gravidade pretendido. O valor numérico exato da gravidade é escolhido com base na política de resposta documentada da organização, em vez de ser copiado às cegas para todos os ambientes.

Um padrão de evento representativo pode ser analisado como JSON:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": {
    "severity": { "numeric": [">=", 7] }
  }
}
```

A equipe testa a regra com uma amostra segura ou uma conta de teste dedicada. Verifica a correspondência da regra, a invocação do destino, a política do tópico SNS e a confirmação dos assinantes. Em seguida, confirma que a mensagem contém a conta e a Região de origem. Se um destino Lambda criar tíquetes, o manipulador usa o ID da descoberta como chave de idempotência para que entregas repetidas não criem uma pilha de tíquetes duplicados.

O proprietário da regra também define o que acontece em caso de falha na entrega. As permissões do destino do EventBridge devem permitir a invocação, e os erros do destino precisam de um caminho observável. As falhas na entrega de alertas devem, por si só, gerar um sinal operacional. Revise as métricas e a configuração do destino da regra após alterações. Mantenha no manual operacional um identificador de descoberta de teste e o resultado esperado, mas não presuma que um evento de amostra testa todos os detalhes da integração subsequente.

Para retenção, a equipe de segurança decide se exportará o evento completo da descoberta para um bucket do S3 com acesso controlado e ciclo de vida documentado. Assim, os analistas podem pesquisar os dados retidos independentemente do período de retenção mais curto das descobertas do GuardDuty. O caminho de exportação deve registrar falhas e preservar metadados suficientes para correlacionar o registro arquivado com a descoberta ativa.

Por fim, a equipe revisa as regras de supressão com os responsáveis pelo serviço. Uma regra pode ser razoável para um recurso de teste conhecido e inofensivo, mas deve ter escopo restrito e ser revisada periodicamente. Se o risco mudar, remova ou revise a supressão. O registro do projeto deve informar se a supressão impede intencionalmente a notificação do EventBridge, para que os responsáveis pela resposta não confundam silêncio com ausência de atividade.

### Revisão do encaminhamento: verifique o evento que desapareceu

Use um identificador de descoberta como chave de rastreamento. Compare a conta e a Região de origem, o tipo de descoberta e a gravidade com o padrão da regra do EventBridge; depois, verifique se houve correspondência e qual destino foi acionado. O fato de um destino ter recebido outra descoberta não prova que este evento percorreu o mesmo caminho. Analise a supressão como uma decisão deliberada de encaminhamento: determine se o evento fica oculto apenas de uma notificação ou também é removido de uma fila de resposta, e documente quem pode suprimi-lo e como essa ação é auditada. O analista precisa de um link para o recurso afetado e de contexto de origem suficiente para iniciar a triagem. Depois de ajustar a regra, reproduza ou gere um evento representativo seguro e confirme tanto o registro central quanto a notificação prevista para a equipe de plantão. Evite ampliar todas as regras para encaminhar todas as descobertas sem considerar o volume e a responsabilidade; o encaminhamento selecionado deve preservar sinais relevantes e manter um meio de investigar os registros suprimidos.

:::predict Várias descobertas do GuardDuty chegam aos consoles das contas, mas uma descoberta suprimida nunca inicia uma notificação. O que o responsável pela resposta deve verificar antes de alterar a supressão?
Rastreie a descoberta pela regra de encaminhamento e pelo destino, e confirme se a supressão a exclui intencionalmente do fluxo de trabalho seguinte. Defina explicitamente o significado da supressão, preserve a descoberta para investigação quando necessário e teste um evento representativo selecionado pelo caminho central de notificação, mantendo intacto o link para o recurso afetado.
:::
```oca-lab
{
  "id": "awsscs-002-finding-route-suppression",
  "type": "branch",
  "title": "Rastreie a descoberta suprimida pelo encaminhamento central",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "Uma descoberta do GuardDuty suprimida automaticamente não notificou o profissional de plantão. O que a pessoa responsável pela resposta deve inspecionar primeiro?",
      "choices": [
        {
          "label": "Rastreie o ID da descoberta pelo padrão do EventBridge, pela decisão de supressão e pelo registro de acionamento do destino.",
          "verdict": "best",
          "outcome": "A equipe consegue identificar se o evento foi excluído, não correspondeu à regra ou falhou na entrega.",
          "explain": "Uma notificação ausente pode ter falhado em vários pontos. Seguir uma descoberta e seus registros de evento preserva essa distinção antes de alterar uma regra.",
          "next": "semantics"
        },
        {
          "label": "Desative todas as regras de supressão e encaminhe todas as descobertas para o mesmo destino de e-mail.",
          "verdict": "avoid",
          "outcome": "O volume de notificações pode aumentar enquanto a falha original de encaminhamento continua sem identificação.",
          "explain": "Remover a supressão de forma ampla não mostra em que ponto essa descoberta saiu do fluxo e pode sobrecarregar a equipe de resposta. Primeiro, rastreie o evento selecionado."
        }
      ]
    },
    "semantics": {
      "prompt": "A regra suprime intencionalmente por e-mail uma descoberta de baixa prioridade. O que o responsável pela segurança deve confirmar?",
      "choices": [
        {
          "label": "Confirme que a descoberta continua disponível para investigação quando necessário e documente exatamente qual ação posterior é ignorada pela supressão.",
          "verdict": "best",
          "outcome": "Os analistas conseguem distinguir a filtragem de notificações da perda do registro de investigação subjacente.",
          "explain": "A supressão precisa ter um significado explícito no fluxo de trabalho e uma trilha de auditoria. Um caminho de notificação silencioso não deve apagar sem aviso as evidências necessárias à equipe."
        },
        {
          "label": "Considere a supressão uma prova de que a descoberta é inofensiva e exclua seu registro.",
          "verdict": "avoid",
          "outcome": "A equipe perde a capacidade de analisar posteriormente a descoberta e o recurso afetado.",
          "explain": "Supressão é uma decisão de encaminhamento, não um veredito sobre a ameaça. Preserve os registros conforme os requisitos de resposta e retenção."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Criar uma regra sem destino.** Um padrão, por si só, não notifica nem processa nada.
- **Presumir que a regra recebe todas as descobertas possíveis.** Regras de supressão podem impedir que descobertas arquivadas automaticamente cheguem ao EventBridge.
- **Tratar uma notificação como evidência durável.** Planeje a retenção explícita das descobertas necessárias além do período de retenção do serviço.
- **Usar um padrão abrangente para alterações automatizadas.** Restrinja a correspondência e limite as permissões antes de habilitar a remediação.
- **Ignorar a frequência de eventos repetidos.** Entenda a agregação antes de interpretar períodos de silêncio como incidentes resolvidos.
- **Testar somente o detector.** Teste a correspondência da regra, as permissões do destino, a entrega aos assinantes e o encaminhamento ao responsável pela resposta.
:::

:::exam-lens Foco do exame
- Diferencie a produção de eventos do roteamento do EventBridge e do processamento pelo destino.
- Selecione um padrão de evento que capture as descobertas de segurança necessárias.
- Reconheça o efeito das regras de supressão do GuardDuty na entrega.
- Escolha destinos de acordo com as necessidades de notificação, automação e retenção.
- Verifique a frequência de agregação e a visibilidade de falhas subsequentes.
:::

## Resumo

- O GuardDuty envia descobertas ao EventBridge, onde regras encaminham eventos correspondentes para destinos.
- Um detector funcionando não garante uma notificação ou resposta bem-sucedida.
- A supressão pode impedir que descobertas entrem em fluxos de trabalho subsequentes do EventBridge.
- Use armazenamento explícito quando for necessária retenção por mais tempo.
- Teste todo o caminho, incluindo as permissões do destino e a responsabilidade humana.
