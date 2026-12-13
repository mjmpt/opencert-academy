---
exam: aws-security-specialty
lang: pt-br
id: awsscs-l-002
title: Encaminhar descobertas de segurança para fluxos de trabalho acionáveis
summary: Use regras e destinos do EventBridge para encaminhar descobertas do GuardDuty aos responsáveis, preservando o contexto
  útil e a retenção.
---

## Cenário

A equipe de segurança de uma plataforma de pagamentos recebe descobertas do GuardDuty em vários consoles de contas, mas o engenheiro de plantão vê apenas resumos por e-mail, sem link para o recurso afetado. Durante uma resposta, os analistas descobrem que uma descoberta suprimida automaticamente nunca chegou ao fluxo de trabalho de notificação. A equipe precisa encaminhar eventos selecionados de forma centralizada, reter dados de investigação e definir o que a supressão significa para o fluxo de trabalho.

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

## Armadilhas comuns

- **Criar uma regra sem destino.** Um padrão, por si só, não notifica nem processa nada.
- **Presumir que a regra recebe todas as descobertas possíveis.** Regras de supressão podem impedir que descobertas arquivadas automaticamente cheguem ao EventBridge.
- **Tratar uma notificação como evidência durável.** Planeje a retenção explícita das descobertas necessárias além do período de retenção do serviço.
- **Usar um padrão abrangente para alterações automatizadas.** Restrinja a correspondência e limite as permissões antes de habilitar a remediação.
- **Ignorar a frequência de eventos repetidos.** Entenda a agregação antes de interpretar períodos de silêncio como incidentes resolvidos.
- **Testar somente o detector.** Teste a correspondência da regra, as permissões do destino, a entrega aos assinantes e o encaminhamento ao responsável pela resposta.

## Foco do exame

- Diferencie a produção de eventos do roteamento do EventBridge e do processamento pelo destino.
- Selecione um padrão de evento que capture as descobertas de segurança necessárias.
- Reconheça o efeito das regras de supressão do GuardDuty na entrega.
- Escolha destinos de acordo com as necessidades de notificação, automação e retenção.
- Verifique a frequência de agregação e a visibilidade de falhas subsequentes.

## Resumo

- O GuardDuty envia descobertas ao EventBridge, onde regras encaminham eventos correspondentes para destinos.
- Um detector funcionando não garante uma notificação ou resposta bem-sucedida.
- A supressão pode impedir que descobertas entrem em fluxos de trabalho subsequentes do EventBridge.
- Use armazenamento explícito quando for necessária retenção por mais tempo.
- Teste todo o caminho, incluindo as permissões do destino e a responsabilidade humana.
