---
id: az700-l-core-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: pt-br
title: Conecte VNets e controle o tráfego com emparelhamento e rotas
summary: Use o emparelhamento de VNet, o trânsito de gateway, o encadeamento de serviços e as rotas definidas pelo usuário para criar e solucionar
  problemas de caminhos de tráfego deliberados.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-peering-overview
  title: Virtual network peering (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - keeping all traffic on Microsoft's private backbone infrastructure
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-udr-overview
  title: User-defined routes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - You can override some of the Azure system routes with custom routes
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
Um provedor regional de serviços de saúde está migrando seu aplicativo de solicitações de reembolso para o Azure. A VNet do aplicativo precisa acessar uma VNet de serviços compartilhados e enviar o tráfego destinado à inspeção por meio de um dispositivo de firewall no hub. Um projeto com emparelhamento direto parece funcionar no diagrama, mas o tráfego de um spoke não consegue alcançar um segundo spoke por meio do hub. Você precisa tornar explícito o modelo de encaminhamento antes da janela de mudança.
:::

## O que você precisa saber

### O emparelhamento fornece conectividade privada direta

O emparelhamento de rede virtual do Azure conecta duas VNets pela rede backbone da Microsoft. As VNets permanecem como recursos separados, mas seus espaços de endereços tornam-se acessíveis por meio da relação de emparelhamento, conforme as rotas efetivas e as regras de segurança. O emparelhamento é útil quando as cargas de trabalho precisam de conectividade privada com baixa latência, sem um gateway VPN entre as VNets. Ele não mescla espaços de endereços, limites de sub-rede nem grupos de segurança de rede.

O emparelhamento não é transitivo. Se a VNet A tiver emparelhamento com a VNet hub B, e B tiver emparelhamento com a VNet C, A não obtém automaticamente uma rota até C por meio de B. Esse comportamento evita que um diagrama com duas linhas de emparelhamento seja confundido com um roteador de uso geral. Se os spokes precisarem se comunicar, implemente um projeto explícito de encaminhamento, como um dispositivo virtual de rede (NVA) no hub com rotas definidas pelo usuário, ou use uma arquitetura de conectividade gerenciada que ofereça suporte à propagação de rotas necessária.

Antes de criar um emparelhamento, confirme que ambas as VNets usam prefixos dos intervalos alocados pela organização e que as configurações de conexão dão suporte à direção de tráfego pretendida. O emparelhamento é representado por recursos pareados. Cada lado tem suas próprias configurações e estado, portanto, coordene a aprovação quando a propriedade for dividida entre equipes.

### Trânsito de gateway e encadeamento de serviços

Um emparelhamento pode permitir que uma VNet use um gateway em sua VNet par. A VNet proprietária do gateway habilita o trânsito de gateway em seu emparelhamento. A VNet consumidora habilita o uso do gateway remoto. Isso é chamado de trânsito de gateway. Ele pode centralizar a conectividade com redes locais, mas não transforma o hub em um roteador de trânsito de uso geral para todos os spokes emparelhados.

O encadeamento de serviços envia o tráfego de um spoke por um serviço em outra VNet, geralmente um firewall ou NVA. O emparelhamento fornece o caminho privado entre as VNets; as tabelas de rotas determinam se uma sub-rede envia o tráfego relevante ao dispositivo. O encaminhamento de IP também precisa estar habilitado na interface de rede do dispositivo, e o sistema operacional ou a configuração do dispositivo virtual precisa encaminhar pacotes. Uma rota para um dispositivo não é suficiente se ele não puder encaminhar o tráfego ou se o caminho de retorno for diferente.

Para o trânsito de gateway, verifique os dois lados do emparelhamento e os anúncios de rotas do gateway. Para o encadeamento de serviços com NVA, verifique a tabela de rotas do spoke, a configuração de encaminhamento do dispositivo, os grupos de segurança de rede, a política do firewall e a rota de retorno. Esses controles resolvem problemas diferentes. O emparelhamento estabelece a acessibilidade, uma rota escolhe o próximo salto e o dispositivo aplica seu próprio comportamento de encaminhamento e inspeção.

### Gerencie a topologia em escala com o Azure Virtual Network Manager

O Azure Virtual Network Manager centraliza o agrupamento e a configuração de VNets entre assinaturas e locatários. Os grupos de rede definem quais VNets participam de uma topologia. Uma configuração de conectividade pode definir conectividade em malha ou hub e spoke e, em seguida, ser implantada no escopo pretendido. Isso é útil quando uma organização precisa gerenciar a topologia de forma consistente em muitas assinaturas, em vez de criar cada emparelhamento manualmente.

Uma configuração de hub e spoke estabelece conectividade entre os spokes e um hub. Dependendo das configurações selecionadas, os spokes também podem receber conectividade direta entre si, e um spoke pode usar o gateway do hub. Essa é uma configuração explícita de topologia gerenciada, não uma alteração à regra geral de que o emparelhamento, por si só, não é transitivo. Revise a associação aos grupos, as opções de topologia, o escopo da implantação e as conexões resultantes antes da implementação. O Virtual Network Manager coordena a conectividade; as UDRs e os dispositivos ainda determinam a inspeção do tráfego e a seleção de rotas quando necessário.

### As rotas definidas pelo usuário controlam os próximos saltos das sub-redes

O Azure cria rotas de sistema para redes conectadas e comportamentos da plataforma. Uma tabela de rotas com rotas definidas pelo usuário (UDRs) pode substituir rotas de sistema aplicáveis para uma sub-rede. Uma rota consiste em um prefixo de endereço e um tipo de próximo salto, com um endereço de próximo salto quando necessário. Associe a tabela de rotas à sub-rede cujo tráfego de saída deve seguir esse caminho. As tabelas de rotas não são anexadas a uma VNet inteira como uma única política de roteamento.

Os tipos comuns de próximo salto incluem Rede virtual, Gateway de rede virtual, Internet e Dispositivo virtual. Uma rota para dispositivo virtual especifica o endereço IP privado do dispositivo. O próximo salto escolhido precisa corresponder ao caminho pretendido e estar acessível. Por exemplo, uma rota padrão de 0.0.0.0/0 para um firewall do hub envia o tráfego IPv4 sem correspondência para esse firewall, enquanto uma rota mais específica pode preservar um caminho direto para determinado prefixo. A correspondência pelo prefixo mais longo escolhe a rota aplicável mais específica; escolhas com prefixos iguais seguem o comportamento de seleção de rotas do Azure e precisam ser verificadas nas rotas efetivas.

O tunelamento forçado é um projeto de roteamento no qual o tráfego destinado à Internet é enviado a uma rede local ou a um ponto de inspeção, em vez de diretamente à Internet. Uma UDR pode direcionar 0.0.0.0/0 a um gateway de rede virtual ou NVA, mas confirme os requisitos da plataforma para a sub-rede. Alguns serviços gerenciados exigem rotas específicas ou pontos de extremidade de serviço, e as configurações de propagação de rotas podem afetar o conjunto de rotas efetivas. Não presuma que uma rota padrão substitua todos os comportamentos específicos da plataforma.

A propagação de rotas aprendidas pelo gateway pode estar habilitada ou desabilitada em uma tabela de rotas. Desabilitar a propagação pode impedir que as rotas do gateway apareçam nas rotas efetivas da sub-rede, o que é útil em projetos deliberadamente isolados, mas também pode interromper a conectividade esperada. Revise as rotas efetivas em uma interface de rede após associar uma tabela. A lista de rotas configuradas é apenas uma entrada. A visualização de rotas efetivas mostra o resultado combinado relevante para essa interface.

### Solucione problemas seguindo o caminho do pacote

Comece pelos endereços IP de origem e destino e pela sub-rede de cada interface. Identifique a rota esperada na origem e, em seguida, verifique a rota efetiva e o próximo salto. Confira se o emparelhamento está conectado e se os intervalos de endereços se sobrepõem. Se a rota apontar para um firewall, confirme que ele tem uma rota de saída e que sua política de segurança permite o fluxo. Por fim, teste o caminho de retorno. Uma rota de saída bem-sucedida não prova que o destino consiga responder por um caminho compatível.

As ferramentas do Network Watcher ajudam a isolar as camadas. A verificação de fluxo IP avalia se as regras do grupo de segurança de rede permitem ou negam um pacote para uma interface e um fluxo especificados. O próximo salto informa o próximo salto selecionado pelo Azure a partir de uma interface de rede de VM para um endereço de destino. A solução de problemas de conexão testa a conectividade entre uma VM do Azure e um destino e pode informar problemas no caminho. Use a ferramenta cuja pergunta corresponda à falha. Um resultado que indica permissão pelo NSG não comprova que o DNS resolva o nome, que um firewall permita o tráfego ou que o destino esteja escutando na porta.

## Como funciona na prática

Uma sub-rede de spoke em 10.42.1.0/24 precisa enviar tráfego ao banco de dados de solicitações de reembolso em 10.80.4.10 por meio de um NVA do hub em 10.40.1.4. O hub e o spoke têm emparelhamento, e a tabela de rotas do spoke está associada à sub-rede do aplicativo. Uma rota para o prefixo do banco de dados direciona os pacotes ao NVA. Na CLI do Azure, a tabela de rotas e a rota podem ser criadas da seguinte forma:

```bash
az network route-table create \
  --resource-group rg-network-prod \
  --name rt-claims-spoke \
  --location eastus

az network route-table route create \
  --resource-group rg-network-prod \
  --route-table-name rt-claims-spoke \
  --name claims-db-via-hub-nva \
  --address-prefix 10.80.4.0/24 \
  --next-hop-type VirtualAppliance \
  --next-hop-ip-address 10.40.1.4

az network vnet subnet update \
  --resource-group rg-claims-prod \
  --vnet-name vnet-claims-east \
  --name snet-app \
  --route-table rt-claims-spoke
```

Os comandos criam e associam recursos do plano de controle. Eles não configuram o encaminhamento de pacotes no NVA, não autorizam tráfego no firewall nem criam o emparelhamento. Essas tarefas são itens de mudança separados. Antes da implementação, verifique se 10.40.1.4 é a interface pretendida do dispositivo, se o prefixo da rota não é mais amplo do que o necessário e se o NVA tem uma rota para 10.80.4.0/24.

Após a associação, inspecione as rotas efetivas da interface da VM no portal, na área de suporte e solução de problemas da interface de rede, ou consulte a tabela de rotas pela CLI do Azure. O próximo salto do Network Watcher pode confirmar o próximo salto selecionado para um destino. Execute a verificação de fluxo IP separadamente quando um NSG puder estar bloqueando o pacote. Registre no tíquete o IP de origem, o IP de destino, o protocolo e a porta de destino para que o teste possa ser repetido.

A revisão testa, então, um fluxo representativo nos dois sentidos. A partir da VM, uma tentativa de conexão TCP com o endereço do banco de dados deve passar pelo NVA. No NVA, os logs devem mostrar a origem e o destino correspondentes. A sub-rede do banco de dados precisa ter uma rota de retorno ao spoke, seja pelo comportamento de emparelhamento esperado, seja por uma rota correspondente ao dispositivo, conforme a topologia. Se o pacote de retorno contornar um firewall com estado, a conexão original poderá falhar mesmo que o pacote de ida tenha sido aceito.

| Opção de projeto | Use quando | Verifique antes da aprovação |
| --- | --- | --- |
| Emparelhamento direto de VNet | Duas VNets precisam de conectividade privada e não precisam de um salto de trânsito | Prefixos sem sobreposição, estado de ambos os emparelhamentos, NSGs e rotas efetivas |
| Trânsito de gateway | Um spoke deve usar o gateway VPN ou ExpressRoute de uma VNet par | Trânsito habilitado no lado do gateway, uso do gateway remoto habilitado no lado do spoke |
| Encadeamento de serviços com NVA | O tráfego precisa passar por inspeção ou por um dispositivo personalizado | Associação da UDR, encaminhamento de IP, política do dispositivo e caminho de retorno simétrico |
| UDR para um gateway | Uma sub-rede precisa de uma rota deliberada para um gateway local | Propagação de rotas do gateway, intenção de tunelamento forçado e restrições específicas do serviço |

:::predict A spoke de claims `10.42.1.0/24` tem rota pelo hub para `10.80.4.0/24` usando o NVA `10.40.1.4`, mas a conexão falha depois que o caminho de ida alcança o dispositivo. O que verificar antes de ajustar a rota?

Confirme que a tabela de rotas está associada à sub-rede de origem, que a interface e a política do NVA permitem o fluxo e que a rota de retorno do banco percorre o caminho compatível de inspeção do hub. Compare rotas efetivas e evidências do dispositivo nas duas direções. Uma entrada de rota ou estado de peering, sozinha, não comprova conectividade de ponta a ponta.
:::

:::warning Armadilhas comuns
- Presumir que o emparelhamento com o hub conecta automaticamente os spokes. O emparelhamento não é transitivo, então adicione uma arquitetura de roteamento explícita.
- Tratar o emparelhamento como um firewall. Os grupos de segurança de rede e as regras do dispositivo ainda controlam o tráfego.
- Adicionar uma UDR e esquecer de associar a tabela de rotas à sub-rede de origem. Nesse caso, a rota não tem efeito nessa sub-rede.
- Enviar tráfego a um NVA sem habilitar o encaminhamento ou permitir o fluxo na política do dispositivo. Verifique as configurações do dispositivo e da interface do Azure.
- Solucionar problemas apenas da rota de ida. A inspeção com estado geralmente precisa de um caminho de retorno compatível.
- Tratar um resultado de permissão do NSG como prova de conectividade de ponta a ponta. Verifique o DNS, o roteamento, a política do firewall, o estado do listener e a rota de resposta separadamente.
:::

:::exam-lens Foco no exame
- Reconheça que o emparelhamento de VNet não é transitivo e exige espaços de endereços sem sobreposição.
- Selecione as configurações de trânsito de gateway quando um spoke precisar usar o gateway de uma VNet par.
- Use UDRs para selecionar um próximo salto para uma sub-rede e identifique onde a tabela de rotas precisa ser associada.
- Diferencie o emparelhamento direto do encadeamento de serviços por um NVA.
- Escolha os diagnósticos do Network Watcher conforme a questão trate de filtragem do NSG, próximo salto selecionado ou conectividade de ponta a ponta.
:::

## Resumo

- O emparelhamento cria conectividade privada direta, mas não fornece trânsito automático por meio de um hub.
- O trânsito de gateway compartilha a conectividade do gateway por meio de configurações explícitas de emparelhamento.
- As UDRs alteram o próximo salto do tráfego da sub-rede quando a tabela de rotas está associada.
- O roteamento por NVA exige encaminhamento, política e um caminho de retorno válido.
- As ferramentas do Network Watcher respondem a diferentes questões de diagnóstico; use a que corresponde à camada suspeita.
