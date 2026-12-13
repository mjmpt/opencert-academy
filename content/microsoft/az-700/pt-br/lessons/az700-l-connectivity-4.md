---
id: az700-l-connectivity-4
exam: az-700
lang: pt-br
title: Arquitetura, SKUs e serviços de hub do Virtual WAN
summary: Escolha uma arquitetura do Virtual WAN e implante gateways de hub em escala,
  conforme as necessidades de conectividade de filiais e da nuvem.
---

## Cenário

Um varejista opera 140 lojas, uma força de trabalho remota e cargas de trabalho em várias regiões do Azure. Cada loja tem um dispositivo SD-WAN gerenciado, e a equipe de segurança quer inspeção centralizada para o tráfego selecionado. O projeto atual usa gateways VPN configurados individualmente e muitas rotas mantidas manualmente. A equipe da plataforma está avaliando o Virtual WAN e precisa decidir qual SKU, layout de hub e escala de gateway atendem aos requisitos do serviço.

## O que você precisa saber

### O Virtual WAN é uma arquitetura de orquestração e trânsito

O Azure Virtual WAN reúne conectividade de filiais, VPN para usuários remotos, ExpressRoute, trânsito de VNet, roteamento e serviços de segurança em uma arquitetura baseada em hubs. Um recurso do Virtual WAN é o contêiner global do plano de controle. Um hub virtual é uma construção de rede regional gerenciada pela Microsoft que hospeda gateways e um roteador de hub. Redes virtuais e sites de filiais se conectam aos hubs como spokes.

O Virtual WAN é útil quando uma organização precisa gerenciar centralmente a conectividade entre muitas filiais, usuários e redes do Azure. Ele automatiza partes do modelo de conectividade, mas não elimina o projeto de rotas, o planejamento de endereços, as dependências de provedores ou os testes operacionais. Um hub não é o mesmo que uma VNet gerenciada pelo cliente. O espaço de endereços do hub deve ser planejado para não entrar em conflito com as redes conectadas.

### Basic e Standard atendem a arquiteturas diferentes

O Basic destina-se a uma arquitetura limitada de VPN site a site. O Standard oferece suporte aos recursos mais amplos do Virtual WAN usados em projetos de trânsito de produção, incluindo vários tipos de gateway, conectividade de VNet e roteamento avançado de hub. Confirme a matriz de recursos atual antes de escolher um SKU, pois a disponibilidade de serviços específicos pode mudar.

O tipo do Virtual WAN é uma decisão de ciclo de vida. Um projeto que precisa de conectividade transitiva de VNet, integração com ExpressRoute, acesso de usuários remotos ou roteamento avançado de hub geralmente exige o Standard. Não presuma que um WAN Basic poderá fornecer todos os recursos do Standard posteriormente sem uma migração. Decida com base nos serviços necessários e no padrão de conectividade, e não apenas na quantidade de sites.

### Os hubs são regionais e a capacidade dos gateways é explícita

Crie hubs nas regiões do Azure em que a organização precisa de trânsito de rede. Implante os tipos de gateway necessários em cada hub, como VPN site a site, VPN ponto a site ou ExpressRoute. Um hub pode hospedar vários tipos de gateway. Cada gateway tem sua própria configuração de unidade de escala e comportamento de capacidade. As unidades de escala não são uma medida universal compartilhada entre os tipos de gateway, portanto use as orientações de dimensionamento pertinentes ao serviço específico.

Estime a quantidade de filiais, a simultaneidade de usuários remotos, a taxa de transferência, a quantidade de rotas e a carga de failover esperada. Um gateway dimensionado apenas para a utilização média pode ser inadequado durante um incidente regional. Inclua a quantidade de túneis VPN e a capacidade dos dispositivos de filial conectados. A presença de um gateway em um hub não torna todos os spokes acessíveis até que associações, propagação e intenção de rota sejam configuradas.

### Escolha os tipos de arquitetura e os serviços de forma deliberada

A topologia do Virtual WAN pode ser organizada em torno de um único hub ou de vários hubs regionais. Um único hub reduz a quantidade de componentes, mas cria um domínio maior de falha e distância. Vários hubs podem aproximar o trânsito das cargas de trabalho e das filiais, mas exigem decisões claras sobre políticas de rotas e entre hubs.

O conjunto de serviços pode incluir conectividade VPN, ExpressRoute, trânsito de VNet, Azure Firewall e appliances virtuais de rede de terceiros. Escolha os serviços de acordo com os fluxos de tráfego. Por exemplo, uma loja pode se conectar por SD-WAN a um hub VPN, enquanto uma VNet de aplicação do Azure se conecta ao mesmo hub para trânsito. Se a inspeção for obrigatória, encaminhe o tráfego relevante pelo caminho de firewall ou NVA escolhido e verifique o roteamento de retorno.

| Necessidade | Elemento de projeto do Virtual WAN | Pergunta de projeto |
| --- | --- | --- |
| Conectividade de filial com o Azure | Gateway VPN site a site ou automação de parceiro | Quantos sites e túneis precisam de suporte? |
| Acesso de funcionários remotos | Gateway ponto a site | Quais requisitos de autenticação e escala de clientes existem? |
| Acesso por circuito privado | Gateway ExpressRoute | Quais circuitos, regiões e rotas são necessários? |
| Trânsito de VNet | Hub Standard e conexões de VNet | Quais spokes podem se comunicar e por qual caminho? |
| Inspeção centralizada | Azure Firewall ou integração com NVA compatível | Quais prefixos de rota devem passar pela inspeção? |
| Recuperação regional | Vários hubs e caminhos alternativos testados | O que acontece quando um hub ou uma região fica indisponível? |

## Como funciona na prática

O varejista começa com dois hubs do Virtual WAN Standard próximos às principais regiões do Azure. A equipe de rede faz o inventário dos locais das lojas, dos tipos de dispositivo de filial, da simultaneidade de usuários, dos prefixos de aplicação e das dependências regionais. Ela identifica quais lojas usam automação de parceiro e quais exigem túneis site a site configurados manualmente.

A equipe da plataforma cria o recurso do Virtual WAN e os hubs regionais com espaços de endereços não sobrepostos. Implanta os gateways VPN e ExpressRoute necessários, selecionando unidades de escala com base nas orientações atuais de capacidade e nos picos medidos. Cada VNet é conectada ao hub previsto. Em seguida, a equipe define associações e propagação de rotas para que as rotas de lojas, VNets e usuários remotos fiquem visíveis apenas onde necessário.

Uma planilha operacional pode registrar o projeto:

```text
WAN SKU: Standard
Hub region: North Europe, hub prefix: 10.250.0.0/23
Branch connectivity: partner SD-WAN to site-to-site VPN gateway
Azure connectivity: spoke VNets connected to regional hub
Inspection: selected internet and east-west prefixes through NVA
Validation: branch route, VNet effective route, return path, failover
```

Esses endereços e escolhas de serviço são exemplos, não comandos de implantação. Antes de criar recursos, a equipe verifica a disponibilidade nas regiões, a capacidade do prefixo do hub, as opções de escala dos gateways, as permissões, as cotas e a prontidão dos provedores. Ela cria uma filial piloto e um spoke de teste, valida o tráfego nos dois sentidos e depois expande em grupos controlados. O monitoramento deve incluir o estado dos túneis, as mudanças de rotas, as métricas dos gateways e a acessibilidade no nível da aplicação.

### Revise o inventário de hubs com o Azure CLI

O grupo de comandos do Virtual WAN é fornecido pela extensão CLI virtual-wan. Liste os hubs no grupo de recursos selecionado antes de compará-los com o projeto regional:

```bash
az network vhub list --resource-group rg-network --output table
```

Este comando de inventário é somente de leitura. Verifique a região e o prefixo de endereço de cada hub em relação à planilha de capacidade e ao registro de IPAM.

## Armadilhas comuns

- Escolher o Basic porque ele atende a um site inicial e depois descobrir que são necessários recursos do Standard. Mapeie todos os serviços previstos para o curto prazo antes da implantação.
- Tratar o Virtual WAN como uma política automática de roteamento. Configure e verifique as associações, a propagação e a intenção de rota.
- Reutilizar para um hub um intervalo de VNet ou de rede local. Reserve um prefixo exclusivo para o hub no IPAM.
- Dimensionar gateways apenas pela quantidade de sites. Inclua taxa de transferência, túneis, simultaneidade e demanda de failover.
- Presumir que todos os recursos do Virtual WAN estão disponíveis em todas as regiões ou SKUs. Verifique a matriz de suporte atual.
- Criar um único hub grande sem testar o impacto de uma falha regional. Defina caminhos de recuperação e teste-os.

## Foco no exame

- Escolha Basic ou Standard conforme os requisitos de conectividade e roteamento.
- Associe as necessidades de filiais, usuários remotos, circuitos privados e VNets aos serviços de hub.
- Escolha hubs regionais e tipos de gateway adequados à topologia.
- Avalie a escala dos gateways usando os requisitos de capacidade específicos de cada serviço.
- Identifique as preocupações relacionadas ao planejamento de endereços, ao projeto de rotas e à resiliência regional.

## Resumo

- O Virtual WAN centraliza a conectividade em torno de um recurso global e de hubs regionais.
- O Standard oferece recursos mais amplos de trânsito e roteamento de produção que o Basic.
- Os hubs hospedam serviços de gateway e conectam redes de filiais e do Azure.
- A escala dos gateways depende do tipo de gateway e do perfil real de tráfego.
- Endereçamento, rotas, inspeção e failover continuam sendo tarefas explícitas de projeto.
- Faça um piloto de conectividade e valide os caminhos de retorno antes de expandir a implantação.
