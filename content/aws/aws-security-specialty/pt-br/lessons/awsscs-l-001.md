---
exam: aws-security-specialty
lang: pt-br
id: awsscs-l-001
title: Criar cobertura de monitoramento em uma organização da AWS
summary: Converta os riscos das workloads em cobertura de contas e regiões e, em seguida, use descobertas centralizadas e
  sinais de integridade para detectar lacunas.
---

## Cenário

Uma empresa regional de software para a área de saúde tem uma conta de gerenciamento, uma conta de ferramentas de segurança e contas de produção separadas para duas equipes de produto. Uma auditoria constata que uma equipe habilitou uma nova região sem avisar a segurança, enquanto outra recebe alertas do GuardDuty apenas em sua própria conta. O responsável pela segurança precisa de um projeto de cobertura que acompanhe o crescimento das contas e torne as lacunas visíveis antes de um incidente.

## O que você precisa saber

### Comece pelas perguntas sobre a workload e as ameaças

O projeto de monitoramento começa perguntando qual mudança ou comportamento seria relevante para o responsável pela workload. Para um serviço voltado à internet, sinais úteis podem incluir atividade suspeita de API, comportamento de rede inesperado, alterações na exposição pública e integridade do serviço. Para uma conta de processamento de dados, o acesso a buckets confidenciais e o uso incomum de credenciais podem ter prioridade maior. As habilidades da tarefa 1.1 do SCS-C03 incluem analisar requisitos de monitoramento de workloads, projetar o monitoramento de workloads, agregar eventos e criar métricas, alertas e painéis.

Transforme cada preocupação em um sinal e atribua um responsável. Um sinal sem responsável vira uma fila de notificações não lida. Um responsável sem uma resposta definida não consegue decidir se deve conter, investigar ou encerrar um evento. Documente a fonte, o atraso esperado na entrega, os critérios de gravidade, o destino, o horário de atendimento e a retenção de evidências para cada alerta. Diferencie um alerta de integridade operacional de uma descoberta de segurança. Ambos podem ser relevantes, mas as equipes e ações podem ser diferentes.

### Cobertura de contas e regiões

O AWS Organizations oferece uma forma de aplicar determinados controles de monitoramento além de uma única conta. Uma trilha da organização pode registrar atividades da conta de gerenciamento e das contas-membro. A AWS documenta que as trilhas da organização criadas no console são trilhas multirregionais para as regiões habilitadas. Uma trilha de região única observa atividades apenas em sua região de origem. As regiões opcionais precisam de atenção, pois as cópias da trilha e a coleta de dados dependem das regiões habilitadas nas contas-membro.

A centralização não comprova automaticamente a cobertura completa. A AWS observa que trilhas da organização podem ser criadas em contas-membro mesmo quando a validação de recursos falha, por exemplo, devido a uma política incorreta de bucket do S3, a um problema de entrega do CloudWatch Logs ou a um problema de permissões do KMS. Portanto, faça o inventário do status das trilhas e dos destinos e monitore a integridade da entrega. Um nome de trilha visível é uma evidência mais fraca do que a entrega bem-sucedida de eventos ao destino central pretendido.

O Security Hub CSPM pode normalizar descobertas de serviços da AWS, produtos de terceiros e integrações personalizadas no AWS Security Finding Format. Com a agregação entre regiões habilitada, descobertas novas e atualizadas das regiões vinculadas são agregadas em uma região de agregação especificada. Isso ajuda os analistas a consultar campos comuns de forma consistente. Não substitui a verificação de que o detector subjacente está habilitado nas contas e regiões corretas.

### Combine sinais em camadas, em vez de esperar que um único serviço faça tudo

O GuardDuty detecta possíveis problemas de segurança e emite descobertas. O Security Hub CSPM pode combinar descobertas de controles e detecções integradas em um modelo consistente de descobertas. Os alarmes do CloudWatch avaliam métricas ou resultados de consultas e podem notificar pessoas ou acionar ações compatíveis. Esses serviços atendem a partes diferentes de um fluxo de trabalho de detecção. Uma descoberta descreve uma condição detectada; um alarme de métrica avalia um valor medido ao longo do tempo; um serviço de agregação ajuda os analistas a visualizar várias fontes em conjunto.

Projete o monitoramento para reunir evidências complementares. Por exemplo, uma descoberta do GuardDuty sobre atividade incomum de API pode ser analisada junto com eventos do CloudTrail e métricas de integridade da workload. Uma descoberta de controle do Security Hub pode revelar um problema de configuração de recurso mesmo sem evidências de uso indevido ativo. Um alarme do CloudWatch pode detectar um problema de disponibilidade do serviço que exige uma análise de segurança caso coincida com uma alteração suspeita.

| Necessidade | Sinal ou serviço útil | Pergunta sobre cobertura |
|---|---|---|
| Registrar atividades de API entre contas | Trilha do CloudTrail da organização | As regiões habilitadas e opcionais estão incluídas, e a entrega está funcionando corretamente? |
| Detectar comportamento suspeito | Descobertas do GuardDuty | A proteção está habilitada nas contas e regiões pretendidas? |
| Normalizar a postura de segurança e as detecções | Security Hub CSPM | As regiões vinculadas e as integrações de produtos estão configuradas? |
| Monitorar medições da workload ou do serviço | Métricas e alarmes do CloudWatch | Cada alarme tem dimensões válidas, comportamento definido para dados ausentes e um responsável? |

## Como funciona na prática

Suponha que a empresa adicione uma conta de produção e habilite uma região para uma nova implantação de cliente. Primeiro, o engenheiro de segurança atualiza o inventário de cobertura. O inventário registra o responsável pela conta, a classificação dos dados, as regiões habilitadas, os detectores necessários, os destinos dos eventos e o responsável pela resposta. Em seguida, o engenheiro valida a trilha da organização e a agregação de descobertas a partir da conta central de segurança.

Use uma lista de verificação vinculada a evidências observáveis, em vez de depender de uma configuração do console lembrada de cabeça:

```text
Account: 444455556666
Region: eu-central-1
Trail expected: OrgSecurityTrail
Trail status: logging enabled, latest delivery checked
Detectors expected: GuardDuty, Security Hub CSPM
Aggregation destination: security account, approved home Region
Alert owner: cloud-security on-call
```

Para uma trilha da organização, um administrador ou administrador delegado precisa das permissões necessárias. Revise os detalhes da trilha ou `get-trail-status` nas contas-membro ao validar erros de entrega. Confirme se a política do bucket central do S3 permite a entrega e se a chave KMS selecionada concede o uso necessário. Se a trilha enviar dados ao CloudWatch Logs, verifique também a função e a configuração do destino. O objetivo é testar o caminho completo, não apenas a página de configuração da trilha.

Para descobertas de segurança, gere um sinal de teste seguro em uma conta de teste dedicada quando o serviço oferecer uma amostra ou um mecanismo de teste apropriado. Confirme se o evento aparece na origem, chega à camada de agregação ou roteamento e gera a notificação pretendida. Registre os horários e os identificadores das descobertas para que os responsáveis pela resposta possam correlacionar os registros. Não gere atividade que cause interrupções em produção para comprovar um caminho de monitoramento.

Ao cadastrar uma conta nova, compare o inventário de contas e regiões com os serviços realmente habilitados. Uma avaliação automatizada breve pode informar detectores ausentes, falta de administração delegada ou configuração desatualizada de destino. Encaminhe o resultado da avaliação ao responsável pela plataforma. Isso está alinhado à ênfase do objetivo do exame em avaliações e investigações regulares, inclusive de controles gerenciados por serviços como AWS Config e Systems Manager.

## Armadilhas comuns

- **Tratar uma trilha multirregional como prova de cobertura em todas as regiões.** Verifique as regiões habilitadas e opcionais de cada conta-membro.
- **Presumir que a criação da trilha significa entrega bem-sucedida.** Inspecione o status de validação e entrega, as políticas dos destinos e as permissões de criptografia.
- **Centralizar descobertas, mas deixar detectores desabilitados.** Valide o cadastro dos detectores por conta e região.
- **Usar um painel como único caminho de alerta.** Defina notificação, responsabilidade e procedimentos de resposta para condições importantes.
- **Confundir descobertas com métricas.** Uma descoberta de segurança e um limite de métrica têm fontes e comportamentos de avaliação diferentes.

## Foco no exame

- Converta riscos das workloads em requisitos específicos de monitoramento e fontes de sinais.
- Escolha a coleta no nível da organização quando for necessária cobertura de todas as contas.
- Identifique verificações de região e destino que podem criar pontos cegos no monitoramento.
- Use descobertas normalizadas para agregar a análise, mantendo o contexto da origem.
- Inclua responsabilidade e validação no projeto dos alertas.

## Resumo

- O monitoramento começa pelos riscos das workloads, pelos responsáveis e pelas expectativas de resposta.
- As trilhas da organização podem cobrir contas-membro, mas a habilitação das regiões e a integridade da entrega continuam sendo importantes.
- O Security Hub CSPM normaliza descobertas integradas e pode agregar regiões vinculadas.
- A cobertura dos detectores e a entrega de eventos precisam ser validadas de forma independente.
- Eventos de teste seguros e inventários de cobertura revelam lacunas antes dos incidentes.
