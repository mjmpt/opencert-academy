---
id: ccst-l-2.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.3
lang: pt-br
title: Endereços IPv6 e formatos de prefixo
summary: Identifique tipos de endereços IPv6 e formatos de prefixo, incluindo compressão, escopo link-local, loopback, unicast global e autoconfiguração.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8200.txt
  title: Internet Protocol Version 6 Specification (RFC 8200)
  checked: 2026-12-09
  expect:
  - Internet Protocol Version 6
  - IPv6 header
- url: https://www.rfc-editor.org/rfc/rfc4861.txt
  title: Neighbor Discovery for IP Version 6 (RFC 4861)
  checked: 2026-12-09
  expect:
  - Neighbor Discovery
  - IPv6
- url: https://www.rfc-editor.org/rfc/rfc4862.txt
  title: IPv6 Stateless Address Autoconfiguration (RFC 4862)
  checked: 2026-12-09
  expect:
  - Stateless Address Autoconfiguration
  - IPv6 addresses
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
Um notebook moderno mostra dois endereços em uma interface: um endereço hexadecimal longo começando com 2400 e um endereço mais curto começando com fe80. Um técnico júnior chama o segundo de inválido porque ele não se parece com os endereços memorizados do IPv4. Ambos são válidos. Um é um endereço unicast global roteado entre redes. O outro é link-local, utilizável apenas no enlace local e pareado com descoberta de vizinhos (Neighbor Discovery). O IPv6 remove o NAT do projeto normal, expande o espaço de endereços além de qualquer contagem prática e escreve endereços em uma forma hexadecimal mais ampla que recompensa o entendimento das regras de compressão.
:::

## O que você precisa saber

### Formato, compressão e zeros à esquerda

Um endereço IPv6 tem 128 bits escritos como oito grupos de quatro dígitos hexadecimais separados por dois pontos, como 2001:0db8:0000:0000:0000:ff00:0042:8329. Zeros à esquerda dentro de um grupo podem ser omitidos, portanto 2001:db8:0:0:0:ff00:42:8329 é o mesmo endereço. Uma sequência de grupos consecutivos de zeros pode ser substituída por dois pontos duplos (::), apenas uma vez em um endereço. O endereço todo zerado escrito como :: é o endereço não especificado. O endereço de loopback é ::1. Erros de compressão em itens de exame incluem usar :: duas vezes, o que torna o endereço ambíguo, ou esticar um único grupo de zeros em :: onde zeros explícitos seriam mais claros.

Dígitos hexadecimais vão de 0 a 9 e de a a f em cada nibble. Cada grupo guarda 16 bits. Oito grupos completam os 128 bits. Notação mista com um endereço IPv4 no final aparece em contextos de transição e deve ser reconhecida sem receio. Maiúsculas e minúsculas não importam em grupos hexadecimais. Um prefixo informa os bits iniciais de rede, escrito como endereço barra comprimento, como 2001:db8:85a3::/48 para uma alocação de site ou 2400:cb00:2048:1::/64 para uma única LAN. LANs comumente usam /64, o que deixa 64 bits de identificador de interface para hosts.

O pensamento por prefixo substitui o pensamento por máscara de sub-rede. Comparar os primeiros N bits decide se dois endereços compartilham uma rede. Uma LAN /64 significa que os quatro primeiros grupos formam a parte de rede em alocações típicas. Hosts constroem identificadores de interface por meio de autoconfiguração sem estado, extensões de privacidade ou atribuição via DHCPv6. A equipe de suporte lê o prefixo para decidir entrega local versus remota e então usa a descoberta de vizinhos para resolver o próximo salto link-local.

### Tipos de endereços e escopos

Endereços unicast globais são roteáveis pela internet, atualmente retirados de 2000::/3 na prática, com alocações familiares começando em 2001:, 2400: e 2600:. Endereços link-local começam com fe80::/10 e são válidos apenas em um enlace. Toda interface IPv6 possui um endereço link-local. Nomes link-local frequentemente precisam de um identificador de zona em alguns sistemas quando existem várias interfaces, escrito com um sinal de porcentagem e nome da interface em exemplos no estilo Linux. O loopback ::1 nunca sai do host. O não especificado :: aparece como origem antes de existir um endereço. Endereços multicast começam com ff00::/8 e atendem entrega em grupo, como solicitação de roteador e descoberta de vizinhos.

Endereços locais únicos (unique local) de fc00::/7 atendem endereçamento de estilo privado dentro de uma organização. Eles são globalmente únicos no sentido estatístico, porém não roteados na internet pública. Exemplos de documentação frequentemente usam 2001:db8::/32, um prefixo reservado para documentação que nunca deve aparecer em produção. Itens de exame usam prefixos de documentação em cenários, portanto reconheça o bloco reservado pelo comportamento em vez de tratar todo endereço 2001 como documentação. Endereços globais de produção vêm de alocações de provedor.

Endereços anycast compartilham um único endereço entre um grupo de servidores, com o roteamento entregando o tráfego ao membro mais próximo. Broadcast não existe no IPv6. Funções antes atendidas por broadcast, notadamente resolução de endereço e descoberta de roteadores, passaram para grupos multicast tratados pela descoberta de vizinhos. Um técnico que procura um endereço de broadcast nas configurações IPv6 não encontrará nenhum, por projeto. A detecção de endereço duplicado continua rodando antes de um endereço ser usado, escutando conflitos no enlace.

### Atribuição de endereço e descoberta de vizinhos

A autoconfiguração de endereço sem estado, SLAAC, permite que um host construa um endereço global a partir de um prefixo anunciado pelo roteador somado a um identificador de interface formado por conta própria. Roteadores anunciam prefixos em mensagens Router Advertisement. Hosts também formam imediatamente um endereço link-local e executam detecção de endereço duplicado. O DHCPv6 pode fornecer endereços com estado, fornecer apenas detalhes de DNS enquanto o SLAAC fornece endereços, ou operar em modo sem estado para outros parâmetros dependendo das flags. Os valores das flags Managed e Other Configuration nos anúncios indicam aos hosts qual modo seguir.

A descoberta de vizinhos substitui o ARP por mensagens ICMPv6. Neighbor Solicitation pergunta quem é dono de um endereço no enlace. Neighbor Advertisement responde com o endereço de camada de enlace. Router Solicitation pede prefixos e padrões aos roteadores. Router Advertisement os fornece periodicamente e sob demanda. Mensagens Redirect informam a um host um primeiro salto melhor no mesmo enlace. O ping para IPv6 ainda usa eco ICMPv6, e regras de firewall que bloqueiam todo ICMPv6 podem quebrar a descoberta e o tratamento de mensagens de caminho, diferentemente de muitos hábitos do IPv4.

Hosts dual stack executam IPv4 e IPv6 juntos. Preferências Happy Eyeballs em resolvedores e navegadores podem tentar IPv6 primeiro e recuar para IPv4. Um site com IPv6 quebrado pode, portanto, apresentar atrasos enquanto o IPv4 responde normalmente, ou o contrário. Etapas de suporte espelham a lógica IPv4 em roupas IPv6: leia endereços globais e link-local, leia a rota padrão, faça ping no endereço link-local ou global do gateway, teste resolução de nomes e inspecione entradas do cache de vizinhos. Os comandos ip -6 address show e ip -6 neighbor show no Linux tornam cada escopo visível.

## Como funciona na prática

Inspecione os escopos IPv6 no Linux e depois comprove a entrega link-local até o vizinho gateway. O Windows mostra os mesmos escopos dentro da saída do ipconfig.

```
Verificações IPv6 no Linux
ip -6 address show
ip -6 route show
ip -6 neighbor show

Verificação IPv6 no Windows
ipconfig

Exemplo de endereço global
2400:cb00:2048:1:8d3:1ff:fe4e:5a7b /64
Rota padrão via próximo salto link-local fe80
```

Um endereço global começando com 2400 fica no espaço unicast global e é roteável. O próximo salto fe80 é link-local, o que está correto para um primeiro salto na LAN. O cache de vizinhos deve listar o endereço MAC do gateway associado a essa entrada link-local depois que o tráfego fluir. Fazer ping em um endereço global por nome testa dados DNS AAAA mais a descoberta. Modos de falha se separam com clareza: nenhum endereço global sugere falhas de anúncio ou atribuição, um endereço global sem rota sugere falhas de gateway e um vizinho resolvido sem resposta sugere falhas de enlace ou firewall.

| Tipo | Prefixo | Escopo | Finalidade |
| --- | --- | --- | --- |
| Unicast global | 2000::/3 na prática | Roteável na internet | Endereçamento normal de host |
| Link-local | fe80::/10 | Um enlace | Primeiro salto e descoberta |
| Loopback | ::1 | O próprio host | Testes locais |
| Multicast | ff00::/8 | Entrega em grupo | Descoberta e serviços |
| Local único (Unique local) | fc00::/7 | Uma organização | Endereçamento estilo privado |

:::predict Evidência: o notebook tem um endereço unicast global e um endereço local de link fe80 na mesma interface. Qual endereço pode permitir a comunicação com um dispositivo vizinho no link local e por que fe80 não é inválido?
O endereço fe80 é válido para comunicação no link local e descoberta de dispositivos vizinhos. Seu escopo termina nesse link, então ele não é o endereço usado para alcançar um destino por meio de um roteador. O endereço unicast global pode ser usado para comunicação roteada quando o prefixo e a rota permitem. Registre os dois endereços com seus escopos em vez de remover o endereço local de link como se fosse duplicado.
:::

:::warning Armadilhas comuns
- Usar dois pontos duplos duas vezes em um único endereço.
- Tratar endereços link-local fe80 como erros. Toda interface tem um.
- Procurar um endereço de broadcast nas configurações IPv6. O IPv6 usa multicast no lugar.
- Bloquear todo ICMPv6 em um firewall e quebrar a descoberta de vizinhos.
- Confundir o prefixo de documentação 2001:db8::/32 com uma alocação de produção.
:::

:::exam-lens Foco no exame
- O IPv6 tem 128 bits em oito grupos hexadecimais.
- Dois pontos duplos podem aparecer uma vez e comprimem grupos de zeros.
- Link-local fe80::/10 é automático em toda interface.
- SLAAC constrói endereços globais a partir de anúncios de roteador.
- A descoberta de vizinhos substitui o ARP e usa ICMPv6.
:::

## Resumo

- O comprimento do prefixo decide entrega local versus remota.
- Escopos global, link-local, loopback, multicast e local único devem ser nomeados corretamente.
- A detecção de endereço duplicado protege todo endereço novo.
- Falhas dual stack podem se esconder atrás do recuo entre famílias de endereços.
- Leia o cache de vizinhos para comprovar a resolução na camada de enlace no IPv6.
