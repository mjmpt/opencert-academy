---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: pt-br
title: Projetar gateways VPN site a site do Azure
summary: Selecione um modelo de VPN site a site, uma configuração de gateway e um desenho de disponibilidade, depois solucione problemas nas rotas
  e no caminho do túnel.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Um distribuidor regional de peças está transferindo seus sistemas de estoque e despacho para o Azure. Seu datacenter tem dois circuitos de internet e um par de firewalls de borda, enquanto o aplicativo no Azure precisa continuar acessível durante a manutenção planejada de qualquer um dos dispositivos de borda. Uma revisão de projeto identifica que a conexão de gateway VPN única proposta deixaria um ponto único de falha oculto. Você precisa escolher o formato do gateway, selecionar um SKU adequado e criar o lado do Azure de uma conexão site a site (S2S), sem confundir redundância do gateway com disponibilidade completa do aplicativo.
:::

## O que você precisa saber

### Trace a conexão antes de escolher os recursos

Uma VPN S2S usa um túnel IPsec pela internet pública entre um gateway de rede virtual do Azure e um dispositivo VPN de borda do cliente. O gateway do Azure é implantado em uma `GatewaySubnet` dedicada, e o dispositivo do cliente é representado no Azure por um gateway de rede local. O gateway de rede local é um objeto de configuração. Ele registra o endereço IP público do dispositivo VPN remoto e os prefixos de endereços privados acessíveis por trás desse dispositivo. Ele não é um dispositivo virtual e não cria o túnel por conta própria.

O gateway de rede virtual do Azure é o endpoint VPN gerenciado. Ele pertence a uma rede virtual e está associado à sub-rede de gateway dessa rede. O dispositivo VPN precisa ter um endpoint público acessível pelo Azure e uma configuração IPsec/IKE compatível. Os dois lados precisam ter propostas correspondentes, uma chave compartilhada ou outro material de autenticação configurado, além de seletores de tráfego consistentes ou comportamento de troca de rotas coerente. Um túnel pode aparecer como conectado enquanto o tráfego do aplicativo ainda falha porque os prefixos anunciados, as rotas efetivas, as regras de segurança ou o firewall do host estão incorretos.

Trate o caminho como uma sequência: sub-rede do aplicativo, rota efetiva, gateway VPN do Azure, caminho criptografado pela internet, gateway do cliente, rota remota e destino. Teste cada limite. Isso evita um erro comum no suporte: alterar repetidamente as configurações criptográficas quando a falha real é um prefixo sobreposto ou a ausência de uma rota de retorno.

### Separe a resiliência das instâncias do gateway da resiliência do site

Um SKU de gateway VPN determina as capacidades e as características de escala. Selecione-o conforme a taxa de transferência necessária, o número de túneis, o suporte a recursos e o desenho de disponibilidade apresentados na documentação atual do Azure. Não escolha apenas pelo nome. As famílias de SKUs e suas capacidades mudam, e alguns recursos do gateway exigem uma geração ou um modelo de implantação específico. Confirme a tabela atual de recursos antes da implantação em produção e verifique se o SKU pretendido oferece suporte tanto ao tipo de VPN necessário quanto ao modo de redundância.

Para disponibilidade, diferencie ativo-em espera de ativo-ativo. No modo ativo-em espera, o Azure opera uma instância primária e outra em espera. Uma falha planejada ou não planejada altera qual instância processa o tráfego. No modo ativo-ativo, ambas as instâncias do gateway podem estabelecer túneis, e o dispositivo do cliente precisa estabelecer um túnel para cada instância do Azure. A borda do cliente também deve ter dispositivos ou interfaces redundantes se o desenho alegar disponibilidade de ponta a ponta. Duas instâncias do Azure conectadas a um único firewall do cliente sem energia não protegem a extremidade remota.

A implantação de um gateway com redundância de zona trata falhas de zona de disponibilidade onde há suporte. Essa é uma dimensão de projeto diferente de ter dois dispositivos de borda do cliente. Um desenho resiliente registra quais falhas precisa tolerar: manutenção da instância, interrupção de uma zona do Azure, falha de um dispositivo do cliente ou perda de um circuito de internet. Em seguida, associa cada falha a um caminho alternativo testado. Evite prometer failover sem interrupções sem verificar a convergência das rotas e o comportamento de novas tentativas do próprio aplicativo.

### Escolha com intenção entre VPN baseada em políticas ou em rotas

Uma VPN baseada em rotas usa encaminhamento IP e rotas para determinar qual tráfego entra no túnel. É o modelo geral de gateway VPN do Azure e oferece suporte a uma ampla variedade de topologias e recursos, incluindo roteamento dinâmico e várias conexões quando a configuração selecionada permite. Uma VPN baseada em políticas usa seletores de tráfego, às vezes chamados de domínios de criptografia, para especificar os intervalos de endereços locais e remotos protegidos pelo túnel. Ela atende a alguns dispositivos mais antigos e a casos restritos de interoperabilidade, mas oferece suporte a menos recursos.

Se o firewall do parceiro oferecer suporte a VPN baseada em rotas, use esse modo, a menos que um requisito documentado determine o contrário. Se o parceiro exigir seletores baseados em políticas, verifique a configuração baseada em políticas compatível com o Azure e suas restrições antes de se comprometer. Não conclua que a palavra “política” se refere à política do Azure Firewall. São conceitos sem relação: um descreve a seleção de tráfego IPsec, o outro rege as regras do firewall.

### Pré-requisitos de endereçamento e roteamento

A VNet do Azure, o site remoto e todas as redes de trânsito precisam ter espaços de endereços não sobrepostos para o roteamento comum. Os prefixos de endereços do gateway de rede local descrevem as redes do outro lado do túnel. Um erro de prefixo pode fazer o Azure enviar tráfego pelo túnel enquanto o dispositivo remoto envia as respostas para outro destino. Mantenha uma fonte de verdade revisada para prefixos remotos e endpoints públicos, e atualize-a por meio do controle de alterações quando a rede do site mudar.

Uma conexão baseada em rotas pode usar o Border Gateway Protocol (BGP) quando tanto a configuração do gateway do Azure quanto o dispositivo do cliente oferecerem suporte. O BGP troca rotas e pode reduzir a manutenção manual dos prefixos, mas não corrige um planejamento de endereços inadequado nem elimina a necessidade de verificar anúncios, o estado do peer e a seleção de rotas. Sem BGP, configure os prefixos do gateway de rede local com precisão e mantenha-os atualizados quando as redes remotas mudarem.

## Como funciona na prática

O distribuidor tem a VNet do Azure `vnet-hub` com o intervalo de endereços `10.80.0.0/16`. O datacenter usa `10.20.0.0/16` e seu firewall de borda tem o endereço público `198.51.100.24`. O IPAM confirma que não há sobreposição com outras redes conectadas. A equipe de rede escolheu um desenho baseado em rotas e um SKU de gateway cuja tabela atual de recursos atende aos requisitos de taxa de transferência e ativo-ativo. O Azure CLI a seguir ilustra a sequência de recursos no lado do Azure. Substitua os valores de exemplo pelos parâmetros de implantação aprovados e consulte a referência atual da CLI antes de usá-la em uma janela de mudança.

Primeiro, crie a sub-rede dedicada do gateway. É necessário usar o nome reservado para uma sub-rede do recurso de gateway:

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

Crie um recurso de IP público e o gateway de rede virtual. O exemplo usa VpnGw2AZ, documentado pela Microsoft no roteiro atual da CLI para gateways baseados em rotas. Confirme a disponibilidade e a capacidade na região na tabela atual de SKUs antes da implantação.

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

Crie o gateway de rede local usando o endpoint público remoto e os prefixos por trás dele. O prefixo de endereço aqui é o da rede do datacenter remoto, não o endereço público do firewall:

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

Em seguida, crie a conexão e forneça uma chave compartilhada protegida por meio do método aprovado de gerenciamento de segredos. Não coloque uma chave de produção no histórico do shell nem em um arquivo versionado. Uma implantação operacional segura deve usar o cofre de segredos da organização ou um fluxo de trabalho interativo seguro. O formato do comando abaixo deixa o valor em uma variável solicitada no momento da execução, em vez de incorporar um segredo de exemplo:

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

Para o modo ativo-ativo, planeje os dois endpoints públicos do Azure e estabeleça um túnel de cada endpoint até o dispositivo do cliente, seguindo as orientações de configuração do Azure do fabricante do dispositivo. Configure os dois lados com parâmetros IPsec/IKE correspondentes. Valide o estado dos túneis e o tráfego nas duas direções. Em uma VM do Azure, inspecione a rota efetiva para um destino no datacenter e teste a porta do aplicativo em seguida. No dispositivo do cliente, verifique a rota correspondente, os contadores da política de segurança e o caminho de retorno. Registre qual túnel transportou cada teste.

### Compare as opções de implantação

| Opção | Apropriada quando | Verificação operacional |
| --- | --- | --- |
| VPN baseada em rotas | O dispositivo oferece suporte a um projeto IPsec roteado moderno ou é necessário roteamento dinâmico | Confirme o SKU, o suporte a BGP e os anúncios de rotas |
| VPN baseada em políticas | Um requisito de interoperabilidade depende de seletores de tráfego específicos | Verifique as restrições do Azure e a simetria exata dos seletores |
| Ativo-em espera | Uma configuração mais simples no cliente é aceitável e o failover foi testado | Confirme o comportamento da instância em espera e a tolerância do aplicativo a novas tentativas |
| Ativo-ativo | As duas instâncias do Azure devem transportar túneis simultaneamente | Configure os dois endpoints do Azure e caminhos redundantes no cliente |
| Prefixos estáticos | Os intervalos remotos mudam raramente e são gerenciados por controle de alterações | Atualize os prefixos do gateway de rede local após cada alteração aprovada |
| BGP | Há suporte para troca de rotas, reduzindo a manutenção manual das rotas | Verifique o estado do peer, as rotas anunciadas e os caminhos selecionados |

:::predict O projeto S2S proposto pelo distribuidor usa uma única conexão de gateway VPN, e qualquer um dos firewalls de borda pode passar por manutenção. Que projeto de gateway e conexão deve ser validado?
Use um gateway VPN ativo-ativo com redundância de zona e represente as duas bordas locais como conexões compatíveis; em seguida, verifique rotas e failover por cada caminho. A resiliência das instâncias do gateway não comprova, por si só, a disponibilidade da aplicação, então teste o serviço completo durante uma janela controlada de manutenção da borda.
:::

:::warning Armadilhas comuns
- **Tratar um gateway de rede local como se fosse o dispositivo remoto.** Ele contém metadados do Azure sobre o endpoint remoto e seus prefixos. O dispositivo VPN físico ou virtual ainda precisa de sua própria configuração.
- **Escolher um SKU de gateway com base em um diagrama antigo.** Verifique novamente a região atual e a matriz de capacidades. Valide em conjunto os requisitos de taxa de transferência, número de túneis, BGP e redundância.
- **Considerar altamente disponível um único túnel.** Identifique os domínios de falha dos lados do Azure e do cliente. Teste o caminho alternativo durante uma janela controlada.
- **Usar seletores de política quando forem necessários recursos baseados em rotas.** Confirme o requisito do parceiro e as limitações do Azure antes de selecionar um modo.
- **Manter prefixos remotos desatualizados no gateway de rede local.** O estabelecimento do túnel não garante o roteamento correto. Compare as tabelas de rotas do Azure e do dispositivo remoto após cada alteração de rede.
- **Alterar as configurações IKE antes de verificar a conectividade.** Verifique a acessibilidade do endpoint público, o tratamento de UDP/IPsec, a sobreposição de endereços e as rotas antes de ajustar as propostas.
:::

:::exam-lens Foco no exame
- Associe o gateway de rede virtual ao lado do Azure e o gateway de rede local à descrição do endpoint remoto.
- Compare os seletores baseados em políticas com o encaminhamento baseado em rotas e reconheça as diferenças de recursos.
- Selecione um SKU de gateway VPN com suporte atual somente após compará-lo com os recursos e a escala necessários.
- Diferencie ativo-ativo, ativo-em espera e resiliência de zona, incluindo o requisito para a borda do cliente.
- Solucione problemas do túnel, da troca de rotas, da rota efetiva, da política de segurança e do caminho de retorno como verificações separadas.
- Inclua o Azure Extended Network no escopo do objetivo S2S e saiba quando um cenário de extensão documentado se aplica.
:::

## Resumo

- Uma VPN S2S do Azure conecta um gateway de rede virtual gerenciado a um dispositivo VPN do cliente por IPsec.
- O gateway de rede local registra o endereço público remoto e os prefixos privados acessíveis.
- O SKU do gateway, o modo do túnel, o método de roteamento e o desenho de disponibilidade devem ser selecionados em conjunto.
- A VPN baseada em rotas é o modelo geral; a VPN baseada em políticas atende a necessidades mais restritas de interoperabilidade.
- O modo ativo-ativo exige túneis correspondentes nas duas instâncias do Azure e uma borda do cliente compatível.
- Um túnel conectado ainda pode não transportar tráfego do aplicativo se as rotas, os prefixos ou os caminhos de retorno estiverem incorretos.
