---
id: netp-l-5.5
exam: netplus
lang: pt-br
title: "Ferramentas e comandos de solução de problemas de rede"
summary: "Qual ferramenta usar para cada problema: ping, traceroute, nslookup e dig, ipconfig e ip, arp, netstat e ss, tcpdump e Wireshark, nmap, iperf, analisadores de Wi-Fi, ferramentas de cabo e de espectro, e comandos show dos dispositivos."
---

## Cenário

Uma nova técnica júnior de redes entra em um provedor de serviços gerenciados. Na primeira semana, ela recebe chamados como "servidor lento", "não consigo alcançar o site do parceiro", "a porta 443 está aberta no novo firewall?" e "o Wi-Fi cai no armazém". Ela conhece os nomes dos comandos, mas não sabe qual deles responde a cada pergunta. Seu mentor lhe dá uma regra: primeiro nomeie a pergunta, depois escolha a ferramenta que responde exatamente a ela. Esta lição é esse conjunto de ferramentas.

## O que você precisa saber

### Ferramentas de linha de comando

| Pergunta | Windows | Linux / macOS |
|---|---|---|
| Qual é o meu endereço, máscara, gateway, DNS? | `ipconfig /all` | `ip addr`, `ip route`, `resolvectl status` (ou `ifconfig` em sistemas mais antigos) |
| Consigo alcançar aquele host? | `ping` | `ping` |
| Por qual caminho os pacotes passam, e onde param? | `tracert`, `pathping` (acrescenta a perda em cada salto) | `traceroute`, `mtr` |
| O nome resolve, e para qual endereço? | `nslookup` | `dig`, `nslookup`, `host` |
| Qual MAC está atrás daquele IP no meu segmento? | `arp -a` | `ip neigh` |
| Quais conexões e portas em escuta este host tem? | `netstat -ano` | `ss -tulpn`, `netstat` |
| Uma porta TCP está aberta em um host remoto? | `Test-NetConnection host -Port 443` | `nc -zv host 443`, `nmap -p 443 host` |
| Qual é o nome e o MAC do meu host? | `hostname`, `getmac` | `hostname`, `ip link` |
| Liberar ou renovar o DHCP, limpar o cache de DNS | `ipconfig /release`, `/renew`, `/flushdns` | `dhclient`, `resolvectl flush-caches` |

### Ferramentas de análise e de descoberta

- **Analisadores de protocolo** (Wireshark, tcpdump) capturam e decodificam pacotes: handshakes TCP, retransmissões, respostas DNS, erros de TLS. Use filtros de exibição como `tcp.analysis.retransmission` ou `dns`.
- **Scanners de porta** (nmap) encontram portas abertas e serviços; use-os somente em sistemas que você está autorizado a examinar.
- **Testadores de throughput** (iperf3) medem a largura de banda real entre duas pontas.
- **Analisadores de Wi-Fi** mostram SSIDs, canais, intensidade do sinal e interferência; **analisadores de espectro** mostram interferências que não são Wi-Fi.
- **Testadores de velocidade de banda larga** medem o throughput da Internet, mas os resultados dependem do servidor de teste.
- **Coletores NetFlow/IPFIX**, **monitores SNMP** e **servidores syslog** para histórico (veja a lição sobre monitoramento).

### Ferramentas de hardware

Testador e certificador de cabos, gerador de tom e sonda, TDR e OTDR, medidor de luz, escopo de inspeção de fibra, plugues de loopback, multímetro, e crimpadores e ferramentas de punch-down para reparos (veja a lição sobre cabeamento).

### Comandos dos dispositivos de rede

A maioria dos switches e roteadores tem comandos "show" semelhantes. Os nomes variam conforme o fabricante, mas os comuns em CLIs no estilo Cisco são:

| Comando | Mostra |
|---|---|
| `show interfaces` / `show interfaces status` | Estado do link, velocidade, duplex, erros |
| `show ip interface brief` | Endereços das interfaces e estado up/down |
| `show mac address-table` | Qual MAC está em qual porta |
| `show vlan brief`, `show interfaces trunk` | Participação em VLANs e trunks |
| `show ip route` | Tabela de roteamento |
| `show arp` | Mapeamentos IP para MAC |
| `show cdp neighbors` / `show lldp neighbors` | Dispositivos conectados diretamente |
| `show spanning-tree` | Bridge raiz, papéis e estados das portas |
| `show logging` | Eventos recentes |
| `show power inline` | Estado do PoE |
| `show running-config` | Configuração atual |

**LLDP** (IEEE 802.1AB) e **CDP** (Cisco) permitem que os dispositivos anunciem seu nome, sua porta e seus recursos aos vizinhos, o que ajuda a descobrir para onde vai um cabo.

### Criando o hábito

Mantenha uma lista pessoal dos comandos que você mais usa, com exemplos de saída de uma rede saudável. Saber como é a saída normal de um `traceroute`, de um `show interfaces` ou de um `ss` na sua própria rede é o que permite identificar rapidamente a linha anormal durante um incidente.

## Como funciona na prática

Os primeiros chamados da técnica júnior, resolvidos com a ferramenta certa:

1. **"Não consigo alcançar o site do parceiro"**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

O caminho para depois do roteador do provedor. O `pathping` confirma 100 por cento de perda no salto 4. Ela abre um chamado com o provedor, com o traceroute anexado.

2. **"A porta 443 está aberta no novo firewall?"**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

Resolvido em um único comando, sem achismos.

3. **"Servidor lento"**: no servidor Linux, `ss -tn state established | wc -l` mostra 4.800 conexões, e `ss -tnp` mostra que a maioria pertence a um único IP de cliente. Uma captura no Wireshark mostra o cliente repetindo em loop apertado uma chamada de API que falhou. A equipe de aplicação corrige o cliente.
4. **"O Wi-Fi cai no armazém"**: um analisador de Wi-Fi mostra sinal de -80 dBm perto das estantes e um AP do vizinho no mesmo canal. O chamado vai para a equipe de redes sem fio com capturas de tela.
5. **"Em qual porta está a impressora de etiquetas?"**: a partir do endereço MAC da impressora (na página de configuração dela), o `show mac address-table address 0011.2233.4455` mostra `Gi1/0/17`, e o `show lldp neighbors` confirma o caminho do uplink.

## Armadilhas comuns

- **Usar o ping como único teste.** O ICMP pode estar bloqueado ou ser tratado de forma diferente da aplicação. Teste a porta real.
- **Ler timeouts do traceroute como falhas.** Alguns roteadores não respondem às sondas do traceroute, mas encaminham o tráfego. Observe onde o caminho realmente para.
- **Fazer varreduras sem permissão.** Varreduras de porta podem violar a política interna ou a lei. Obtenha autorização.
- **Capturar na interface errada ou sem SPAN.** Você vê apenas parte do tráfego.
- **Testes de velocidade com um servidor aleatório.** Os resultados variam; use o iperf3 entre as suas próprias pontas para números reais.
- **Não salvar as saídas.** Cole as saídas dos comandos no chamado; elas são a evidência.
- **Executar comandos no dispositivo errado.** Em um incidente movimentado, é fácil digitar na janela SSH errada. Configure nomes de host e prompts descritivos em todos os dispositivos, e confira o prompt antes de executar qualquer coisa que altere o estado, como zerar contadores ou desligar interfaces.

## Foco do exame

- Escolha o comando certo para cada pergunta: ipconfig ou ip, ping, tracert ou traceroute, pathping ou mtr, nslookup ou dig, arp, netstat ou ss.
- Escolha ferramentas de análise: analisador de protocolo, scanner de porta, iperf, analisadores de Wi-Fi e de espectro.
- Conheça os comandos show comuns dos dispositivos e o que o LLDP e o CDP revelam.
- Associe ferramentas de hardware a problemas físicos.

## Resumo

- Primeiro nomeie a pergunta, depois escolha a ferramenta que a responde.
- Endereçamento: ipconfig ou ip; alcance: ping; caminho: traceroute; nomes: nslookup ou dig.
- Conexões e portas: netstat ou ss, Test-NetConnection, nc, nmap.
- Capturas de pacotes mostram o que realmente acontece no meio físico.
- Os comandos show dos dispositivos e o LLDP ou CDP revelam portas, VLANs, rotas e vizinhos.
- Cole as saídas dos comandos no chamado, porque elas são a evidência para o próximo técnico que trabalhar nele.
