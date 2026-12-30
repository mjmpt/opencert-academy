---
id: oci-l-2.1d
exam: oracle-1z0-1072-26
lang: pt-br
title: "Security Lists, Network Security Groups e regras stateful"
summary: "Compare Security Lists em nível de subnet com Network Security Groups em nível de VNIC, gerencie regras stateful versus stateless e acompanhe a ordem de avaliação por união."
---

:::brief Regras excessivamente permissivas de subnet durante auditoria de microssegmentação
Uma auditoria de segurança sinalizou uma VCN de e-commerce porque toda instância em uma subnet regional compartilhada de aplicação herda uma regra legada de Security List permitindo SSH a partir de `0.0.0.0/0`. Enquanto isso, a equipe de operações precisa que os nós de banco de dados aceitem conexões na porta TCP 1521 estritamente dos servidores de aplicação, sem abrir essa porta para proxies web que compartilham a mesma subnet privada. Remover a entrada excessivamente ampla da Security List e aplicar Network Security Groups em nível de VNIC restaura o isolamento de privilégio mínimo.
:::

## Security Lists vs Network Security Groups (NSGs)

A OCI fornece dois mecanismos de firewall virtual para filtrar entrada e saída de pacotes dentro de uma VCN: **Security Lists** e **Network Security Groups (NSGs)**. Ambos aplicam regras **somente de permissão (allow-only)** (não existem regras explícitas de negação; qualquer pacote não correspondido por uma regra allow ativa é descartado por negação implícita). Contudo, eles diferem no ponto onde são anexados e em como identificam os pares de comunicação.

| Recurso | Security List | Network Security Group (NSG) |
|---|---|---|
| Nível de anexo | Nível de subnet (aplica-se a todas as VNICs na subnet) | Nível de VNIC (aplica-se apenas às VNICs atribuídas ao NSG) |
| Alvo de origem / destino | Apenas bloco CIDR ou rótulo CIDR de serviço | Bloco CIDR, rótulo CIDR de serviço ou **outro NSG** |
| Microssegmentação dentro de uma subnet | Não consegue diferenciar entre VNICs na mesma subnet | Isola papéis dentro da mesma subnet de forma limpa |
| Recomendação da Oracle | Apenas legado ou linha de base compartilhada de subnet | Mecanismo preferido para novas arquiteturas |
| Avaliação com outros controles | União de todas as Security Lists na subnet e todos os NSGs na VNIC | União de todos os NSGs na VNIC e todas as Security Lists na subnet |

Como um NSG pode especificar **outro NSG** como origem ou destino, o NSG do seu banco de dados pode permitir TCP 1521 a partir de `app-tier-nsg` independentemente de qual subnet ou quais endereços IP as instâncias de aplicação ocupam. Quando o auto scaling adiciona novas instâncias de aplicação dentro de `app-tier-nsg`, o acesso ao banco de dados funciona automaticamente sem editar listas de CIDRs.

## Como a OCI avalia Security Lists e NSGs

Cada VNIC pode pertencer a até cinco NSGs, e sua subnet pode associar-se a até cinco Security Lists. Quando um pacote entra ou sai de uma VNIC, a OCI avalia a **união** de todas as regras em:

1. Todas as Security Lists anexadas à subnet da VNIC.
2. Todos os Network Security Groups atribuídos diretamente àquela VNIC.

Se **qualquer regra única** entre essas Security Lists ou NSGs permitir o pacote, a OCI o autoriza. Como as regras da OCI são somente de permissão e combinadas por união, você **não pode** usar um NSG para bloquear tráfego que uma Security List excessivamente ampla já permite na subnet. Para impor privilégio mínimo, remova regras amplas da Security List da subnet (ou anexe uma Security List vazia) e coloque regras de permissão específicas por papel dentro de NSGs.

## Regras de segurança stateful vs stateless

Cada regra de entrada (ingress) ou saída (egress) em uma Security List ou NSG é marcada como **stateful** (o padrão) ou **stateless**. Compreender o rastreamento de conexões evita timeouts sutis em serviços de alto throughput e load balancers.

- **Regras stateful**: a OCI rastreia conexões ativas em uma tabela de estado. Quando uma requisição de entrada corresponde a uma regra de ingress stateful (por exemplo, TCP 443 para um servidor web), o tráfego de retorno dessa conexão é automaticamente permitido na saída mesmo sem uma regra de egress correspondente. Da mesma forma, o tráfego de retorno para um fluxo stateful de saída é automaticamente permitido na entrada.
- **Regras stateless**: a OCI executa zero rastreamento de conexão (`isStateless: true`). Você deve definir explicitamente **tanto** a regra de requisição de entrada quanto a regra de resposta de saída (e vice-versa), incluindo a faixa de portas efêmeras de origem do cliente (`1024-65535`).

Administradores usam regras stateless quando contagens altas de conexões (como milhões de sessões UDP de curta duração ou sessões web de alto volume) se aproximam dos limites de rastreamento de estado de conexões, ou quando o roteamento assimétrico exige que pacotes entrem por um caminho e saiam por outro.

:::warning Nunca misture regras stateful e stateless para o mesmo fluxo de tráfego
Se uma regra de ingress for stateless e a regra de egress de retorno correspondente for stateful (ou vice-versa), a OCI não consegue corresponder o estado da conexão de maneira consistente e descarta pacotes de retorno. Mantenha ambas as direções de qualquer fluxo todas stateful ou todas stateless.
:::

## Projeto de regras stateless e faixas de portas efêmeras

Quando um engenheiro altera uma regra para stateless (`isStateless: true`), a OCI para de rastrear o estado TCP ou sessões UDP para essa regra. Considere um servidor web stateless de alto throughput escutando na porta TCP 443 atendendo clientes externos a partir de `0.0.0.0/0`:

1. **Regra de ingress**: permitir protocolo `6` (TCP), origem `0.0.0.0/0`, porta de origem `All`, porta de destino `443`, `isStateless: true`.
2. **Regra de egress**: permitir protocolo `6` (TCP), destino `0.0.0.0/0`, porta de origem `443`, porta de destino **`1024-65535`** (a faixa de portas efêmeras do cliente), `isStateless: true`.

Se você esquecer a regra de egress stateless ou restringir a porta de destino para `443` na saída, o servidor web recebe o pacote SYN do cliente, tenta responder para a porta de origem efêmera aleatória do cliente, e a OCI descarta cada SYN-ACK silenciosamente na fronteira da VNIC. Da mesma forma, para chamadas de saída de uma instância usando regras stateless, você precisa de uma regra de egress stateless para a porta do serviço de destino e uma regra de ingress stateless permitindo a porta de origem `<porta-destino>` de volta para as portas efêmeras locais `1024-65535`.

## Regras da Default Security List a revisar

Quando a OCI cria uma VCN com recursos padrão, a Default Security List inclui quatro regras stateful iniciais:

- **Ingress**: porta TCP 22 (SSH) de `0.0.0.0/0` (aberta para o mundo se usada em uma subnet pública).
- **Ingress**: ICMP Tipo 3, Código 4 (Fragmentation Needed) de `0.0.0.0/0` (necessário para Path MTU Discovery).
- **Ingress**: ICMP Tipo 3 (todos os códigos) do bloco CIDR da VCN.
- **Egress**: todos os protocolos (`all`) para `0.0.0.0/0`.

Em subnets de produção, remova ou restrinja imediatamente a regra de TCP 22 de `0.0.0.0/0` para que apenas sua subnet bastion ou o CIDR da VPN corporativa possa iniciar SSH. Mantenha ICMP Tipo 3 Código 4 permitido para que o Path MTU Discovery funcione corretamente através de VPNs e links de peering.

:::predict A Security List de uma subnet permite TCP porta 22 stateful a partir de `0.0.0.0/0`. Um administrador anexa a uma VNIC de banco de dados um NSG que permite apenas TCP porta 1521 a partir de `app-nsg`. Um host na internet ainda consegue alcançar a porta TCP 22 nessa VNIC de banco de dados se ela tiver um IP público?
Sim. A OCI avalia a união das Security Lists da subnet e dos NSGs da VNIC. Como a Security List já permite TCP 22 a partir de `0.0.0.0/0`, o NSG não consegue sobrescrever nem negar essa regra. Você deve remover a regra ampla de TCP 22 da Security List.
:::

## Laboratório interativo: avaliação por união de Security List e NSG na OCI

Neste simulador de política allow-only, inspecione como a OCI combina Security Lists de subnet e NSGs de VNIC. Desabilite a regra legada ampla da Security List (`SL-LEGACY-SSH-ALL`) e habilite a regra com escopo do NSG (`NSG-APP-TO-DB-1521`) para que apenas os caminhos aprovados passem e o tráfego não autorizado caia na negação implícita da OCI.

```oca-lab
{
  "id": "oci-l-2-1d-nsg-security-rules",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Avaliação Allow-Only de Security List e NSG na OCI",
  "prompt": "Regras de segurança da OCI são allow-only com negação implícita. Desabilite a regra legada ampla da Security List e habilite a regra de NSG para porta 1521 app-para-DB para que todas as quatro verificações atendam ao privilégio mínimo.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "rules": [
    {
      "id": "SL-LEGACY-SSH-ALL",
      "effect": "ALLOW",
      "subject": "*",
      "action": "TCP-22",
      "resource": "*",
      "enabled": true
    },
    {
      "id": "NSG-BASTION-SSH",
      "effect": "ALLOW",
      "subject": "Bastion-NSG",
      "action": "TCP-22",
      "resource": "App-VNIC",
      "enabled": true
    },
    {
      "id": "NSG-APP-TO-DB-1521",
      "effect": "ALLOW",
      "subject": "App-NSG",
      "action": "TCP-1521",
      "resource": "DB-VNIC",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Bastion host inicia SSH (TCP 22) para App-VNIC",
      "subject": "Bastion-NSG",
      "action": "TCP-22",
      "resource": "App-VNIC",
      "expect": "ALLOW",
      "explain": "NSG-BASTION-SSH permite SSH especificamente de Bastion-NSG para App-VNIC."
    },
    {
      "label": "Servidor de aplicação conecta na TCP 1521 em DB-VNIC",
      "subject": "App-NSG",
      "action": "TCP-1521",
      "resource": "DB-VNIC",
      "expect": "ALLOW",
      "explain": "Habilite NSG-APP-TO-DB-1521 para que App-NSG possa alcançar o listener do banco de dados na porta 1521."
    },
    {
      "label": "Host não confiável da internet tenta SSH (TCP 22) em DB-VNIC",
      "subject": "Internet-0.0.0.0/0",
      "action": "TCP-22",
      "resource": "DB-VNIC",
      "expect": "DENY",
      "explain": "Desabilite SL-LEGACY-SSH-ALL. Como as regras da OCI são allow-only e combinadas por união, deixar a regra da Security List ativa expõe todas as VNICs da subnet."
    },
    {
      "label": "Proxy web na mesma subnet testa TCP 1521 em DB-VNIC",
      "subject": "Web-NSG",
      "action": "TCP-1521",
      "resource": "DB-VNIC",
      "expect": "DENY",
      "explain": "Nenhuma regra de NSG ou Security List concede a Web-NSG acesso à TCP 1521, portanto a negação implícita descarta o pacote."
    }
  ]
}
```

## Criando NSGs e regras stateless via OCI CLI

Use comandos `oci network nsg` para construir microssegmentação NSG-para-NSG e verificar anexos de security lists em subnets existentes.

```bash
# Criar um NSG para a camada de banco de dados
oci network nsg create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name db-tier-nsg

# Adicionar uma regra de ingress stateful permitindo TCP 1521 a partir do OCID do NSG da aplicação
oci network nsg rules add \
  --nsg-id ocid1.networksecuritygroup.oc1.iad.exampledbnsg \
  --security-rules '[
    {
      "direction": "INGRESS",
      "protocol": "6",
      "source": "ocid1.networksecuritygroup.oc1.iad.exampleappnsg",
      "sourceType": "NETWORK_SECURITY_GROUP",
      "isStateless": false,
      "tcpOptions": {
        "destinationPortRange": {"min": 1521, "max": 1521}
      }
    }
  ]'

# Inspecionar Security Lists na VCN para auditar regras amplas 0.0.0.0/0
oci network security-list list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --output table
```

Ao escrever regras de segurança em JSON para a OCI CLI, TCP usa o número de protocolo IANA `"6"`, UDP usa `"17"` e ICMP usa `"1"`. Definir `"sourceType": "NETWORK_SECURITY_GROUP"` instrui a OCI a avaliar a associação ao NSG de origem em vez de corresponder a um bloco CIDR.

:::exam-lens O que o exame 1Z0-1072-26 cobra sobre Security Lists e NSGs
Espere questões testando que **NSGs se aplicam no nível da VNIC** e permitem **regras NSG-para-NSG**, enquanto Security Lists se aplicam a todas as VNICs em uma **subnet**. Lembre-se de que a OCI avalia a **união** de todas as Security Lists e NSGs (não existem regras explícitas de negação), regras **stateful** rastreiam e permitem automaticamente os fluxos de retorno e regras **stateless** exigem regras bidirecionais explícitas incluindo portas efêmeras (`1024-65535`).
:::
