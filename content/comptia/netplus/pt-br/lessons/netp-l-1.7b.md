---
id: netp-l-1.7b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: pt-br
title: "IPv4 na prática: NAT, planejamento de sub-redes e endereçamento IPv6"
summary: "Planejamento prático de endereços com NAT e sumarização, depois os tipos de endereço IPv6, a notação e a autoconfiguração que a prova espera."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration (IETF)"
    checked: 2026-11-23
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-23
    expect: ["network address translator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fusão de empresas gera sub-redes RFC 1918 sobrepostas
A empresa da lição anterior foi informada de que seu ISP agora oferece IPv6 e de que um parceiro só vai se conectar por IPv6. O engenheiro precisa produzir um plano IPv6 junto com o projeto IPv4 existente, explicar por que os hosts IPv4 ainda alcançam a Internet com endereços privados e decidir como os hosts vão obter seus endereços IPv6. No caminho, um colega pergunta por que duas filiais não podem ser interligadas: as duas usam `192.168.1.0/24`.
:::

## Planejar VLSM, tradução NAT e endereçamento IPv6

### NAT e PAT

A Network Address Translation (RFC 3022) reescreve endereços nos cabeçalhos dos pacotes ao atravessar um dispositivo de borda, para que hosts privados usem um número menor de endereços públicos.

| Tipo | Mapeamento | Uso |
|---|---|---|
| NAT estático | Um privado para um público, permanente | Publicar um servidor interno |
| NAT dinâmico | Privado para um pool de endereços públicos | Raro hoje em dia |
| PAT (NAT overload) | Muitos privados para um público, separados por porta | Quase toda Internet residencial e de escritório |
| Redirecionamento de porta | Porta pública para um host e porta internos | Publicar um serviço atrás do PAT |

Uma tabela de tradução PAT pode ser assim:

```
Router# show ip nat translations
Pro  Inside global         Inside local          Outside global
tcp  203.0.113.5:40001     192.168.10.37:51514   93.184.216.34:443
tcp  203.0.113.5:40002     192.168.10.40:49722   93.184.216.34:443
```

Os dois hosts internos aparecem como `203.0.113.5`, mas com portas de origem diferentes. O NAT quebra o endereçamento verdadeiramente fim a fim e complica protocolos que embutem endereços, mas também oculta a estrutura interna. Ele não é, sozinho, um controle de segurança.

### Planejamento e sumarização

- Faixas privadas sobrepostas entre sites ou empresas que se fundem exigem renumeração ou NAT entre elas. Escolha desde o início partes diferentes do espaço RFC 1918 para cada site, por exemplo `10.1.0.0/16` para o site 1 e `10.2.0.0/16` para o site 2.
- A **sumarização de rotas** (supernetting) representa várias sub-redes contíguas por um único prefixo. As quatro redes `192.168.4.0/24` a `192.168.7.0/24` se sumarizam em `192.168.4.0/22`, pois os primeiros 22 bits são comuns. As sumarizações reduzem as tabelas de roteamento e escondem instabilidades.
- Um **/31** é permitido em links ponto a ponto (RFC 3021), e um **/32** identifica um único host, como um loopback.
- **Faixas de documentação** para exemplos são `192.0.2.0/24`, `198.51.100.0/24` e `203.0.113.0/24`.

### Noções de IPv6

O IPv6 usa endereços de 128 bits, escritos como oito grupos de quatro dígitos hexadecimais, por exemplo `2001:0db8:0000:0000:0000:ff00:0042:8329`. Duas regras de abreviação se aplicam:

1. Zeros à esquerda de um grupo podem ser omitidos: `2001:db8:0:0:0:ff00:42:8329`.
2. Uma sequência de grupos totalmente zerados pode ser substituída por `::`, uma única vez: `2001:db8::ff00:42:8329`.

Um tamanho de prefixo IPv6 funciona como o CIDR, por exemplo `2001:db8:1::/48`. Uma sub-rede LAN normal é uma `/64`: 64 bits de prefixo de rede e 64 bits de identificador de interface. Não há broadcast e não há necessidade de economizar endereços dentro de uma sub-rede.

### Tipos de endereço IPv6

| Tipo | Prefixo | Finalidade |
|---|---|---|
| Unicast global | `2000::/3` | Roteável na Internet |
| Unique local (ULA) | `fc00::/7` (usado como `fd00::/8`) | Privado, como a RFC 1918 |
| Link-local | `fe80::/10` | Válido em um único link, sempre presente, usado em descoberta de vizinhos e como próximo salto de protocolos de roteamento |
| Loopback | `::1/128` | O próprio host |
| Não especificado | `::/128` | Ainda sem endereço |
| Multicast | `ff00::/8` | Um para muitos, por exemplo `ff02::1` para todos os nós |
| Anycast | Alocado do espaço unicast | O mais próximo entre vários |

O prefixo de documentação é `2001:db8::/32`.

### Como os hosts obtêm endereços IPv6

- **SLAAC** (stateless address autoconfiguration, RFC 4862): um roteador envia um Router Advertisement com um prefixo, e o host constrói o seu próprio identificador de interface, seja a partir do endereço MAC (EUI-64), seja de forma aleatória por privacidade.
- **DHCPv6 stateful**: um servidor atribui endereços e opções.
- **DHCPv6 stateless**: SLAAC para o endereço e DHCPv6 para opções como o DNS.
- Configuração **estática** para servidores e roteadores.

A Neighbor Discovery (usando ICMPv6) substitui o ARP: uma Neighbor Solicitation pergunta "quem tem este endereço?", e uma Neighbor Advertisement responde.

### Mecanismos de coexistência

| Mecanismo | Ideia |
|---|---|
| Dual stack | Os hosts rodam IPv4 e IPv6 ao mesmo tempo |
| Túnel | Pacotes IPv6 encapsulados em IPv4 através de um caminho somente IPv4 |
| NAT64 / DNS64 | Clientes somente IPv6 alcançam servidores somente IPv4 |

```oca-lab
{
  "id": "netp-l-1-7b-subnet-28",
  "type": "subnet",
  "title": "Calcular um bloco VLSM /28 para servidores",
  "prompt": "Confira os limites exatos de uma sub-rede DMZ de 14 hosts antes de atualizar o NAT.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "cidr": "10.20.30.16/28",
  "questions": [
    {
      "field": "mask",
      "label": "Máscara de sub-rede (decimal com pontos)",
      "answer": "255.255.255.240",
      "explain": "4 bits de host (bloco 16): 256 menos 16 = 240."
    },
    {
      "field": "first",
      "label": "Primeiro IP utilizável",
      "answer": "10.20.30.17",
      "explain": "Um endereço acima da rede 10.20.30.16."
    },
    {
      "field": "last",
      "label": "Último IP utilizável",
      "answer": "10.20.30.30",
      "explain": "Um endereço abaixo do broadcast 10.20.30.31."
    },
    {
      "field": "broadcast",
      "label": "Endereço de broadcast",
      "answer": "10.20.30.31",
      "explain": "O próximo bloco /28 inicia em .32."
    }
  ]
}
```

## Comparar faixas privadas, PAT e estrutura de prefixos IPv6

**Resolvendo a sobreposição.** As duas filiais usam `192.168.1.0/24`. A solução permanente é renumerar uma filial para `192.168.2.0/24`. Se não for possível renumerar, a sede pode executar NAT entre elas, fazendo com que a filial B apareça como `10.99.2.0/24` para a filial A. O engenheiro escolhe a renumeração e planeja uma janela de mudança.

**Exibindo IPv6 em um cliente.** Depois que o ISP delega `2001:db8:a100::/48`, o engenheiro atribui `2001:db8:a100:10::/64` à VLAN de funcionários. Um host nessa VLAN mostra:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv6 Address. . . . . . . . . . . : 2001:db8:a100:10:5c3f:1b2a:9e44:7d10
   Temporary IPv6 Address. . . . . . : 2001:db8:a100:10:a1b2:c3d4:e5f6:0718
   Link-local IPv6 Address . . . . . : fe80::5c3f:1b2a:9e44:7d10%7
   Default Gateway . . . . . . . . . : fe80::1%7
```

Observações. O endereço global compartilha o prefixo `/64`. O endereço temporário é um endereço de privacidade que muda e é usado para conexões de saída. O endereço link-local começa com `fe80` e a zona `%7` identifica a interface. É normal que o gateway padrão seja um endereço link-local.

No Linux:

```
$ ip -6 addr show dev eth0
inet6 2001:db8:a100:10:5c3f:1b2a:9e44:7d10/64 scope global dynamic mngtmpaddr
inet6 fe80::5c3f:1b2a:9e44:7d10/64 scope link
$ ping -6 -c 2 2001:db8:a100:10::1
```

**Verificando a sumarização.** As sub-redes `10.1.0.0/24`, `10.1.1.0/24`, `10.1.2.0/24` e `10.1.3.0/24` se convertem em `10.1.0.0/22`, porque 4 sub-redes de 256 endereços somam 1024 endereços, e 1024 corresponde a 10 bits de host, então 32 menos 10 dá /22. O roteador da filial anuncia uma rota em vez de quatro.

### Comparando IPv4 e IPv6

| Característica | IPv4 | IPv6 |
|---|---|---|
| Tamanho do endereço | 32 bits | 128 bits |
| Notação | Decimal pontuada | Hexadecimal, separado por dois-pontos |
| Broadcast | Sim | Não, usa multicast |
| Resolução | ARP | Neighbor Discovery |
| Configuração | DHCP, estática | SLAAC, DHCPv6, estática |
| Cabeçalho | Variável, tem checksum | Fixo de 40 bytes, sem checksum |
| Necessidade de NAT | Alta | Não é necessário |

Mantenha um IPAM centralizado registrando todos os blocos CIDR, reservas e pools NAT.

:::predict Qual é a forma comprimida válida mais curta de `2001:0db8:0000:0000:0000:ff00:0042:8329`?
Removendo zeros à esquerda e comprimindo a maior sequência de zeros resulta `2001:db8::ff00:42:8329`.
:::

:::warning Evitar usar `::` duas vezes no mesmo endereço IPv6
- **Usar `::` duas vezes.** Ele pode aparecer uma única vez em um endereço.
- **Usar um prefixo diferente de /64 em uma LAN.** O SLAAC exige /64.
- **Achar que o NAT é um firewall.** Adicione também um firewall stateful no IPv6, já que os hosts recebem endereços globais.
- **Esquecer que endereços link-local precisam de uma zona.** Em um host com várias interfaces, especifique a interface (`%7`, `%eth0`).
- **Desabilitar o IPv6 para "resolver" um problema.** Isso pode quebrar recursos e esconde a falha real. Faça o troubleshooting corretamente.
- **Faixas de filiais sobrepostas.** Mantenha um registro de gerenciamento de endereços IP (IPAM) de cada prefixo alocado.
:::

:::exam-lens Aplicar VLSM, NAT/PAT e regras de notação IPv6
- Identificar um tipo de endereço IPv6 pelo seu prefixo.
- Abreviar ou expandir corretamente um endereço IPv6.
- Explicar o SLAAC, o DHCPv6 e o papel dos Router Advertisements.
- Diferenciar NAT estático, NAT dinâmico e PAT.
- Sumarizar sub-redes contíguas e reconhecer dual stack, túnel e NAT64.

Pontos principais:

- O PAT permite que muitos hosts privados compartilhem um único endereço público, usando portas de origem diferentes.
- Sumarizar sub-redes contíguas resulta em tabelas de roteamento menores.
- O IPv6 tem endereços de 128 bits, não tem broadcast, e um /64 é a sub-rede normal.
- Link-local, unique local e unicast global são os tipos de endereço que você deve conhecer.
- Os hosts se configuram por SLAAC ou DHCPv6, e a Neighbor Discovery substitui o ARP.
:::
