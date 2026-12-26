---
id: awsscs-l-024
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: pt-br
title: Proteja caminhos híbridos e reduza a alcançabilidade desnecessária
summary: Selecione controles de conectividade privada e segmentação para ambientes híbridos e, em seguida, identifique e remova caminhos desnecessários.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design secure connectivity between hybrid and multi-cloud networks
  - Identify unnecessary network access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC?
  checked: '2026-12-13'
  expect:
  - Use a transit gateway
  - which acts as a central hub
  - Connect your VPCs to your on-premises networks using AWS Virtual Private Network
- url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
  title: What is AWS Site-to-Site VPN?
  checked: '2026-12-13'
  expect:
  - AWS Site-to-Site VPN
- url: https://docs.aws.amazon.com/vpc/latest/network-access-analyzer/what-is-network-access-analyzer.html
  title: What is Network Access Analyzer?
  checked: '2026-12-13'
  expect:
  - identify potential network paths that do not meet your specified requirements
- url: https://docs.aws.amazon.com/verified-access/latest/ug/what-is-verified-access.html
  title: What is AWS Verified Access?
  checked: '2026-12-13'
  expect:
  - you can provide secure access to your applications without requiring the use of a virtual private network (VPN)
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
Um fabricante conecta a rede de sua fábrica à AWS para um aplicativo de telemetria de produção. Um segundo ambiente de nuvem está sendo adicionado para análise, e o projeto original de VPN permite que várias redes amplas de escritório acessem a VPC. A equipe de operações de segurança precisa de conectividade resiliente e, ao mesmo tempo, limitar quais usuários e workloads podem acessar cada aplicativo.
:::

## O que você precisa saber

### Escolha a conectividade adequada ao requisito de rede

O AWS Site-to-Site VPN fornece uma conexão IPsec entre uma VPC ou rede e uma rede externa. Ele pode ser adequado para conectividade criptografada pela internet e pode ser implantado com vários túneis para garantir disponibilidade. O AWS Direct Connect fornece uma conexão de rede dedicada de um local até a AWS. Ele costuma ser usado para conectividade privada consistente ou para necessidades de maior throughput, considerando os requisitos de criptografia separadamente. O Direct Connect não é, por si só, um firewall e não define quais aplicativos uma rede conectada pode acessar.

O Transit Gateway atua como um hub central para o roteamento entre VPCs e conexões locais. Um hub pode reduzir o número de conexões ponto a ponto, mas também concentra as decisões de roteamento. As associações e propagações de tabelas de rotas devem refletir as zonas de confiança. Evite anunciar todas as redes a todas as conexões por padrão. Faixas de endereços sobrepostas complicam o roteamento e devem ser resolvidas ou traduzidas deliberadamente antes da conexão dos ambientes.

O MAC Security (MACsec) protege links Ethernet ponto a ponto compatíveis na camada de enlace de dados. Ele é relevante para determinadas conexões do Direct Connect quando o serviço e o local físico são compatíveis. Não substitui a filtragem na camada IP, as verificações de identidade nem a autorização de aplicativos. Escolha o tipo de conexão com base nos requisitos de disponibilidade, throughput, latência, criptografia e operação; em seguida, adicione controles no limite do workload.

### Separe a alcançabilidade da rede do acesso do usuário

Uma VPN estabelece conectividade de rede. Isso não significa automaticamente que todas as pessoas na rede conectada devam acessar todos os aplicativos. O AWS Verified Access fornece acesso a aplicativos sem exigir uma conexão VPN tradicional, avaliando as políticas de acesso configuradas e o contexto de identidade e dispositivo. Ele é adequado para casos de uso de acesso a aplicativos em que o contexto do usuário e do dispositivo deve afetar a autorização. Não é uma substituição geral de rotas para todos os protocolos de workload.

Os caminhos entre workloads ainda precisam de controles de rede. Um serviço do data center pode chamar uma API na AWS, enquanto um worker da AWS pode precisar de um caminho distinto de volta para um banco de dados da fábrica. Defina claramente a direção e a iniciação das conexões. Use grupos de segurança e segmentação de rede para restringir os fluxos de serviço permitidos. Para acesso de usuários, use um padrão de acesso com reconhecimento de identidade quando for adequado e, em seguida, verifique se as rotas de rede não criam um desvio mais amplo ao redor dele.

### Localize e remova caminhos que excedem o requisito

O Network Access Analyzer ajuda a identificar caminhos de rede de e para recursos com base em escopos de acesso especificados. Use-o para testar se um recurso pode ser alcançado por um internet gateway, uma rede específica ou outro limite definido. As descobertas de alcançabilidade de rede do Amazon Inspector podem identificar caminhos de exposição associados a recursos compatíveis. Essas descobertas são dados para investigação, não uma prova automática de que um aplicativo vulnerável pode ser explorado.

Compare os caminhos observados ou modelados com o inventário de fluxos aprovado. Um caminho de acesso pode existir por meio de uma rota, conexão de emparelhamento, transit gateway, internet gateway, load balancer ou grupo de segurança. O caminho pode ser intencional, mas não estar documentado, ou pode estar obsoleto. Determine o responsável e a necessidade de negócio antes de removê-lo. Um controle que exclui um caminho válido de emergência sem uma substituição operacional pode causar uma interrupção.

### Projete a segmentação em ambientes híbridos

Crie um diagrama de zonas de confiança que mostre redes locais, VPCs de nuvem, serviços compartilhados e fornecedores externos. Atribua a cada conexão uma finalidade, faixa de origem, faixa de destino, protocolo, responsável e data de revisão. Mantenha separados o tráfego de gerenciamento, de aplicativos de produção, de desenvolvimento e de parceiros. Um hub de roteamento compartilhado não deve eliminar esses limites. Use tabelas de rotas ou conexões separadas quando necessário e evite a propagação ampla de rotas, que cria alcançabilidade transitiva acidental.

Os controles híbridos exigem testes nas duas direções de roteamento e do comportamento em caso de falha. Um túnel ou link redundante só ajuda se as rotas convergirem conforme esperado e a rede remota tiver uma rota de retorno. Teste o failover durante uma janela controlada. Verifique o comportamento do DNS separadamente, pois a resolução de nomes pode direcionar clientes para um endpoint inacessível ou não pretendido. Use monitoramento para o estado do túnel e a integridade no nível do aplicativo, lembrando que um túnel em estado normal não comprova que um serviço específico está acessível.

| Necessidade | Controle candidato | Pergunta de segurança |
|---|---|---|
| Conectividade criptografada por uma rede IP | Site-to-Site VPN | Quais CIDRs e rotas são trocados e como o failover é testado? |
| Link dedicado à AWS | Direct Connect | Quais controles de criptografia e filtragem protegem o tráfego? |
| Muitas conexões de VPCs e redes externas | Transit Gateway | Qual tabela de rotas expõe cada conexão a quais redes? |
| Acesso de usuários a aplicativos selecionados | Verified Access | Qual contexto de identidade e dispositivo concede a sessão do aplicativo? |
| Analisar caminhos de rede não pretendidos | Network Access Analyzer | Qual caminho modelado viola o inventário de fluxos aprovado? |

## Como funciona na prática

O fabricante começa com um requisito de conectividade: os controladores da fábrica enviam telemetria para um serviço de ingestão da AWS, enquanto somente um grupo de operações identificado pode acessar um portal de manutenção. A rede da fábrica não deve iniciar sessões para a VPC de análise. Antes de escolher uma conexão, os engenheiros documentam CIDRs separados, portas de aplicativos, responsáveis e direção dos dados.

Para o caminho da fábrica até a AWS, a equipe de arquitetura compara o Site-to-Site VPN com o Direct Connect. O local já tem conectividade redundante com a internet e largura de banda moderada, então a equipe seleciona a VPN para a conexão roteada privada inicial. Ela usa dois túneis e encaminha apenas a faixa de origem da telemetria da fábrica para as sub-redes de ingestão. A equipe de destino garante que as respostas retornem pela conexão esperada. Quando throughput ou transporte privado previsível se tornar um requisito, a equipe poderá avaliar o Direct Connect e documentar separadamente os controles de criptografia e filtragem.

A nova VPC de análise se conecta a um Transit Gateway. A equipe de rede a coloca em uma tabela de rotas que recebe apenas a rota do serviço de dados compartilhado de que precisa. Ela não associa a conexão da VPC de análise à tabela de rotas da fábrica. Um grupo de segurança na interface de ingestão aceita conexões na porta de escuta da telemetria somente da faixa de origem da fábrica. Um grupo de aplicativos separado controla as chamadas da camada de ingestão para a análise. Isso cria uma aplicação de controles em camadas: a visibilidade das rotas limita os caminhos e os grupos de segurança restringem os workloads que podem usá-los.

Uma revisão trimestral usa o Network Access Analyzer com escopos que representam os limites externos e internos aprovados. Um resultado mostra que uma instância de teste legada pode receber tráfego de um internet gateway porque a rota de sua sub-rede e o grupo de segurança permitem esse caminho. O responsável pela instância confirma que o teste terminou há meses. A equipe remove o caminho público e verifica que o analisador não o relata mais. Outra descoberta envolve um load balancer público aprovado, que é documentado como uma exceção com responsável e data de revisão, em vez de ser removido sem análise.

Durante um failover planejado do túnel, a equipe de operações verifica o estado do túnel, a seleção de rotas e uma solicitação sintética da fábrica ao endpoint de ingestão. O responsável pelo aplicativo confirma que os registros chegam. A equipe também verifica que a VPC de análise continua sem poder iniciar uma conexão com os controladores da fábrica. Os testes positivos e negativos são incluídos nas evidências da mudança. Isso detecta uma propagação acidental de rotas que uma simples métrica de “túnel ativo” não identificaria.



:::predict Verificação de evidências: Um serviço de parceiro está acessível por uma rota híbrida ampla, embora a carga de trabalho precise de um único endpoint de serviço gerenciado. Como a equipe deve reduzir a exposição?
Documente a origem, o destino, o protocolo e a autorização de serviço necessários. Em seguida, use um endpoint privado apropriado ou um caminho PrivateLink quando houver suporte. Inspecione as rotas e os limites de segurança para localizar acessos amplos restantes e use o Network Access Analyzer para identificar caminhos que violem a necessidade declarada.
:::

```oca-lab
{
  "id": "awsscs-024-private-path",
  "type": "branch",
  "title": "Revisar um caminho híbrido de serviço",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Uma carga de trabalho precisa de um serviço gerenciado com suporte, mas sua rota híbrida permite amplo alcance de rede. Qual é a análise de projeto preferível?",
      "choices": [
        {
          "label": "Manter a rota híbrida ampla porque a aplicação já consegue acessar o serviço.",
          "verdict": "avoid",
          "outcome": "A carga de trabalho mantém acesso a destinos sem relação com sua necessidade.",
          "explain": "Uma solicitação bem-sucedida demonstra conectividade. A revisão também precisa tratar do escopo da rota."
        },
        {
          "label": "Avaliar um caminho de endpoint privado compatível e restringir as rotas e a autorização ao serviço necessário.",
          "verdict": "best",
          "outcome": "O projeto restringe o alcance da rede e mantém as verificações de autorização do serviço.",
          "explain": "A conectividade privada pode reduzir a exposição, mas não concede acesso ao serviço por si só.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "O Network Access Analyzer identifica um caminho indesejado a partir de uma sub-rede do parceiro. O que o responsável deve fazer?",
      "choices": [
        {
          "label": "Confirmar que o caminho está fora da necessidade, ajustar a rota ou o limite responsável e executar a análise novamente.",
          "verdict": "best",
          "outcome": "A revisão vincula a correção ao caminho e confirma a necessidade depois da alteração.",
          "explain": "Uma constatação indica um caminho potencial a ser avaliado, e uma nova execução verifica o projeto revisado."
        },
        {
          "label": "Ignorar o caminho inesperado porque os registros de fluxo recentes não mostram tráfego correspondente.",
          "verdict": "avoid",
          "outcome": "A sub-rede do parceiro continua tendo uma rota possível.",
          "explain": "Uma constatação de configuração descreve alcance potencial. A ausência de tráfego observado em uma amostra não resolve o problema."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Tratar VPN ou Direct Connect como controle de autorização. Use rotas e filtros de workload para restringir os fluxos de rede.
- Presumir que um link dedicado fornece criptografia automaticamente. Verifique os requisitos do serviço e do link selecionados.
- Anunciar todas as rotas por meio de um hub de trânsito. Limite a visibilidade das rotas às necessidades de comunicação documentadas.
- Usar um alerta de túnel ativo como único teste de integridade. Verifique um fluxo real do aplicativo e o caminho de retorno esperado.
- Remover um caminho indicado por uma descoberta do analisador sem confirmar quem é o responsável. Valide primeiro o requisito de negócio e o caminho substituto.
- Confundir o acesso do usuário a aplicativos com a rede entre workloads. Use acesso com reconhecimento de identidade para sessões de usuários quando adequado e controles separados para workloads.
:::

:::exam-lens Foco no exame
- Selecione VPN, Direct Connect e Transit Gateway com base na topologia e nos requisitos de conexão.
- Reconheça o MACsec como proteção de link com escopo limitado, não como política de aplicativo.
- Diferencie conectividade de rede da autorização do usuário para acessar um aplicativo.
- Use a análise de alcançabilidade para identificar caminhos que violam um projeto de acesso aprovado.
- Segmente as rotas híbridas e verifique tanto o failover quanto os fluxos proibidos.
:::

## Resumo

- Os serviços de conectividade criam caminhos; não definem todas as ações de aplicativo permitidas.
- O roteamento de trânsito deve preservar os limites de confiança por meio de tabelas de rotas planejadas.
- O Verified Access trata das decisões de acesso de usuários a aplicativos, enquanto os fluxos entre workloads precisam de controles próprios.
- As ferramentas de alcançabilidade ajudam a revelar caminhos que devem ser revisados em relação à intenção de negócio.
- Valide o fluxo de ida, o roteamento de retorno, o failover e os casos negativos.
