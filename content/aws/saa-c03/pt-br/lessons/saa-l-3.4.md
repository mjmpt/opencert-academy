---
id: saa-l-3.4
exam: saa-c03
lang: pt-br
title: "Projeto de arquitetura de rede: estrutura da VPC, endereçamento IP, roteamento, peering e Transit Gateway"
summary: "Planeje os intervalos CIDR e as camadas de sub-redes da VPC e conecte muitas VPCs com peering, Transit Gateway e serviços compartilhados."
---

## Cenário

Um varejista passa de uma conta da AWS para doze, e cada equipe criou a própria VPC com o mesmo intervalo 10.0.0.0/16. Agora a equipe de serviços compartilhados não consegue conectar as VPCs, porque endereços sobrepostos não podem ser roteados. Enquanto isso, a rede local precisa alcançar todas as VPCs, e uma malha rápida de peering exigiria dezenas de conexões. Você deve criar um plano de endereçamento e uma topologia que escale para cinquenta VPCs.

## O que você precisa saber

### Endereçamento de VPC

Uma VPC tem um bloco CIDR IPv4 entre /16 e /28 (e pode ter blocos CIDR secundários), além de um bloco IPv6 opcional. As sub-redes ocupam uma parte do intervalo da VPC e ficam em uma única AZ. A AWS reserva cinco endereços IP em cada sub-rede (os quatro primeiros e o último), então uma /24 tem 251 endereços utilizáveis. Regras de planejamento:

- **Não sobreponha** intervalos entre VPCs nem com redes locais que você vai conectar. Use intervalos privados da RFC 1918: 10.0.0.0/8, 172.16.0.0/12 e 192.168.0.0/16.
- Planeje para o crescimento: aloque blocos maiores que o necessário (uma /16 por VPC, uma /20 ou /24 por sub-rede) e reserve intervalos por conta e por Região em um plano central de gestão de endereços IP. O **Amazon VPC IP Address Manager (IPAM)** acompanha e aloca CIDRs entre contas e Regiões.
- Use **sub-redes separadas por camada e por AZ**: pública, de aplicação, de dados e, às vezes, sub-redes de endpoints e de gerenciamento. Dimensione as sub-redes para o número de ENIs, porque serviços como o Lambda em uma VPC, os pods do EKS e os endpoints de interface consomem endereços.
- Considere IPv6: VPCs em pilha dupla (dual-stack) evitam NAT para o tráfego IPv6 de saída, usando um gateway de internet somente de saída.

### Roteamento

Cada sub-rede é associada a uma tabela de rotas. A rota `local` é automática. Acrescente rotas para um gateway de internet, um gateway NAT, uma conexão de peering de VPC, um Transit Gateway, um gateway privado virtual, um endpoint de VPC ou uma interface de rede. A **correspondência de prefixo mais longo** vence. As rotas não são transitivas no peering: se A faz peering com B e B com C, A não alcança C passando por B. As associações de borda e as tabelas de rotas de gateway permitem que appliances de inspeção fiquem no caminho.

### Peering de VPC

Uma **conexão de peering de VPC** é um enlace privado um a um entre duas VPCs, na mesma conta ou em contas diferentes, e na mesma Região ou em Regiões diferentes. O tráfego permanece na rede da AWS, sem gargalo de gateway ou de largura de banda, e o peering na mesma Região não tem taxa por hora (a cobrança de transferência de dados se aplica entre AZs e Regiões). Limites: sem CIDRs sobrepostos, sem roteamento transitivo, sem roteamento de borda para borda pela VPN ou pelo gateway de internet do peer, e cada lado precisa de rotas e de regras de grupos de segurança. O peering serve a um número pequeno de VPCs. Com N VPCs, uma malha completa precisa de N(N-1)/2 conexões, o que se torna inviável (50 VPCs exigiriam 1.225).

### AWS Transit Gateway

Um **Transit Gateway** é um hub regional que conecta VPCs, conexões VPN e gateways do Direct Connect, em um modelo hub e spoke. Cada VPC cria um **anexo** (attachment). O roteamento é controlado por **tabelas de rotas do Transit Gateway**, que permitem segmentação, por exemplo, separar produção de desenvolvimento ou forçar o tráfego por uma VPC de inspeção. Propriedades:

- Roteamento transitivo entre anexos, se as tabelas de rotas permitirem.
- Suporta **peering entre Regiões** entre Transit Gateways, e multicast.
- Compartilhado entre contas com o AWS RAM.
- Cobra por hora de anexo e por GB processado.
- Escala para milhares de VPCs, com alta largura de banda por anexo de VPC (com um limite por anexo).

| Característica | Peering de VPC | Transit Gateway |
|---|---|---|
| Topologia | Um a um | Hub e spoke |
| Transitivo | Não | Sim, por tabela de rotas |
| Escala | Poucas VPCs | Centenas ou milhares |
| Custo | Somente transferência de dados (mesma Região) | Taxa horária por anexo mais processamento de dados |
| Inspeção centralizada | Difícil | Natural |
| Largura de banda | Sem limite de gateway | Limite por anexo |

### Outros padrões de conexão

O **AWS PrivateLink** expõe um serviço de uma VPC para outras como um endpoint de interface, sem expor a rede inteira, e sem preocupação com sobreposição de CIDR. Serve a SaaS e a serviços compartilhados consumidos por muitas contas. O **AWS Cloud WAN** gerencia redes globais entre Regiões com uma política. Uma **VPC compartilhada** (compartilhamento de sub-redes pelo RAM) permite que muitas contas usem uma mesma VPC, evitando roteamento entre elas. O **Network Firewall** e o **Gateway Load Balancer** inserem inspeção em uma VPC central.

### Posicionamento de recursos

Coloque os recursos onde atendem às metas de latência, conformidade e custo: perto dos usuários, em uma Região que atenda à residência dos dados, em sub-redes da camada certa e na mesma AZ dos parceiros que trocam muitas mensagens, para reduzir a transferência entre AZs quando a resiliência permitir.

## Como funciona na prática

Corrigindo a rede do varejista:

1. Adote um pool do IPAM de 10.0.0.0/8, com alocações de /16 por VPC. Plano: produção 10.16.0.0/12 e desenvolvimento 10.32.0.0/12, rede local 10.0.0.0/16.
2. Reendereçe as VPCs que se sobrepõem (uma reconstrução, já que o CIDR primário não pode ser alterado). Use CIDRs secundários somente para crescimento.
3. Crie um Transit Gateway na Região principal e compartilhe-o com a organização pelo RAM.
4. Anexe todas as VPCs e o gateway da VPN Site-to-Site ou do Direct Connect. Crie duas tabelas de rotas: `prod` e `dev`. Associe os anexos e propague as rotas para que a produção alcance os serviços compartilhados e a rede local, mas não o desenvolvimento.
5. Em cada VPC, adicione uma rota para 10.0.0.0/8 apontando para o Transit Gateway em cada tabela de rotas das sub-redes privadas.

```bash
aws ec2 create-transit-gateway --description "org-hub" --options AmazonSideAsn=64512,DefaultRouteTableAssociation=disable,DefaultRouteTablePropagation=disable
aws ec2 create-transit-gateway-vpc-attachment --transit-gateway-id tgw-0abc --vpc-id vpc-0111 --subnet-ids subnet-0a subnet-0b
aws ec2 create-route --route-table-id rtb-0app1 --destination-cidr-block 10.0.0.0/8 --transit-gateway-id tgw-0abc
```

Cálculo de sub-rede: uma /24 tem 256 endereços, menos 5 reservados, então 251 utilizáveis. Uma /20 tem 4.096, então 4.091 utilizáveis.

## Armadilhas comuns

- **CIDRs sobrepostos.** Eles bloqueiam conexões de peering, VPN e Transit Gateway. Planeje de forma central.
- **Esperar que o peering seja transitivo.** Use Transit Gateway ou um peering direto.
- **Esquecer as rotas nos dois lados.** Um peering ou um anexo sozinho não faz nada sem rotas e regras de grupos de segurança.
- **Sub-redes subdimensionadas.** Pods, endpoints e ENIs do Lambda consomem endereços.
- **Uma tabela de rotas única e plana para tudo.** Use tabelas de rotas separadas no Transit Gateway para impor a segmentação.
- **Ignorar as cobranças de processamento de dados do Transit Gateway.** Um tráfego leste-oeste intenso pode sair mais barato pelo peering.

## Foco do exame

- Monte um plano de CIDR que evite sobreposição e deixe espaço para crescer.
- Escolha o peering de VPC para poucas VPCs e o Transit Gateway para muitas redes, híbridas e segmentadas.
- Use o PrivateLink para compartilhar um serviço sem conectividade total de rede.
- Determine as camadas de sub-redes e o posicionamento de recursos para latência e conformidade.
- Projete o roteamento que escala conforme o número de VPCs cresce.

## Resumo

- Planeje CIDRs não sobrepostos de forma central. A AWS reserva cinco endereços por sub-rede.
- As tabelas de rotas decidem os caminhos do tráfego. Vence o prefixo mais longo.
- O peering é simples, um a um e não transitivo.
- O Transit Gateway é o hub escalável e transitivo, com segmentação por tabela de rotas.
- O PrivateLink expõe apenas um serviço, e não a rede.
- VPCs compartilhadas e o Cloud WAN simplificam redes multiconta e globais.
