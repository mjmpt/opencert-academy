---
id: netp-l-1.4
exam: netplus
lang: pt-br
title: "Portas e protocolos comuns"
summary: "Os números de porta e os protocolos de transporte dos serviços que todo técnico de rede precisa conhecer, e como encontrá-los em um sistema em operação."
---


## Cenário

Uma nova política de firewall está sendo escrita para um pequeno data center. A equipe de segurança entrega ao técnico de rede uma lista de aplicações: um portal web, um depósito SFTP para fornecedores, um relay de e-mail, um sistema de monitoramento, um serviço de diretório e um banco de dados. Para cada item, o firewall precisa de um protocolo (TCP ou UDP) e de uma porta. Um número errado ou quebra a aplicação ou abre uma brecha. O técnico precisa conhecer as portas comuns de cabeça e confirmar as desconhecidas em um sistema real.

## O que você precisa saber

### Como as portas funcionam

Uma porta é um número de 16 bits (0 a 65535) na Camada 4 que identifica uma aplicação em um host. A Internet Assigned Numbers Authority (IANA) as agrupa:

- **Portas well-known** 0 a 1023, atribuídas a serviços padrão.
- **Portas registradas** 1024 a 49151, registradas por fabricantes.
- **Portas dinâmicas ou efêmeras** 49152 a 65535, usadas pelos clientes como portas de origem (muitos sistemas operacionais usam faixas um pouco diferentes).

Um **socket** é a combinação de endereço IP, protocolo e porta. Um servidor **escuta** em uma porta, e um cliente se conecta a partir de uma porta efêmera aleatória; por isso, cada conexão é identificada pelos quatro valores: IP de origem, porta de origem, IP de destino e porta de destino.

### A tabela essencial de portas

| Porta | Protocolo | Serviço | Observações |
|---|---|---|---|
| 20, 21 | TCP | Dados e controle do FTP | Texto claro, evite |
| 22 | TCP | SSH, SCP, SFTP | Shell remoto e transferência de arquivos criptografados |
| 23 | TCP | Telnet | Texto claro, substitua por SSH |
| 25 | TCP | SMTP | E-mail entre servidores |
| 53 | UDP e TCP | DNS | TCP para transferências de zona e respostas grandes |
| 67, 68 | UDP | Servidor e cliente DHCP | |
| 69 | UDP | TFTP | Sem autenticação |
| 80 | TCP | HTTP | |
| 110 | TCP | POP3 | Recuperação de e-mail em texto claro |
| 123 | UDP | NTP | |
| 143 | TCP | IMAP | |
| 161, 162 | UDP | Agente SNMP, traps | A v3 acrescenta segurança |
| 389 | TCP e UDP | LDAP | Consultas ao diretório |
| 443 | TCP | HTTPS | HTTP sobre TLS (o QUIC usa UDP 443) |
| 445 | TCP | SMB | Compartilhamento de arquivos do Windows |
| 514 | UDP | Syslog | Muitas vezes TCP 514 ou 6514 (TLS) |
| 587 | TCP | Submissão SMTP | Cliente para servidor de e-mail, com STARTTLS |
| 636 | TCP | LDAPS | LDAP sobre TLS |
| 993, 995 | TCP | IMAPS, POP3S | Recuperação de e-mail sobre TLS |
| 1433 | TCP | Microsoft SQL Server | |
| 1521 | TCP | Banco de dados Oracle | |
| 3306 | TCP | MySQL / MariaDB | |
| 3389 | TCP | Área de Trabalho Remota (RDP) | |
| 5060, 5061 | TCP e UDP | SIP, SIP sobre TLS | Sinalização de VoIP |

As substituições seguras seguem um padrão: Telnet por SSH, FTP por SFTP ou FTPS, HTTP por HTTPS, LDAP por LDAPS, SNMPv1 ou v2c por SNMPv3.

### TCP versus UDP

| Característica | TCP | UDP |
|---|---|---|
| Conexão | Handshake primeiro | Nenhuma |
| Confiabilidade | Confirmado, retransmitido | Melhor esforço |
| Ordenação | Sequenciado | Não garantida |
| Overhead | Cabeçalho mínimo de 20 bytes | 8 bytes |
| Uso típico | Web, e-mail, transferência de arquivos, SSH | Consultas DNS, DHCP, voz, vídeo, NTP, SNMP |

O TCP também oferece controle de fluxo pela janela e controle de congestionamento. Uma aplicação pode combinar os dois: o DNS usa UDP para consultas comuns e TCP quando a resposta é grande demais para um único datagrama.

### Números de protocolo IP

Nem todo protocolo usa portas. Protocolos de Camada 3 são identificados pelo número de protocolo no cabeçalho IP: ICMP é 1, TCP é 6, UDP é 17, GRE é 47, ESP é 50, AH é 51 e OSPF é 89. Um firewall que precisa permitir IPsec deve liberar o protocolo 50 (ESP), além de UDP 500 (IKE) e UDP 4500 (NAT traversal).

### Encontrando portas em um sistema em operação

Você pode perguntar ao sistema operacional o que está escutando. No Windows, use `netstat -ano`; no Linux, `ss -tuln`.

## Como funciona na prática

Monte a tabela de regras de firewall para a lista entregue pela equipe de segurança.

| Aplicação | Permitir de | Para | Protocolo/porta |
|---|---|---|---|
| Portal web | Internet | Servidores web | TCP 443 |
| SFTP de fornecedores | IPs dos fornecedores | Servidor SFTP | TCP 22 |
| Relay de e-mail | Internet | Gateway de e-mail | TCP 25 |
| Monitoramento | Servidor de monitoramento | Todos os dispositivos | UDP 161 (SNMP), ICMP |
| Diretório | Servidores | Controladores de domínio | TCP/UDP 389, TCP 636 |
| Banco de dados | Servidores de aplicação | Servidor de banco | TCP 1433 |

Depois, verifique em que portas cada servidor realmente escuta. Em um servidor web Windows:

```
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:443     0.0.0.0:0   LISTENING   4
  TCP    0.0.0.0:3389    0.0.0.0:0   LISTENING   1020
  TCP    0.0.0.0:445     0.0.0.0:0   LISTENING   4
```

As portas 3389 e 445 estão abertas em todas as interfaces. Nenhuma das duas está na lista deste servidor, então devem ser restringidas ou fechadas. No Linux:

```
$ ss -tuln
Netid State  Local Address:Port
tcp   LISTEN 0.0.0.0:22
tcp   LISTEN 0.0.0.0:443
udp   UNCONN 0.0.0.0:123
```

Para testar a alcançabilidade a partir de outra máquina, sem um cliente da aplicação:

```
$ nc -zv 10.30.4.20 1433
Connection to 10.30.4.20 1433 port [tcp/ms-sql-s] succeeded!
PS C:\> Test-NetConnection 10.30.4.20 -Port 1433
```

UDP é mais difícil de testar, porque não há handshake. Uma porta silenciosa pode estar aberta ou filtrada.

Os nomes padrão no Windows e no Linux associam números a serviços no arquivo `services` (`C:\Windows\System32\drivers\etc\services` ou `/etc/services`), por isso as ferramentas mostram `ms-sql-s` em vez de `1433`.

## Armadilhas comuns

- **Misturar portas seguras e de texto claro.** 143 e 993, 110 e 995, 389 e 636, 80 e 443 diferem na criptografia.
- **Esquecer que o DNS também usa TCP.** Bloquear TCP 53 quebra respostas grandes e transferências de zona.
- **Abrir portas "por precaução".** Cada porta aberta é superfície de ataque. Permita apenas o que a aplicação precisa.
- **Memorizar só os nomes.** A prova dá um número e pede o serviço, ou o contrário.
- **Presumir que a porta comprova o serviço.** Qualquer coisa pode rodar em qualquer porta. Uma captura de pacotes ou um banner mostra o protocolo real.
- **Esquecer os números de protocolo.** ESP e GRE não têm portas. Filtrar "porta 50" não faz sentido.

## Foco do exame

- Associar um serviço à sua porta e ao protocolo de transporte, incluindo a variante segura.
- Escolher TCP ou UDP para uma aplicação com base na necessidade de confiabilidade.
- Reconhecer números de protocolo como ESP, AH, GRE e ICMP.
- Escrever ou interpretar uma regra simples de permissão para um serviço descrito.
- Usar netstat ou ss para determinar o que está escutando.

## Resumo

- As portas de 0 a 1023 são well-known, e os clientes usam portas efêmeras altas.
- Saiba SSH 22, DNS 53, DHCP 67 e 68, HTTP 80, HTTPS 443, SMB 445, RDP 3389, SNMP 161, NTP 123 e syslog 514.
- O TCP oferece entrega confiável e ordenada; o UDP oferece baixo overhead.
- Protocolos seguros geralmente usam uma porta diferente da sua versão em texto claro.
- Protocolos de Camada 3, como ICMP, ESP, AH e GRE, usam números de protocolo em vez de portas.
