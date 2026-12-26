---
id: netp-l-5.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.5]
lang: pt-br
title: "Ferramentas e comandos de solução de problemas de rede"
summary: "Qual ferramenta usar para cada problema: ping, traceroute, nslookup e dig, ipconfig e ip, arp, netstat e ss, tcpdump e Wireshark, nmap, iperf, analisadores de Wi-Fi, ferramentas de cabo e de espectro, e comandos show dos dispositivos."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["tracert"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/netstat
    title: "netstat (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["netstat"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-11-24
    expect: ["ip"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss(8), Linux manual page"
    checked: 2026-11-24
    expect: ["socket"]
  - url: https://man7.org/linux/man-pages/man8/traceroute.8.html
    title: "traceroute(8), Linux manual page"
    checked: 2026-11-24
    expect: ["traceroute"]
  - url: https://learn.microsoft.com/en-us/powershell/module/nettcpip/test-netconnection?view=windowsserver2025-ps
    title: "Test-NetConnection (NetTCPIP) (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["TcpTestSucceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Perda intermitente de pacotes exige checagem CLI salto a salto
Uma nova técnica júnior de redes entra em um provedor de serviços gerenciados. Na primeira semana, ela recebe chamados como "servidor lento", "não consigo alcançar o site do parceiro", "a porta 443 está aberta no novo firewall?" e "o Wi-Fi cai no armazém". Ela conhece os nomes dos comandos, mas não sabe qual deles responde a cada pergunta. Seu mentor lhe dá uma regra: primeiro nomeie a pergunta, depois escolha a ferramenta que responde exatamente a ela. Esta lição é esse conjunto de ferramentas.
:::

## Escolher ping, traceroute, dig, arp, ss, tcpdump e nmap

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

```oca-lab
{
  "id": "netp-l-5-5-tools-terminal",
  "type": "terminal",
  "title": "Executar diagnóstico CLI multicamada",
  "prompt": "Inspecione vizinhos ARP, sockets em escuta e resultados DNS. Saídas simuladas; nenhuma configuração é alterada e nenhuma consulta DNS é enviada neste laboratório.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "arp",
      "prompt": "Exiba vizinhos IP-para-MAC de camada 2 em eth0.",
      "hint": "ip neigh show dev eth0",
      "accept": [
        "^ip\\s+neigh\\s+show\\s+dev\\s+eth0\\s*$"
      ],
      "output": "192.0.2.1 dev eth0 lladdr 00:1a:2b:3c:4d:5e REACHABLE"
    },
    {
      "id": "ss",
      "prompt": "Liste sockets TCP e UDP em escuta com portas numéricas.",
      "hint": "ss -tuln",
      "accept": [
        "^ss\\s+-tuln\\s*$"
      ],
      "output": "Netid State  Recv-Q Send-Q Local Address:Port Peer Address:Port\\nudp   UNCONN 0      0      0.0.0.0:68       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:22       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:443      0.0.0.0:*"
    },
    {
      "id": "dig",
      "prompt": "Resolva o registro A de app.example.com e mostre somente as respostas.",
      "hint": "dig app.example.com A +noall +answer",
      "accept": [
        "^dig\\s+app\\.example\\.com\\s+A\\s+\\+noall\\s+\\+answer\\s*$"
      ],
      "output": "app.example.com. 300 IN A 203.0.113.25"
    }
  ],
  "hostTitle": "netops@diag-lab:~ - bash (SSH)",
  "promptText": "[netops@diag-lab ~]$",
  "envBadge": "RHEL 9 | CLI simulada somente leitura"
}
```

## Interprete corretamente as saídas da CLI durante incidentes em andamento

Os primeiros chamados da técnica júnior, resolvidos com a ferramenta certa:

1. **"Não consigo acessar o site do parceiro"**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

O caminho termina depois do roteador do provedor. `pathping` confirma perda de 100 por cento no salto 4. Ela abre um chamado com o provedor e anexa o traceroute.

2. **"A porta 443 está aberta no firewall novo?"**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

Resolvido em um único comando, sem achismos.

3. **"Servidor lento"**: no servidor Linux, `ss -tn state established | wc -l` mostra 4.800 conexões, e `ss -tnp` mostra que a maioria pertence a um único IP de cliente. Uma captura no Wireshark mostra o cliente repetindo em loop apertado uma chamada de API que falhou. A equipe de aplicação corrige o cliente.
4. **"O Wi-Fi cai no armazém"**: um analisador de Wi-Fi mostra sinal de -80 dBm perto das estantes e um AP do vizinho no mesmo canal. O chamado vai para a equipe de redes sem fio com capturas de tela.
5. **"Em qual porta está a impressora de etiquetas?"**: a partir do endereço MAC da impressora (na página de configuração dela), o `show mac address-table address 0011.2233.4455` mostra `Gi1/0/17`, e o `show lldp neighbors` confirma o caminho do uplink.

Para um chamado no Windows que informa que um portal não abre, teste o destino e a porta TCP exatos a partir da estação afetada:

```
PS C:\> Test-NetConnection portal.example.com -Port 443
ComputerName     : portal.example.com
RemoteAddress    : 203.0.113.25
RemotePort       : 443
TcpTestSucceeded : False
```

Este é um exemplo simulado. `TcpTestSucceeded : False` significa que a conexão TCP não foi concluída a partir daquela origem naquele momento; isso não identifica o firewall como causa. Verifique a resolução de nomes, a rota e a interface de origem selecionada, o serviço em escuta e a política em cada limite. Se a consulta retornar um endereço diferente do esperado pela equipe da aplicação, corrija o DNS primeiro. Se o DNS estiver correto, mas a rota passar por uma VPN de contingência, compare com uma estação que funciona e registre os endereços de origem antes de pedir à equipe do firewall que revise os logs. Um teste de porta bem-sucedido prova apenas que o handshake TCP foi concluído, não que TLS, autenticação ou a aplicação web estejam funcionando. Se o handshake funcionar, mas o portal continuar falhando, use o navegador ou a verificação de integridade da aplicação que tiver sido aprovada e guarde o status e o horário no chamado.

Para uma verificação autorizada em um switch, capture uma referência antes de mudar qualquer coisa: registre o prompt do dispositivo e o nível de privilégio, execute os comandos somente leitura `show interfaces status` e `show logging` correspondentes e cole as linhas relevantes no chamado de mudança. No Linux, `ss -tuln` lista sockets em escuta, mas não prova que um firewall remoto permite acessá-los. `ip neigh` mostra apenas informações de vizinhos no link local. `dig app.example.com A` consulta o DNS por um registro A, enquanto `dig app.example.com AAAA` consulta IPv6; uma resposta DNS correta não prova que o serviço está acessível. Esses limites evitam tratar uma ferramenta como evidência mais ampla do que ela fornece.

Confirme se o salto apenas limita respostas ICMP TTL-Exceeded antes de culpá-lo.

:::predict Qual ferramenta captura pacotes ao vivo em uma interface para inspeção de cabeçalhos?
`tcpdump` captura pacotes brutos para inspecionar cabeçalhos, flags e retransmissões.
:::

:::warning Evitar assumir que um timeout ICMP no traceroute significa perda real de pacotes
- **Usar o ping como único teste.** O ICMP pode estar bloqueado ou ser tratado de forma diferente da aplicação. Teste a porta real.
- **Ler timeouts do traceroute como falhas.** Alguns roteadores não respondem às sondas do traceroute, mas encaminham o tráfego. Observe onde o caminho realmente para.
- **Fazer varreduras sem permissão.** Varreduras de porta podem violar a política interna ou a lei. Obtenha autorização.
- **Capturar na interface errada ou sem SPAN.** Você vê apenas parte do tráfego.
- **Testes de velocidade com um servidor aleatório.** Os resultados variam; use o iperf3 entre as suas próprias pontas para números reais.
- **Não salvar as saídas.** Cole as saídas dos comandos no chamado; elas são a evidência.
- **Executar comandos no dispositivo errado.** Em um incidente movimentado, é fácil digitar na janela SSH errada. Configure nomes de host e prompts descritivos em todos os dispositivos, e confira o prompt antes de executar qualquer coisa que altere o estado, como zerar contadores ou desligar interfaces.
:::

:::exam-lens Associar comandos de diagnóstico às camadas OSI e evidências
- Escolha o comando certo para cada pergunta: ipconfig ou ip, ping, tracert ou traceroute, pathping ou mtr, nslookup ou dig, arp, netstat ou ss.
- Escolha ferramentas de análise: analisador de protocolo, scanner de porta, iperf, analisadores de Wi-Fi e de espectro.
- Conheça os comandos show comuns dos dispositivos e o que o LLDP e o CDP revelam.
- Associe ferramentas de hardware a problemas físicos.

Pontos principais:

- Primeiro nomeie a pergunta, depois escolha a ferramenta que a responde.
- Endereçamento: ipconfig ou ip; alcance: ping; caminho: traceroute; nomes: nslookup ou dig.
- Conexões e portas: netstat ou ss, Test-NetConnection, nc, nmap.
- Capturas de pacotes mostram o que realmente acontece no meio físico.
- Os comandos show dos dispositivos e o LLDP ou CDP revelam portas, VLANs, rotas e vizinhos.
- Cole as saídas dos comandos no chamado, porque elas são a evidência para o próximo técnico que trabalhar nele.
:::
