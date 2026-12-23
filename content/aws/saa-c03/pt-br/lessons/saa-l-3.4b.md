---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: pt-br
title: "Rede de borda e híbrida: CloudFront, Global Accelerator, load balancers, VPN e Direct Connect"
summary: "Escolha caminhos de rede de borda e híbridos separados e verifique tráfego, prontidão e failover em cada um."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três caminhos de tráfego têm três prazos diferentes
Um fornecedor de peças publica seu catálogo na web para clientes do mundo todo, oferece uma integração TCP usada por distribuidores e envia cinco terabytes decimais de registros de estoque para a AWS todos os dias. Os clientes precisam baixar imagens com rapidez. Os distribuidores mantêm endereços de entrada fixos em allowlists e querem reconectar se uma Região falhar. A equipe do armazém precisa que os dados cheguem antes da janela de processamento da manhã, mesmo durante um incidente de conectividade.
:::

## Escolha o serviço de borda pelo protocolo e pelo ponto de entrada

| Requisito | Opção | Verificação |
|---|---|---|
| Entregar objetos HTTP reutilizáveis perto dos visualizadores | Amazon CloudFront | Comportamento de cache, solicitações à origem e tempo de resposta do cliente |
| Apresentar endereços IP globais fixos para aplicativos compatíveis | AWS Global Accelerator | Endereços de entrada, prontidão do endpoint e nova conexão bem-sucedida após failover |
| Rotejar solicitações HTTP por hostname ou caminho dentro de uma Região | Application Load Balancer | Regra do listener e estado dos targets para cada caminho |
| Levar um fluxo TCP a um target regional com requisito de endereço fixo | Network Load Balancer | Protocolo do listener, endereços e conexão real do cliente |
| Expor um serviço privado a outra VPC | Um endpoint AWS PrivateLink adequado | Resolução DNS, endpoint policy quando compatível e solicitações de serviço permitidas |

O CloudFront armazena em cache respostas HTTP elegíveis perto dos visualizadores. Uma imagem de produto cuja URL inclui uma versão pode usar um tempo de cache maior. Uma resposta de status de pedido com sessão iniciada precisa de comportamento e autorização apropriados. Meça os cache hits e a carga na origem separadamente. A baixa latência de um objeto em cache não indica o desempenho de uma solicitação sem cache. Use um ALB atrás da borda quando o aplicativo precisar de roteamento HTTP para vários target groups.

Um accelerator padrão do Global Accelerator oferece endereços de entrada anycast estáticos. A rede da AWS encaminha o tráfego relevante para um endpoint regional conforme a integridade, a localização do cliente e a configuração do accelerator. Isso pode atender ao requisito dos distribuidores de usar endereços globais fixos com TCP. O serviço não fornece um cache de respostas HTTP. Teste os dois endereços estáticos e uma nova conexão do cliente em uma rede representativa de distribuidores. Um cliente com uma conexão TCP longa ainda pode precisar se reconectar depois que um endpoint fica indisponível. Inclua esse comportamento na medição do tempo.

Um traffic dial controla a porcentagem do tráfego que já seria encaminhado para um endpoint group regional. Não é uma porcentagem de todas as solicitações recebidas pelo accelerator. Quando a equipe altera o controle, a configuração vale para novas conexões; as existentes não são encerradas para migrar o tráfego. Em um sandbox, compare o destino de uma nova conexão com o de uma conexão já estabelecida que continua ativa. Confirme se a integridade do endpoint e o caminho do aplicativo são compatíveis. Alterar o traffic dial não corrige um endpoint que não implementa o protocolo de aplicativo necessário.

## Dimensione o link híbrido pela vazão utilizável

Com cinco terabytes decimais por dia, o tráfego médio de rede apenas para o payload é de cerca de 463 megabits por segundo quando distribuído por 24 horas. Se as transferências só puderem ocorrer em uma janela de seis horas, a média será de cerca de 1,85 gigabits por segundo antes do overhead. Esse segundo valor é o mínimo relevante para o prazo do armazém. Observe o disco de origem, o overhead do protocolo e as tentativas repetidas. O link também atende a outros aplicativos que podem consumir parte da largura de banda durante a mesma janela. Reserve capacidade para recuperar transferências após interrupções e teste a capacidade de backup com o conjunto de dados real.

A AWS Site-to-Site VPN pode ser um caminho primário ou de backup, conforme os requisitos de latência e capacidade. Cada conexão inclui dois túneis. Teste cada túnel individualmente e verifique se há equipamentos e conectividade independentes quando for necessário sobreviver à falha de um dispositivo local. O [guia de túneis da AWS VPN](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html) documenta até 1,25 Gbps para um túnel padrão e até 5 Gbps para um Large Bandwidth Tunnel elegível conectado ao Transit Gateway ou Cloud WAN. Os máximos publicados podem diferir da taxa de transferência utilizável. A topologia do anexo, a largura de banda disponível e a política de roteamento determinam qual desenho de backup atende à janela de seis horas.

O AWS Direct Connect oferece conectividade dedicada cuja capacidade pode ser escolhida para a carga de trabalho. Use o [Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html) para comparar modelos de redundância e ensaiar o failover. Dois circuitos com local, dispositivo ou provedor compartilhado ainda podem falhar juntos. Inspecione o caminho físico, a virtual interface e o estado de roteamento; depois teste a rota redundante a partir de um cliente do armazém. Ao substituir uma VPN pela internet por Direct Connect como caminho normal de dados, verifique separadamente os requisitos de proteção do tráfego da organização.

## Inspecione os metadados da conexão durante a janela de mudança

A referência da [AWS CLI describe-connections](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html) documenta o estado da conexão, a largura de banda da porta e o local retornados para cada conexão. Esta versão somente leitura seleciona uma conexão de sandbox. Substitua o ID ilustrativo e use a Região proprietária.

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

Esta projeção simulada mostra o estado da conexão e a largura de banda nominal da porta. O local é um código ilustrativo. O resultado não informa a largura de banda utilizável para a transferência do armazém nem o estado de uma virtual interface.

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

Compare os dois circuitos antes de um ensaio de failover aprovado. Para o caminho físico, a métrica `ConnectionState` do CloudWatch vale um quando a conexão está ativa e zero quando está inativa. Verifique a integridade da virtual interface e as rotas BGP que o roteador local envia e recebe para o destino na AWS. Em seguida, transfira um conjunto conhecido de registros do armazém e meça a quantidade de bytes, o tempo decorrido e a conclusão verificada. Repita a mesma transferência no caminho redundante ou meça uma amostra representativa para estimar o tempo de recuperação. Registre a rota selecionada e quando o aplicativo volta a funcionar.

Suponha que a rota de backup fique utilizável depois de dois minutos, mas sustente apenas 700 megabits por segundo. A essa taxa, seriam necessárias mais de quinze horas para mover todo o payload diário. Reconectar rapidamente atenderia a um objetivo curto de disponibilidade de rede, mas ainda perderia o prazo da manhã do armazém. Teste um fallback que mova primeiro os registros críticos e envie o restante quando houver capacidade. Registre o tempo de conclusão verificado de cada grupo separadamente no plano de continuidade.

## Use acesso privado ao serviço quando o roteamento amplo for desnecessário

Se uma carga de trabalho em outra VPC precisar somente do serviço de validação de distribuidores, um interface endpoint apoiado por uma configuração apropriada do PrivateLink pode dar acesso sem abrir conectividade entre VPCs inteiras. Provisione as interfaces de rede do endpoint nas sub-redes necessárias e verifique os nomes DNS que o aplicativo resolve em cada rede. Confira quem pode usar o endpoint e como o serviço identifica os chamadores permitidos. Uma resposta bem-sucedida pelo endpoint privado deve ser distinguível de uma resposta roteada por uma conexão mais ampla, como um anexo do Transit Gateway.

Os caminhos de borda e de armazém podem falhar de forma independente. Simule a indisponibilidade de um endpoint, verifique se uma nova conexão do distribuidor chega à Região de recuperação e compare o tempo com o requisito do parceiro. No ensaio híbrido, teste o transporte de backup com o volume de tráfego esperado. Encerre o chamado registrando o comportamento observado do aplicativo e medições separadas para roteamento, reconexão e tempo de transferência.

:::exam-lens Relacione o gargalo ao caminho
O CloudFront armazena conteúdo HTTP em cache. O Global Accelerator fornece pontos de entrada estáticos e encaminha novas conexões para endpoints regionais. Site-to-Site VPN e Direct Connect conectam redes, enquanto PrivateLink dá acesso a um serviço selecionado. Verifique a vazão real e a diversidade dos caminhos antes de depender de um link de backup para cumprir um prazo.
:::
