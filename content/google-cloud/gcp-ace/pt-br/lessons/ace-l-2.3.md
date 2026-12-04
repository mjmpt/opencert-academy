---
id: ace-l-2.3
exam: gcp-ace
lang: pt-br
title: "Redes VPC, sub-redes e endereçamento IP"
summary: "Desenhe e crie redes VPC em modo personalizado e sub-redes, reserve endereços IP e use o Private Google Access."
---

## Cenário

Um novo ambiente de produção precisa de uma rede. A empresa tem um intervalo local de 10.0.0.0/8 parcialmente em uso, planeja executar cargas de trabalho em duas regiões e quer VMs sem IP público que ainda consigam alcançar as APIs do Google. A rede padrão do novo projeto usa sub-redes criadas automaticamente, que se sobrepõem a partes do intervalo local. Você a substitui por um desenho planejado.

## O que você precisa saber

### Noções básicas de VPC

Uma **rede Virtual Private Cloud (VPC)** é uma rede global, definida por software, dentro de um projeto. Diferentemente de algumas nuvens, uma VPC do Google Cloud é **global**: uma mesma rede pode ter sub-redes em várias regiões, e VMs de regiões diferentes na mesma VPC podem se comunicar por IPs internos sem roteamento extra. As **sub-redes** são **regionais**, e cada uma tem um intervalo IPv4 primário e, opcionalmente, intervalos secundários (usados para Pods e Services do GKE). O intervalo de uma sub-rede pode ser expandido, mas não reduzido.

### Modo automático e modo personalizado

| Modo | O que faz | Uso |
|---|---|---|
| Modo automático | Cria uma sub-rede por região automaticamente, a partir de um bloco fixo (10.128.0.0/9) | Apenas testes rápidos |
| Modo personalizado | Você cria cada sub-rede e escolhe os seus intervalos | Produção e qualquer configuração híbrida |

Os intervalos do modo automático podem se sobrepor aos de redes locais ou de outras VPCs, o que bloqueia o peering e a VPN. Os desenhos de produção usam o modo personalizado. Uma rede em modo automático pode ser convertida para o modo personalizado, e essa mudança não pode ser revertida. O Google também cria uma rede `default` em novos projetos, a menos que uma política da organização impeça isso, e ela vem com regras de firewall permissivas, então a maioria das organizações a exclui.

### Endereços IP

- Os **IPs internos** vêm dos intervalos das sub-redes. Podem ser efêmeros ou estáticos reservados.
- Os **IPs externos** são públicos. Podem ser efêmeros ou estáticos reservados, e são cobrados. VMs sem um IP externo podem usar o Cloud NAT para acesso de saída à internet.
- Alguns endereços de cada sub-rede são reservados: o endereço de rede, o gateway padrão, o penúltimo endereço e o endereço de broadcast. Ou seja, o primeiro e os dois últimos endereços que parecem utilizáveis não ficam disponíveis para as VMs.
- Os **intervalos de IP de alias** permitem que uma mesma interface de VM tenha vários IPs, o que o GKE usa para os Pods.

### Private Google Access

Uma VM sem IP externo não consegue alcançar as APIs do Google pela internet. Ativar o **Private Google Access** na sub-rede dela permite que essas VMs alcancem as APIs e os serviços do Google usando roteamento interno. É uma configuração da sub-rede, e não da VM, e é o motivo pelo qual uma VM bloqueada ainda consegue acessar o Cloud Storage ou o Artifact Registry. Para acesso privado a serviços específicos do Google ou de parceiros, o **Private Service Connect** oferece endpoints dentro da sua VPC.

### Planejando os intervalos

Planeje os intervalos em uma tabela antes de criar qualquer coisa. Mantenha os intervalos sem sobreposição com a rede local, com outras VPCs com as quais você possa fazer peering e entre si. Deixe espaço para crescer: um /24 comporta cerca de 250 VMs, e um cluster GKE pode precisar de intervalos secundários de /14 ou maiores, dependendo do número de Pods.

## Como funciona na prática

Crie a VPC personalizada e duas sub-redes regionais com Private Google Access, logs de fluxo e um intervalo secundário para o GKE:

```bash
gcloud compute networks create retail-vpc --subnet-mode=custom --bgp-routing-mode=global

gcloud compute networks subnets create app-eu4 --network=retail-vpc \
  --region=europe-west4 --range=10.20.0.0/20 \
  --enable-private-ip-google-access --enable-flow-logs \
  --secondary-range=pods=10.64.0.0/14,services=10.68.0.0/20

gcloud compute networks subnets create app-eu1 --network=retail-vpc \
  --region=europe-west1 --range=10.21.0.0/20 \
  --enable-private-ip-google-access
```

Verifique, reserve um endereço e expanda uma sub-rede que ficou cheia:

```bash
gcloud compute networks subnets list --network=retail-vpc
gcloud compute addresses create ingress-ip --region=europe-west4
gcloud compute networks subnets expand-ip-range app-eu4 --region=europe-west4 --prefix-length=19
```

Exclua a rede `default` insegura, depois de confirmar que nada a usa:

```bash
gcloud compute firewall-rules list --filter="network:default" --format="value(name)" | xargs -r gcloud compute firewall-rules delete -q
gcloud compute networks delete default
```

A mesma rede no Terraform:

```hcl
resource "google_compute_network" "retail" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
  routing_mode            = "GLOBAL"
}

resource "google_compute_subnetwork" "app_eu4" {
  name                     = "app-eu4"
  region                   = "europe-west4"
  network                  = google_compute_network.retail.id
  ip_cidr_range            = "10.20.0.0/20"
  private_ip_google_access = true
}
```

### Um plano de intervalos

| Finalidade | Intervalo | Região |
|---|---|---|
| Sub-rede da aplicação | 10.20.0.0/20 | europe-west4 |
| Sub-rede da aplicação | 10.21.0.0/20 | europe-west1 |
| Pods do GKE | 10.64.0.0/14 | europe-west4 |
| Services do GKE | 10.68.0.0/20 | europe-west4 |
| Rede local | 10.0.0.0/16 | fora do Google Cloud |

Nenhum desses intervalos se sobrepõe, o que mantém possíveis a VPN e o peering no futuro.

### Lendo um plano de rede como administrador

Ao revisar um desenho, verifique quatro coisas. A primeira é a **sobreposição**: liste todos os intervalos, incluindo os de redes locais, de parceiros e de outras VPCs, e confirme que nenhum colide. A segunda é a **folga**: para cada sub-rede, estime o número de VMs, de endereços de balanceadores de carga internos e de nós do GKE, e multiplique pelo crescimento que você espera em dois anos. A terceira é o **posicionamento**: sub-redes nas regiões onde as cargas rodam, com uma segunda região para recuperação. A quarta é a **saída**: decida como as VMs privadas alcançam a internet (Cloud NAT) e as APIs do Google (Private Google Access ou Private Service Connect).

Dois detalhes causam erros na prova. O DNS interno funciona dentro de uma VPC sem nenhuma configuração: cada VM recebe um nome como `web-tool.europe-west4-a.c.ecom-web-dev-4822.internal`, e o Cloud DNS pode adicionar zonas privadas para os seus próprios nomes. E a VPC roteia entre sub-redes automaticamente, então VMs em `europe-west4` e `europe-west1` conseguem se comunicar quando as regras de firewall permitem, e o tráfego entre regiões usa o backbone do Google.

Para o GKE, use clusters nativos de VPC com intervalos secundários nomeados na sub-rede. Os Pods então recebem IPs de alias roteáveis, o que permite que as regras de firewall e os logs de fluxo enxerguem os endereços dos Pods. Uma sub-rede com `purpose=PRIVATE` é uma sub-rede normal, enquanto existem finalidades especiais para sub-redes somente-proxy usadas por balanceadores baseados em Envoy e para o Private Service Connect.

Os logs de fluxo merecem uma menção. Ativar os VPC Flow Logs em uma sub-rede gera amostras de registros de tráfego para solução de problemas e análise de segurança, com um custo proporcional ao volume. Ative-os em sub-redes sensíveis com uma taxa de amostragem e escolhas de metadados que equilibrem custo e detalhe, e envie-os para um destino que a sua equipe de segurança controle.

## Armadilhas comuns

- **Manter a rede default.** Ela tem regras amplas e intervalos sobrepostos. Substitua-a.
- **Usar o modo automático em produção.** A sobreposição com a rede local quebra as ligações híbridas.
- **Planejar /24 para tudo.** O GKE e os clusters grandes podem esgotar um intervalo pequeno, e reduzi-lo não é possível.
- **Esquecer o Private Google Access.** As VMs privadas então não conseguem alcançar o Cloud Storage nem o Artifact Registry.
- **Presumir que as sub-redes são globais.** As sub-redes são regionais, enquanto a VPC é global.
- **Liberar um IP estático reservado que está em uso por um registro de DNS.** Acompanhe as reservas.

## Foco do exame

- Escolha o modo personalizado em vez do automático e explique por quê.
- Saiba que as VPCs são globais e as sub-redes são regionais.
- Use o Private Google Access para que VMs sem IP externo alcancem as APIs do Google.
- Crie redes, sub-redes e endereços reservados com o gcloud.
- Planeje intervalos sem sobreposição para cenários híbridos e de peering.

## Resumo

- Uma VPC é global, e as sub-redes são regionais, com intervalos expansíveis.
- Use o modo personalizado para produção e planeje os intervalos antes de criá-los.
- Os IPs internos vêm das sub-redes; os IPs externos são opcionais e cobrados.
- O Private Google Access dá às VMs privadas uma rota para as APIs do Google.
- Os intervalos secundários dão suporte aos Pods e Services do GKE.
- Remova a rede default quando a política permitir.
