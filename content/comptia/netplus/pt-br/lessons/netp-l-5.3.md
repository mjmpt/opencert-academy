---
id: netp-l-5.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.3]
lang: pt-br
title: "Solução de problemas em serviços de rede: endereçamento, DHCP, DNS, roteamento e VLAN"
summary: "Como diagnosticar problemas comuns de serviço: conflitos de IP, máscaras e gateways errados, esgotamento do DHCP e servidores falsos, falhas de DNS, erros de VLAN e de trunk, loops de roteamento e rotas ausentes, bloqueios por ACL e problemas de NTP."
origin: ai-draft
sources:
  - url: https://bind9.readthedocs.io/en/v9.20.19/manpages.html
    title: "ISC BIND 9 dig command reference"
    checked: 2026-12-23
    expect: ["dig", "timeout for a query"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
    title: "nslookup (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["nslookup"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Usuários alcançam IPs internos mas não resolvem nomes de domínio
O técnico de TI de um hotel tem cinco chamados abertos em um mesmo turno: um hóspede diz "conectado, sem Internet"; a impressora da recepção está inacessível desde que um notebook novo entrou na rede; os usuários da sala de conferências recebem endereços de uma faixa desconhecida 192.168.0.x; a nova VLAN das smart TVs não tem conectividade alguma; e a equipe remota alcança o sistema de reservas pelo IP, mas não pelo nome. Cada chamado é um problema de serviço diferente. Esta lição mostra como identificá-los rapidamente.
:::

## Isolar esgotamento DHCP, falhas DNS, gateway e problemas de VLAN

### Problemas de endereçamento

| Sintoma | Causa provável | Verificação |
|---|---|---|
| Endereço 169.254.x.x | DHCP inacessível | Servidor DHCP, relay, escopo, VLAN |
| Alcança hosts locais, mas não outras sub-redes | Gateway padrão errado ou ausente | `ipconfig`, gateway alcançável |
| Alguns hosts locais inacessíveis | Máscara de sub-rede errada | Compare a máscara com o plano de sub-redes |
| Conectividade intermitente, avisos de "IP duplicado" | Conflito de endereço IP | Tabela ARP, reservas DHCP, atribuições estáticas |
| Endereço de uma faixa inesperada | Servidor DHCP falso | DHCP snooping, localizar o dispositivo pelo MAC |
| Novos clientes não recebem endereço, os outros estão bem | Escopo DHCP esgotado | Uso do escopo, tempo de concessão (lease) |

### Problemas de DNS

- Nome falha, mas o IP funciona: servidor DNS inacessível, servidor DNS configurado errado, registro ausente ou cache desatualizado.
- Resposta errada: registro desatualizado, configuração de split-horizon incorreta, envenenamento de cache.
- Primeiro acesso lento: tempo esgotado em um servidor DNS primário inativo antes que o secundário responda.
- Ferramentas: `nslookup`, `dig`, `ipconfig /flushdns`, verificação do TTL.

### Problemas de VLAN e de comutação

- Porta na **VLAN errada** (porta de acesso mal configurada): o dispositivo recebe endereço de outra sub-rede ou não recebe nenhum.
- VLAN **ausente na lista de permitidas** do trunk: dispositivos dessa VLAN em um switch remoto não alcançam o gateway.
- **Incompatibilidade de VLAN nativa**: o tráfego vaza entre VLANs e os switches registram erros.
- VLAN não criada em um switch, ou SVI desligada.
- **Spanning tree** bloqueando a porta errada após uma mudança de topologia, gerando um caminho subótimo.

### Problemas de roteamento

- **Rota ausente**: o roteador não tem caminho para uma sub-rede; o traceroute para naquele roteador.
- **Loop de roteamento**: o traceroute mostra os mesmos saltos se repetindo até o TTL expirar.
- **Roteamento assimétrico**: o tráfego sai por um caminho e volta por outro, o que costuma quebrar firewalls com estado.
- **Rota padrão errada** ou rota de retorno ausente do lado remoto.
- Vizinhos de roteamento dinâmico que não se formam (área, temporizadores ou autenticação incompatíveis).

### Outros problemas de serviço

- **ACL ou regra de firewall** bloqueando uma porta: o ping funciona, mas a aplicação falha. Teste a porta com `Test-NetConnection` ou `nc`.
- **NTP**: horário errado quebra a autenticação Kerberos, os certificados e os logs.
- **Problemas de certificado**: certificados vencidos ou com nomes que não batem quebram os serviços HTTPS.
- **Pool de NAT ou PAT esgotado**: novas sessões de saída falham nos horários de pico.

### Sequência de solução de problemas de serviço

Quando um usuário diz "a rede caiu", percorra os serviços na ordem em que um cliente os utiliza:

1. **Link**: a interface está ativa, na velocidade correta?
2. **Endereço**: o cliente tem um endereço na sub-rede correta, com a máscara correta? Um endereço APIPA ou de faixa inesperada aponta para o DHCP.
3. **Gateway**: o cliente consegue dar ping no gateway padrão? Se não, verifique a VLAN, a SVI e a ARP.
4. **Além do gateway**: ele alcança um endereço IP em outra sub-rede ou na Internet? Se não, verifique rotas, ACLs e NAT.
5. **Nomes**: a resolução de nomes funciona e retorna o endereço correto? Se não, verifique as configurações de DNS, os registros e os caches.
6. **Aplicação**: a porta está aberta e o serviço responde? Teste a porta e leia os logs da aplicação.

A primeira etapa que falha indica qual serviço examinar. Registre o resultado de cada etapa no chamado para que uma escalação comece com fatos.

Neste chamado simulado do hotel, `198.51.100.10` é o destino de teste em outra sub-rede e `10.10.20.53` é o resolvedor DNS interno. Confirme o endereço IPv4 e o prefixo da interface. As duas respostas ICMP do destino numérico comprovaram a comunicação com esse IP sem usar DNS. Depois, use o `dig` do BIND para consultar diretamente o resolvedor indicado. O tempo limite indica que nenhuma resposta DNS chegou à estação. `NXDOMAIN` seria uma resposta do servidor informando que o nome não existe. Encaminhe à equipe de redes o IP testado, o resolvedor e o tempo limite para verificar o serviço e o caminho do DNS.

```oca-lab
{
  "id": "netp-l-5-3-service-terminal",
  "type": "terminal",
  "title": "Isolar falha de serviço DHCP e DNS",
  "prompt": "Verifique o endereço IPv4, a comunicação pelo IP e o resolvedor interno na estação de treinamento.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ipaddr",
      "prompt": "Mostre o endereço IPv4 de eth0 e compare com a sub-rede esperada 10.10.20.0/24.",
      "hint": "ip -4 addr show dev eth0",
      "accept": [
        "^ip \\-4 addr show dev eth0$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP group default qlen 1000\n    inet 10.10.20.45/24 brd 10.10.20.255 scope global dynamic eth0\n       valid_lft 3540sec preferred_lft 3540sec",
      "success": "A interface eth0 tem 10.10.20.45/24 na sub-rede esperada."
    },
    {
      "id": "pingip",
      "prompt": "Envie dois pings ao IP de teste sem consultar um nome.",
      "hint": "ping -n -c 2 198.51.100.10",
      "accept": [
        "^ping \\-n \\-c 2 198\\.51\\.100\\.10$"
      ],
      "output": "PING 198.51.100.10 (198.51.100.10) 56(84) bytes of data.\n64 bytes from 198.51.100.10: icmp_seq=1 ttl=60 time=12.4 ms\n64 bytes from 198.51.100.10: icmp_seq=2 ttl=60 time=12.8 ms\n\n--- 198.51.100.10 ping statistics ---\n2 packets transmitted, 2 received, 0% packet loss, time 1001ms\nrtt min/avg/max/mdev = 12.400/12.600/12.800/0.200 ms",
      "success": "As duas sondas ICMP receberam resposta. O destino de teste está acessível pelo IP.",
      "diagnostics": [
        {
          "match": "^ping \\-n \\-c 2 portal\\.example\\.com$",
          "why": "A resolução do nome falhou antes do teste de conectividade. Use o IP numérico para testar apenas o ICMP."
        }
      ]
    },
    {
      "id": "dig",
      "prompt": "Consulte o resolvedor 10.10.20.53 para obter o registro IPv4 de portal.example.com. Use uma tentativa e tempo limite de um segundo.",
      "hint": "dig @10.10.20.53 portal.example.com A +time=1 +tries=1",
      "accept": [
        "^dig @10\\.10\\.20\\.53 portal\\.example\\.com A \\+time=1 \\+tries=1$"
      ],
      "output": ";; communications error to 10.10.20.53#53: timed out\n\n; <<>> DiG 9.20.24 <<>> @10.10.20.53 portal.example.com A +time=1 +tries=1\n; (1 server found)\n;; global options: +cmd\n;; no servers could be reached",
      "success": "O resolvedor indicado não respondeu. Verifique o serviço e o caminho do DNS antes de alterar o endereço da estação."
    }
  ],
  "hostTitle": "hotel-frontdesk: Linux network diagnostics",
  "promptText": "netops@hotel-frontdesk$",
  "envBadge": "Linux / BIND dig",
  "welcome": "Estação Linux simulada. Os endereços, o resolvedor e os resultados pertencem à rede de treinamento do hotel.",
  "commands": {
    "ping -n -c 2 portal.example.com": "ping: portal.example.com: Temporary failure in name resolution"
  }
}
```

## Diferencie falhas de conectividade de falhas de resolução de nomes

The technician's shift:

1. **Hóspede sem Internet**: o notebook mostra `169.254.33.7`. Os outros hóspedes estão bem. O escopo DHCP dos hóspedes mostra 250 de 250 endereços concedidos, com concessão de 7 dias. **Causa**: esgotamento do escopo. **Correção**: reduzir a concessão para 4 horas e ampliar o escopo para /22.
2. **Impressora da recepção**: o notebook novo foi configurado com o IP estático da impressora. `arp -a` no gateway do switch mostra o IP da impressora alternando entre dois endereços MAC. **Causa**: conflito de IP. **Correção**: configurar o notebook para usar DHCP, criar uma reserva para a impressora e excluir o endereço do escopo.
3. **Sala de conferências 192.168.0.x**: um hóspede conectou um roteador de viagem. `show ip dhcp snooping binding` não retorna entradas porque o snooping está desativado nesse switch. **Correção**: remover o roteador de viagem e ativar DHCP snooping, confiando apenas no uplink.
4. **VLAN das smart TVs**: a VLAN existe no switch de acesso, mas:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

A VLAN 40 não está permitida no trunk até o núcleo. **Correção**: `switchport trunk allowed vlan add 40`.

5. **Acesso da equipe remota por nome**: em um notebook remoto:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

O perfil da VPN usa split tunnel e não envia o servidor DNS interno. **Correção**: perfil da VPN atualizado para enviar os servidores DNS internos e o sufixo de domínio interno.

Cada correção é verificada com o usuário afetado, e o chamado registra a causa para a base de conhecimento.

Siga uma ordem fixa: IP/máscara, gateway, ping externo por IP e por fim DNS com `dig` ou `nslookup`.

:::predict Um notebook faz ping para `8.8.8.8` sem erro, mas não resolve `portal.example.com`. O que verificar primeiro?
O roteamento e o gateway funcionam; verifique primeiro DNS, porta 53 e registros de domínio.
:::

:::warning Evitar culpar o ISP quando o ping por IP numérico já funciona
- **Presumir que "sem Internet" significa o link de Internet.** Verifique primeiro o endereço do cliente.
- **Endereços estáticos dentro de faixas DHCP.** Os conflitos vêm em seguida. Exclua-os ou reserve-os.
- **Esquecer o trunk ao adicionar uma VLAN.** A VLAN funciona em apenas um switch.
- **Testar apenas com ping.** O ICMP pode passar enquanto a porta da aplicação está bloqueada. Teste a porta.
- **Limpar o cache de DNS apenas no cliente.** Registros desatualizados podem estar no servidor ou em um cache de resolvedor com TTL longo.
- **Ignorar o caminho de retorno.** Uma rota que existe em um sentido não basta; verifique os dois sentidos.
- **Mudar várias configurações ao mesmo tempo.** Quando uma VLAN, uma rota e um registro DNS são editados juntos, você não sabe qual deles corrigiu ou quebrou o serviço. Faça uma mudança, teste e só então siga adiante.
:::

:::exam-lens Diagnosticar IP, DHCP, DNS, VLAN e gateway padrão
- Diagnostique endereços APIPA, máscaras ou gateways errados, conflitos de IP, DHCP falso e esgotamento de escopo.
- Diagnostique problemas de DNS: servidor errado, registro ausente, cache desatualizado, DNS de split tunnel.
- Diagnostique problemas de VLAN: VLAN de acesso errada, listas de VLANs permitidas no trunk, incompatibilidade de VLAN nativa.
- Diagnostique problemas de roteamento: rotas ausentes, loops, caminhos assimétricos.
- Reconheça problemas de ACL, NTP, certificados e esgotamento de NAT.

Pontos principais:

- Comece pela configuração do próprio cliente: endereço, máscara, gateway, DNS.
- Problemas de DHCP aparecem como endereços APIPA, faixas estranhas ou nenhum endereço para novos clientes.
- Problemas de DNS aparecem como "funciona pelo IP, não pelo nome".
- Problemas de VLAN costumam se esconder na configuração do trunk.
- Problemas de roteamento aparecem no traceroute; verifique os dois sentidos.
:::
