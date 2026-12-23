---
id: netp-l-1.3b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: pt-br
title: "Conectividade com a nuvem: VPN, links diretos e gateways"
summary: "Como uma organização alcança a sua rede na nuvem, com VPN, circuitos dedicados, endpoints privados e as trocas entre eles."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4301
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ipsec"]
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc4364
    title: "RFC 4364, BGP/MPLS IP Virtual Private Networks (IETF)"
    checked: 2026-11-23
    expect: ["vpn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Picos de latência em VPN pela internet motivam avaliar link dedicado
A loja virtual do varejista funciona, mas o tráfego do checkout para o banco de dados local atravessa uma VPN IPsec pela Internet pública. Durante uma promoção, o túnel cai duas vezes, a latência sobe de 20 ms para 140 ms e os pedidos dão timeout. O CIO pergunta se uma "conexão direta" seria melhor e quanto custaria. O técnico precisa comparar as opções de conectividade disponíveis e recomendar uma delas, incluindo um projeto resiliente.
:::

## Comparar VPN site-to-site, links privados diretos e gateways

### Opção 1: VPN pela Internet

Uma VPN IPsec cria um túnel criptografado pela Internet entre o seu gateway e o gateway privado virtual do provedor. O IPsec (RFC 4301) oferece autenticação e criptografia na camada IP. No modo túnel, o pacote original inteiro é encapsulado; no modo transporte, apenas o payload é protegido. Pontos principais:

- Rápida de implantar (minutos a horas), custo baixo, criptografada.
- O desempenho depende do caminho pela Internet. A banda é limitada pelo gateway e, em serviços comuns, costuma ficar na faixa de um gigabit por túnel.
- Use dois túneis para dois endpoints do provedor e roteamento dinâmico (BGP) para failover.

### Opção 2: Conexão privada dedicada

Os provedores oferecem um circuito físico ou virtual que contorna a Internet pública. Cada nuvem dá um nome diferente (por exemplo, Direct Connect, ExpressRoute ou Interconnect), mas o conceito é o mesmo: um circuito de Camada 2 ou Camada 3 entre o seu site ou a sua colocation e a borda do provedor.

- Latência e vazão previsíveis.
- O tráfego é privado, mas **não é criptografado por padrão**. Adicione IPsec ou MACsec se a política exigir criptografia.
- Leva semanas para ser provisionada e tem um custo recorrente de porta ou de circuito.
- Muitas vezes usa, nos bastidores, a rede MPLS de uma operadora. As VPNs MPLS (RFC 4364) separam os clientes por instâncias de roteamento e encaminhamento virtuais (VRF).

### Opção 3: Endpoints privados e links de serviço

Um **endpoint privado** expõe um serviço da plataforma (por exemplo, armazenamento de objetos ou um banco de dados) com um endereço IP privado dentro da sua VPC, de modo que o tráfego nunca toca a Internet pública. Um link de **VPC peering** une duas VPCs e roteia entre elas, mas não é transitivo: se A faz peering com B e B com C, A não alcança C através de B. Um **transit gateway** é um hub que conecta muitas VPCs e VPNs e elimina o problema do peering em malha completa.

### Opção 4: Conectividade do lado do usuário

Usuários remotos acessam SaaS diretamente pela Internet, por isso muitas empresas adicionam um **secure access service edge (SASE)** ou um **secure web gateway**, em vez de fazer backhaul para a sede. O **zero trust network access (ZTNA)** dá a cada usuário um túnel por aplicação, em vez de acesso amplo à rede.

### Comparando as opções

| Opção | Latência | Criptografada | Tempo de implantação | Custo | Melhor para |
|---|---|---|---|---|---|
| VPN pela Internet | Variável | Sim | Horas | Baixo | Sites pequenos, caminho de backup, início de operação |
| Circuito dedicado | Estável, baixa | Não por padrão | Semanas | Alto | Bancos de dados, grandes transferências de dados |
| Endpoint privado | Baixa (dentro do provedor) | Rede do provedor | Minutos | Baixo | Serviços da plataforma |
| Peering | Baixa | Rede do provedor | Minutos | Baixo | Duas VPCs em um projeto pequeno |
| Transit gateway | Baixa | Rede do provedor | Minutos | Por anexo | Muitas VPCs e sites |

### Roteamento através do link

Rotas estáticas funcionam para uma sub-rede em cada sentido. O roteamento dinâmico com BGP (RFC 4271) anuncia prefixos automaticamente e permite preferir um caminho. Projeto típico: circuito dedicado principal, com preferência BGP mais alta (local preference), e VPN como backup. Não esqueça de definir o **MTU**: um túnel IPsec o reduz, e uma limitação de MSS em cerca de 1350 a 1400 bytes evita conexões travadas.

## Equilibrar custo, criptografia e desempenho WAN previsível

O arquiteto propõe um circuito dedicado como principal, com a VPN atual como backup:

```
Head office router  ==== dedicated circuit (BGP AS 65010) ====  Cloud gateway
                    ---- IPsec VPN (backup, BGP AS 65010)  ----
```

Ideia de configuração em um roteador de borda (estilo Cisco, simplificada):

```
router bgp 65010
 neighbor 169.254.10.1 remote-as 64512
 neighbor 169.254.10.1 route-map PREFER-CIRCUIT in
 neighbor 169.254.20.1 remote-as 64512
route-map PREFER-CIRCUIT permit 10
 set local-preference 200
```

O vizinho do circuito recebe local preference 200, enquanto o vizinho da VPN mantém o padrão 100, então o circuito vence enquanto a sessão estiver ativa. Quando o circuito falha, o BGP retira as rotas dele e o tráfego passa para a VPN em segundos.

Para verificar o caminho em um host Linux na nuvem:

```
$ traceroute -n 192.168.5.20
 1  10.20.2.1  0.4 ms
 2  169.254.10.1  1.1 ms
 3  192.168.5.20  3.2 ms
```

O salto 2 é o endereço de link do circuito dedicado. Depois de um teste de failover, o salto 2 mostraria o endereço do túnel VPN, e a latência subiria.

Antes de fazer o pedido, a equipe verifica: a banda necessária (só o backup noturno gera 800 GB), se há um provedor de colocation perto, o prazo de entrega e se a política exige criptografia no circuito. Dados classificados como confidenciais recebem IPsec sobre o circuito.

### Custo e fatores de decisão

Compare as opções por mais do que o preço mensal. Pergunte quantos dados trafegam por dia, se a aplicação é "falante" (muitas trocas pequenas sofrem com a latência), qual deve ser o tempo de recuperação se o link cair e se uma regra de conformidade exige que o tráfego nunca toque a Internet pública. Uma réplica de banco de dados que envia 800 GB por noite combina bem com um circuito dedicado, porque as taxas de transferência por gigabyte costumam ser menores nele. Um ambiente de desenvolvimento usado por dez engenheiros combina bem com uma VPN. Meça antes de decidir: rode `ping` e `iperf3` pela VPN atual no horário de pico e registre latência, jitter e vazão, para que o caso de negócio se apoie em números.

```
$ iperf3 -c 192.168.5.20 -t 10
[ ID] Interval        Transfer     Bitrate         Retr
[  5] 0.00-10.00 sec   412 MBytes   346 Mbits/sec   87
```

Uma contagem alta de retransmissões (`Retr`) em um caminho VPN sugere perda ou incompatibilidade de MTU, o que é um argumento para um caminho melhor.

Valide ASNs BGP, interconexões redundantes em instalações distintas e temporizadores de failover antes da migração.

:::predict Por que muitas equipes ainda executam IPsec sobre um link privado dedicado à nuvem?
O link privado evita a internet pública e estabiliza a latência, enquanto o IPsec adiciona criptografia ponta a ponta.
:::

:::warning Evitar depender de um único link de nuvem sem rota de failover
- **Presumir que um circuito dedicado é criptografado.** Privado não significa criptografado.
- **Um único circuito, um único provedor.** Uma escavação acidental ou a queda de uma operadora derruba o link. Planeje um segundo caminho.
- **Esperar que o VPC peering seja transitivo.** Use um transit gateway quando muitas redes precisarem se falar.
- **Esquecer MTU e MSS.** O overhead do túnel causa travamentos em transferências grandes.
- **Prefixos sobrepostos.** O BGP não resolve dois sites com a mesma sub-rede.
- **Fazer backhaul de tráfego SaaS.** Enviar Microsoft 365 ou tráfego parecido pelo data center aumenta a latência sem benefício.
:::

:::exam-lens Escolher conectividade cloud por SLA, vazão e segurança
- Escolher entre VPN, conexão direta, peering e endpoints privados a partir de requisitos (custo, latência, velocidade de implantação, privacidade).
- Explicar que links dedicados são privados, mas podem precisar de criptografia adicional.
- Identificar a finalidade de um transit gateway e a natureza não transitiva do peering.
- Descrever VPN site a site versus VPN de cliente em um cenário de nuvem.
- Usar um caminho principal e um de backup com roteamento dinâmico.

Pontos principais:

- VPNs pela Internet são rápidas e criptografadas, mas compartilham a imprevisibilidade da Internet.
- Circuitos dedicados entregam desempenho estável e precisam de criptografia separada, se exigida.
- Endpoints privados mantêm o tráfego de serviços fora da Internet pública, e transit gateways simplificam projetos em hub e spoke.
- A preferência do BGP permite que um circuito seja o principal e uma VPN seja o backup.
- Planeje faixas de endereços únicas, MTU e redundância antes de encomendar o circuito.
:::
