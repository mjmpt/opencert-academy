---
id: ace-l-3.3
exam: gcp-ace
lang: pt-br
title: "Gerenciando redes: VPC compartilhada, peering e Private Service Connect"
summary: "Compartilhe redes entre projetos com a VPC compartilhada, conecte VPCs com peering, publique serviços de forma privada e diagnostique a conectividade."
---

## Cenário

O varejista agora tem doze projetos em três departamentos, e cada um criou a sua própria VPC. Intervalos sobrepostos bloqueiam um peering planejado, as regras de firewall variam de equipe para equipe, e o engenheiro de rede não consegue ver o tráfego entre projetos. A liderança quer uma rede gerenciada de forma centralizada, que as equipes de aplicação usem sem serem donas dela, além de uma conexão privada com o serviço de um parceiro.

## O que você precisa saber

### VPC compartilhada

A **VPC compartilhada** permite que uma organização conecte recursos de vários projetos a uma única rede VPC que fica em um **projeto host**. Os projetos que a usam são os **projetos de serviço**. As sub-redes pertencem à rede do projeto host, e os recursos dos projetos de serviço, como VMs e clusters GKE, recebem IPs internos dessas sub-redes. Os engenheiros centrais de rede e de segurança gerenciam sub-redes, regras de firewall, rotas e VPN no projeto host, e as equipes de aplicação criam recursos nos seus próprios projetos de serviço, com faturamento, IAM e cotas próprios.

Requisitos e papéis:

| Item | Detalhe |
|---|---|
| Exige uma organização | A VPC compartilhada só está disponível dentro de uma organização |
| Shared VPC Admin | `roles/compute.xpnAdmin`, ativa o projeto host e vincula os projetos de serviço |
| Acesso no nível da sub-rede | `roles/compute.networkUser` em uma sub-rede ou no projeto host permite que um usuário do projeto de serviço a utilize |
| Um host por projeto de serviço | Um projeto de serviço se vincula a exatamente um projeto host |
| O projeto host não pode ser um projeto de serviço | Os papéis são exclusivos |

As concessões de `networkUser` no nível da sub-rede são o desenho de menor privilégio: a equipe financeira pode usar apenas as sub-redes financeiras, mesmo que a rede seja compartilhada.

### Peering de VPC

O **Peering de VPC** conecta duas redes VPC, no mesmo projeto, em projetos diferentes ou em organizações diferentes, por IPs internos, usando a rede do Google sem gateways. Os dois lados precisam criar um peering para que ele fique ativo. Regras-chave:

- As sub-redes com peering não podem se sobrepor.
- O peering **não é transitivo**. Se A faz peering com B e B faz peering com C, A não consegue alcançar C passando por B.
- Cada rede mantém suas próprias regras de firewall e rotas, e as rotas personalizadas só são trocadas se você ativar a importação e a exportação.
- O peering tem limites no número de peerings e de regras de encaminhamento, o que importa em desenhos grandes.

### Escolhendo entre compartilhar e fazer peering

| Necessidade | Escolha |
|---|---|
| Controle central de uma rede usada por muitas equipes | VPC compartilhada |
| Conectar redes de donos independentes (parceiros, outras unidades de negócio) | Peering de VPC |
| Publicar um serviço para muitos consumidores sem expor a rede | Private Service Connect |
| Alcançar as APIs do Google de forma privada | Private Google Access ou um endpoint do Private Service Connect |

### Private Service Connect

O **Private Service Connect (PSC)** expõe um serviço por meio de um **endpoint** com um IP interno na VPC do consumidor. O produtor publica um **anexo de serviço (service attachment)**. Os consumidores se conectam sem peering e sem preocupação com sobreposição, já que o tráfego passa por tradução de endereços de rede. O PSC também consegue alcançar as APIs do Google e serviços gerenciados, como o Cloud SQL, com endereços privados.

### Testes de conectividade e dados de fluxo

A **Network Intelligence Center** inclui os Connectivity Tests, a Network Topology e o Performance Dashboard. Os VPC Flow Logs, o registro de regras de firewall e o espelhamento de pacotes oferecem evidências para diagnóstico e segurança.

## Como funciona na prática

Crie o projeto host e vincule dois projetos de serviço. Você precisa do papel Shared VPC Admin na organização ou na pasta:

```bash
gcloud compute shared-vpc enable net-hub-prod
gcloud compute shared-vpc associated-projects add ecom-web-prod-4821 --host-project=net-hub-prod
gcloud compute shared-vpc associated-projects add fin-app-prod-5530 --host-project=net-hub-prod
```

Permita que uma equipe use apenas a sub-rede dela:

```bash
gcloud compute networks subnets add-iam-policy-binding fin-eu4 \
  --project=net-hub-prod --region=europe-west4 \
  --member="group:finance-devs@retail.example" --role="roles/compute.networkUser"
```

Crie uma VM em um projeto de serviço na sub-rede compartilhada, informando o caminho completo da sub-rede:

```bash
gcloud compute instances create fin-report-1 --project=fin-app-prod-5530 --zone=europe-west4-a \
  --subnet=projects/net-hub-prod/regions/europe-west4/subnetworks/fin-eu4 --no-address
```

Para o GKE em um projeto de serviço, o agente de serviço do GKE e a conta de serviço das APIs do Google também precisam de `roles/compute.networkUser` e `roles/container.hostServiceAgentUser` no projeto host.

Faça o peering de duas VPCs independentes. O comando precisa ser executado nos dois lados:

```bash
gcloud compute networks peerings create to-partner --network=retail-vpc \
  --peer-project=partner-prod-1 --peer-network=partner-vpc \
  --import-custom-routes --export-custom-routes
# o parceiro executa o comando espelho a partir do projeto dele
gcloud compute networks peerings list --network=retail-vpc
```

Publique um serviço interno com o Private Service Connect. O produtor cria um anexo de serviço, e o consumidor cria um endpoint:

```bash
gcloud compute service-attachments create orders-api \
  --region=europe-west4 --producer-forwarding-rule=orders-ilb-fr \
  --connection-preference=ACCEPT_MANUAL --consumer-accept-list=partner-prod-1=5 \
  --nat-subnets=psc-nat-subnet

gcloud compute addresses create orders-endpoint-ip --region=europe-west4 --subnet=partner-subnet
gcloud compute forwarding-rules create orders-endpoint --region=europe-west4 \
  --network=partner-vpc --address=orders-endpoint-ip \
  --target-service-attachment=projects/ecom-web-prod-4821/regions/europe-west4/serviceAttachments/orders-api
```

Verifique as rotas e os firewalls efetivos de uma VM, uma visão rápida quando uma conexão falha:

```bash
gcloud compute networks get-effective-firewalls retail-vpc
gcloud compute routes list --filter="network:retail-vpc" --format="table(name,destRange,nextHopGateway,nextHopPeering,priority)"
```

### Ordem de diagnóstico

1. A origem e o destino compartilham uma VPC, um peering ou um anexo de VPC compartilhada?
2. Os intervalos se sobrepõem? O peering e a VPN não funcionarão se isso acontecer.
3. Existe uma rota? Verifique as rotas efetivas.
4. Uma regra de firewall permite o fluxo na direção correta?
5. O serviço está escutando, e a verificação de integridade concorda?

### Migrando doze redes de projetos para uma só

O varejista não consegue trocar tudo de uma vez. Um plano realista tem quatro etapas. Primeiro, faça o inventário dos intervalos de cada projeto e escolha um plano sem sobreposição para o novo projeto host, usando intervalos que também evitem o data center local. Segundo, construa a rede do projeto host com sub-redes personalizadas, bases de firewall (negar por padrão, com permissões para o IAP e para as verificações de integridade) e Cloud NAT. Terceiro, mova as cargas de trabalho gradualmente: as VMs não mudam de rede no lugar, então crie novas instâncias ou templates de grupos de instâncias gerenciados nas sub-redes compartilhadas, desloque o tráfego pelo balanceador de carga e exclua as antigas. Os clusters GKE são recriados nas sub-redes compartilhadas com intervalos secundários. Quarto, remova as VPCs antigas dos projetos e, quando alguma rede antiga precisar permanecer por um tempo, faça o peering dela com a VPC compartilhada como uma ponte temporária, desde que os intervalos não se sobreponham.

A centralização também muda as responsabilidades. A equipe de rede é dona das sub-redes, das rotas e das regras de firewall, então as equipes de aplicação precisam pedir uma regra para abrir uma porta. Resolva isso com um processo de autoatendimento: um repositório de Terraform para as regras de firewall, revisado pela equipe de rede, com alvos por conta de serviço, para que as equipes abram portas apenas para as suas próprias cargas de trabalho. Use restrições de política da organização, como `compute.restrictSharedVpcSubnetworks` e `compute.restrictVpcPeering`, para impedir que os projetos criem conexões não planejadas.

## Armadilhas comuns

- **Presumir que o peering é transitivo.** Conecte cada par ou use um hub com proxy ou VPN.
- **Conceder `networkUser` no projeto host inteiro.** Prefira concessões no nível da sub-rede.
- **Intervalos sobrepostos.** Eles bloqueiam o peering e as ligações híbridas, e não podem ser corrigidos sem recriar as sub-redes.
- **Esquecer o segundo lado de um peering.** O estado permanece INACTIVE até que os dois lados existam.
- **Usar a VPC compartilhada sem uma organização.** Ela não está disponível.
- **Faltar os papéis do agente de serviço do GKE.** A criação do cluster falha com erros de permissão no projeto host.

## Foco do exame

- Escolha entre VPC compartilhada, peering ou Private Service Connect a partir do requisito.
- Cite os papéis para a administração da VPC compartilhada e para o uso das sub-redes.
- Informe os limites do peering: sobreposição, não transitividade e criação nos dois lados.
- Diagnostique a alcançabilidade com rotas, firewalls e Connectivity Tests.
- Reconheça quando o Private Google Access ou o PSC substituem caminhos públicos.

## Resumo

- A VPC compartilhada centraliza o controle da rede enquanto os projetos mantêm os próprios recursos e o faturamento.
- O peering liga duas redes de forma privada, mas não é transitivo e exige intervalos únicos.
- O Private Service Connect publica serviços sem expor redes inteiras.
- O IAM no nível da sub-rede mantém as redes compartilhadas com o menor privilégio.
- A Network Intelligence Center e os logs de fluxo oferecem evidências.
- Planeje o espaço de endereços antes de qualquer conexão.
