---
id: saa-l-3.4b
exam: saa-c03
lang: pt-br
title: "Rede de borda e híbrida: CloudFront, Global Accelerator, escolha de balanceador de carga, VPN e Direct Connect"
summary: "Escolha serviços de borda, balanceadores de carga e conectividade híbrida para reduzir a latência e escalar o acesso à rede."
---

## Cenário

Um estúdio de jogos multiplayer hospeda servidores em Frankfurt e na Virgínia. Jogadores na Ásia veem 250 ms de latência e perda de pacotes esporádica pela internet pública. O site de marketing do estúdio mistura conteúdo estático e dinâmico e é servido de uma única Região. O escritório do estúdio também precisa de uma conexão privada, estável e rápida com as VPCs na AWS, para os artefatos de build de vários terabytes por dia. Você deve escolher as opções certas de borda, de balanceamento de carga e de conectividade híbrida.

## O que você precisa saber

### Amazon CloudFront

O CloudFront é uma rede de entrega de conteúdo com centenas de pontos de borda. Ele armazena em cache conteúdo HTTP e HTTPS e também acelera requisições dinâmicas, encerrando a conexão do visualizador perto dele e usando a rede da AWS até a origem. Use-o para sites, APIs, streaming de vídeo, downloads de software e conteúdo estático no S3. Recursos: políticas de cache e de requisição de origem, TTLs, invalidações, URLs e cookies assinados, criptografia em nível de campo, grupos de origem para failover, suporte a WebSocket, Lambda@Edge e CloudFront Functions, integração com WAF e Shield, e controle de acesso à origem para o S3. É uma boa resposta para latência HTTP e para reduzir a carga nas origens.

### AWS Global Accelerator

O Global Accelerator oferece dois endereços IP **anycast** estáticos que ficam na frente da sua aplicação. O tráfego entra na rede global da AWS no ponto de borda mais próximo e viaja pelo backbone até o endpoint saudável: ALB, NLB, instâncias EC2 ou Elastic IPs em uma ou mais Regiões. Ele suporta TCP e UDP, então se encaixa em jogos, VoIP e IoT. As verificações de integridade e os **controles de tráfego** (traffic dials) deslocam o tráfego entre Regiões em segundos, sem os atrasos de cache do DNS. Ele melhora o desempenho e o failover rápido para cargas não HTTP e para HTTP que precisa de IPs estáticos.

| Necessidade | CloudFront | Global Accelerator |
|---|---|---|
| Armazenar em cache conteúdo HTTP estático e dinâmico | Sim | Sem cache |
| Protocolos | HTTP, HTTPS, WebSocket | TCP, UDP |
| IPs anycast estáticos | Não (nomes DNS) | Sim, dois |
| Failover regional rápido sem TTL do DNS | Grupos de origem | Sim, integrado |
| Uso típico | Sites, mídia, APIs | Jogos, VoIP, cargas não HTTP, listas de IPs permitidos estáticos |

### Escolhendo o balanceador de carga

Para o backend do site de marketing, um ALB com roteamento por caminho é o correto. Para o tráfego UDP e TCP dos servidores de jogo com IPs estáticos, use um NLB, opcionalmente atrás do Global Accelerator. O Gateway Load Balancer se encaixa em appliances de inspeção. Coloque os balanceadores em sub-redes públicas para o tráfego voltado à internet e em sub-redes privadas para o uso interno. Ative várias AZs, o balanceamento entre zonas quando for adequado e a terminação TLS com certificados do ACM. Use grupos de destino ponderados para releases blue/green e canário.

### AWS Site-to-Site VPN

A AWS Site-to-Site VPN cria túneis IPsec pela internet entre a sua rede e um gateway privado virtual ou um Transit Gateway. Cada conexão tem dois túneis em AZs diferentes, para redundância. É rápida de configurar e tem custo baixo. A taxa de transferência é limitada por túnel (um túnel padrão de até cerca de 1,25 Gbps), e a qualidade depende da internet. Com um Transit Gateway, o **roteamento multicaminho de custo igual (ECMP)** pode agregar vários túneis para mais largura de banda. O roteamento usa BGP (dinâmico) ou rotas estáticas. A **VPN acelerada** envia o túnel pelos pontos de borda do Global Accelerator, para melhor desempenho. A **AWS Client VPN** é uma VPN gerenciada para usuários individuais. Em conexões via Transit Gateway ou AWS Cloud WAN, um Large Bandwidth Tunnel compatível oferece até 5 Gbps. Meça a vazão efetiva do enlace.

### AWS Direct Connect

O Direct Connect oferece uma conexão de rede privada dedicada entre o seu site (ou um local de parceiro) e a AWS, com latência e largura de banda consistentes: conexões dedicadas de 1, 10 ou 100 Gbps (e mais, onde oferecido), e conexões hospedadas por parceiros em velocidades menores. Ele usa interfaces virtuais:

- **VIF privada**: para uma VPC, por meio de um gateway privado virtual ou de um gateway do Direct Connect.
- **VIF de trânsito**: para Transit Gateways, por meio de um gateway do Direct Connect.
- **VIF pública**: para serviços públicos da AWS, como o S3, com IPs públicos.

Um **gateway do Direct Connect** conecta VPCs em várias Regiões. O Direct Connect **não é criptografado por padrão**. Para criptografia, execute uma VPN sobre ele ou use MACsec em conexões dedicadas compatíveis. Para resiliência, a AWS recomenda conexões redundantes em locais separados, e uma VPN como backup. O prazo para uma nova conexão pode ser de semanas.

| Opção | Tempo de configuração | Largura de banda | Consistência | Criptografia |
|---|---|---|---|---|
| Site-to-Site VPN | Minutos a horas | Até 1,25 Gbps por túnel padrão ou 5 Gbps por Large Bandwidth Tunnel compatível | Variável (internet) | IPsec |
| Direct Connect | Semanas | 1 a 100 Gbps por conexão | Consistente | Opcional (MACsec ou VPN) |
| VPN sobre Direct Connect | Semanas | Limites por túnel | Consistente | IPsec |

### AWS PrivateLink e endpoints

O PrivateLink dá acesso privado a serviços da AWS, aos seus próprios serviços e a SaaS a partir de uma VPC, por meio de endpoints de interface, com o tráfego fora da internet e sem mudanças nas tabelas de rotas além do próprio endpoint. Combine um NLB (ou GWLB) como front-end do serviço na VPC do provedor.

## Como funciona na prática

Para o estúdio de jogos:

1. Crie um Global Accelerator com dois listeners (UDP 7777 e TCP 443), grupos de endpoints em Frankfurt e na Virgínia apontando para NLBs, e um controle de tráfego de 100% em cada um. Os jogadores usam os dois IPs estáticos.
2. Coloque o CloudFront na frente do site de marketing, com uma origem S3 para os recursos estáticos e uma origem ALB para as páginas dinâmicas. Adicione uma ACL web do WAF.
3. Para o escritório, encomende uma conexão dedicada de 10 Gbps do Direct Connect em um local próximo, com uma VIF de trânsito para um gateway do Direct Connect associado ao Transit Gateway.
4. Crie uma VPN Site-to-Site para o mesmo Transit Gateway, como caminho de backup, com BGP, e use uma preferência local maior no caminho do Direct Connect.
5. Monitore o `ConnectionState` e o estado dos túneis no CloudWatch.

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

Estimativa de transferência: 5 TB por dia são 40 x 10^12 bits, divididos por 86.400 segundos, cerca de 460 Mbps sustentados. Um único enlace de 1 Gbps do Direct Connect basta em média, mas deixa pouca folga, então use 10 Gbps.

## Armadilhas comuns

- **Usar o CloudFront para tráfego UDP de jogos.** Ele trata HTTP e HTTPS. Use o Global Accelerator e o NLB.
- **Supor que o Direct Connect é criptografado.** Adicione MACsec ou uma VPN, se for exigido.
- **Um único enlace do Direct Connect.** Construa redundância em locais separados, com uma VPN de backup.
- **Depender do failover por DNS para trocas rápidas.** Os resolvedores guardam em cache. O Global Accelerator desloca sem esperar.
- **Usar VPN para throughput constante de vários gigabits.** Use o Direct Connect ou, no melhor caso, ECMP sobre vários túneis.
- **Esquecer a preferência de rotas BGP.** Os dois caminhos anunciam os mesmos prefixos, então o tráfego pode seguir o caminho errado.

## Foco do exame

- Escolha entre CloudFront e Global Accelerator pelo protocolo, pelo cache e pela necessidade de IPs estáticos.
- Selecione o balanceador de carga certo para roteamento na camada 7, na camada 4 e para IPs estáticos.
- Escolha entre VPN, Direct Connect ou os dois juntos, considerando velocidade, custo, tempo de configuração e criptografia.
- Use o PrivateLink para acesso privado a serviços.
- Projete para escala conforme os usuários e a largura de banda crescem.

## Resumo

- O CloudFront armazena em cache e acelera conteúdo HTTP a partir dos pontos de borda.
- O Global Accelerator oferece IPs anycast estáticos e failover rápido para TCP e UDP.
- ALB para a camada 7, NLB para a camada 4 e IPs estáticos, GWLB para appliances.
- A VPN Site-to-Site é rápida e criptografada. O Direct Connect é privado e consistente, mas não é criptografado por padrão.
- Combine o Direct Connect com uma VPN para backup ou criptografia.
- O PrivateLink expõe serviços de forma privada, sem conectividade em toda a rede.
