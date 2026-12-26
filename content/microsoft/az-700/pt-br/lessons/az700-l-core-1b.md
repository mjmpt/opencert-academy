---
id: az700-l-core-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: pt-br
title: Planeje sub-redes delegadas e recursos de IP público
summary: Associe os limites das sub-redes aos requisitos dos serviços do Azure, diferencie sub-redes de serviço compartilhadas e dedicadas e planeje
  prefixos de IP público e prefixos de endereço personalizados.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/subnet-delegation-overview
  title: Subnet delegation overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - enables you to designate a specific subnet
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-address-prefix
  title: Public IP address prefixes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - is a reserved range of public IP addresses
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
Um provedor de serviços de saúde está padronizando os planos de sub-redes para uma nova região do Azure. A equipe de plataforma quer colocar um serviço de aplicativo delegado, Private Endpoints, Azure Firewall e um Application Gateway em uma única sub-rede grande para simplificar o gerenciamento de endereços. O arquiteto de segurança rejeita a proposta porque a propriedade dos serviços e os requisitos de política são diferentes, e solicita um plano revisado que também ofereça suporte a listas de permissões de saída estáveis.
:::

## O que você precisa saber

### O escopo do guia de estudos sobre endereçamento IP

O guia de estudos AZ-700 de 27 de julho de 2026 inclui segmentação de rede e espaços de endereços, criação de VNet, sub-redes para gateways, Private Endpoints, service endpoints, firewalls, Application Gateway, serviços de plataforma integrados à VNet e Azure Bastion. Ele também cita delegação de sub-redes, sub-redes compartilhadas ou dedicadas, prefixos de IP público, prefixos de endereço IP personalizados, criação de IP público e associação de IPs públicos a recursos. Essas decisões estão relacionadas, mas cada uma tem uma restrição diferente. Uma sub-rede não é intercambiável com outra apenas porque seu intervalo CIDR é grande o suficiente.

Crie um plano de endereços que registre a finalidade, o responsável, o prefixo, o grupo de segurança de rede, a tabela de rotas, a delegação e se cada sub-rede é compartilhada ou dedicada. Um registro de projeto breve evita que uma equipe posterior consuma endereços necessários para um serviço gerenciado. Também facilita a revisão quando a implantação do serviço muda.

### Sub-redes delegadas

A delegação de sub-rede concede a um serviço nomeado do Azure permissão para criar recursos específicos do serviço em uma sub-rede. É uma associação explícita entre uma sub-rede e um namespace de delegação de serviço. A delegação pode permitir que um serviço de plataforma aplique a configuração de rede necessária e pode restringir quais outros recursos podem ser colocados ali. As operações de serviço e restrições compatíveis exatas dependem do serviço. Consulte a documentação de rede atual do serviço antes de escolher um prefixo ou adicionar outros recursos.

Delegação não é o mesmo que service endpoint. Um service endpoint estende a identidade de uma sub-rede a um serviço do Azure compatível pela rede backbone do Azure e permite que regras de rede restrinjam esse serviço a VNets selecionadas. A delegação reserva uma relação de sub-rede para um serviço implantado na VNet. Um Private Endpoint cria uma NIC privada na sua VNet para uma instância de serviço específica. Esses mecanismos resolvem problemas diferentes de posicionamento e acesso à rede.

Alguns serviços integrados exigem uma sub-rede delegada dedicada. Outros permitem uma sub-rede compartilhada ou impõem condições específicas para o compartilhamento. Nunca presuma que uma sub-rede pode ser compartilhada apenas porque, em geral, ela aceita vários recursos. Consulte os requisitos específicos do serviço e verifique se as políticas de rede, tabelas de rotas, NSGs ou configurações de delegação são compatíveis com os recursos que compartilharão a sub-rede.

### Limites de sub-redes dedicadas

Uma sub-rede dedicada separa recursos cujas regras de serviço ou responsabilidades por alterações são diferentes. O Azure Firewall usa uma sub-rede com nome específico, AzureFirewallSubnet, e uma implantação do Application Gateway exige uma sub-rede para suas instâncias. O Azure Bastion usa AzureBastionSubnet. Os nomes e tamanhos mínimos específicos dessas sub-redes devem ser obtidos na documentação atual do serviço. Eles não são apenas rótulos para qualquer intervalo disponível.

Uma sub-rede de gateway também é diferente de uma sub-rede de carga de trabalho. Um gateway de rede virtual é implantado na sub-rede chamada GatewaySubnet. Não coloque cargas de trabalho sem relação ali. Reserve capacidade para expansão do gateway e mudanças de SKU, e siga os requisitos atuais para grupos de segurança de rede e tabelas de rotas. Private Endpoints têm seus próprios endereços de interface de rede, portanto o dimensionamento da sub-rede deve considerar a quantidade de endpoints e o crescimento. As políticas de rede de Private Endpoint podem ser configuradas no escopo da sub-rede, o que afeta a aplicação de NSGs e tabelas de rotas.

Sub-redes compartilhadas reduzem o número de prefixos e podem ser adequadas quando os serviços do Azure oferecem suporte explícito ao compartilhamento e o modelo de segurança é uniforme. Sub-redes dedicadas simplificam a delegação, o controle de rotas, a solução de problemas e a separação de responsabilidades por alterações. Elas também consomem espaço de endereçamento e podem gerar um número excessivo de intervalos pequenos. Escolha com base nas restrições documentadas dos serviços e nos limites reais das políticas, em vez de seguir uma regra geral.

### Prefixos de IP público

Um Public IP Prefix é um intervalo contíguo reservado de endereços públicos em uma região do Azure. O prefixo permite alocar recursos de IP público Standard estáticos a partir de um bloco conhecido. Os recursos criados a partir do prefixo podem ser atribuídos a recursos do Azure compatíveis na mesma região e assinatura. Quando um IP público individual do prefixo é excluído, ele retorna ao intervalo reservado para reutilização posterior. O prefixo permanece reservado até que o recurso de prefixo seja excluído.

Os tamanhos dos prefixos são especificados como comprimentos CIDR. A documentação da Microsoft lista tamanhos IPv4 /28 (16 endereços), /29 (8), /30 (4) e /31 (2), com tamanhos IPv6 correspondentes. Escolha o menor intervalo que comporte a quantidade conhecida de endpoints e o crescimento planejado para o curto prazo. O tamanho total do prefixo conta para a cota regional de IP público, mesmo antes da criação de endereços individuais. Não é possível alterar o tamanho do prefixo depois da criação. Portanto, uma mudança na quantidade pode exigir outro prefixo e um plano de transição.

Um prefixo ajuda quando vários endpoints públicos precisam vir de um intervalo conhecido, como um conjunto de endereços de máquinas virtuais que um parceiro precisa incluir na lista de permissões. Ele não aloca IPs públicos automaticamente para todos os recursos. Crie recursos de IP público individuais a partir do prefixo e associe-os a recursos compatíveis. Antes da implementação, verifique SKU, região, comportamento das zonas de disponibilidade, tipo de recurso e cota.

### Prefixos de endereço IP personalizados

Um Custom IP Prefix, comumente chamado de bring your own IP (BYOIP), permite que uma organização traga para o Azure um intervalo público IPv4 ou IPv6 que possui. Isso é diferente de um Public IP Prefix pertencente ao Azure. O BYOIP tem etapas de validação e provisionamento. A Microsoft precisa verificar o controle sobre o intervalo de endereços antes que ele possa ser anunciado pelo Azure. O provisionamento não é imediato, portanto deve fazer parte de um plano de migração com uma janela de transição e uma abordagem de reversão.

Um prefixo personalizado pode preservar a reputação do endereço, as listas de permissões de clientes existentes ou um intervalo independente do provedor quando as cargas de trabalho são movidas para o Azure. Seu uso não significa que todos os serviços do Azure aceitam um endereço desse intervalo. Confirme o modelo de implantação e os tipos de recursos compatíveis. Planeje o estado de origem e anúncio, e evite mover um endereço até que o plano de roteamento externo e DNS esteja pronto.

### Compare as opções de sub-redes e endereços públicos

| Escolha | Finalidade principal | Verificação de projeto |
| --- | --- | --- |
| Sub-rede delegada | Hospedar um serviço de plataforma do Azure compatível sob sua delegação | Namespace do serviço, prefixo mínimo, limites de compartilhamento e de políticas |
| Sub-rede de serviço dedicada | Isolar um gateway, firewall, Bastion ou Application Gateway | Nome de sub-rede exigido, tamanho e restrições de rota e NSG |
| Sub-rede compartilhada | Colocar serviços compatíveis sob um limite de política comum | Suporte explícito ao compartilhamento e responsabilidade bem definida |
| Azure Public IP Prefix | Reservar um intervalo contíguo de endereços públicos pertencentes ao Azure | Cota cobrada pelo intervalo inteiro e tamanho imutável do prefixo |
| Custom IP Prefix | Anunciar no Azure um intervalo público pertencente à organização | Validação de propriedade, estado de provisionamento e compatibilidade dos serviços |

## Como funciona na prática

A equipe de plataforma recebe um /20 aprovado para a VNet regional. Ela reserva prefixos separados para o gateway, o firewall, o Application Gateway, o Azure Bastion e os Private Endpoints. O responsável pelo serviço confirma os tamanhos e nomes atuais na documentação dos serviços da Microsoft. Um serviço de aplicativo gerenciado recebe uma sub-rede delegada somente depois que seu namespace de provedor e as regras de compartilhamento são confirmados. O registro da sub-rede indica qual equipe pode alterar seu NSG e sua tabela de rotas.

A equipe de saída tem três máquinas virtuais que precisam de endereços públicos estáveis para uma lista de permissões de um parceiro. A expectativa é adicionar mais duas depois. Ela escolhe um Public IP Prefix /29, que fornece oito endereços, após verificar a cota regional e confirmar que endereços de um prefixo são compatíveis com o tipo de recurso selecionado. Em seguida, a equipe cria recursos de IP público estáticos a partir do prefixo e os conecta às NICs pretendidas. O intervalo completo de oito endereços do prefixo consome cota, mesmo que hoje existam apenas três IPs públicos individuais.

Um exemplo de criação de prefixo com Azure CLI é:

```bash
az network public-ip prefix create \
  --resource-group rg-network-prod \
  --name pip-prefix-partner-egress \
  --location eastus \
  --length 29 \
  --sku Standard \
  --version IPv4
```

O comando cria o prefixo, não os recursos individuais de IP público das VMs. O operador verifica o estado de provisionamento retornado pelo comando e, em seguida, cria os recursos de IP público estáticos necessários a partir do prefixo usando os parâmetros documentados de `public-ip create` compatíveis com a versão instalada do Azure CLI. O operador associa cada endereço à NIC da VM pretendida somente após a revisão de segurança. Um prefixo, por si só, não é um projeto de NAT de saída, e um endereço público no nível da instância pode não ser a melhor opção para um serviço que exige SNAT de saída gerenciado.

Para BYOIP, a equipe não substitui diretamente o espaço de endereços privados da VNet pelo intervalo de endereços existente. Ela confirma a propriedade do prefixo público e segue o processo de integração do Custom IP Prefix. A equipe aguarda a conclusão da validação e do provisionamento antes de anunciar o intervalo pelo Azure. Só então implanta recursos de IP público compatíveis e agenda as alterações de DNS externo e firewall. Isso evita um período em que um endereço é retirado de um provedor, mas ainda não está acessível pelo outro.

:::predict A VNet regional tem um `/20` aprovado; três VMs precisam de saída estável em lista permitida por um parceiro e outras duas estão planejadas. O que confirmar antes de selecionar o prefixo de IP público?

Confirme que um Public IP Prefix `/29` fornece oito endereços, verifique a cota regional e o suporte a endereços derivados do prefixo no tipo de recurso selecionado e reserve as sub-redes delegada e de serviço separadas para as finalidades documentadas. Registre a equipe responsável por mudanças de política da sub-rede e associe somente recursos de saída aprovados.
:::

:::warning Armadilhas comuns
- Tratar delegação, service endpoints e Private Endpoints como sinônimos. Associe cada requisito ao mecanismo de rede adequado.
- Colocar recursos sem relação em uma sub-rede reservada para um serviço nomeado do Azure. Confirme a regra de sub-rede dedicada do serviço antes da implantação.
- Presumir que todos os serviços permitem o compartilhamento de sub-redes. Verifique os requisitos exatos do serviço e o limite de política pretendido.
- Dimensionar um Public IP Prefix apenas para os endereços de hoje. O tamanho do prefixo é fixo, e o tamanho total conta para a cota.
- Presumir que um Public IP Prefix cria recursos individuais de IP público. Crie e associe os endereços individuais separadamente.
- Tratar BYOIP como uma transferência imediata de endereço. Conclua a validação de propriedade e o provisionamento do Azure antes de alterar os anúncios externos.
:::

:::exam-lens Foco no exame
- Associe os requisitos de sub-rede, delegação e uso dedicado ou compartilhado de um serviço ao cenário.
- Diferencie a delegação de sub-rede de um service endpoint e de um Private Endpoint.
- Reconheça quando um intervalo público contíguo e conhecido é útil e considere a cota pelo tamanho do prefixo.
- Selecione Azure Public IP Prefix ou Custom IP Prefix conforme a propriedade do intervalo público.
- Identifique a necessidade de associar recursos individuais de IP público a recursos compatíveis após a criação do prefixo.
:::

## Resumo

- O objetivo de julho de 2026 abrange o planejamento de sub-redes específicas de serviços e o ciclo de vida de recursos de IP público.
- A delegação é uma relação específica entre um serviço e uma sub-rede, sujeita às restrições definidas pelo provedor.
- Sub-redes dedicadas podem simplificar as políticas e atender aos requisitos dos serviços. O compartilhamento é condicional.
- Azure Public IP Prefix reserva um intervalo fixo e cobra seu tamanho total na cota.
- Custom IP Prefix traz para o Azure um intervalo público próprio após validação e provisionamento.
- A criação do prefixo, a criação de IPs públicos individuais e a associação desses recursos são ações distintas.
