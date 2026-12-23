---
id: ace-l-2.3b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: pt-br
title: "Regras de firewall, rotas e Cloud NAT"
summary: "Controle o tráfego com regras de firewall da VPC, tags ou contas de serviço, entenda o roteamento e dê acesso de saída às VMs privadas com o Cloud NAT."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/firewalls
    title: "VPC firewall rules (Google Cloud)"
    checked: 2026-11-23
    expect: ["implied", "priority"]
  - url: https://cloud.google.com/vpc/docs/routes
    title: "Routes (Google Cloud)"
    checked: 2026-11-23
    expect: ["routes"]
  - url: https://cloud.google.com/nat/docs/overview
    title: "Cloud NAT overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud nat"]
  - url: https://cloud.google.com/vpc/docs/using-firewalls
    title: "Use VPC firewall rules (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud compute firewall-rules create"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
A camada web em `app-eu4` precisa aceitar HTTPS da internet por meio de um balanceador de carga, a camada de banco de dados deve aceitar conexões apenas da camada web, e os administradores precisam alcançar VMs sem IP público. As VMs privadas também precisam baixar atualizações do sistema operacional. Uma revisão de segurança encontrou uma regra que permite SSH de `0.0.0.0/0`. Você refaz as regras e adiciona o acesso de saída.
:::

## Avaliação de firewall, rotas e Cloud NAT

### Regras de firewall da VPC

As regras de firewall da VPC permitem ou negam o tráfego de e para as interfaces das VMs. Elas são **com estado**: quando uma conexão é permitida em uma direção, as respostas são permitidas automaticamente. Cada regra tem uma direção (entrada ou saída), uma prioridade de 0 a 65535 (vence o número menor), uma ação (permitir ou negar), um alvo (a quais VMs a regra se aplica), uma origem ou destino, além de protocolos e portas.

Toda VPC tem duas **regras implícitas** que você não pode excluir: permitir toda a saída e negar toda a entrada, ambas com a menor prioridade (65535). Assim, por padrão, as VMs podem sair, e nada consegue entrar até que você adicione regras de permissão. Os novos projetos com a rede `default` também incluem regras como `default-allow-ssh` e `default-allow-icmp`, que a maioria das equipes remove.

Os **alvos** podem ser todas as instâncias da rede, instâncias com uma **tag de rede** específica ou instâncias que rodam com uma **conta de serviço** específica. As contas de serviço são mais fortes que as tags, porque apenas quem tem a permissão certa do IAM pode alterar qual conta uma VM usa, enquanto qualquer pessoa que pode editar uma VM pode alterar as suas tags. As origens podem ser intervalos de IP, tags ou contas de serviço.

As regras de firewall se aplicam no nível da VM, dentro da VPC. Para regras compartilhadas por muitos projetos, **políticas de firewall** podem ser anexadas à organização ou às pastas (políticas hierárquicas) ou a uma VPC, e podem usar tags seguras, parecidas com tags. Ordem de avaliação: políticas hierárquicas, depois as regras da VPC e as políticas de rede conforme configuradas, e por fim as regras implícitas.

### Rotas

Uma **rota** informa para onde enviar os pacotes de um intervalo de destino. Toda VPC tem uma **rota padrão gerada pelo sistema** para o gateway de internet (`0.0.0.0/0`) e uma **rota de sub-rede** para cada sub-rede, que faz o tráfego interno funcionar. Você pode adicionar **rotas estáticas personalizadas**, por exemplo para enviar o tráfego a um appliance virtual de rede, e **rotas dinâmicas** aprendidas pelo Cloud Router e pelo BGP a partir de VPN ou Interconnect. Vence o destino mais específico, e a prioridade desempata. Excluir a rota padrão remove o acesso à internet das VMs que a usam, o que é uma forma documentada de isolar uma rede.

### Cloud NAT

Uma VM sem IP externo não consegue acessar a internet para atualizações ou APIs externas. O **Cloud NAT** oferece tradução de endereços de rede de saída por meio de um **Cloud Router**, sem nenhuma VM no caminho dos dados. Ele permite que VMs privadas e nós do GKE iniciem conexões de saída, mas não permite conexões de entrada não solicitadas vindas da internet. O Cloud NAT é regional e se aplica às sub-redes escolhidas ou a todas. Ele não trata o tráfego para as APIs do Google quando o Private Google Access está ativo, porque esse tráfego usa rotas internas.

### Acesso administrativo sem IPs públicos

O **encaminhamento TCP do Identity-Aware Proxy (IAP)** permite que administradores alcancem SSH e RDP em VMs privadas depois que o IAP verifica a identidade deles. O firewall deve permitir a entrada a partir do intervalo do IAP `35.235.240.0/20` na porta. O OS Login vincula o acesso SSH aos papéis do IAM, em vez de chaves gerenciadas manualmente.

## Rastrear tráfego de entrada, saída e privado

Remova a regra perigosa e crie as regras específicas:

```bash
gcloud compute firewall-rules delete allow-ssh-anywhere -q

# HTTPS from Google Front Ends and health check ranges to web VMs (load balancer ranges)
gcloud compute firewall-rules create allow-lb-to-web \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:443 \
  --source-ranges=130.211.0.0/22,35.191.0.0/16 \
  --target-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Web tier to database tier only
gcloud compute firewall-rules create allow-web-to-db \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:5432 \
  --source-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com \
  --target-service-accounts=db-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Admin access through IAP
gcloud compute firewall-rules create allow-iap-ssh \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 --target-tags=admin-ssh
```

Conecte-se pelo IAP:

```bash
gcloud compute ssh web-tool --zone=europe-west4-a --tunnel-through-iap
```

Dê às VMs privadas acesso de saída com um roteador e um gateway NAT:

```bash
gcloud compute routers create nat-router --network=retail-vpc --region=europe-west4
gcloud compute routers nats create nat-eu4 --router=nat-router --region=europe-west4 \
  --auto-allocate-nat-external-ips --nat-all-subnet-ip-ranges --enable-logging
```

Teste e depure. A ferramenta **Connectivity Tests** analisa a alcançabilidade pela configuração, sem enviar pacotes, e o registro de regras de firewall registra as correspondências:

```bash
gcloud compute firewall-rules update allow-web-to-db --enable-logging
gcloud network-management connectivity-tests create web-to-db \
  --source-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1 \
  --destination-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/db-1 \
  --destination-port=5432 --protocol=TCP
```

### Exemplo de prioridade de regras

| Prioridade | Direção | Ação | Correspondência | Resultado |
|---|---|---|---|---|
| 1000 | Entrada | Permitir | tcp:443 dos intervalos do LB | VMs web acessíveis |
| 900 | Entrada | Negar | tcp:443 de 203.0.113.0/24 | Bloqueado, sobrepõe a prioridade 1000 |
| 65535 | Entrada | Negar | tudo (implícita) | Todo o restante bloqueado |

O número menor vence, então a negação em 900 derrota a permissão em 1000 para esse intervalo.

O equivalente em Terraform de uma regra é `google_compute_firewall` com `allow { protocol = "tcp" ports = ["5432"] }`, `source_service_accounts` e `target_service_accounts`.

### Diagnosticando uma conexão bloqueada

Quando a camada web não consegue alcançar o banco de dados, trabalhe a partir do ponto de vista do pacote. Primeiro, confirme que as duas VMs estão na mesma VPC e que existe uma rota, o que é automático para sub-redes de uma mesma VPC. Segundo, liste as regras de entrada que têm como alvo o banco de dados: alguma permite tcp:5432 a partir da origem da camada web (intervalo, tag ou conta de serviço)? Terceiro, verifique as prioridades: uma negação com número menor que o da sua permissão vence. Quarto, verifique se a VM de destino realmente escuta na porta, porque um firewall que permite o tráfego não ajuda um serviço que não está rodando. Um Connectivity Test cobre as três primeiras verificações e informa a regra exata que descarta o pacote, e o registro de regras de firewall mostra as correspondências em tempo real no Cloud Logging, no log `compute.googleapis.com/firewall`.

A saída merece o mesmo cuidado. A regra implícita de permitir toda a saída costuma ser substituída, em ambientes regulados, por uma regra explícita de negar toda a saída com baixa prioridade, mais permissões específicas, por exemplo para os intervalos das APIs do Google e para o caminho do NAT. Se você adicionar uma negação de saída, lembre-se dos destinos do Private Google Access, do servidor de metadados em 169.254.169.254 e do DNS, ou as VMs deixarão de iniciar corretamente. Para um cenário de prova em que uma VM "não consegue baixar pacotes", pense primeiro no Cloud NAT ou em um IP externo ausente, depois nas regras de saída e por fim no DNS.

As políticas de firewall hierárquicas adicionam uma segunda camada para equipes de segurança. Uma política na organização pode permitir os intervalos do IAP em todos os lugares e negar intervalos conhecidos como maliciosos, com uma ação `goto_next` para passar o restante do tráfego para as regras da VPC. Isso permite que os administradores imponham uma linha de base sem editar regras em cada projeto, enquanto as equipes dos projetos gerenciam as regras da aplicação dentro dela.

```oca-lab
{
  "id": "ace-l-2-3b-firewall-policy",
  "type": "policy",
  "title": "Auditoria de prioridades e tags de firewall VPC",
  "prompt": "Configure as regras mínimas para liberar HTTPS às VMs web, SSH somente da faixa IAP e manter SSH público (0.0.0.0/0) bloqueado.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "rules": [
    {
      "id": "fw-allow-https",
      "effect": "ALLOW",
      "subject": "0.0.0.0/0",
      "action": "tcp:443",
      "resource": "tag:web",
      "enabled": true
    },
    {
      "id": "fw-allow-ssh-iap",
      "effect": "ALLOW",
      "subject": "35.235.240.0/20",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": false
    },
    {
      "id": "fw-legacy-ssh-any",
      "effect": "ALLOW",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": true
    },
    {
      "id": "fw-deny-ssh-public",
      "effect": "DENY",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Cliente público conecta em HTTPS 443",
      "subject": "0.0.0.0/0",
      "action": "tcp:443",
      "resource": "tag:web",
      "expect": "ALLOW",
      "explain": "HTTPS público para VMs com tag web está permitido."
    },
    {
      "label": "SSH administrativo via Identity-Aware Proxy (IAP)",
      "subject": "35.235.240.0/20",
      "action": "tcp:22",
      "resource": "tag:web",
      "expect": "ALLOW",
      "explain": "Habilite a regra da faixa IAP (35.235.240.0/20) para encaminhamento SSH seguro."
    },
    {
      "label": "Internet pública tenta SSH direto 22",
      "subject": "0.0.0.0/0",
      "action": "tcp:22",
      "resource": "tag:web",
      "expect": "DENY",
      "explain": "Desabilite a regra legada 0.0.0.0/0 de SSH e bloqueie acesso público."
    }
  ]
}
```

## Pontos de atenção operacionais

- **Acreditar que a VPC permite todo o tráfego interno por padrão.** Apenas a rede `default` traz essa regra. As VPCs personalizadas começam com negação de entrada.
- **Usar tags como fronteiras de segurança.** Qualquer pessoa que pode editar uma instância pode adicionar uma tag. Use contas de serviço para as camadas sensíveis.
- **Esquecer os intervalos de verificação de integridade.** O balanceador de carga marca os backends como não saudáveis se as sondagens de `130.211.0.0/22` e `35.191.0.0/16` forem bloqueadas.
- **Permitir SSH a partir da internet.** Use o encaminhamento do IAP e o OS Login.
- **Esperar que o Cloud NAT permita entrada.** Ele trata apenas fluxos iniciados de dentro para fora.
- **Mesma prioridade para permissão e negação.** Em prioridade igual, a negação vence, então mantenha uma diferença intencional.

:::exam-lens O que o exame testa
- Escreva uma regra a partir dos requisitos: direção, prioridade, alvo, origem e portas.
- Conheça as regras implícitas e o efeito da prioridade.
- Escolha alvos por conta de serviço para um isolamento mais forte do que o de tags.
- Dê acesso de saída às VMs privadas com o Cloud NAT, e acesso administrativo com o IAP.
- Use os Connectivity Tests e os logs de firewall para diagnosticar tráfego bloqueado.
:::
