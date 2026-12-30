---
id: oci-l-2.2f
exam: oracle-1z0-1072-26
lang: pt-br
title: "Network Command Center: Visualizer, Path Analyzer, Flow Logs e VTAP"
summary: "Diagnostique a topologia de rede da OCI, verifique a alcançabilidade no plano de controle com Network Path Analyzer, audite o tráfego via VCN Flow Logs e espelhe pacotes usando VTAPs e Capture Filters."
---
:::brief Timeout Silencioso de Conexão Entre VCNs em Peering
Após uma alteração de roteamento no fim de semana, um nó de aplicação (`10.20.4.15`) na `App-VCN` não consegue mais alcançar um banco de dados Oracle (`10.40.2.20`) na porta TCP 1521 através de um DRG em `us-ashburn-1`. Antes de capturar pacotes ao vivo nos hosts de produção, você precisa visualizar a topologia entre VCNs, testar se route tables ou NSGs descartam o fluxo, auditar se as tentativas rejeitadas de conexão aparecem nos metadados de fluxo e espelhar payloads suspeitos para um appliance de inspeção de segurança.
:::

## Escolhendo a ferramenta certa do Network Command Center

A OCI reúne quatro ferramentas complementares de visibilidade e diagnóstico dentro do **Network Command Center**. Cada ferramenta responde a uma pergunta operacional diferente:

| Ferramenta | Camada de inspeção | Envia pacotes ao vivo? | Melhor caso de uso diagnóstico |
|---|---|---|---|
| **Network Visualizer** | Topologia regional no plano de controle | Não | Mapear visualmente VCNs, sub-redes, DRGs, LPGs, VPNs, FastConnect e a postura de roteamento e segurança |
| **Network Path Analyzer** | Simulação de rotas e segurança no plano de controle | Não | Apontar exatamente a regra de rota, DRG route table, Security List ou NSG ausente que bloqueia um fluxo |
| **VCN Flow Logs** | Metadados de conexão 5-tupla no plano de dados (`ACCEPT` / `REJECT`) | Registro passivo | Auditar quais IPs/portas foram realmente aceitos ou rejeitados em uma sub-rede ou VNIC ao longo do tempo |
| **VTAP + Capture Filters** | Espelhamento completo de pacotes no plano de dados (cabeçalhos + payloads) | Espelha quadros ao vivo | Encaminhar cópias completas de pacotes de uma VNIC/LB/DB para um IDS ou analisador profundo de pacotes atrás de um NLB |

### Network Visualizer

O **Network Visualizer** gera um diagrama interativo da sua arquitetura de rede regional entre compartimentos em uma tenancy. Você alterna entre uma visualização de **Regional Network Topology** (exibindo VCNs, DRGs, LPGs, FastConnect, Site-to-Site VPN e links de peering) e uma visualização de **Virtual Cloud Network Topology** (detalhando sub-redes, route tables, gateways, security lists e NSGs). Use o Network Visualizer primeiro durante a triagem de incidentes ou integração para confirmar se um anexo de DRG ou link de peering está realmente conectado conforme documentado, e exporte snapshots da topologia para revisões de arquitetura ou aprovações de controle de mudanças.

### Network Path Analyzer

O **Network Path Analyzer** rastreia caminhos de rede de ida e retorno opcional entre uma origem e um destino especificados (VNIC, endereço IP, sub-rede ou endpoint da internet) através de VCNs, DRGs, LPGs, gateways, Security Lists e NSGs **sem enviar nenhum pacote ao vivo** pela rede.

Principais características operacionais do Network Path Analyzer:

- **Análise bidirecional**: você pode testar caminhos apenas de ida ou **bidirecionais** (fundamental para detectar roteamento assimétrico ou lacunas em regras de segurança stateless no caminho de retorno).
- **Zero exigência de agente**: funciona inteiramente com base na configuração do plano de controle da OCI, mesmo quando um firewall do sistema operacional ou um serviço parado dentro da VM convidada ainda não foi iniciado.
- **Atribuição exata de descarte**: quando um caminho falha, o Path Analyzer destaca exatamente o salto (por exemplo, import route distribution ausente no DRG ou regra de entrada ausente no NSG) que bloqueia o pacote.
- **Rastreamento entre VCNs e híbrido**: avalia caminhos que atravessam VCNs, LPGs, DRGs, circuitos FastConnect e túneis IPSec para apontar onde a propagação de rotas é interrompida.

### VCN Flow Logs

Os **VCN Flow Logs** registram metadados sobre o tráfego IP que entra e sai das VNICs dentro de uma VCN e enviam os registros ao **OCI Logging** (onde você pode pesquisá-los, criar alarmes ou transmiti-los ao OCI Connector Hub e plataformas SIEM). Diferentemente das capturas de pacotes, os flow logs nunca armazenam payloads dos pacotes; cada registro captura campos JSON estruturados incluindo `sourceAddress`, `destinationAddress`, `sourcePort`, `destinationPort`, `protocol`, `bytesOut` / `bytesIn`, `packets`, `startTime`, `endTime` e a **ação** de segurança (`ACCEPT` ou `REJECT`).

Os flow logs são habilitados como Service Logs em uma **sub-rede** (aplicando-se automaticamente a todas as VNICs atuais e futuras naquela sub-rede) ou em uma **VNIC** individual quando você precisa de solução de problemas direcionada sem registrar uma sub-rede inteira. Você também pode anexar um **`FLOWLOG` Capture Filter** para registrar apenas tráfego correspondente (por exemplo, registrar apenas pacotes `REJECT`, excluir tráfego ruidoso de health check ou filtrar blocos CIDR e portas específicos) para que as equipes de segurança inspecionem anomalias rapidamente sem esgotar cotas de retenção de logs.

### Virtual Test Access Points (VTAPs) e Capture Filters

Quando os metadados de 5-tupla nos VCN Flow Logs não são suficientes e as equipes de segurança precisam dos **payloads completos dos pacotes**, implante um **Virtual Test Access Point (VTAP)**. Um VTAP espelha o tráfego que passa por uma **origem** (como a VNIC de uma instância Compute, Load Balancer ou sistema de banco de dados) para um **destino** (um **Network Load Balancer** da OCI posicionado na frente de instâncias de inspeção de pacotes, IDS ou análise de tráfego). O NLB distribui os quadros espelhados entre o backend set de inspeção preservando os detalhes do pacote dentro de encapsulamento VXLAN (`VXLAN` porta UDP 4789), portanto seu appliance de inspeção deve suportar desencapsulamento VXLAN.

Lembre-se de três regras operacionais críticas de VTAP:

- **Capture Filter obrigatório**: todo VTAP vincula-se a um **Capture Filter** (`filterType: "VTAP"`) contendo regras ordenadas (`INCLUDE` ou `EXCLUDE`) que especificam direção (`INGRESS` ou `EGRESS`), protocolo, CIDRs de origem/destino e faixas de portas a espelhar. Sem regras correspondentes, nada é espelhado.
- **Opção de tamanho máximo de pacote**: você pode opcionalmente truncar pacotes espelhados com `maxPacketSize` quando os appliances precisarem apenas dos cabeçalhos de pacote em vez de payloads completos da aplicação.
- **Inicia no estado `STOPPED`**: criar um VTAP o deixa no estado `STOPPED` por padrão. Você deve **iniciar** explicitamente o VTAP (`oci network vtap update --is-vtap-enabled true` ou pelo Console) antes que o tráfego espelhado flua para o NLB de destino.

:::warning O Path Analyzer verifica a configuração da OCI, não firewalls do sistema operacional convidado
Se o Network Path Analyzer reportar `Reachable` em todas as VCN route tables, DRGs, Security Lists e NSGs, mas as conexões TCP ainda expirarem por timeout, inspecione o firewall do sistema operacional convidado (`iptables`, `nftables`, `firewalld`) e confirme se o daemon da aplicação está realmente escutando no IP e porta de destino.
:::

:::predict Uma equipe de conformidade exige inspeção completa de payload de todo tráfego na porta TCP 443 que chega a uma instância de API de pagamentos, sem alterar a latência de produção. Qual recurso da OCI você deve configurar?
Configure um **Capture Filter (`VTAP`)** correspondendo à porta TCP 443 e anexe um **VTAP** à VNIC da API de pagamentos direcionado a um **Network Load Balancer** conectado aos seus appliances de inspeção de pacotes, e depois habilite o VTAP. Os VCN Flow Logs registram apenas metadados de 5-tupla, e não payloads de pacotes.
:::

## Laboratório interativo: diagnósticos de rede somente leitura na OCI CLI

Execute comandos de diagnóstico somente leitura de `oci network` nesta sessão simulada do OCI Cloud Shell para inspecionar o inventário de VCNs, listar capture filters `VTAP` e verificar se o VTAP de inspeção está em execução ou parado.

```oca-lab
{
  "id": "oci-l-2-2f-ncc-cli",
  "type": "terminal",
  "guidedCLI": true,
  "title": "Diagnósticos somente leitura do Network Command Center via OCI CLI",
  "prompt": "Execute as três verificações somente leitura na OCI CLI para confirmar o ID da VCN, inspecionar capture filters VTAP e verificar o estado operacional do VTAP.",
  "trademark": "Sessão simulada da OCI CLI baseada na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "hostTitle": "operator@oci-cloudshell: ~ (us-ashburn-1)",
  "envBadge": "OCI CLI simulada (somente leitura)",
  "promptText": "operator@oci-cloudshell:~$",
  "inputLabel": "Entrada de comando da OCI CLI",
  "placeholder": "Digite um comando oci network e pressione Enter",
  "welcome": "OCI Cloud Shell simulado (us-ashburn-1). Todas as respostas são fixtures locais; nenhuma chamada à API de nuvem é executada.",
  "helpText": "Use Dica para visualizar o comando oci network somente leitura exato da etapa atual.",
  "tasks": [
    {
      "id": "oci-ncc-list-vcns",
      "prompt": "Tarefa 1: Liste as VCNs no compartimento ocid1.compartment.oc1..prod usando saída em tabela.",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network vcn list --compartment-id ocid1.compartment.oc1..prod --output table",
      "accept": [
        "^oci\\s+network\\s+vcn\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.prod\\s+--output\\s+table$"
      ],
      "output": "+--------------------+----------------+------------------------------+-----------------+\n| cidr-block         | display-name   | id                           | lifecycle-state |\n+--------------------+----------------+------------------------------+-----------------+\n| 10.20.0.0/16       | app-prod-vcn   | ocid1.vcn.oc1.iad.appprod01  | AVAILABLE       |\n| 10.40.0.0/16       | db-prod-vcn    | ocid1.vcn.oc1.iad.dbprod02   | AVAILABLE       |\n+--------------------+----------------+------------------------------+-----------------+",
      "success": "Verificadas as VCNs app-prod-vcn (ocid1.vcn.oc1.iad.appprod01) e db-prod-vcn.",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+vcn\\s+(create|update|delete)", "why": "Use um comando list somente leitura aqui; não modifique recursos de VCN." },
        { "match": "^oci\\s+network\\s+vcn\\s+list\\s+--compartment-id\\s+[^\\s]+$", "why": "Inclua --output table para formatar a tabela de VCNs do compartimento conforme solicitado." }
      ]
    },
    {
      "id": "oci-ncc-list-capture-filters",
      "prompt": "Tarefa 2: Liste os capture filters no compartimento ocid1.compartment.oc1..prod.",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network capture-filter list --compartment-id ocid1.compartment.oc1..prod",
      "accept": [
        "^oci\\s+network\\s+capture-filter\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.prod(\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"display-name\": \"vtap-tcp-1521-filter\",\n      \"filter-type\": \"VTAP\",\n      \"id\": \"ocid1.capturefilter.oc1.iad.cf1521\",\n      \"lifecycle-state\": \"AVAILABLE\"\n    }\n  ]\n}",
      "success": "Encontrado o capture filter vtap-tcp-1521-filter com filter-type VTAP.",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+capture-filter\\s+(create|delete|update)", "why": "Mantenha esta etapa somente leitura usando capture-filter list." }
      ]
    },
    {
      "id": "oci-ncc-get-vtap",
      "prompt": "Tarefa 3: Inspecione o VTAP ocid1.vtap.oc1.iad.appvtap01 para verificar se o espelhamento de pacotes está habilitado.",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network vtap get --vtap-id ocid1.vtap.oc1.iad.appvtap01",
      "accept": [
        "^oci\\s+network\\s+vtap\\s+get\\s+--vtap-id\\s+ocid1\\.vtap\\.oc1\\.iad\\.appvtap01$"
      ],
      "output": "{\n  \"data\": {\n    \"capture-filter-id\": \"ocid1.capturefilter.oc1.iad.cf1521\",\n    \"display-name\": \"app-to-db-vtap\",\n    \"id\": \"ocid1.vtap.oc1.iad.appvtap01\",\n    \"is-vtap-enabled\": false,\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"lifecycle-state-details\": \"STOPPED\",\n    \"source-id\": \"ocid1.vnic.oc1.iad.appvnic01\",\n    \"target-id\": \"ocid1.networkloadbalancer.oc1.iad.idsnlb01\"\n  }\n}",
      "success": "Diagnosticado por que nenhum quadro espelhado chegou ao idsnlb01: o VTAP ainda está no estado STOPPED (is-vtap-enabled: false).",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+vtap\\s+list", "why": "Use vtap get com --vtap-id ocid1.vtap.oc1.iad.appvtap01 para inspecionar o estado específico do VTAP." },
        { "match": "^oci\\s+network\\s+vtap\\s+update", "why": "Diagnostique primeiro o estado STOPPED em modo somente leitura antes de agendar uma alteração para habilitar o espelhamento." }
      ]
    }
  ]
}
```

## Fluxo de solução de problemas no Network Command Center

Quando um chamado de incidente chegar, siga uma progressão disciplinada da inspeção de plano de controle com impacto zero até a telemetria mais profunda no plano de dados. Cada estágio reduz a causa raiz preservando a largura de banda de produção e evitando reinicializações desnecessárias de hosts:

1. **Mapeie a topologia** com o **Network Visualizer** para confirmar se anexos, DRGs e sub-redes correspondem ao seu diagrama de arquitetura.
2. **Rastreie o fluxo** com o **Network Path Analyzer** (bidirecional) para identificar rotas de VCN ausentes, lacunas na distribuição de rotas do DRG ou regras de Security List/NSG bloqueando sem tocar nos pacotes de produção.
3. **Audite as decisões reais de tráfego** nos **VCN Flow Logs** (filtrados por um `FLOWLOG` Capture Filter, se necessário) para verificar se a OCI aceitou ou rejeitou conexões 5-tupla ao vivo.
4. **Espelhe pacotes** com um **VTAP** e um **Capture Filter** `VTAP` para uma frota de inspeção atrás de um NLB apenas quando inspeção em nível de payload ou análise de IDS for exigida, e lembre-se de verificar `is-vtap-enabled: true` após a criação.

:::exam-lens O que a prova 1Z0-1072-26 cobra sobre Network Command Center
Associe cada objetivo de solução de problemas ao serviço exato: **Network Visualizer** para diagramas de topologia regional, **Network Path Analyzer** para verificação de alcançabilidade no plano de controle (sem enviar pacotes, verificando rotas e segurança de ida e volta), **VCN Flow Logs** para metadados de conexão 5-tupla `ACCEPT`/`REJECT` no OCI Logging e **VTAPs + Capture Filters** para espelhamento de pacotes completos para um Network Load Balancer (observando que VTAPs iniciam no estado `STOPPED` ao serem criados).
:::
