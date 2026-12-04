---
id: netp-l-1.1b
exam: netplus
lang: pt-br
title: "Modelo TCP/IP, encapsulamento e formato no fio"
summary: "Como os dados são empacotados ao descer pela pilha, como o modelo TCP/IP se mapeia no OSI, e o que os cabeçalhos de um quadro capturado contêm."
---


## Cenário

Um analista de segurança pergunta a um técnico júnior por que uma regra de firewall que bloqueia a "porta 445" também parece afetar um tráfego que o técnico achava ser "só IP". O técnico abre uma captura de pacotes e vê um quadro Ethernet contendo um pacote IPv4, que contém um segmento TCP, que carrega uma mensagem SMB. Para explicar o comportamento do firewall, o técnico precisa ler o aninhamento de fora para dentro. Esta lição mostra como esse aninhamento é construído e como o modelo TCP/IP se relaciona com as sete camadas do OSI.

## O que você precisa saber

### O modelo TCP/IP

O TCP/IP foi projetado antes de o OSI ser concluído, e é ele que a Internet usa. Costuma ser apresentado com quatro camadas (alguns livros dividem a inferior para chegar a cinco).

| Camada TCP/IP | Camadas OSI cobertas | Exemplos |
|---|---|---|
| Aplicação | 5, 6, 7 | HTTP, DNS, SMTP, SSH, DHCP |
| Transporte | 4 | TCP, UDP |
| Internet | 3 | IPv4, IPv6, ICMP |
| Enlace (acesso à rede) | 1, 2 | Ethernet, Wi-Fi, ARP |

Quando uma questão diz "camada Internet", ela se refere à Camada 3 do OSI. Quando diz "camada de enlace", refere-se às Camadas 1 e 2 juntas.

### Encapsulamento

Quando uma aplicação envia dados, cada camada adiciona o próprio cabeçalho (e às vezes um trailer) em volta do que recebeu da camada de cima. Isso é o encapsulamento.

1. A aplicação produz os dados, por exemplo uma requisição HTTP.
2. O TCP adiciona um cabeçalho com as portas de origem e destino, um número de sequência, um número de confirmação, flags e janela. Os dados mais o cabeçalho TCP formam um **segmento**.
3. O IP adiciona um cabeçalho com os endereços IP de origem e destino, TTL e número do protocolo. O resultado é um **pacote**.
4. A Ethernet adiciona um cabeçalho com os MACs de destino e origem e um EtherType, e um trailer com a Frame Check Sequence. O resultado é um **quadro**.
5. A camada física envia o quadro como **bits**.

O receptor faz o processo inverso (desencapsulamento): verifica a FCS, remove o cabeçalho Ethernet, lê o cabeçalho IP, remove-o, lê o cabeçalho TCP e entrega os dados à aplicação na porta correta.

### Os cabeçalhos que importam

**Quadro Ethernet II**

| Campo | Tamanho | Finalidade |
|---|---|---|
| MAC de destino | 6 bytes | Próximo salto no enlace local |
| MAC de origem | 6 bytes | Remetente deste quadro |
| EtherType | 2 bytes | Tipo de payload: 0x0800 IPv4, 0x86DD IPv6, 0x0806 ARP |
| Payload | 46 a 1500 bytes | O pacote |
| FCS | 4 bytes | Detecta corrupção |

O payload máximo da Ethernet padrão é de 1500 bytes. Esse valor é o Maximum Transmission Unit (MTU).

O **cabeçalho IPv4** (RFC 791) tem no mínimo 20 bytes. Campos que você deve reconhecer: versão, tamanho do cabeçalho, DSCP/ECN (prioridade), tamanho total, identificação, flags e deslocamento de fragmento (usado quando um pacote é dividido), TTL, protocolo (1 ICMP, 6 TCP, 17 UDP), checksum do cabeçalho, endereço de origem e de destino.

O **cabeçalho TCP** (RFC 9293) tem no mínimo 20 bytes: porta de origem, porta de destino, número de sequência, número de confirmação, flags (SYN, ACK, FIN, RST, PSH, URG), tamanho da janela e checksum. O **UDP** (RFC 768) tem apenas 8 bytes: porta de origem, porta de destino, tamanho e checksum.

### Endereços MAC mudam a cada salto, endereços IP não

Quando um host envia um pacote para um destino em outra rede, o endereço IP de destino permanece o mesmo em todo o caminho. O MAC de destino muda em cada roteador: o host endereça o quadro ao MAC do gateway padrão, o gateway o reempacota para o próximo enlace, e assim por diante. Por isso um switch só precisa aprender os MACs locais, e um roteador só precisa conhecer as redes.

### Fragmentação e MTU

Se um pacote for maior que o MTU do enlace, o IPv4 pode fragmentá-lo (a RFC 791 define o deslocamento de fragmento e a flag "don't fragment"). No IPv6, roteadores não podem fragmentar; o remetente precisa dimensionar os pacotes pelo path MTU. Túneis como VPNs adicionam cabeçalhos, e por isso o MTU efetivo diminui. Um sintoma comum de MTU grande demais é que pings pequenos funcionam, mas transferências de arquivos grandes travam.

### O handshake de três vias

O TCP inicia uma conexão com SYN, SYN-ACK, ACK. O cliente envia um SYN com um número de sequência inicial. O servidor responde com SYN-ACK. O cliente envia ACK e os dados podem fluir. O encerramento da conexão usa FIN e ACK de cada lado, e um RST encerra a conexão de forma abrupta. O UDP não tem handshake.

## Como funciona na prática

Veja uma captura simplificada de um cliente abrindo uma página web, no formato que uma ferramenta como o `tcpdump` mostra:

```
10:02:11.104 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [S],  seq 1000, win 64240, length 0
10:02:11.131 IP 93.184.216.34.443 > 192.168.1.50.51514: Flags [S.], seq 7000, ack 1001, win 65535, length 0
10:02:11.131 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [.],  ack 7001, win 64240, length 0
```

Lendo: o cliente usa uma porta de origem efêmera (51514) e a porta de destino conhecida 443. `[S]` é SYN, `[S.]` é SYN-ACK e `[.]` é ACK. O número de ACK do cliente é o número de sequência do servidor mais um.

Para ver o encapsulamento em um host Windows, você pode usar `pktmon`, ou, no Wireshark, expandir a árvore do pacote. Ela lista Frame, Ethernet II, Internet Protocol Version 4, Transmission Control Protocol e, depois, o protocolo da aplicação, exatamente na ordem do encapsulamento.

Para verificar o MTU no caminho, use um ping com não fragmentação. No Windows, o payload é 28 bytes menor que o MTU (20 de IP mais 8 de ICMP):

```
C:\> ping -f -l 1472 www.example.com
Pinging www.example.com [93.184.216.34] with 1472 bytes of data:
Reply from 93.184.216.34: bytes=1472 time=24ms TTL=56
C:\> ping -f -l 1473 www.example.com
Packet needs to be fragmented but DF set.
```

Logo, o MTU do caminho é 1500 (1472 + 28). No Linux, o equivalente é `ping -M do -s 1472 www.example.com`.

### OSI versus TCP/IP, em resumo

| Pergunta | OSI | TCP/IP |
|---|---|---|
| Camadas | 7 | 4 (ou 5) |
| Origem | Modelo de referência da ISO | Protocolos da Internet em uso |
| Sessão e apresentação | Camadas separadas | Parte da aplicação |
| Usado para | Ensino e nomenclatura de camadas | Conjunto de protocolos em operação |

## Armadilhas comuns

- **Esperar que o MAC de destino seja o do host final.** Para hosts remotos, o MAC do quadro é o do gateway.
- **Esquecer o overhead dos cabeçalhos.** Com MTU de 1500 bytes e cabeçalhos de 20 bytes, sobram 1480 para o payload IP e 1460 para dados TCP. Cabeçalhos de VPN e túneis reduzem esse valor ainda mais.
- **Chamar toda unidade de pacote.** A prova pode pedir especificamente "segmento", "quadro" ou "datagrama".
- **Achar que o UDP não serve para nada.** DNS, DHCP, voz, NTP e streaming dependem dele. É rápido, e a aplicação trata as perdas.
- **Ler o número de ACK como o último byte recebido.** Ele é o próximo byte que o receptor espera.
- **Bloquear ICMP em todo lugar.** Bloquear as mensagens ICMP "fragmentation needed" quebra o path MTU discovery e causa travamentos.

## Foco do exame

- Mapear as camadas OSI nas quatro camadas do TCP/IP.
- Descrever o encapsulamento e nomear a PDU em cada etapa.
- Identificar em qual campo do cabeçalho ficam as informações de MAC, IP e porta, e quais delas mudam salto a salto.
- Explicar o handshake de três vias do TCP e a diferença em relação ao UDP.
- Reconhecer um problema de MTU a partir dos sintomas.

## Resumo

- O TCP/IP tem as camadas Aplicação, Transporte, Internet e Enlace, que agrupam as sete camadas do OSI.
- Os dados são empacotados como segmento, pacote, quadro e bits na descida, e desempacotados na subida.
- Os endereços MAC são reescritos a cada salto de roteador, enquanto os endereços IP permanecem os mesmos de ponta a ponta.
- O MTU padrão da Ethernet é de 1500 bytes, e túneis e VPNs reduzem o tamanho útil.
- O TCP usa SYN, SYN-ACK, ACK para iniciar; o UDP não tem handshake e usa apenas um cabeçalho de 8 bytes.
