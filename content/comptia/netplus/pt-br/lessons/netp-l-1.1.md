---
id: netp-l-1.1
exam: netplus
lang: pt-br
title: "O modelo OSI, camada por camada"
summary: "O que cada uma das sete camadas faz, quais dispositivos e protocolos ficam em cada uma, e como usar o modelo para localizar uma falha."
---


## Cenário

Às 09:10, um escritório filial informa que "a internet caiu". A central de suporte tem três relatos para separar. Um usuário não vê a luz de link no notebook. Outro consegue abrir `https://10.20.0.5`, mas não consegue abrir `https://intranet`. Um terceiro consegue fazer ping no gateway, mas uma aplicação web dá timeout. São três sintomas diferentes, em três camadas diferentes. O modelo de referência Open Systems Interconnection (OSI) dá à equipe um vocabulário comum para dizer "isso é um problema da Camada 1" ou "parece Camada 7" e passar para a ferramenta certa em menos de um minuto.

## O que você precisa saber

### Por que existe um modelo em camadas

Uma rede precisa movimentar bits por cobre, fibra ou rádio, endereçar dispositivos, escolher caminhos, entregar dados com confiabilidade e apresentá-los a uma aplicação. Nenhum software isolado faz tudo isso. O modelo OSI divide o trabalho em sete camadas. Cada camada conversa com a camada acima e com a abaixo, e também com a mesma camada do outro host. Uma camada só precisa conhecer a interface com seus vizinhos. Por isso, você pode trocar Wi-Fi por Ethernet nas Camadas 1 e 2 sem mudar o navegador na Camada 7.

O modelo é uma referência de ensino e de troubleshooting. Pilhas reais, como a TCP/IP, não seguem o modelo à risca, mas a prova e todos os fabricantes continuam usando os números de camada do OSI.

### As sete camadas

| Camada | Nome | Função | Unidade de dados (PDU) | Exemplos típicos |
|---|---|---|---|---|
| 7 | Aplicação | Serviços de rede usados pelas aplicações | Dados | HTTP, DNS, SMTP, SSH |
| 6 | Apresentação | Codificação, compressão, formato de criptografia | Dados | Formatação TLS, JPEG, ASCII/Unicode |
| 5 | Sessão | Abrir, manter e encerrar diálogos | Dados | RPC, sessões NetBIOS, sessões SQL |
| 4 | Transporte | Entrega fim a fim, portas, confiabilidade | Segmento (TCP) / Datagrama (UDP) | TCP, UDP |
| 3 | Rede | Endereçamento lógico e roteamento | Pacote | IPv4, IPv6, ICMP, roteadores |
| 2 | Enlace de dados | Entrega local por endereço MAC, enquadramento, detecção de erros | Quadro | Ethernet, 802.11, switches, ARP |
| 1 | Física | Sinais no meio físico | Bits | Cabos, fibra, rádio, hubs, conectores |

Um recurso de memorização, de baixo para cima, é "Please Do Not Throw Sausage Pizza Away". De cima para baixo, você pode usar "All People Seem To Need Data Processing". Use o que fizer sentido para você, mas saiba dizer os números além dos nomes.

### Camada 1: Física

A Camada 1 define tensões, pulsos de luz, frequências de rádio, pinagem, conectores e comprimentos de cabo. Ela não entende endereços nem dados. Hubs, repetidores, conversores de mídia, patch panels e a cablagem são Camada 1. As falhas aqui são as mais básicas: um cabo desconectado, uma fibra dobrada além do limite, uma porta sem energia. O sintoma quase sempre é "sem link".

### Camada 2: Enlace de dados

A Camada 2 move quadros entre dispositivos da mesma rede local. Ela usa endereços Media Access Control (MAC), com 48 bits escritos como `00:1A:2B:3C:4D:5E`. Ethernet (IEEE 802.3) e Wi-Fi (IEEE 802.11) funcionam aqui. A Camada 2 adiciona um cabeçalho com os MACs de origem e destino e um trailer com a Frame Check Sequence (FCS), usada para detectar corrupção. Switches e pontes são dispositivos de Camada 2. O Address Resolution Protocol (ARP, RFC 826) conecta a Camada 3 à Camada 2: ele pergunta "quem tem 192.168.1.1?" e aprende o endereço MAC que responde.

A camada de enlace de dados costuma ser dividida em duas subcamadas: Logical Link Control (LLC), voltada para a camada de rede, e Media Access Control (MAC), voltada para o meio físico.

### Camada 3: Rede

A Camada 3 dá a cada host um endereço lógico e escolhe um caminho entre muitas redes. IPv4 (RFC 791) e IPv6 usam endereços que podem ser agregados em redes. Roteadores encaminham pacotes entre redes usando uma tabela de roteamento. O ICMP, protocolo por trás de `ping` e `traceroute`, também fica aqui. Switches multicamada que roteiam são dispositivos de Camada 3.

### Camada 4: Transporte

A Camada 4 entrega dados entre aplicações em dois hosts. Os números de porta identificam a aplicação. O TCP (RFC 9293) é orientado à conexão: usa um handshake de três vias, números de sequência, confirmações, retransmissão e controle de fluxo. O UDP não é orientado à conexão e é leve, usado em consultas DNS, voz e vídeo. Um firewall que filtra por porta trabalha na Camada 4.

### Camadas 5, 6 e 7

A Camada 5 estabelece, mantém e encerra sessões, incluindo os pontos de verificação. A Camada 6 traduz entre o formato de dados da aplicação e o que vai pelo meio físico: codificação de caracteres, compressão e o formato de criptografia (por exemplo, o formato de registro TLS). A Camada 7 é onde os serviços de rede encontram o software do usuário: HTTP para a web, SMTP para e-mail, DNS para nomes, SSH para shells remotos. Camada 7 não significa "a aplicação em si"; significa o protocolo que a aplicação usa para se comunicar pela rede.

Na prática, as três camadas superiores costumam ser tratadas como um único bloco. A prova ainda espera que você posicione os protocolos, então lembre que o TLS normalmente é descrito na Camada 6 (às vezes na 5), e que DNS e HTTP são Camada 7.

### Comunicação entre pares e a PDU

Uma camada do remetente monta uma protocol data unit (PDU), e a camada correspondente do destinatário a lê. A PDU da Camada 4 é um segmento (TCP) ou um datagrama (UDP); na Camada 3 é um pacote; na Camada 2, um quadro; na Camada 1, bits. A próxima lição mostra como os cabeçalhos são adicionados e removidos (encapsulamento e desencapsulamento).

## Como funciona na prática

Use o modelo como uma checklist de baixo para cima. Comece pelo escritório filial do cenário.

1. **Usuário 1: sem luz de link.** Verifique a Camada 1. Troque o cabo de rede, teste outra tomada de parede, observe o LED da porta do switch. Um cabo trocado restabelece o link.
2. **Usuário 2: `https://10.20.0.5` funciona, `https://intranet` não.** O caminho IP (Camadas 1 a 4) claramente funciona, porque a página carrega pelo endereço. A falha está na resolução de nomes, na Camada 7. Confirme com:

```
C:\> nslookup intranet
Server:  UnKnown
Address:  10.20.0.2

*** UnKnown can't find intranet: Non-existent domain
```

O servidor DNS interno não tem o registro, ou o cliente está com o sufixo DNS errado. A correção é um registro DNS, não um cabo.

3. **Usuário 3: faz ping no gateway, mas a aplicação web dá timeout.** As Camadas 1 a 3 funcionam até o gateway. Teste a porta de transporte diretamente:

```
PS C:\> Test-NetConnection app.example.internal -Port 443
ComputerName     : app.example.internal
RemoteAddress    : 10.30.4.20
RemotePort       : 443
TcpTestSucceeded : False
```

`TcpTestSucceeded : False` aponta para a Camada 4: uma regra de firewall ou um serviço que não está escutando. Você separou os três chamados em três camadas sem chutar.

Um segundo hábito é identificar a camada pela ferramenta que informa o erro. "Destination host unreachable" vindo de um roteador local é Camada 3. "Connection refused" significa um reset na Camada 4, enviado por um host sem listener. Um HTTP 503 é Camada 7, e a rede está funcionando bem o suficiente para entregar um erro do servidor.

### Dispositivos por camada

| Dispositivo | Camada | Decide com base em |
|---|---|---|
| Hub, repetidor, conversor de mídia | 1 | Nada (copia o sinal) |
| Ponte, switch de Camada 2, ponto de acesso wireless | 2 | MAC de destino |
| Roteador, switch de Camada 3 | 3 | IP de destino |
| Firewall stateful, balanceador de carga (por porta) | 4 | IP e porta |
| Proxy, web application firewall, filtro de conteúdo | 7 | URL, cabeçalhos, conteúdo |

## Armadilhas comuns

- **Confundir o modelo OSI com o modelo TCP/IP.** O OSI tem sete camadas; o TCP/IP tem quatro ou cinco. Na prova, "Camada 3" sempre significa a numeração OSI.
- **Colocar um switch na Camada 3.** Um switch básico encaminha por endereços MAC e é Camada 2. Só um switch multicamada (Camada 3) roteia.
- **Tratar "a aplicação" como Camada 7.** O navegador não é a Camada 7. A Camada 7 é o protocolo HTTP que ele fala.
- **Pular a Camada 1.** Uma parcela grande das falhas reais é de cabos, SFPs e energia. Verifique o caminho físico antes de mudar a configuração.
- **Misturar os nomes das PDUs.** Um segmento TCP fica dentro de um pacote IP, que fica dentro de um quadro Ethernet. Não chame tudo de pacote quando a questão pede a unidade da Camada 2.
- **Culpar a rede por um erro da Camada 7.** Se você recebe um código de erro HTTP, os pacotes estão circulando. Olhe o servidor ou a aplicação.

## Foco do exame

- Saiba o número de cada camada, sua função e sua PDU.
- Posicione um dispositivo (hub, switch, roteador, firewall, proxy) ou um protocolo (ARP, IP, ICMP, TCP, UDP, TLS, HTTP) na camada correta.
- A partir de um sintoma, decida qual camada é a mais provável para a falha.
- Diferencie um endereço MAC (Camada 2) de um endereço IP (Camada 3) e de uma porta (Camada 4).
- Saiba que o encapsulamento desce pela pilha no remetente, e o desencapsulamento sobe no destinatário.

## Resumo

- O OSI tem sete camadas: Física, Enlace de dados, Rede, Transporte, Sessão, Apresentação, Aplicação.
- A Camada 1 trata sinais, a Camada 2 trata quadros locais e endereços MAC, a Camada 3 trata endereçamento e roteamento IP, a Camada 4 trata portas e confiabilidade.
- As PDUs são bits, quadros, pacotes, segmentos ou datagramas, e depois os dados.
- Hubs são Camada 1, switches Camada 2, roteadores Camada 3, e proxies e web firewalls Camada 7.
- Faça o troubleshooting de baixo para cima ou pelo sintoma, e deixe a mensagem de erro indicar a camada.
