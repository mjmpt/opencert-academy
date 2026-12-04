---
id: netp-l-2.1
exam: netplus
lang: pt-br
title: "Tecnologias de roteamento: estático, dinâmico e tipos de protocolo"
summary: "Como os roteadores constroem e usam a tabela de roteamento, e em que diferem as rotas estáticas, o RIP, o OSPF, o EIGRP e o BGP."
---


## Cenário

Uma empresa tem uma sede e três filiais. Cada roteador de filial tem uma rota padrão para a sede, e o roteador da sede tem uma rota estática para cada LAN de filial. Agora o negócio acrescenta uma quarta filial e um segundo link WAN. Depois que o novo link entra em operação, o tráfego para a filial 2 passa por um caminho pela filial 3, e um usuário reclama do acesso lento aos arquivos. As rotas estáticas não conseguem mais acompanhar a topologia. O engenheiro precisa escolher entre mais rotas estáticas e um protocolo de roteamento dinâmico, e depois escolher o protocolo certo.

## O que você precisa saber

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

## Como funciona na prática

Para a empresa, o engenheiro revisa a tabela de roteamento antes de decidir:

```
R-HQ# show ip route
S    10.2.0.0/24 [1/0] via 192.0.2.2
S    10.3.0.0/24 [1/0] via 192.0.2.6
C    10.1.0.0/24 is directly connected, GigabitEthernet0/1
S*   0.0.0.0/0 [1/0] via 198.51.100.1
```

Com um novo link, o engenheiro precisaria de várias rotas estáticas a mais em cada roteador, mais um plano para removê-las se um link cair. Em vez disso, o OSPF é habilitado nos cinco roteadores:

```
router ospf 1
 router-id 1.1.1.1
 network 10.1.0.0 0.0.0.255 area 0
 network 192.0.2.0 0.0.0.255 area 0
 passive-interface GigabitEthernet0/1
```

O `passive-interface` impede os Hellos na LAN dos usuários, mas a rede continua sendo anunciada. Depois da convergência, a tabela mostra as rotas aprendidas:

```
O    10.2.0.0/24 [110/20] via 192.0.2.2, 00:02:14, GigabitEthernet0/0
O    10.3.0.0/24 [110/30] via 192.0.2.6, 00:02:14, GigabitEthernet0/2
```

`O` marca as rotas OSPF, `110` é a distância administrativa e `20` o custo. O engenheiro corrige o caminho lento ajustando o custo da interface, para que o link direto tenha o total mais baixo. Em hosts e servidores Linux, verifica-se a mesma lógica:

```
$ ip route
default via 10.1.0.1 dev eth0
10.1.0.0/24 dev eth0 proto kernel scope link src 10.1.0.25
$ ip route get 10.3.0.15
10.3.0.15 via 10.1.0.1 dev eth0 src 10.1.0.25
```

Para uma rota padrão de backup para um ISP secundário, o engenheiro acrescenta uma rota estática flutuante com AD 250:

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

## Armadilhas comuns

- **Esquecer a rota de retorno.** Os pacotes chegam ao destino, mas as respostas não têm para onde ir.
- **Confundir AD e métrica.** A AD ranqueia origens; a métrica ranqueia caminhos.
- **Rotas estáticas apontando para o próximo salto errado.** O próximo salto precisa ser alcançável em uma rede diretamente conectada.
- **Prefixos sobrepostos ou não sumarizados.** A correspondência de prefixo mais longo escolhe a rota mais específica, o que pode atrair tráfego de forma inesperada.
- **Rodar protocolos de roteamento em portas de usuários.** Use interfaces passivas e autenticação para impedir vizinhos não autorizados.
- **Presumir que o RIP escala.** O limite de 15 saltos restringe o diâmetro da rede.

## Foco do exame

- Explicar a correspondência de prefixo mais longo, a rota padrão e as fontes da tabela de roteamento.
- Comparar roteamento estático e dinâmico e citar um uso para as rotas estáticas flutuantes.
- Classificar RIP, OSPF, EIGRP e BGP como vetor de distância, estado de enlace ou vetor de caminho, e como IGP ou EGP.
- Usar a distância administrativa e a métrica para prever a rota que será instalada.
- Identificar áreas OSPF e sistemas autônomos BGP em um cenário.

## Resumo

- Roteadores encaminham pela correspondência de prefixo mais longo e recorrem à rota padrão.
- Rotas estáticas são simples, mas não se adaptam; protocolos dinâmicos se adaptam, mas exigem projeto.
- O OSPF é um IGP de estado de enlace que usa custo; o BGP é um EGP de vetor de caminho entre sistemas autônomos.
- A distância administrativa escolhe o protocolo, e a métrica escolhe o caminho.
- Uma rota estática flutuante é um backup com distância mais alta.
