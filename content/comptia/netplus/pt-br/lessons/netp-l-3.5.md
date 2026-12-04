---
id: netp-l-3.5
exam: netplus
lang: pt-br
title: "Métodos de acesso e gerenciamento de rede: VPNs, acesso remoto e gerenciamento fora de banda"
summary: "Como usuários e administradores alcançam as redes: VPNs site a site e de cliente, túneis completo e dividido, desktop remoto, SSH, APIs e consoles, jump boxes e gerenciamento in-band versus fora de banda."
---

## Cenário

Uma empresa industrial tem uma sede, duas fábricas e 80 vendedores remotos. Hoje, as redes das fábricas se conectam pela Internet, sem criptografia, a um servidor de arquivos; os vendedores usam uma porta de desktop remoto exposta à Internet; e os engenheiros de rede gerenciam os switches por Telnet na rede de produção. Quando um switch core falhou no mês passado, os engenheiros perderam o acesso a todos os outros dispositivos, porque o tráfego de gerenciamento passava por esse switch. A revisão de segurança pede conexões seguras e um projeto de gerenciamento que funcione mesmo durante uma falha.

## O que você precisa saber

### VPNs site a site

Uma **VPN site a site** conecta redes inteiras pela Internet por meio de um túnel criptografado entre dois gateways (firewalls ou roteadores). Os usuários não instalam nada. O conjunto de protocolos mais comum é o **IPsec**:

- **IKE (Internet Key Exchange)**, na UDP 500 (e UDP 4500 com NAT traversal), negocia as chaves e as associações de segurança.
- **ESP (Encapsulating Security Payload)** criptografa e autentica o tráfego; o **AH** apenas autentica e raramente é usado.
- O **modo túnel** criptografa o pacote original inteiro (usado entre gateways); o **modo transporte** criptografa o payload (usado entre hosts).

Alternativas incluem túneis **GRE** (sem criptografia por si só, muitas vezes combinados com IPsec), redes MPLS de provedores e overlays SD-WAN.

### VPNs de cliente (acesso remoto)

Uma **VPN cliente para site** conecta um dispositivo à rede. As opções são clientes IPsec, **VPNs SSL/TLS** (muitas vezes na TCP 443, que atravessa a maioria dos firewalls) e VPNs **sem cliente**, que publicam aplicações web por um portal no navegador.

- **Túnel completo**: todo o tráfego do dispositivo passa pela VPN, então a empresa pode inspecioná-lo e filtrá-lo. Mais banda consumida no link da empresa.
- **Túnel dividido**: apenas o tráfego da empresa passa pela VPN; o tráfego da Internet segue direto. Menos carga, mas menos visibilidade e controle.

### Protocolos de gerenciamento remoto

| Método | Porta | Uso | Observações |
|---|---|---|---|
| SSH | TCP 22 | CLI criptografada para dispositivos de rede e servidores | Substitui o Telnet (TCP 23, texto claro) |
| RDP | TCP 3389 | Área de trabalho remota do Windows | Nunca exponha diretamente à Internet; use VPN ou um gateway |
| VNC | TCP 5900 e acima | Área de trabalho remota em muitas plataformas | Criptografe e restrinja |
| GUI HTTPS | TCP 443 | Interfaces web de gerenciamento | Desabilite o HTTP |
| APIs | Geralmente HTTPS | Automação, controladores, nuvem | Use tokens e menor privilégio |
| Console | Serial ou USB | Acesso direto a um dispositivo | Necessário para a configuração inicial e a recuperação |

### Jump boxes e bastion hosts

Um **jump box** (bastion host) é um sistema reforçado ao qual os administradores se conectam primeiro, com MFA e registro de logs, antes de alcançar as interfaces de gerenciamento. Ele reduz a quantidade de sistemas que aceitam logins administrativos e registra as sessões.

### Gerenciamento in-band versus fora de banda

- **Gerenciamento in-band** usa a mesma rede que transporta o tráfego dos usuários. É simples, mas, se essa rede falhar, você perde o acesso para consertá-la.
- **Gerenciamento fora de banda (OOB)** usa um caminho separado: uma rede de gerenciamento dedicada, **servidores de console** conectados às portas seriais dos dispositivos, ou um link celular ou de Internet separado. Ele continua funcionando quando a rede de produção está fora do ar.
- Uma **VLAN de gerenciamento** dedicada com access lists é um meio-termo: logicamente separada, fisicamente compartilhada.

### Escolhendo o método de acesso correto

O método depende de quem precisa de acesso, a quê e de onde:

| Necessidade | Boa escolha |
|---|---|
| Filial para sede, sempre ligada | VPN IPsec site a site ou SD-WAN |
| Notebooks da equipe para aplicações internas | VPN de cliente com MFA, ou acesso Zero Trust por aplicação |
| Parceiro para uma única aplicação web | Portal sem cliente ou uma aplicação publicada com federação, e não acesso à rede inteira |
| Administrador para dispositivos de rede | SSH ou HTTPS a partir de uma rede de gerenciamento ou de um jump box, com TACACS+ e MFA |
| Administrador durante uma falha de rede | Servidor de console fora de banda por um link separado |
| Automação e orquestração | APIs sobre HTTPS com tokens limitados à tarefa |

O **zero trust network access (ZTNA)** é uma alternativa mais nova às VPNs de cliente: em vez de colocar o dispositivo na rede, um intermediário conecta o usuário a uma aplicação por vez, depois de verificar a identidade e a saúde do dispositivo. Qualquer que seja o método, aplique menor privilégio, registre as sessões e revise os acessos regularmente, porque os caminhos de acesso remoto estão entre os primeiros lugares que os atacantes tentam.

## Como funciona na prática

O novo projeto da empresa:

1. **Fábricas**: túneis IPsec site a site de cada firewall de fábrica até o firewall da sede, com IKEv2 e certificados, criptografia AES-GCM. Apenas as sub-redes necessárias estão na política do túnel.
2. **Vendedores**: um cliente de VPN SSL com MFA, em túnel completo, para que o filtro web se aplique no Wi-Fi de hotéis. A porta RDP exposta é fechada; os vendedores usam o desktop remoto somente dentro da VPN.
3. **Engenheiros**: Telnet desabilitado em todos os dispositivos, apenas SSH, a partir da sub-rede de gerenciamento:

```
ip domain-name corp.example
crypto key generate rsa modulus 3072
ip ssh version 2
line vty 0 15
 transport input ssh
 access-class MGMT-ONLY in
 login local
ip access-list standard MGMT-ONLY
 permit 10.99.0.0 0.0.0.255
```

4. **Jump box**: os engenheiros se conectam a um host reforçado com MFA; os logs de sessão vão para o SIEM.
5. **Fora de banda**: um servidor de console em cada rack do site está cabeado às portas de console do switch core, do firewall e do roteador, acessível por um roteador celular com a própria VPN. Quando o switch core falhar de novo, os engenheiros ainda alcançam o console de todos os dispositivos.

## Armadilhas comuns

- **Gerenciamento por Telnet e HTTP.** As credenciais viajam em texto claro. Use SSH e HTTPS.
- **RDP aberto para a Internet.** É um ponto de entrada frequente de ransomware. Coloque-o atrás de uma VPN ou de um gateway com MFA.
- **Gerenciamento somente in-band.** Uma falha tranca você do lado de fora. Adicione acesso fora de banda para os dispositivos críticos.
- **Túnel dividido sem outros controles.** Os dispositivos navegam na Internet sem a proteção da empresa. Use proteção de endpoint ou escolha o túnel completo.
- **Contas administrativas compartilhadas.** Sem responsabilização. Use contas individuais com autenticação centralizada (RADIUS ou TACACS+).
- **Túneis IPsec com configurações incompatíveis.** Propostas da fase 1 ou da fase 2 que não batem impedem o túnel de subir. Documente e combine os parâmetros.

## Foco do exame

- Comparar VPNs site a site e de cliente, túneis completo e dividido, VPNs IPsec e SSL/TLS.
- Escolher métodos de gerenciamento: SSH, RDP, VNC, GUI HTTPS, APIs e console.
- Explicar os jump boxes e por que eles reduzem o risco.
- Diferenciar o gerenciamento in-band do fora de banda e quando cada um é necessário.

## Resumo

- VPNs site a site conectam redes; VPNs de cliente conectam dispositivos; IPsec e TLS são os protocolos comuns.
- Túneis completos dão controle; túneis divididos economizam banda.
- Use SSH, HTTPS e APIs com autenticação forte; evite Telnet e RDP exposto.
- Jump boxes centralizam e registram o acesso administrativo.
- O gerenciamento fora de banda mantém o acesso aos dispositivos durante falhas de rede.
