---
id: netp-l-4.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.2]
lang: pt-br
title: "Ataques de rede e seu impacto"
summary: "Os ataques que um administrador de rede precisa reconhecer: DoS e DDoS, ataques on-path, envenenamento de ARP e de DNS, VLAN hopping, MAC flooding, DHCP e access points falsos, evil twins, phishing e outras engenharias sociais, e malware."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/denial_of_service
    title: "Denial of service (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["denial"]
  - url: https://csrc.nist.gov/glossary/term/man_in_the_middle_attack
    title: "Man-in-the-middle attack (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["attack"]
  - url: https://csrc.nist.gov/glossary/term/spoofing
    title: "Spoofing (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["spoofing"]
  - url: https://csrc.nist.gov/glossary/term/social_engineering
    title: "Social engineering (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["social engineering"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-24
    expect: ["address resolution protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ARP spoofing intercepta tráfego em andar de visitantes desprotegido
Na mesma terça-feira, três chamados chegam à equipe de rede de uma universidade. A biblioteca informa que os alunos conectados ao Wi-Fi estão vendo alertas de certificado no portal do aluno. A secretaria financeira relata que o switch do seu setor "ficou lento", e alguém percebeu tráfego dos computadores financeiros passando por um notebook de aluno. E o site público está fora do ar porque recebe vários gigabits por segundo de tráfego lixo. Cada chamado é um ataque diferente. Esta lição trata dos ataques de rede que você precisa reconhecer, o que cada um faz e o que os impede.
:::

## Reconhecer DDoS, envenenamento ARP/DNS, salto de VLAN e phishing

### Ataques de disponibilidade

- **Negação de serviço (DoS)**: uma única origem sobrecarrega um serviço com tráfego ou requisições, ou explora uma falha para derrubá-lo.
- **Negação de serviço distribuída (DDoS)**: muitas origens (muitas vezes uma **botnet** de dispositivos comprometidos) atacam ao mesmo tempo. Os tipos incluem inundações volumétricas (UDP, ICMP), ataques de protocolo (inundações SYN que esgotam as tabelas de conexão) e inundações na camada de aplicação (muitas requisições HTTP). Ataques de **amplificação e reflexão** enviam pequenas requisições forjadas a serviços como resolvedores DNS abertos ou servidores NTP, que respondem com grandes volumes de dados para a vítima.
- Defesas: serviço de proteção contra DDoS do provedor ou da nuvem com limpeza de tráfego, limitação de taxa (rate limiting), SYN cookies e não manter você mesmo resolvedores ou refletores abertos.

### Ataques on-path (man-in-the-middle)

O atacante se coloca entre duas partes para ler ou alterar o tráfego.

- **Spoofing ou envenenamento de ARP**: o ARP não tem autenticação, então o atacante envia respostas ARP falsas afirmando que o endereço IP do gateway pertence ao seu endereço MAC. O tráfego passa então pelo atacante. Defesa: **dynamic ARP inspection** nos switches, usando os dados do DHCP snooping.
- **Envenenamento ou spoofing de DNS**: o atacante insere registros falsos no cache de um resolvedor, ou responde às consultas antes do servidor real, enviando os usuários a sites falsos. Defesas: validação DNSSEC, resolvedores seguros e DNS criptografado.
- **Servidor DHCP falso**: entrega o endereço do atacante como gateway ou servidor DNS. Defesa: **DHCP snooping**, que aceita ofertas DHCP apenas nas portas de uplink.
- **Evil twin**: um access point falso com o mesmo SSID de um real. Os clientes se conectam e o tráfego deles passa pelo atacante. Defesas: 802.1X com validação do certificado do servidor, sistema de prevenção de intrusão em redes sem fio e treinamento para que os usuários respeitem os alertas de certificado.
- **Access point falso**: um AP não autorizado ligado à rede cabeada, que cria uma porta dos fundos aberta. Defesa: varredura do ambiente sem fio e 802.1X nas portas do switch.

### Ataques contra switches

- **MAC flooding**: o atacante envia quadros com muitos endereços MAC de origem falsos para encher a tabela MAC. Alguns switches então passam a encaminhar todo o tráfego para todas as portas, como um hub, e o atacante passa a ver os quadros dos outros usuários. Defesa: **port security**, que limita o número de MACs por porta.
- **VLAN hopping**: por meio de **switch spoofing** (negociar um trunk com uma porta de switch que negocia trunking automaticamente) ou de **double tagging** (abusando da VLAN nativa), o atacante envia tráfego para VLANs que não deveria alcançar. Defesas: desativar o trunking automático nas portas de acesso, configurar as portas de acesso explicitamente, usar uma VLAN nativa não utilizada e marcá-la com tag.

### Ataques de credenciais e de engenharia social

- **Phishing** (e-mail), **smishing** (SMS), **vishing** (voz), **spear phishing** (direcionado), **whaling** (executivos).
- **Tailgating** e **piggybacking**: seguir alguém através de uma porta segura.
- **Shoulder surfing** (espiar por cima do ombro) e **dumpster diving** (vasculhar o lixo em busca de informações).
- **Ataques a senhas**: força bruta, dicionário, password spraying (uma senha comum testada em muitas contas) e credential stuffing (reutilização de senhas vazadas).

### Malware

Vírus, worms (que se espalham sozinhos pela rede), trojans, ransomware, spyware, rootkits e agentes de botnet. Worms e ransomware usam a rede para se espalhar, e por isso a segmentação limita os danos.

### Mapa de ataques e defesas

| Ataque | Principal defesa de rede |
|---|---|
| DDoS | Serviço de proteção contra DDoS, limitação de taxa, filtragem no provedor |
| Envenenamento de ARP | Dynamic ARP inspection |
| DHCP falso | DHCP snooping |
| MAC flooding | Port security |
| VLAN hopping | Portas de acesso estáticas, sem trunking automático, VLAN nativa não utilizada e marcada |
| Evil twin, AP falso | 802.1X com validação de certificado, IPS para redes sem fio |
| Envenenamento de DNS | Validação DNSSEC, resolvedores seguros |
| Phishing | Filtragem de e-mail, MFA, treinamento |

### Lendo as evidências

A maioria dos ataques deixa rastros nas ferramentas que você já tem: logs do switch para violações de port security e mudanças de MAC, contadores de descarte do DHCP snooping e do dynamic ARP inspection, relatórios de APs falsos no controlador sem fio, logs de firewall e de fluxo para inundações, e logs de DNS para consultas incomuns.

## Associar cada vetor de ataque à camada OSI e ao impacto

A equipe da universidade trata os três chamados:

1. **Alertas de certificado na biblioteca**: uma varredura sem fio encontra um segundo AP transmitindo o SSID dos alunos com alta potência no salão de leitura, conectado a um notebook. É um **evil twin**. A equipe o remove, ativa a detecção e a contenção de APs falsos no controlador sem fio e lembra os alunos de nunca aceitar alertas de certificado.
2. **Switch da área financeira**: os logs do switch mostram milhares de novos endereços MAC em uma mesma porta em um minuto. É **MAC flooding**, que fez o switch enviar o tráfego financeiro para todas as portas. A equipe configura o port security e o DHCP snooping com o dynamic ARP inspection:

```
ip dhcp snooping
ip dhcp snooping vlan 10,20
ip arp inspection vlan 10,20
interface range GigabitEthernet1/0/1 - 46
 switchport mode access
 switchport port-security
 switchport port-security maximum 3
 switchport port-security violation restrict
interface GigabitEthernet1/0/48
 ip dhcp snooping trust
 ip arp inspection trust
```

3. **DDoS no site**: os dados de fluxo mostram tráfego UDP de milhares de origens na porta 123, um ataque de **amplificação NTP**. A equipe ativa o serviço de limpeza de DDoS do provedor e coloca o site atrás de uma CDN com proteção contra DDoS.

Cada incidente é documentado com o nome do ataque, as evidências e o controle adicionado.

Combine DHCP snooping, DAI e port security com monitoramento de DNS e fluxos de borda.

:::predict Qual recurso de switch mitiga ARP spoofing validando vínculos IP-MAC via DHCP snooping?
Dynamic ARP Inspection (DAI) descarta pacotes ARP falsificados que divergem da tabela confiável.
:::

:::warning Evitar deixar DHCP snooping desativado em switches de acesso
- **Ignorar alertas de certificado.** Muitas vezes são o único sinal visível de um ataque on-path.
- **Portas de acesso deixadas em modo de trunk dinâmico.** Isso permite o switch spoofing. Configure o modo de acesso explicitamente.
- **Não usar DHCP snooping.** Qualquer dispositivo pode virar um servidor DHCP. Ative o recurso e confie apenas nos uplinks.
- **Manter resolvedores DNS ou servidores NTP abertos.** Eles são usados para amplificar ataques contra outros. Restrinja-os.
- **Tratar o phishing apenas como problema do usuário.** Adicione filtragem e MFA para que um clique não comprometa a rede.
- **Redes planas.** Worms e ransomware se espalham por tudo. Segmente.
:::

:::exam-lens Identificar assinaturas de ataque, camadas-alvo e mitigações iniciais
- Identifique ataques DoS, DDoS, de amplificação e de reflexão, e suas defesas.
- Reconheça ataques on-path: envenenamento de ARP, envenenamento de DNS, DHCP falso, evil twin e AP falso.
- Explique o MAC flooding e o VLAN hopping e os recursos do switch que os impedem.
- Identifique a engenharia social e os ataques a senhas, e o impacto do malware nas redes.

Pontos principais:

- Ataques DDoS esgotam a largura de banda, as tabelas de conexão ou as aplicações; use a proteção do provedor.
- Ataques on-path exploram a confiança em ARP, DNS, DHCP e Wi-Fi; recursos de switch e de rede sem fio os bloqueiam.
- MAC flooding e VLAN hopping têm como alvo os switches; port security e modos de porta estritos os impedem.
- Engenharia social e ataques a senhas têm como alvo as pessoas; MFA e treinamento reduzem o risco.
- A segmentação limita o quanto o malware consegue se espalhar.
:::
