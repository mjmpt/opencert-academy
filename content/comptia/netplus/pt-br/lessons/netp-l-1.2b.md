---
id: netp-l-1.2b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: pt-br
title: "Funções de rede: VPN, QoS, NTP, cache e outros serviços"
summary: "As aplicações e funções que rodam sobre os dispositivos de rede ou ao lado deles, da VPN e do QoS até a entrega de conteúdo e o traffic shaping."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Differentiated Services Field (IETF)"
    checked: 2026-11-23
    expect: ["differentiated services"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4 (IETF)"
    checked: 2026-11-23
    expect: ["stratum"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Chamadas de voz picotam até que o QoS priorize tempo real
Depois da migração para telefonia IP, os usuários reclamam que as chamadas ficam picotadas às 10:00, justamente quando a equipe financeira envia os backups para um provedor de nuvem. O uplink não está fora do ar. Ele está cheio. A equipe de rede precisa decidir se compra mais banda ou se aplica quality of service. Ao mesmo tempo, um trabalhador remoto precisa de acesso seguro, e os logs de dois switches mostram timestamps com três minutos de diferença. Os três problemas pertencem ao mesmo objetivo: as funções que os dispositivos de rede oferecem além do encaminhamento simples.
:::

## Comparar VPN, QoS, NTP, proxy, cache e CDN

### Redes privadas virtuais

Uma VPN cria uma conexão lógica protegida sobre uma rede não confiável. A NIST define uma VPN como uma rede virtual construída sobre redes existentes, que oferece comunicações seguras.

- **VPN site a site** une duas redes, por exemplo uma filial e a sede, usando gateways em cada ponta. Os usuários não percebem.
- **VPN cliente para site (acesso remoto)** permite que um dispositivo se conecte à rede corporativa. Usa um cliente ou o próprio sistema operacional.
- **VPN sem cliente** dá acesso por um navegador web, normalmente a aplicações selecionadas.
- **Túnel completo** envia todo o tráfego pela VPN; **túnel dividido** envia só o tráfego corporativo e deixa o tráfego da Internet seguir direto.
- Tecnologias comuns são o IPsec (Camada 3, definido na RFC 4301) e VPNs baseadas em TLS. O IPsec usa ESP para criptografar e autenticar.

### Quality of service

O QoS decide qual tráfego tem prioridade quando um enlace está congestionado. Ele não cria banda.

1. **Classificar** o tráfego, por exemplo voz como prioridade alta, videoconferência como média e backup como baixa.
2. **Marcar** o tráfego, normalmente com um valor DSCP no cabeçalho IP. A RFC 2474 define o campo Differentiated Services. A voz costuma ser marcada como EF (Expedited Forwarding, DSCP 46).
3. **Enfileirar** para que as filas de alta prioridade sejam atendidas primeiro.
4. **Policiar ou moldar** o tráfego. O policing descarta o que passa de uma taxa. O shaping armazena em buffer e envia em uma taxa constante.

A voz é sensível à **latência**, ao **jitter** (variação do atraso) e à **perda de pacotes**. Backups não são.

### Time to live (TTL)

O TTL é um campo do cabeçalho IPv4 (hop limit no IPv6). Cada roteador o decrementa em uma unidade. Quando chega a zero, o pacote é descartado e uma mensagem ICMP "time exceeded" é devolvida. O TTL impede que loops circulem para sempre, e o `traceroute` o usa para mapear o caminho. No DNS, um TTL diferente controla por quanto tempo um registro pode ficar em cache.

### Network Time Protocol

O NTP (RFC 5905) sincroniza relógios. Ele usa uma hierarquia de **strata**: stratum 0 são relógios de referência, como GPS ou relógios atômicos; servidores stratum 1 estão diretamente conectados a eles; e cada salto adicional soma um. Um horário preciso é necessário para correlacionar logs, para a autenticação Kerberos e para a validade de certificados. O NTP usa a porta UDP 123.

### Redes de entrega de conteúdo e cache

Uma **CDN** coloca cópias de conteúdo estático em servidores de borda próximos aos usuários. Ela reduz a latência e protege o servidor de origem. Proxies de cache e caches de navegador seguem o mesmo princípio.

### Traffic shaping, banda e rate limiting

O shaping é atrasar pacotes de propósito para ajustá-los a uma taxa contratada. Os ISPs costumam fazer policing na taxa contratada. O rate limiting também ajuda a proteger serviços contra abuso.

### Outras funções que você deve reconhecer

| Função | O que faz |
|---|---|
| NAT / PAT | Traduz endereços privados em públicos; muitos hosts para um endereço, usando portas |
| DHCP relay | Encaminha broadcasts DHCP para um servidor em outra rede |
| Espelhamento de porta (SPAN) | Copia o tráfego de uma porta para um analisador |
| Agregação de links | Agrupa vários enlaces em um único enlace lógico |
| Load balancing | Distribui sessões entre servidores ou enlaces |
| Filtragem de conteúdo | Bloqueia categorias de conteúdo web |
| Geofencing | Permite ou bloqueia conforme a geografia ou a localização |
| Wake on LAN | Liga um PC por um magic packet |

## Ajustar serviços de apoio de rede para maior confiabilidade

**Corrigindo a qualidade das chamadas.** A equipe classifica o tráfego de voz SIP e RTP e o marca como EF no switch de acesso, e confia nessa marcação somente vinda da VLAN dos telefones. No roteador de borda da WAN, eles criam uma fila de prioridade para o EF e uma fila menor para o tráfego de backup. Uma política simplificada no estilo Cisco fica assim:

```
class-map match-any VOICE
 match dscp ef
policy-map WAN-OUT
 class VOICE
  priority percent 20
 class class-default
  fair-queue
interface GigabitEthernet0/0
 service-policy output WAN-OUT
```

A fila de voz agora é atendida primeiro e limitada a 20 por cento, para não deixar o restante do tráfego sem recursos. A verificação usa `show policy-map interface`: os descartes devem aparecer na classe padrão, e não na VOICE.

**Dando acesso ao trabalhador remoto.** Uma VPN cliente para site permite que o trabalhador se autentique com certificado ou MFA e receba um endereço do pool da VPN. Com túnel dividido, um ping para um servidor corporativo passa pelo túnel, enquanto chamadas de vídeo para a Internet pública não passam.

```
C:\> route print 10.*
Network Destination  Netmask         Gateway        Interface
10.0.0.0             255.0.0.0       172.16.99.1    172.16.99.2
```

A faixa corporativa `10.0.0.0/8` tem uma rota pelo adaptador da VPN (`172.16.99.2`), o que indica túnel dividido.

**Corrigindo os relógios.** Os dois switches apontam para os mesmos servidores NTP internos, que se sincronizam com duas fontes externas stratum 1 ou 2:

```
ntp server 10.0.0.10
ntp server 10.0.0.11
show ntp status
Clock is synchronized, stratum 3, reference is 10.0.0.10
```

Depois disso, o syslog de todos os dispositivos é ordenado corretamente no SIEM.

### Comparando tipos de VPN

| Tipo | Conecta | Uso típico |
|---|---|---|
| IPsec site a site | Rede com rede | Filial com a sede |
| Cliente para site | Um dispositivo do usuário com uma rede | Trabalhadores remotos |
| SSL/TLS sem cliente | Navegador com aplicações selecionadas | Portal de terceirizados |
| Sempre ativa | O dispositivo se conecta automaticamente | Notebooks gerenciados |

Documente filas DSCP de ponta a ponta entre switches, roteadores e conexões WAN.

:::predict Por que a autenticação Kerberos e a correlação de logs falham quando o NTP desvia mais de cinco minutos?
O Kerberos rejeita tickets fora da janela de horário e relógios desalinhados quebram a linha do tempo no SIEM.
:::

:::warning Evitar aplicar marcação QoS sem confiança ponta a ponta nos trunks
- **Tratar o QoS como banda extra.** Ele só escolhe quem espera. Se o enlace está cronicamente cheio, compre capacidade.
- **Marcar sem limites de confiança.** Usuários podem marcar os próprios pacotes como EF. Refaça a marcação na borda.
- **Usar túnel completo para tudo.** Isso sobrecarrega o concentrador VPN e atrasa as chamadas de vídeo. Use túnel dividido onde a política permitir.
- **Ignorar a sincronização de horário.** O Kerberos tolera só uma pequena diferença de relógio (cinco minutos por padrão), e a correlação de logs falha sem sincronização.
- **Confundir os dois TTLs.** O TTL do IP conta saltos; o TTL do DNS conta segundos de cache.
- **Trocar shaping por policing.** O shaping atrasa; o policing descarta.
:::

:::exam-lens Escolher o serviço de rede que resolve cada lacuna operacional
- Associar um requisito (acesso remoto seguro, prioridade para voz, logs sincronizados, descarregar conteúdo estático) à função correta.
- Explicar a diferença entre VPN site a site, cliente para site, túnel completo e túnel dividido.
- Descrever o que fazem a classificação, a marcação e o enfileiramento do QoS, e quais métricas a voz exige.
- Explicar o TTL e a hierarquia de strata do NTP.
- Identificar a função de NAT, espelhamento de porta e agregação de links em um cenário.

Pontos principais:

- VPNs protegem o tráfego sobre redes não confiáveis, na forma site a site ou cliente para site.
- O QoS classifica, marca e enfileira o tráfego para que os fluxos sensíveis à latência sejam atendidos primeiro durante o congestionamento.
- O TTL impede loops e permite o traceroute, enquanto os strata do NTP distribuem a hora correta.
- CDNs e caches colocam o conteúdo perto dos usuários e reduzem a carga sobre a origem.
- Espelhamento de porta, agregação de links e NAT são funções de apoio comuns que você deve reconhecer.
:::
