---
id: netp-l-1.8
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.8]
lang: pt-br
title: "Ambientes de rede modernos: SDN, SASE, IoT e automação"
summary: "Redes definidas por software, infraestrutura como código, zero trust, SASE, IoT e tecnologia operacional, VXLAN e outras tendências que mudam a forma como as redes são construídas."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["software"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-12-23
    expect: ["zero trust"]
  - url: https://www.rfc-editor.org/rfc/rfc6241
    title: "RFC 6241, NETCONF (IETF)"
    checked: 2026-12-23
    expect: ["netconf"]
  - url: https://docs.ansible.com/projects/ansible/latest/playbook_guide/playbooks_checkmode.html
    title: "Validating tasks: check mode and diff mode (Ansible Community Documentation)"
    checked: 2026-12-23
    expect: ["check mode", "diff mode"]
  - url: https://docs.ansible.com/projects/ansible/latest/collections/cisco/ios/ios_config_module.html
    title: "Ansible Cisco IOS configuration module"
    checked: 2026-12-23
    expect: ["Apply templated configuration using content parameter", "set of commands"]
  - url: https://docs.ansible.com/projects/ansible/latest/network/user_guide/platform_ios.html
    title: "Ansible Cisco IOS platform connection settings"
    checked: 2026-12-23
    expect: ["network_cli", "cisco.ios.ios"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Expansão de filiais automatiza políticas VLAN com SDN e SASE
Um varejista abre dez lojas novas por mês. Cada loja precisa de um roteador, Wi-Fi, leitores de cartão, câmeras e sensores inteligentes de prateleira. Configurar cada site à mão leva um técnico um dia e produz pequenas diferenças que causam interrupções. O responsável por TI quer que as lojas novas entrem no ar a partir de um modelo, que os leitores de cartão fiquem isolados das câmeras e que a equipe das lojas acesse aplicações em nuvem sem precisar de VPN para a sede. As ferramentas são os tópicos de "rede moderna": SDN e automação, zero trust, SASE e segmentação de IoT.
:::

## Comparar SDN, SD-WAN, SASE, IaC e redes IoT segmentadas

### Redes definidas por software (SDN)

A SDN separa o **plano de controle** (onde as decisões são tomadas) do **plano de dados** (onde os pacotes são encaminhados). Um **controlador** programa os dispositivos por APIs. Uma terceira camada é o **plano de gerenciamento**, usado para a configuração. Os benefícios são política central, mudanças mais rápidas e visibilidade.

- **API northbound**: das aplicações para o controlador (muitas vezes REST).
- **API southbound**: do controlador para os dispositivos (NETCONF, RESTCONF, OpenFlow, gNMI).
- **Overlay e underlay**: a rede IP física é o underlay; túneis como o VXLAN formam o overlay e transportam os segmentos virtuais. O VXLAN usa um identificador de rede de 24 bits (VNI), dando cerca de 16 milhões de segmentos, contra 4094 VLANs.
- **Fabrics de data center** usam EVPN com VXLAN. O **SD-WAN** aplica a mesma ideia à WAN.

### Infraestrutura como código e automação

A configuração é armazenada como texto em um controle de versão, revisada e aplicada por ferramentas, o que gera mudanças repetíveis e auditáveis.

- **Modelos e variáveis** produzem a configuração de cada dispositivo a partir de uma única fonte.
- **Orquestração** coordena muitas etapas entre dispositivos. **Automação** executa uma tarefa.
- **Ferramentas** incluem Ansible, Terraform e scripts em Python, que conversam com os dispositivos por SSH, NETCONF ou APIs REST. O NETCONF (RFC 6241) oferece operações padronizadas para recuperar e editar configurações.
- **Formatos de dados**: JSON, YAML e XML.
- **Provisionamento zero-touch (ZTP)** permite que um dispositivo novo busque sua configuração e seu firmware no primeiro boot.
- **Desvio de configuração (drift)** é a diferença entre a configuração pretendida e a real. Compare e corrija automaticamente.

### Arquitetura zero trust

O zero trust não presume confiança implícita com base na localização na rede. A NIST SP 800-207 descreve a verificação contínua de cada requisição de acesso usando identidade, postura do dispositivo e contexto, com um ponto de decisão de política e um ponto de aplicação de política para cada recurso. Os objetivos: menor privilégio, microssegmentação e nenhuma rede interna plana. O **zero trust network access (ZTNA)** dá a um usuário acesso a uma aplicação específica, em vez de à rede inteira.

### SASE e SSE

O **secure access service edge (SASE)** combina recursos de WAN (SD-WAN) com segurança entregue pela nuvem: secure web gateway, cloud access security broker (CASB), ZTNA e firewall como serviço. O **security service edge (SSE)** é a metade de segurança. O tráfego de filiais e de usuários remotos vai ao ponto de presença (PoP) mais próximo do provedor, em vez de passar pela sede.

### IoT e tecnologia operacional

Dispositivos da Internet das Coisas (câmeras, sensores, painéis inteligentes, controles prediais) são numerosos, muitas vezes têm segurança fraca e raramente recebem atualizações. Segmente-os em uma VLAN ou SSID próprio, com listas de permissão rígidas. As tecnologias sem fio comuns são Zigbee, Z-Wave, Bluetooth Low Energy e Wi-Fi. A **tecnologia operacional (OT)** e os sistemas **SCADA/ICS** controlam processos físicos, usam protocolos especiais como o Modbus e precisam de forte isolamento em relação à rede corporativa.

### Outros casos de uso em evolução

- **Adoção do IPv6** e **dual stack**.
- **Computação de borda e fog** colocam o processamento perto da fonte de dados para reduzir a latência.
- **5G e celular privado** oferecem WAN sem fio de baixa latência e redes de campus.
- **Rede como serviço** e **rede gerenciada pela nuvem** reduzem os controladores locais.
- **Acesso definido por software** e **NAC** atribuem automaticamente usuários e dispositivos a grupos.

### Tabela comparativa

| Abordagem | Problema que resolve | Ideia central |
|---|---|---|
| SDN | Mudanças lentas e inconsistentes | Controlador central e APIs |
| IaC / automação | Erros manuais, desvio de configuração | Configuração como código em controle de versão |
| Zero trust | Confiança interna plana | Verificar cada requisição, menor privilégio |
| SASE | Backhaul e proliferação de ferramentas | Rede e segurança entregues pela nuvem |
| Segmentação de IoT | Dispositivos fracos | Isolar e restringir por política |

## Manter dispositivos OT e IoT isolados da LAN corporativa

O varejista monta um modelo de loja.

1. **Arquivo de variáveis** de uma loja (YAML):

```yaml
store: S0412
wan_ip: 203.0.113.42/30
vlans:
  - { id: 10, name: pos,      subnet: 10.4.12.0/26 }
  - { id: 20, name: cameras,  subnet: 10.4.12.64/26 }
  - { id: 30, name: guest,    subnet: 10.4.12.128/25 }
```

2. Um modelo gera a configuração do roteador e do switch, e uma ferramenta de automação a envia. Use `inventory.yml` para selecionar o equipamento IOS XE canário. Forneça as credenciais do dispositivo de laboratório separadamente nas configurações do inventário. O exemplo usa `cisco.ios` 11.7.1 e a coleção de conexão `ansible.netcommon`.

```yaml
stores:
  hosts:
    S0412:
      ansible_host: 192.0.2.12
  vars:
    ansible_connection: ansible.netcommon.network_cli
    ansible_network_os: cisco.ios.ios
```

Salve o playbook como `check.yml` e a configuração curta do IOS XE abaixo como `templates/store.j2`. O exemplo altera uma descrição. Mantenha a atribuição de VLAN existente na porta.

```yaml
- name: Revisar a configuração da porta de acesso do ponto de venda
  hosts: stores
  gather_facts: false
  tasks:
    - name: Comparar o modelo pretendido com a configuração do dispositivo
      cisco.ios.ios_config:
        content: "{{ lookup('ansible.builtin.template', 'templates/store.j2') }}"
      register: proposed
    - name: Exibir os comandos propostos no modo de verificação
      ansible.builtin.debug:
        var: proposed.commands
      when: ansible_check_mode
```

```text
interface GigabitEthernet1/0/20
 description POS checkout
```

3. Com o **ZTP**, o roteador busca seu arquivo no primeiro boot, então nenhum técnico precisa fazer login.
4. **Segmentação**: as regras de firewall permitem que `pos` alcance apenas o gateway de pagamento na TCP 443, permitem que `cameras` alcance apenas o servidor de vídeo, e negam todos os caminhos entre elas.
5. **SASE**: o tráfego da loja para aplicações em nuvem sai localmente pelo ponto de segurança mais próximo, sem passar pela sede.
6. **Verificação** da política pretendida:

```
$ ansible-playbook -i inventory.yml check.yml --limit S0412 --check
changed: [S0412]
ok: [S0412] => {
    "proposed.commands": [
        "interface GigabitEthernet1/0/20",
        "description POS checkout"
    ]
}
```

Este resultado simulado mostra os comandos de configuração planejados. A tarefa oferece suporte ao modo check e não aplica os comandos nesse modo. Se a revisão da mudança exigir um diff entre a configuração atual e a pretendida, adicione uma comparação separada configurada explicitamente para isso. O varejista abre um chamado quando aparecem alterações planejadas inesperadas.

Quando se descobriu uma câmera conversando com a Internet, a segmentação transformou o problema em uma correção de uma linha: adicionar a regra de negação na VLAN `cameras` e enviá-la a todas as lojas em minutos.

Versione templates IaC, teste em laboratório e exija revisão por pares antes de aplicar em produção.

### Preparar a implantação automatizada e manter um caminho de reversão

Para cada implantação em lojas, o chamado de mudança deve identificar a revisão do modelo, os locais afetados, a pessoa responsável, a janela de manutenção, as VLANs esperadas e o commit de recuperação. Uma pessoa revisora confere a configuração renderizada antes de ela chegar à produção. Execute `ansible-playbook -i inventory.yml check.yml --syntax-check` e depois use o modo check em uma única loja canário. Limite as mudanças à interface prevista e revise os comandos apresentados antes de aplicá-los. A execução em modo check não deve ser a única verificação. Após a aprovação, aplique a mudança no canário. Confirme que o segmento POS alcança o gateway de pagamento na TCP 443, que as câmeras alcançam somente o gravador e que as duas zonas não conseguem se comunicar entre si. Depois do envio, confira a saúde do controlador e a configuração do dispositivo. Se surgir uma rota inesperada ou uma regra de permissão ampla, interrompa o lote e restaure o último modelo revisado pelo processo normal de mudança. Amplie a implantação em pequenos grupos somente depois que o canário passar. Anexe o diff, os resultados dos testes, a aprovação e a revisão de reversão ao chamado para que as próximas lojas usem a mesma base validada.

:::predict Qual mudança arquitetural separa plano de controle e plano de dados para programação central?
A rede definida por software (SDN) centraliza o plano de controle enquanto os equipamentos encaminham pacotes.
:::

:::warning Evitar ligar sensores IoT sem gerência diretamente em VLANs de usuários ou servidores
- **Automatizar um projeto ruim.** A automação multiplica erros tão rápido quanto multiplica boas mudanças. Teste primeiro em laboratório ou com o modo check.
- **Tratar o zero trust como um produto único.** É uma estratégia construída com identidade, postura do dispositivo, segmentação e monitoramento.
- **Deixar a IoT na VLAN principal.** Uma câmera comprometida passa então a alcançar a rede do ponto de venda.
- **Expor o controlador.** Um controlador SDN com senha fraca controla a rede inteira. Proteja-o com MFA e uma rede de gerenciamento.
- **Ignorar as credenciais de API.** Guarde os tokens em um cofre, e não em scripts.
- **Presumir que o SASE dispensa o SD-WAN ou um bom projeto local.** Ele complementa esses elementos.
:::

:::exam-lens Identificar paradigmas modernos de rede e ganhos de automação
- Explicar os planos de controle, de dados e de gerenciamento, e onde fica um controlador SDN.
- Citar usos do VXLAN, da infraestrutura como código, do ZTP e da detecção de desvio.
- Descrever o zero trust e diferenciá-lo da segurança de perímetro.
- Reconhecer os componentes SASE, SSE, ZTNA e CASB.
- Escolher a segmentação para dispositivos de IoT e OT.

Pontos principais:

- A SDN centraliza as decisões em um controlador e programa os dispositivos por APIs.
- A infraestrutura como código e o ZTP tornam as mudanças de rede repetíveis e auditáveis.
- O zero trust verifica cada requisição e limita o acesso à aplicação.
- O SASE entrega WAN e segurança a partir da nuvem, perto dos usuários.
- Dispositivos de IoT e OT devem ficar em segmentos isolados, com acesso mínimo.
:::
