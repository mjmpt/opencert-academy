---
id: netp-l-2.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: pt-br
title: "Tecnologias de roteamento: estático, dinâmico e tipos de protocolo"
summary: "Como os roteadores constroem e usam a tabela de roteamento, e em que diferem as rotas estáticas, o RIP, o OSPF, o EIGRP e o BGP."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["link-state"]
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-11-23
    expect: ["autonomous system"]
  - url: https://www.rfc-editor.org/rfc/rfc2453
    title: "RFC 2453, RIP Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["distance vector"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Queda de rota estática padrão para tráfego no ISP de backup
Uma empresa tem uma sede e três filiais. Cada roteador de filial tem uma rota padrão para a sede, e o roteador da sede tem uma rota estática para cada LAN de filial. Agora o negócio acrescenta uma quarta filial e um segundo link WAN. Depois que o novo link entra em operação, o tráfego para a filial 2 passa por um caminho pela filial 3, e um usuário reclama do acesso lento aos arquivos. As rotas estáticas não conseguem mais acompanhar a topologia. O engenheiro precisa escolher entre mais rotas estáticas e um protocolo de roteamento dinâmico, e depois escolher o protocolo certo.
:::

## Comparar roteamento estático, vetor de distância, estado de enlace e vetor de caminho

### Como um roteador decide

Um roteador encaminha cada pacote consultando o destino na sua **tabela de roteamento**. A tabela é formada por três fontes: redes diretamente conectadas, rotas estáticas e rotas aprendidas dinamicamente. Para cada destino, o roteador escolhe a **correspondência de prefixo mais longo** (a rota mais específica). Se nada corresponder, ele usa a **rota padrão** `0.0.0.0/0`, ou descarta o pacote e envia um ICMP "destination unreachable".

Uma entrada da tabela de roteamento contém o prefixo, o próximo salto (ou a interface de saída), a métrica e a origem (distância administrativa).

### Roteamento estático

O administrador digita cada rota manualmente.

- **Vantagens**: simples, previsível, sem overhead de protocolo, seguro.
- **Desvantagens**: não se adapta a falhas, fica difícil de manter, sujeito a erros.
- **Uso**: redes stub com uma única saída, uma rota padrão para um ISP, uma rota de backup (**rota estática flutuante**) com distância administrativa mais alta, que só aparece quando a principal desaparece.

### Roteamento dinâmico

Os roteadores trocam informações e calculam os caminhos automaticamente. Os protocolos diferem na forma como aprendem e no que medem.

| Protocolo | Tipo | Escopo | Métrica | Observações |
|---|---|---|---|---|
| RIP v2 | Vetor de distância | IGP | Contagem de saltos (máximo 15) | Convergência lenta, redes pequenas, UDP 520 |
| OSPF | Estado de enlace | IGP | Custo (baseado na banda) | Padrão aberto, áreas, convergência rápida, protocolo IP 89 |
| EIGRP | Vetor de distância avançado | IGP | Composta de banda e atraso | Originalmente Cisco, hoje documentado |
| IS-IS | Estado de enlace | IGP | Métrica | Usado em grandes redes de provedores |
| BGP | Vetor de caminho | EGP | Atributos de caminho e política | Roteamento da Internet entre sistemas autônomos, TCP 179 |

- Um **Interior Gateway Protocol (IGP)** roda dentro do sistema autônomo de uma organização. Um **Exterior Gateway Protocol (EGP)**, que na prática significa BGP, conecta sistemas autônomos.
- Protocolos de **vetor de distância** aprendem rotas a partir das tabelas dos vizinhos e conhecem apenas a distância e a direção. Protocolos de **estado de enlace** (OSPF) inundam a topologia para que cada roteador construa um mapa completo e execute o algoritmo do caminho mais curto primeiro (RFC 2328). O **vetor de caminho** (BGP, RFC 4271) carrega a lista de sistemas autônomos que uma rota atravessou, o que evita loops e permite políticas.
- **Convergência** é o tempo que todos os roteadores levam para concordar depois de uma mudança. Estado de enlace e BGP, com ajustes, convergem mais rápido que o RIP clássico.

### Distância administrativa

Quando dois protocolos oferecem uma rota para o mesmo prefixo, vence a menor distância administrativa (AD). Estes são valores típicos padrão em plataformas comuns:

| Origem | AD |
|---|---|
| Conectada | 0 |
| Estática | 1 |
| eBGP | 20 |
| EIGRP | 90 |
| OSPF | 110 |
| IS-IS | 115 |
| RIP | 120 |
| iBGP | 200 |

Os valores variam conforme o fabricante, mas a ordem é o que a prova espera.

### Métrica versus distância

A AD escolhe entre **origens**. A métrica escolhe entre **caminhos** dentro de um mesmo protocolo. Se as métricas empatarem, os roteadores podem balancear a carga entre rotas de **multicaminho de custo igual (ECMP)**.

### Essenciais do OSPF

Os roteadores OSPF formam relações de vizinhança em um link usando pacotes Hello (multicast `224.0.0.5`) e depois trocam anúncios de estado de enlace. Redes grandes são divididas em **áreas** em torno de uma **área de backbone 0**. Em segmentos multiacesso, um roteador designado e um de backup são eleitos para reduzir a inundação.

### Essenciais do BGP

O BGP faz peering pela porta TCP 179. O **eBGP** conecta sistemas autônomos diferentes, e o **iBGP** funciona dentro de um mesmo sistema. A política usa atributos como o tamanho do AS path e a local preference. Pequenas empresas usam o BGP principalmente para se conectar a dois ISPs (multihoming) ou a um provedor de nuvem.

```oca-walkthrough
{
  "id": "netp-l-2-1-route-selection",
  "mode": "flow",
  "platform": "Mecanismo de encaminhamento IPv4",
  "title": "Como o roteador escolhe a rota vencedora",
  "caption": "Prefixo mais longo vence distância administrativa, que vence métrica de protocolo.",
  "trademark": "Diagrama ilustrativo alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "nodes": [
    {
      "id": "lpm",
      "label": "1. Prefixo mais longo",
      "sub": "/24 vence /16"
    },
    {
      "id": "ad",
      "label": "2. Distância admin (AD)",
      "sub": "Menor valor vence"
    },
    {
      "id": "metric",
      "label": "3. Métrica",
      "sub": "Custo / saltos"
    },
    {
      "id": "fwd",
      "label": "4. Encaminhar pacote",
      "sub": "Próximo salto"
    }
  ],
  "steps": [
    {
      "label": "1. Comparar tamanho do prefixo",
      "note": "Uma rota /24 sempre vence uma /16 para destinos compatíveis.",
      "activeNodes": [
        "lpm"
      ]
    },
    {
      "label": "2. Desempatar pela AD",
      "note": "Com prefixos iguais, Static (AD 1) vence OSPF (AD 110) e RIP (AD 120).",
      "activeNodes": [
        "ad"
      ]
    },
    {
      "label": "3. Desempatar pela métrica",
      "note": "No mesmo protocolo vence a menor métrica.",
      "activeNodes": [
        "metric"
      ]
    },
    {
      "label": "4. Instalar e encaminhar",
      "note": "A rota vencedora entra na FIB e encaminha pacotes.",
      "activeNodes": [
        "fwd"
      ]
    }
  ]
}
```

## Acompanhar a seleção de rotas pela correspondência de prefixo mais longo e pela AD

Na empresa, o engenheiro revisa a tabela de roteamento antes de tomar uma decisão:

```
R-HQ# show ip route
S    10.2.0.0/24 [1/0] via 192.0.2.2
S    10.3.0.0/24 [1/0] via 192.0.2.6
C    10.1.0.0/24 is directly connected, GigabitEthernet0/1
S*   0.0.0.0/0 [1/0] via 198.51.100.1
```

Com um novo link, o engenheiro precisaria de várias outras rotas estáticas em cada roteador, além de um plano para removê-las se um link falhasse. Em vez disso, o OSPF é habilitado nos cinco roteadores:

```
router ospf 1
 router-id 1.1.1.1
 network 10.1.0.0 0.0.0.255 area 0
 network 192.0.2.0 0.0.0.255 area 0
 passive-interface GigabitEthernet0/1
```

`passive-interface` interrompe os pacotes Hello na LAN dos usuários, mas continua anunciando a rede. Após a convergência, a tabela mostra as rotas aprendidas:

```
O    10.2.0.0/24 [110/20] via 192.0.2.2, 00:02:14, GigabitEthernet0/0
O    10.3.0.0/24 [110/30] via 192.0.2.6, 00:02:14, GigabitEthernet0/2
```

`O` identifica rotas OSPF, `110` é a distância administrativa e `20` é o custo. O engenheiro corrige o caminho lento definindo o custo da interface para que o link direto tenha um total menor. Em hosts e servidores Linux, a mesma lógica pode ser verificada:

```
$ ip route
default via 10.1.0.1 dev eth0
10.1.0.0/24 dev eth0 proto kernel scope link src 10.1.0.25
$ ip route get 10.3.0.15
10.3.0.15 via 10.1.0.1 dev eth0 src 10.1.0.25
```

Para uma rota padrão de backup para um ISP secundário, o engenheiro adiciona uma rota estática flutuante com AD 250:

```
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

Ela fica fora da tabela enquanto a rota principal (AD 1 ou aprendida via BGP) existir, e assume automaticamente se essa rota desaparecer.

### Escolhendo um método de roteamento

| Situação | Escolha |
|---|---|
| Saída única, site stub | Rota padrão estática |
| Caminho de backup para uma rota estática | Rota estática flutuante |
| Vários sites, fabricantes misturados | OSPF |
| Muito pequena, legada | RIP v2 |
| Conexão com ISPs ou nuvem, aplicação de política | BGP |

Se um vizinho OSPF não chegar a FULL, revise IDs de área, autenticação e timers hello/dead.

:::predict Um roteador aprende `10.10.0.0/16` via OSPF e `10.10.4.0/24` via RIP. Qual rota vence para `10.10.4.55`?
A rota `/24` do RIP vence porque o prefixo mais longo sempre tem prioridade sobre a distância administrativa.
:::

:::warning Evitar avaliar distância administrativa antes do tamanho do prefixo
- **Esquecer a rota de retorno.** Os pacotes chegam ao destino, mas as respostas não têm para onde ir.
- **Confundir AD e métrica.** A AD ranqueia origens; a métrica ranqueia caminhos.
- **Rotas estáticas apontando para o próximo salto errado.** O próximo salto precisa ser alcançável em uma rede diretamente conectada.
- **Prefixos sobrepostos ou não sumarizados.** A correspondência de prefixo mais longo escolhe a rota mais específica, o que pode atrair tráfego de forma inesperada.
- **Rodar protocolos de roteamento em portas de usuários.** Use interfaces passivas e autenticação para impedir vizinhos não autorizados.
- **Presumir que o RIP escala.** O limite de 15 saltos restringe o diâmetro da rede.
:::

:::exam-lens Distinguir famílias de protocolos dinâmicos, métricas e regras de seleção
- Explicar a correspondência de prefixo mais longo, a rota padrão e as fontes da tabela de roteamento.
- Comparar roteamento estático e dinâmico e citar um uso para as rotas estáticas flutuantes.
- Classificar RIP, OSPF, EIGRP e BGP como vetor de distância, estado de enlace ou vetor de caminho, e como IGP ou EGP.
- Usar a distância administrativa e a métrica para prever a rota que será instalada.
- Identificar áreas OSPF e sistemas autônomos BGP em um cenário.

Pontos principais:

- Roteadores encaminham pela correspondência de prefixo mais longo e recorrem à rota padrão.
- Rotas estáticas são simples, mas não se adaptam; protocolos dinâmicos se adaptam, mas exigem projeto.
- O OSPF é um IGP de estado de enlace que usa custo; o BGP é um EGP de vetor de caminho entre sistemas autônomos.
- A distância administrativa escolhe o protocolo, e a métrica escolhe o caminho.
- Uma rota estática flutuante é um backup com distância mais alta.
:::
