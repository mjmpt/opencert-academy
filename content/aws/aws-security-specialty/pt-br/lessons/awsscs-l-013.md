---
id: awsscs-l-013
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: pt-br
title: Conter e investigar uma instância EC2 possivelmente comprometida
summary: Faça a triagem de uma descoberta do EC2, isole a carga de trabalho preservando as evidências e decida quando reconstruí-la.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/guardduty/latest/ug/compromised-ec2.html
  title: Remediating a potentially compromised Amazon EC2 instance
  checked: '2026-12-13'
  expect:
  - Isolate the potentially compromised Amazon EC2 instance
  - existing tracked connections won't be terminated
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: Operations, Security Pillar
  checked: '2026-12-13'
  expect:
  - Minimize and limit the scope of the security event
  - Restore systems to known safe state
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
Um serviço regional de pagamentos recebe uma descoberta de alta severidade do GuardDuty indicando que um host de aplicação do EC2 está se comunicando com um endereço malicioso conhecido. A instância processa solicitações de clientes, então interrompê-la pode afetar transações, mas manter o acesso de rede inalterado traz o risco de danos adicionais. O líder do incidente precisa conter o host, preservar opções de investigação e escolher um caminho de recuperação confiável.
:::

## O que você precisa saber

### Trate uma descoberta como uma pista para investigação

Uma descoberta do GuardDuty identifica comportamento suspeito e inclui detalhes sobre recursos e atividades. Por si só, ela não é uma linha do tempo completa do incidente nem prova do ponto de entrada do invasor. Comece registrando o ID, o tipo e a severidade da descoberta, os horários da primeira e da última observação, a conta e a região afetadas, o ID da instância, os detalhes de rede e quaisquer entidades principais associadas. Mantenha os detalhes originais da descoberta junto ao registro do caso para que os próximos responsáveis possam comparar o sinal inicial com o que descobrirem.

Leia a descoberta no contexto da carga de trabalho. Verifique o proprietário, a função comercial, o histórico de implantação, as janelas de manutenção e os destinos de saída esperados. Compare a atividade suspeita com os eventos do CloudTrail, os VPC Flow Logs, os logs da aplicação e a telemetria do host que sua equipe já retém. Essas fontes respondem a perguntas diferentes. O CloudTrail registra atividades de API compatíveis da AWS. Os Flow Logs descrevem metadados do tráfego IP. Os registros da aplicação e do host podem explicar o comportamento dos processos e as solicitações. A ausência de um registro não comprova que uma ação não ocorreu, especialmente se o registro não estava habilitado ou retido durante o período relevante.

A severidade do GuardDuty ajuda a priorizar a resposta, mas a equipe ainda precisa avaliar o impacto e o escopo. Uma descoberta de alta severidade exige correção urgente. Uma descoberta de severidade média pode ser suspeita e precisa de investigação. Não reduza a urgência apenas porque o proprietário da aplicação reconhece o nome da instância. Confirme se o processo, o destino e o horário observados são esperados. Se nenhum proprietário puder validar o comportamento, trate o recurso como possivelmente comprometido enquanto coleta informações.

### Isole sem destruir as evidências

A contenção limita a capacidade do invasor de afetar outros recursos. Para uma instância do EC2, um grupo de segurança dedicado ao isolamento pode restringir o tráfego de entrada e saída aos caminhos de investigação aprovados. Revise todos os grupos de segurança associados e remova os grupos comuns depois de anexar o grupo de isolamento. Uma regra ampla, como todos os protocolos para `0.0.0.0/0`, anula o isolamento. Defina os endereços dos investigadores permitidos e qualquer rota de gerenciamento necessária antes de aplicar a alteração.

A alteração dos grupos de segurança afeta o tráfego novo, mas não encerra as conexões rastreadas existentes. Esse detalhe importa quando a atividade suspeita usa uma conexão já estabelecida. A documentação da AWS descreve listas de controle de acesso à rede como um possível controle adicional para bloquear conexões suspeitas existentes, mas as alterações nas listas afetam sub-redes e podem interromper cargas de trabalho não relacionadas. Use-as somente depois de mapear o impacto na sub-rede e os indicadores relevantes. Registre os controles de rede originais para que a recuperação seja deliberada, e não baseada em suposições.

Isolamento não é o mesmo que erradicação. Evite encerrar uma instância imediatamente quando a equipe de resposta talvez precise de evidências voláteis ou quando a função do host não estiver clara. Preserve a instância e o armazenamento anexado conforme o plano de resposta a incidentes. Capture snapshots ou dados forenses relevantes usando procedimentos aprovados, registre quem realizou cada ação e proteja as cópias contra modificações. Não navegue por arquivos desconhecidos nem os execute em uma estação de trabalho comum de administrador.

### Decida se deve reparar ou substituir

Após a contenção, determine o que a descoberta representa. Identifique o processo ou a conexão suspeita, o caminho de acesso inicial, o software afetado, as credenciais disponíveis para a carga de trabalho e quaisquer recursos adicionais contatados. A verificação de malware pode acrescentar evidências, mas uma verificação limpa não comprova que o sistema é seguro. Valide a imagem, a configuração de inicialização, a função da instância, os dados do usuário e os artefatos de implantação. Procure descobertas relacionadas em outras instâncias e contas, pois uma imagem vulnerável compartilhada ou uma credencial roubada pode afetar uma frota.

Se a equipe conseguir identificar e remover a causa com confiança, poderá corrigir a carga de trabalho e validá-la antes de restaurar o serviço. Se não for possível identificar e interromper a atividade não autorizada, a AWS recomenda encerrar a instância comprometida e substituí-la conforme necessário. A substituta deve ser criada a partir de uma imagem confiável e de uma definição de infraestrutura aprovada. Altere as credenciais que a instância poderia acessar e revise as permissões da função para remover acessos desnecessários. Reanexar a instância antiga à produção porque uma verificação de integridade foi aprovada não demonstra que a persistência foi removida.

### Inclua a continuidade do serviço no plano de resposta

Quando houver tempo, o responsável pela resposta deve coordenar com o responsável pelo serviço antes da contenção. Identifique se um balanceador de carga pode retirar o host do pool, se há capacidade em outros lugares e se algum banco de dados ou fila depende dele. Se uma ameaça ativa estiver causando danos contínuos, a contenção poderá ter prioridade sobre a aprovação normal de alterações. Documente quem aceitou o impacto na disponibilidade e qual procedimento de emergência autorizou a ação.

| Ação | Efeito na segurança | Consideração operacional |
|---|---|---|
| Grupo de segurança restritivo | Bloqueia o tráfego novo fora das permissões explícitas | As conexões rastreadas existentes podem continuar |
| Regra de lista de controle de acesso à rede | Pode bloquear o tráfego da sub-rede, incluindo fluxos estabelecidos | Aplica-se no limite da sub-rede e pode afetar recursos pares |
| Parar a instância | Interrompe a execução da carga de trabalho | Perde o estado dos processos ativos e pode interromper o serviço |
| Substituir por uma imagem confiável | Restaura a partir de uma linha de base conhecida | Exige validação da imagem, da configuração e do tratamento dos dados |

## Como funciona na prática

Uma equipe de resposta recebe uma descoberta do EC2 na conta de produção. Primeiro, o analista de plantão confirma a conta e a região, registra o JSON da descoberta e identifica o proprietário da instância. A equipe verifica o sistema de implantação e confirma que a instância é um nó de aplicação, e não um host de análise de malware aprovado recentemente. Os Flow Logs mostram conexões de saída repetidas para um endereço inesperado. O CloudTrail não mostra nenhuma alteração recente na política da função da instância, mas isso não descarta um comprometimento da aplicação.

O líder do incidente verifica o pool do serviço e pede ao responsável pelo serviço que retire o nó do balanceador de carga. Um grupo de isolamento dedicado já foi preparado com um caminho restrito a partir da sub-rede forense. O operador anexa esse grupo, remove todos os outros grupos e registra a configuração antes e depois. Os responsáveis verificam se novas conexões de teste são bloqueadas. Avaliam separadamente se alguma conexão existente permanece e aplicam um bloqueio restrito por lista de controle de acesso à rede, caso o plano de resposta ao incidente exija. Evitam alterar as regras de toda a sub-rede sem revisar os outros hosts.

A equipe preserva o armazenamento e os registros de diagnóstico relevantes e, em seguida, examina a instância pelo fluxo de trabalho forense aprovado. Os investigadores encontram um componente vulnerável da aplicação e evidências de execução não autorizada. Como não conseguem confirmar que o host está livre de persistência, não o devolvem ao pool. Eles alteram o segredo acessível pela função, corrigem a aplicação, criam uma substituta a partir da imagem mantida e a implantam pelo pipeline normal. O responsável valida o comportamento da aplicação e a telemetria de segurança antes de restaurar o tráfego.

Um registro de caso útil documenta a ação, o responsável, o horário, o recurso-alvo, o motivo e o resultado. Por exemplo:

```text
14:08Z achado registrado: ID do achado GuardDuty e ID da instância
14:16Z nó drenado pelo responsável do serviço, capacidade do pool confirmada
14:21Z grupo de segurança de isolamento associado, grupos comuns removidos
14:25Z novo teste de conexão externa negado
14:31Z solicitação de snapshot forense aprovada conforme procedimento do incidente
```

Mantenha a linha do tempo baseada em fatos. Identifique hipóteses como hipóteses. Se uma alteração no grupo de segurança falhar, pare e verifique a instância-alvo e a região, em vez de repetir o comando em um conjunto mais amplo de recursos. Uma ação de contenção equivocada pode causar uma segunda interrupção e confundir as evidências.

:::predict A descoberta do GuardDuty identifica um host voltado a clientes, que pode conter evidências necessárias à investigação. A pessoa responsável pela resposta deve encerrá-lo para interromper a comunicação?
Primeiro, a pessoa responsável pela resposta deve usar o controle de contenção aprovado para limitar o acesso de rede do host, registrando sua identidade de instância, os controles atuais, a descoberta e os horários. Encerrar a instância removeria um recurso ativo antes que a equipe decida de quais evidências precisa. A liderança do incidente deve coordenar o impacto no serviço e preservar os dados conforme o procedimento aprovado. Em seguida, a equipe de investigação pode avaliar a atividade e decidir se uma substituição limpa é mais segura. Verifique a contenção na configuração do recurso e na telemetria relevante, e mantenha a implantação substituta separada do host suspeito.
:::

:::warning Erros comuns
- **Encerrar o host antes de avaliar as necessidades de evidência.** Preserve os dados pelo procedimento aprovado e, em seguida, decida se a substituição é mais segura.
- **Deixar outro grupo de segurança permissivo associado.** Verifique a lista completa de associações depois de aplicar o grupo de isolamento.
- **Supor que o grupo de segurança encerra todos os fluxos ativos.** As conexões rastreadas existentes podem permanecer; quando necessário, considere a opção documentada de lista de controle de acesso à rede.
- **Tratar uma verificação de malware bem-sucedida como prova de um estado limpo.** Correlacione as evidências do host, o histórico da imagem, as credenciais e os recursos relacionados.
- **Restaurar o host original após uma verificação básica de integridade.** Reconstrua o host quando houver incerteza sobre persistência ou causa raiz.
- **Esquecer as dependências da carga de trabalho.** Retire a capacidade do pool e coordene o impacto no serviço enquanto a contenção prossegue.
:::

:::exam-lens Foco no exame
- Use o contexto da descoberta e a telemetria relacionada para avaliar se a atividade é esperada.
- Escolha um isolamento de rede que limite o tráfego novo e leve em conta as conexões existentes.
- Preserve as evidências e registre as ações de resposta antes da correção destrutiva.
- Substitua uma instância quando não for possível identificar e interromper de forma confiável a atividade não autorizada.
- Valide a substituta e o serviço antes de declarar a recuperação concluída.
:::

## Resumo

- Uma descoberta do GuardDuty é uma pista para investigação e contenção.
- Grupos de segurança restritivos bloqueiam o tráfego novo, enquanto conexões rastreadas podem permanecer ativas.
- Isolamento, preservação de evidências, erradicação e recuperação são decisões distintas.
- Uma substituta confiável é mais segura quando não é possível confiar no host comprometido.
- Coordene a disponibilidade da carga de trabalho e mantenha um registro do incidente com horários.
