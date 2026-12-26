---
id: awsscs-l-023
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: pt-br
title: Solucionar problemas de filtragem de rede e evidências de tráfego
summary: Diagnostique fluxos bloqueados e inesperados separando rotas, grupos de segurança, avaliação de ACLs de rede e evidências de logs de
  fluxo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design and troubleshoot network security controls
  - Design and troubleshoot appropriate network controls
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
  title: Control traffic using security groups
  checked: '2026-12-13'
  expect:
  - Security groups are stateful
  - A security group controls the traffic
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
  title: Control subnet traffic with network ACLs
  checked: '2026-12-13'
  expect:
  - We evaluate the rules in order
  - starting with the lowest numbered rule
  - NACLs are stateless
- url: https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html
  title: Logging IP traffic using VPC Flow Logs
  checked: '2026-12-13'
  expect:
  - capture information about the IP traffic going to and from network interfaces
  - Diagnosing overly restrictive security group rules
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
Uma empresa de logística implanta um novo serviço de pagamento atrás de um balanceador de carga interno. As verificações de integridade são aprovadas, mas as solicitações da aplicação provenientes de uma sub-rede de trabalhadores expiram após uma alteração de segurança. O engenheiro de plantão precisa identificar qual camada de rede bloqueia o fluxo sem ampliar o acesso para todas as cargas de trabalho.
:::

## O que você precisa saber

### Uma conexão depende de várias decisões independentes

Um pacote é entregue somente quando a rede tem um caminho e os controles aplicáveis permitem sua passagem. O roteamento determina o próximo salto. Os grupos de segurança filtram o tráfego em um recurso ou interface associada. As ACLs de rede filtram o tráfego nos limites das sub-redes. Um firewall de rede ou dispositivo de rede pode adicionar outro ponto de política quando o roteamento envia o tráfego por ele. A resolução de DNS, a configuração do listener, os firewalls do host e a integridade da aplicação também podem falhar de forma independente. A solução de problemas é mais rápida quando cada camada é testada como uma hipótese separada.

Anote a tupla da conexão com falha: IP e porta de origem, IP e porta de destino, protocolo e intervalo de tempo. Registre o chamador e o destino esperados. Confirme se a origem é resolvida para o endereço que você espera. Verifique se o listener de destino está íntegro e escutando na porta pretendida. Não comece adicionando uma regra para todo o tráfego. Isso pode ocultar a causa e criar uma exposição duradoura.

### Grupos de segurança são listas de permissão com estado

Um grupo de segurança controla o tráfego permitido para alcançar e sair dos recursos associados. Suas regras especificam protocolo, intervalo de portas e origem para o tráfego de entrada, e destino para o tráfego de saída. Os grupos de segurança mantêm o estado: o tráfego de resposta de uma conexão permitida é automaticamente autorizado. Uma conexão de saída bem-sucedida não exige uma regra de entrada separada para a resposta. Uma nova conexão iniciada pelo outro lado é diferente e deve corresponder à própria regra de entrada.

Verifique o grupo de segurança realmente associado à interface de rede de destino, e não apenas um grupo com um nome familiar. Um recurso pode ter vários grupos de segurança, e as regras de permissão deles são combinadas. Um grupo restritivo não remove a permissão concedida por outro grupo associado. Para uma relação entre camadas, referências a grupos podem expressar melhor a intenção do que um intervalo CIDR que talvez inclua sistemas sem relação.

### ACLs de rede são ordenadas e não têm estado

Cada sub-rede é associada a uma ACL de rede por vez. As regras de entrada e saída das ACLs são numeradas e avaliadas da menor para a maior. A primeira regra correspondente decide se permite ou nega, portanto uma negação específica posterior não pode substituir uma permissão ampla anterior. Se nenhuma regra numerada corresponder, aplica-se o comportamento final padrão. Revise a associação real e a ordem das regras para as sub-redes de origem e destino.

Como as ACLs não têm estado, os pacotes de solicitação e resposta são avaliados separadamente. Uma permissão de entrada para uma porta de serviço não permite automaticamente o pacote de retorno. O projeto deve levar em conta as portas de origem e destino nas duas direções. Essa é uma causa frequente de expiração: a solicitação chega ao destino, mas a resposta é rejeitada no limite de uma sub-rede. O controle de estado dos grupos de segurança não altera o comportamento das ACLs.

### Os logs de fluxo fornecem evidências com limitações

Os VPC Flow Logs capturam informações sobre o tráfego IP de e para interfaces de rede, sub-redes ou uma VPC, dependendo de onde são configurados. Os dados podem ser entregues ao CloudWatch Logs, Amazon S3 ou Amazon Data Firehose. Os registros podem ajudar a diagnosticar regras de grupo restritivas demais, monitorar o tráfego que chega a uma instância e determinar a direção. A coleta de logs ocorre fora do caminho do tráfego e não adiciona latência à rede.

Um registro não é uma captura de pacotes e não explica a intenção da aplicação. A configuração de entrega e as permissões precisam funcionar antes que os registros apareçam. A ausência de um registro pode significar que o escopo observado ou o intervalo de tempo está incorreto, ou que a entrega ainda não foi concluída. Use os campos e o status dos logs de fluxo para restringir uma hipótese de rede e, em seguida, confirme as regras e rotas relacionadas. O log não prova que a aplicação processou a solicitação corretamente.

| Evidência ou controle | O que pode informar | O que não pode estabelecer por si só |
|---|---|---|
| Tabela de rotas | Qual destino é selecionado para um endereço de destino | Que o destino aceita o tráfego |
| Regras de grupo de segurança | Se uma regra de permissão no nível do recurso corresponde | Se uma rota ou ACL permite o pacote |
| Regras de ACL de rede | Se as regras ordenadas da sub-rede permitem cada direção | Se o controle de estado da resposta se aplica |
| VPC Flow Logs | Metadados do tráfego observado e evidências de aceitação ou rejeição | Sucesso no nível da aplicação ou conteúdo completo dos pacotes |
| Verificação de integridade da aplicação | Se o serviço informa estar íntegro ao verificador | Que o caminho de cada cliente está autorizado |

## Como funciona na prática

Primeiro, o engenheiro registra um fluxo com falha do endereço de trabalhador 10.20.4.17 para o endereço do balanceador de carga interno 10.20.12.40 pela porta TCP 9443. Os endereços e a porta exatos pertencem à rede fictícia da empresa. Um teste de conexão pela linha de comando confirma a expiração, e os responsáveis pelo serviço confirmam que o listener de destino está íntegro. Isso separa a disponibilidade do serviço de um problema geral no caminho de rede, mas não identifica um filtro.

O engenheiro verifica na tabela de rotas da sub-rede de trabalhadores se há uma rota para a sub-rede do balanceador de carga e confirma que a rota local esperada da VPC se aplica. A sub-rede de destino tem a associação esperada. Nenhuma rota por dispositivo de inspeção está envolvida. Se houvesse uma rota personalizada, o engenheiro também verificaria o caminho de retorno do dispositivo. O roteamento assimétrico pode causar falhas mesmo quando uma direção parece estar sendo encaminhada corretamente.

Em seguida, o engenheiro inspeciona os grupos associados à interface de rede de destino. O grupo do balanceador de carga permite TCP 9443 a partir do grupo de trabalhadores da aplicação. Essa regra corresponde à relação pretendida. O engenheiro então verifica as ACLs associadas às duas sub-redes. A ACL de destino permite a solicitação, mas a lista de saída da ACL de origem tem uma negação anterior que corresponde ao intervalo de portas de destino da resposta. Como as ACLs não têm estado e são ordenadas, essa é uma causa plausível. A análise também verifica se a ACL de saída da sub-rede de destino permite o pacote inicial e se a ACL de entrada da sub-rede de trabalhadores permite a resposta.

A equipe evita substituir a negação por uma permissão ampla. Ela restringe a regra aos intervalos de origem e destino documentados e ao comportamento exigido de protocolo e porta, após validar como a aplicação e o controle de conexões usam as portas. A alteração é revisada pelo responsável pela rede. Um teste feito a partir do trabalhador aprovado é bem-sucedido, enquanto um teste feito a partir de uma sub-rede de uso geral separada continua bloqueado. Esse teste negativo é importante porque uma correção que restaura o serviço abrindo toda a VPC não preservou a segmentação.

Os registros de fluxo podem ser consultados por interface, endereço, protocolo, porta e horário. Mantenha os relógios e fusos horários alinhados entre o log da aplicação, o log do balanceador de carga e o registro de rede. Um registro de tráfego rejeitado pode indicar uma decisão de filtragem, mas não identifica necessariamente a linha exata da política responsável. Use a interface e a direção para localizar o grupo ou a ACL de sub-rede relevante e, em seguida, inspecione a configuração ativa. Tráfego aceito significa que a camada de rede observada o permitiu. Isso não confirma que a negociação TLS, a autenticação ou a solicitação da aplicação foram bem-sucedidas.

:::predict Verificação de evidências: Uma tentativa de conexão não aparece no registro da aplicação, e o endereço de origem informado é conhecido. Quais evidências o responsável pela resposta deve comparar antes de alterar uma regra?
Verifique a rota e a ACL de rede da sub-rede nas duas direções. Depois, inspecione as regras com estado do grupo de segurança e os Flow Logs pertinentes ao período. A ausência de um evento na aplicação não identifica qual camada de rede bloqueou a conexão. Altere somente a camada cujas evidências mostrem a divergência.
:::

:::warning Armadilhas comuns
- Abrir todos os protocolos de toda uma VPC para diagnosticar uma única expiração. Identifique a tupla de cinco elementos exata e adicione somente o fluxo justificado.
- Examinar um grupo de segurança não associado. Verifique os grupos na interface de rede real ou no balanceador de carga.
- Supor que uma regra de ACL de entrada permite a resposta. As ACLs avaliam cada direção de forma independente.
- Colocar uma negação específica de ACL depois de uma permissão ampla. A primeira regra correspondente prevalece.
- Tratar a ausência de dados de logs de fluxo como prova de que nenhum pacote foi enviado. Verifique o escopo, o horário, a entrega e os campos da consulta.
- Parar na aceitação da rede. Confirme que o listener e a aplicação processam a solicitação.
:::

:::exam-lens Foco no exame
- Diferencie o comportamento com estado dos grupos de segurança da avaliação sem estado das ACLs.
- Aplique a ordem das regras de ACL ao decidir qual entrada corresponde.
- Solucione problemas usando evidências de rota, interface, associação de sub-rede e fluxo.
- Reconheça por que o tráfego de retorno pode falhar mesmo quando a solicitação inicial é permitida.
- Use logs para restringir uma falha sem confundi-los com captura de pacotes ou validação da aplicação.
:::

## Resumo

- Rastreie um fluxo usando origem, destino, protocolo, portas e horário.
- As rotas selecionam um caminho; os controles de segurança permitem ou rejeitam o tráfego de forma independente.
- Os grupos de segurança mantêm o estado, enquanto as ACLs de rede não têm estado.
- As regras de ACL são avaliadas a partir do menor número, e a primeira correspondência controla a decisão.
- Os Flow Logs ajudam no diagnóstico, mas não descrevem o processamento da aplicação.
