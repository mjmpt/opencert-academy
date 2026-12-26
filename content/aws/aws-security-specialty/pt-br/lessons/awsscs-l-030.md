---
id: awsscs-l-030
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.1
lang: pt-br
title: Caminhos privados e criptografia entre recursos da AWS
summary: Separe a privacidade da rede da criptografia TLS e valide a criptografia nos caminhos entre serviços.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: Data Protection'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
  - AWS PrivateLink
- url: https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html
  title: Logging IP traffic using VPC Flow Logs
  checked: '2026-12-13'
  expect:
  - capture information about the IP traffic
  - does not affect network throughput or latency
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: '2026-12-13'
  expect:
  - TLS protects against eavesdropping, data tampering, and man-in-the-middle attacks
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
Uma empresa de serviços financeiros move arquivos de transações de uma VPC de aplicação para um serviço gerenciado e executa análises em uma VPC de dados separada. A revisão da rede mostra que o endpoint do serviço é acessado de forma privada, mas a equipe de aplicação presume que o roteamento privado, por si só, criptografa a carga útil. O arquiteto de segurança deve definir o que a conectividade privada oferece, onde o TLS continua sendo necessário e como verificar o tráfego sem interrompê-lo.
:::

## O que você precisa saber

### A privacidade do caminho de rede e a proteção criptográfica resolvem problemas diferentes

Um caminho privado limita como o tráfego chega a um serviço. O AWS PrivateLink e os endpoints da VPC são exemplos das habilidades da tarefa SCS-C03 para acesso seguro e privado. Essas opções podem manter o acesso ao serviço nos caminhos de rede da AWS, sem exigir roteamento pela internet pública. Elas oferecem controles de conectividade de rede e exposição, mas uma rota privada, por si só, não comprova que os dados da aplicação estejam criptografados. Avalie separadamente o protocolo do serviço e sua configuração de criptografia.

O TLS protege os dados em uma conexão por meio de criptografia e autenticação da outra parte, de acordo com a configuração de confiança do cliente. Ele é relevante mesmo quando os pacotes permanecem em uma rede privada. A decisão de arquitetura deve identificar cada salto: da carga de trabalho ao endpoint, do balanceador de carga ao destino e de um nó de serviço a outro. Para cada salto, identifique o protocolo, a identidade do endpoint, as versões de TLS compatíveis e a fonte de evidências. Um diagrama que identifica uma sub-rede como privada não responde a essas perguntas.

### Padrões de conectividade privada

Um endpoint da VPC oferece um caminho de acesso privado a serviços da AWS compatíveis ou a serviços de endpoint. Endpoints de gateway e endpoints de interface diferem na forma como são representados e roteados. Portanto, escolha o tipo compatível com o serviço de destino e com o projeto de roteamento da organização. O AWS PrivateLink expõe um serviço por meio de interfaces de rede de endpoint na VPC do consumidor. Isso pode reduzir a necessidade de conectividade de entrada ampla entre as redes do fabricante e do consumidor. Ainda assim, o proprietário do serviço e o consumidor precisam coordenar o DNS, os grupos de segurança, as políticas de endpoint quando aplicáveis e a autorização.

O acesso privado não equivale à autorização de acesso. Um endpoint acessível ainda pode rejeitar uma solicitação devido ao IAM, à política de recurso, à política de endpoint ou a controles do próprio serviço. Por outro lado, uma política excessivamente ampla pode conceder acesso por um caminho privado a mais entidades principais do que o pretendido. Revise juntos o escopo da rota e a política de identidade. Se um serviço oferecer endpoints públicos e privados, confirme que os clientes resolvem e usam o endpoint esperado e considere controles que impeçam o acesso público não intencional.

### Criptografia entre recursos

O objetivo do exame inclui criptografia em trânsito entre recursos, com exemplos como configurações de criptografia entre nós para Amazon EMR, Amazon EKS, SageMaker AI e criptografia Nitro. O controle específico depende do serviço e do tipo de tráfego. Um listener HTTPS voltado ao cliente não protege automaticamente o tráfego do balanceador de carga até os destinos nem o tráfego entre nós da aplicação. Da mesma forma, um endpoint privado para um serviço gerenciado não informa, por si só, quais são as garantias de criptografia do protocolo do cliente ou dos processos internos do serviço.

Mapeie o fluxo de dados antes de selecionar os controles. Determine se o tráfego atravessa uma conta, VPC, endpoint de serviço, nó de cluster ou limite de parceiro externo. Identifique os recursos de criptografia documentados do serviço e os requisitos de configuração. Quando um serviço oferecer uma opção explícita de criptografia, verifique a configuração e avalie se a alteração exige uma reinicialização ou migração da carga de trabalho. Quando o protocolo fornecer criptografia de transporte, garanta que os clientes validem os certificados e não recorram silenciosamente a texto sem criptografia.

### Observe sem confundir logs com criptografia

Os logs de fluxo da VPC capturam informações sobre o tráfego IP que entra e sai das interfaces de rede e podem ajudar a diagnosticar a conectividade de rede. Eles são coletados fora do caminho do tráfego de rede. Por isso, a AWS informa que não afetam a taxa de transferência nem a latência. Os logs de fluxo são úteis para identificar a origem, o destino, o protocolo e o tráfego permitido ou rejeitado, conforme o formato de registro configurado. Eles não revelam o conteúdo da carga útil da aplicação, e sua presença não comprova que o TLS foi negociado.

Use a evidência adequada para cada pergunta. Os logs de fluxo podem confirmar que uma conexão atravessou as interfaces esperadas. Os logs do serviço ou os metadados de conexão TLS podem comprovar a negociação do protocolo, quando disponíveis. A revisão da configuração mostra as definições pretendidas, enquanto as evidências de execução mostram o comportamento observado. Mantenha juntos o intervalo de tempo, os identificadores dos recursos e os campos de log relevantes para que um responsável pela resposta a incidentes possa correlacionar o caminho sem coletar cargas úteis confidenciais.

| Pergunta de projeto | Controle ou evidência relevante | O que isso não comprova |
|---|---|---|
| O serviço deve ser acessível sem uma rota pública? | PrivateLink ou um endpoint da VPC adequado | Criptografia da carga útil na camada da aplicação |
| O tráfego atravessou as interfaces de rede esperadas? | Logs de fluxo da VPC | Versão do TLS ou confidencialidade da carga útil |
| Um cliente negociou TLS? | Logs de serviço compatíveis com TLS ou metadados de conexão | Que todos os outros saltos usam TLS |
| O tráfego entre nós está protegido? | Configuração de criptografia entre nós específica do serviço | Autorização para a operação do serviço |

## Como funciona na prática

No fluxo de trabalho de análise, primeiro liste os componentes e a direção dos dados. A aplicação grava em um endpoint gerenciado; o cluster de análise lê os dados; os administradores acessam o plano de controle separadamente. Para cada seta, registre o nome do endpoint, a resolução DNS, a rota, o limite do grupo de segurança, a autorização do serviço e o mecanismo de criptografia. Essa tabela revela lacunas como um endpoint privado com um cliente configurado para usar um protocolo sem criptografia.

Em seguida, valide o roteamento privado em uma conta que não seja de produção. Confirme se a carga de trabalho resolve o nome do serviço para os endereços de endpoint esperados e se somente os grupos de segurança de origem necessários podem se conectar. Verifique se a política de endpoint e a política de recurso do serviço incluem as entidades principais e ações corretas. Teste uma solicitação autorizada e outra intencionalmente não autorizada. A segunda deve falhar por um motivo de autorização, demonstrando que a conectividade de rede não é o único controle.

Depois, verifique a criptografia em cada salto compatível. Para uma API HTTPS, exija TLS no cliente e valide a identidade do serviço. Para um serviço com uma configuração explícita de criptografia entre nós, inspecione a configuração do serviço e compare-a com a documentação do fabricante para esse serviço. Não deduza essa configuração pela existência de uma sub-rede privada. Se habilitar a criptografia alterar o ciclo de vida de um cluster ou de uma carga de trabalho, programe uma janela de manutenção controlada e teste antes o desempenho e a compatibilidade dos clientes.

Habilite os logs de fluxo da VPC no escopo de recurso relevante e envie-os a um destino de registro aprovado. Durante uma solicitação controlada, revise os registros para observar o caminho esperado entre origem e destino e verificar se o tráfego foi aceito. Correlacione-os com evidências de TLS no lado do serviço para responder à questão criptográfica. Evite capturar pacotes com cargas úteis confidenciais de produção quando metadados e logs do serviço forem suficientes. Registre explicitamente as lacunas: um registro de fluxo pode comprovar que houve uma conexão, mas não certifica a cifra negociada nem a confidencialidade do protocolo da aplicação.

Para transferir informações à equipe de resposta a incidentes, preserve o ID do endpoint, os IDs das interfaces de rede, o intervalo de tempo, a identidade de origem, os IDs de solicitação do serviço e a revisão de configuração relevante. Isso permite que outro engenheiro diferencie um problema de roteamento de uma negação de autorização ou de uma falha de handshake TLS. Se as evidências mostrarem uma rota pública inesperada, corrija o caminho e valide a partir do cliente. Se a rota for esperada, mas a conexão estiver sem criptografia, altere o protocolo ou imponha criptografia no limite do serviço. Aplique o menor controle que corrija a lacuna demonstrada e repita os testes positivos e negativos.

:::predict Verificação de evidências: O Flow Logs mostra que uma aplicação alcançou um serviço gerenciado pelo endpoint privado esperado, mas a equipe não tem evidências sobre a criptografia dessa conexão. O que deve verificar em seguida?
Trate o registro de fluxo somente como evidência do caminho de rede. Verifique o protocolo do cliente e a documentação do serviço ou os metadados de conexão com suporte a TLS para determinar se a conexão da aplicação usa TLS. Registre cada trecho separadamente, pois um endpoint privado não comprova a criptografia dos dados transmitidos nem protege outras conexões.
:::

:::warning Erros comuns
- **Chamar um endpoint privado de criptografia.** Trate-o como um controle de caminho e verifique separadamente a criptografia do protocolo.
- **Presumir que um listener TLS na interface proteja todos os saltos internos.** Analise cada conexão separadamente.
- **Usar logs de fluxo como prova de TLS.** Eles descrevem o tráfego IP, não os detalhes da criptografia negociada.
- **Ignorar a autorização do endpoint.** Combine a revisão da conectividade de rede com a revisão das políticas de identidade e de recurso.
- **Ativar a criptografia do serviço sem planejar o ciclo de vida.** Verifique os requisitos específicos do serviço e teste uma alteração gradual.
:::

:::exam-lens Foco no exame
- Diferencie a conectividade privada da proteção criptográfica em trânsito.
- Selecione um padrão de endpoint com base no suporte do serviço e nas necessidades de exposição da rede.
- Identifique configurações de criptografia entre recursos específicas do serviço.
- Associe os logs de fluxo e os logs compatíveis com TLS às perguntas que cada um pode responder.
:::

## Resumo

- O PrivateLink e os endpoints da VPC podem oferecer acesso privado controlado a serviços.
- O roteamento privado, por si só, não comprova a criptografia dos dados da aplicação.
- Revise cada salto, incluindo conexões do balanceador de carga, dos destinos e entre nós.
- Os logs de fluxo ajudam a validar caminhos de rede sem transportar o tráfego no próprio caminho.
- Use a configuração do serviço e os metadados TLS para verificar o comportamento da criptografia.
