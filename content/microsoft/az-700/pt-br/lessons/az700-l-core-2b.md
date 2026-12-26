---
id: az700-l-core-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: pt-br
title: Projetar o Azure DNS Private Resolver para resolução híbrida de nomes
summary: Use pontos de extremidade de entrada e saída, conjuntos de regras de encaminhamento e links de rede virtual para resolver namespaces
  do Azure e locais em uma rede híbrida.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
  title: Azure DNS Private Resolver overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure DNS Private Resolver is a fully managed, highly available service
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
  title: Create an Azure DNS Private Resolver (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - walks you through the steps to create an Azure DNS Private Resolver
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
Um fabricante conecta o hub do Azure a dois datacenters por meio do ExpressRoute. A equipe de aplicativos do Azure usa zonas DNS privadas, enquanto os datacenters hospedam zonas de manufatura e de diretório. Os administradores mantêm máquinas virtuais de encaminhamento de DNS em cada região, e uma correção de servidor causou falhas intermitentes de resolução. A equipe de rede quer um encaminhamento de DNS gerenciado, com caminhos claros nas duas direções.
:::

## O que você precisa saber

### As duas direções do DNS híbrido

A resolução híbrida de nomes tem duas direções distintas de consulta. Clientes do Azure podem precisar resolver nomes hospedados localmente. Clientes locais podem precisar resolver nomes hospedados em zonas DNS Privadas do Azure. Um ponto de extremidade não resolve automaticamente as duas direções. O Azure DNS Private Resolver oferece pontos de extremidade e conjuntos de regras gerenciados para que as consultas DNS atravessem o limite entre o Azure e o ambiente local sem implantar máquinas virtuais de encaminhamento de DNS.

Um ponto de extremidade de entrada fornece aos clientes DNS fora de sua rede virtual um endereço acessível para o qual eles podem enviar consultas de resolução DNS do Azure. Os resolvedores locais podem encaminhar consultas de namespaces privados selecionados do Azure para esse ponto de extremidade. O ponto de extremidade fica em uma sub-rede delegada ao serviço de resolvedor e tem um endereço IP dessa sub-rede. Os clientes ainda precisam de conectividade de rede e regras de firewall que permitam tráfego DNS para o ponto de extremidade.

Um ponto de extremidade de saída fornece a origem das consultas que o Azure envia a servidores DNS externos conforme as regras de encaminhamento. Um conjunto de regras de encaminhamento DNS contém regras específicas de domínio e endereços IP de servidores DNS de destino. O conjunto de regras é associado a redes virtuais para que as cargas de trabalho nelas possam usar o comportamento de encaminhamento. Esse é o caminho para clientes do Azure que precisam resolver zonas corporativas hospedadas em DNS local.

### Rede virtual do resolvedor e posicionamento dos pontos de extremidade

O resolvedor é associado a uma rede virtual, e seus pontos de extremidade são implantados em sub-redes delegadas. Planeje sub-redes dedicadas para pontos de extremidade de entrada e saída conforme os requisitos de implantação atuais. Não reutilize uma sub-rede que hospede cargas de trabalho não relacionadas. Antes da implantação, confirme a delegação exigida, a disponibilidade de endereços e as restrições de sub-rede na documentação atual do Azure DNS Private Resolver.

A rede virtual do resolvedor precisa ter um caminho de rede até os servidores DNS de destino e as redes de clientes que usam seus pontos de extremidade. Isso pode usar emparelhamento de redes virtuais, VPN, ExpressRoute ou uma arquitetura de hub compatível. Um conjunto de regras pode especificar destinos DNS, mas não cria rotas nem permissões de firewall. Valide a acessibilidade dos endereços e o tratamento de DNS por UDP e TCP ao longo do caminho real.

O endereço do ponto de extremidade de entrada do resolvedor deve ser tratado como um destino DNS gerenciado para os clientes. Evite codificá-lo em um grande número de configurações individuais de máquinas virtuais quando um resolvedor local centralizado puder encaminhar as zonas relevantes. O encaminhamento centralizado simplifica a configuração dos clientes e facilita a auditoria do caminho das consultas.

### Regras e links de conjuntos de regras

Uma regra de encaminhamento mapeia um sufixo de domínio para um ou mais endereços IP de servidores DNS. Por exemplo, uma regra para `corp.example` pode enviar consultas de nomes desse sufixo para os servidores DNS locais da organização. A regra faz parte de um conjunto de regras de encaminhamento associado a um ponto de extremidade de saída. Em seguida, o conjunto de regras é vinculado a uma ou mais redes virtuais nas quais o comportamento de encaminhamento deve ser aplicado.

As regras são baseadas em sufixos. A regra correspondente mais específica deve representar o caminho de namespace pretendido. Evite regras sobrepostas que enviem os mesmos nomes a destinos diferentes, a menos que o comportamento de precedência seja explicitamente compreendido e testado. Mantenha um registro do domínio, dos resolvedores de destino, da equipe responsável e das redes virtuais vinculadas. Se os servidores de destino forem alterados durante uma migração de datacenter, o registro deixa visível o impacto de uma mudança no conjunto de regras.

O link do conjunto de regras tem um escopo. Uma rede virtual que não esteja associada ao conjunto de regras não o utilizará só porque está emparelhada com uma rede virtual vinculada. Vincule o conjunto de regras a cada rede virtual cujos clientes DNS do Azure precisem do comportamento de encaminhamento configurado, respeitando as restrições do serviço. Valide a partir de uma máquina virtual em cada rede virtual vinculada.

### Conectar a resolução de entrada às zonas privadas

Para que clientes locais resolvam registros privados do Azure, seus servidores DNS encaminham o sufixo relevante para o endereço IP do ponto de extremidade de entrada do resolvedor. O resolvedor pode então resolver nomes usando o DNS do Azure, incluindo registros em zonas DNS Privadas visíveis para sua rede virtual conforme o projeto dos links de zona. A zona DNS Privada ainda precisa dos registros corretos e dos links de rede virtual apropriados. O ponto de extremidade de entrada não cria uma zona privada nem preenche registros ausentes.

Para que clientes do Azure resolvam registros locais, associe o conjunto de regras de encaminhamento à rede virtual e configure uma regra para o sufixo corporativo que tenha como destino servidores DNS locais acessíveis. Esses caminhos de consulta são complementares. Um padrão comum usa um ponto de extremidade de entrada no hub para consultas do ambiente local ao Azure e um ponto de extremidade de saída com conjunto de regras para consultas do Azure ao ambiente local.

### Resiliência e operações

O DNS costuma ser uma dependência para a inicialização de aplicativos, a descoberta de serviços e a identidade. Implante o resolvedor com a capacidade exigida para os pontos de extremidade e conectividade resiliente. Quando houver vários datacenters, use como destinos servidores DNS acessíveis pela topologia de rede planejada. Evite criar uma dependência única de um endereço do resolvedor acessível apenas por um circuito ou caminho de firewall que possa falhar.

As verificações operacionais devem distinguir os tipos de falha. Se o cliente não conseguir alcançar o IP do ponto de extremidade, inspecione o roteamento e a política de firewall. Se alcançar o ponto de extremidade, mas receber uma resposta sem resolução, inspecione o link da zona, o registro, o sufixo da regra e o destino DNS. Se apenas uma rede spoke falhar, compare a associação ao conjunto de regras e o caminho de rota dela com os de uma rede spoke funcional. Use `nslookup` ou `dig` em clientes representativos e inspecione o endereço do servidor exibido na saída.

O Azure DNS Private Resolver é um serviço gerenciado, mas suas dependências continuam sendo responsabilidade da equipe de rede: sub-redes dos pontos de extremidade, links de rede virtual, propagação de rotas, emparelhamentos, conectividade com os destinos DNS e integridade dos servidores de destino. O monitoramento deve incluir os resultados das consultas e o status do caminho de rede subjacente.

### Comparar abordagens de encaminhamento

| Padrão | Direção da consulta | Ponto de configuração | Uso típico |
| --- | --- | --- | --- |
| Ponto de extremidade de entrada | Do ambiente local para o DNS do Azure | O encaminhador condicional local usa o IP de entrada como destino | Resolver zonas privadas do Azure a partir de clientes de filiais ou datacenters |
| Ponto de extremidade de saída e conjunto de regras | Do Azure para o DNS local | A regra de domínio do conjunto de regras usa servidores DNS corporativos como destino; links de rede virtual associam o conjunto de regras | Resolver nomes de diretório ou datacenter a partir de cargas de trabalho do Azure |
| Máquina virtual de encaminhamento DNS | Depende da configuração da máquina virtual | Sistema operacional e software DNS | Projeto de resolvedor personalizado existente ou recursos não atendidos pelo serviço gerenciado |

## Como funciona na prática

O fabricante implanta um DNS Private Resolver na rede virtual do hub. Reserva uma sub-rede de entrada delegada e outra sub-rede de saída delegada, depois de confirmar os requisitos mínimos atuais. O hub já tem rotas do ExpressRoute para dois servidores DNS de datacenter. A política de segurança de rede permite DNS do ponto de extremidade de saída para esses servidores de destino e dos datacenters para o ponto de extremidade de entrada.

A equipe cria um ponto de extremidade de saída e, em seguida, um conjunto de regras de encaminhamento associado a ele. Adiciona uma regra para `corp.example` com os endereços dos dois servidores DNS de datacenter como destinos. O conjunto de regras é vinculado à rede virtual spoke do aplicativo. O link de rede virtual é essencial: apenas o emparelhamento não aplicaria as regras de encaminhamento DNS aos clientes DNS do Azure na rede spoke.

Um fluxo de trabalho representativo da CLI do Azure usa comandos específicos de cada recurso. O conjunto exato de parâmetros pode variar conforme a CLI evolui, por isso os operadores consultam primeiro `az dns-resolver --help` para verificar a versão instalada e usam os comandos de criação documentados. Um formato simplificado para criar um conjunto de regras é:

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

Em seguida, a equipe cria uma regra de encaminhamento para o sufixo corporativo, associa o conjunto de regras à rede virtual spoke e verifica os estados de provisionamento de cada recurso. Como esse serviço tem vários recursos vinculados, uma implantação bem-sucedida do resolvedor, por si só, não comprova que todo o caminho de consulta funciona.

Para o caminho inverso, o administrador de DNS local configura um encaminhador condicional para o sufixo da zona DNS Privada do Azure, apontando para o IP do ponto de extremidade de entrada. A zona DNS Privada do Azure é vinculada à rede virtual do resolvedor conforme o projeto do resolvedor. O administrador testa um registro privado a partir de um cliente local. Separadamente, o engenheiro de aplicativos do Azure testa um registro corporativo a partir de uma máquina virtual na rede spoke vinculada. Ambos os testes verificam o endereço retornado e qual servidor respondeu.

Durante uma janela de mudança controlada, a equipe compara os resultados de uma consulta conhecida como válida com os de um nome deliberadamente inexistente. A resposta negativa esperada ajuda a distinguir uma falha de encaminhamento de um registro ausente. A equipe registra a latência, o servidor de destino e a rede virtual. Quando o servidor DNS secundário do datacenter fica indisponível durante um teste planejado, a equipe confirma que o resolvedor consegue usar o outro destino acessível e que as consultas de nomes do aplicativo continuam funcionando.

:::predict VMs encaminhadoras de DNS regionais causaram falhas intermitentes de resolução, enquanto cargas do Azure e dois datacenters precisam de nomes privados nos dois sentidos. Que projeto gerenciado a equipe de rede deve validar?

Valide o Azure DNS Private Resolver no hub com sub-redes delegadas separadas de entrada e saída, um endpoint de saída e um conjunto de regras de encaminhamento para `corp.example` direcionado aos dois servidores DNS dos datacenters. Vincule o conjunto à spoke da aplicação e confirme que rotas e regras de segurança DNS permitem os fluxos pretendidos. O peering, sozinho, não aplica o conjunto de regras à spoke.
:::

:::warning Erros comuns
- Usar um ponto de extremidade de entrada para encaminhar consultas do Azure para o ambiente local. Clientes do Azure precisam de um ponto de extremidade de saída e de um conjunto de regras de encaminhamento.
- Criar uma regra de saída sem vincular o conjunto de regras à rede virtual do cliente. Uma relação de emparelhamento não equivale a uma associação ao conjunto de regras.
- Encaminhar um sufixo corporativo para um ponto de extremidade de entrada do Azure quando os registros autoritativos existem apenas no ambiente local. Escolha servidores de destino que hospedem a zona.
- Presumir que o ponto de extremidade de entrada cria ou expõe todos os registros DNS Privados. Os links de zona e os registros ainda precisam estar corretos.
- Esquecer rotas ou regras de firewall para os servidores DNS de destino. A configuração do resolvedor não fornece conectividade de rede.
- Testar apenas a partir do hub. Valide a resolução em todas as redes virtuais e populações de clientes que usam o conjunto de regras.
:::

:::exam-lens Foco no exame
- Escolha pontos de extremidade de entrada ou saída de acordo com a direção da consulta.
- Trace a relação entre o ponto de extremidade, o conjunto de regras de encaminhamento, a regra, a associação à rede virtual e o destino DNS.
- Diferencie a associação ao conjunto de regras do emparelhamento de redes virtuais e do vínculo de zona privada.
- Diagnostique falhas de resolução e de acessibilidade considerando o cliente, o ponto de extremidade, a rota, o conjunto de regras e o servidor de destino.
- Projete caminhos de consulta do Azure para o ambiente local e do ambiente local para o Azure quando os requisitos exigirem resolução bidirecional.
:::

## Resumo

- O DNS híbrido exige planejar cada direção de consulta separadamente.
- Pontos de extremidade de entrada recebem consultas de clientes externos para resolução DNS do Azure.
- Pontos de extremidade de saída e regras de encaminhamento enviam consultas selecionadas do Azure para servidores DNS externos.
- Um conjunto de regras de encaminhamento precisa ser associado a cada rede virtual que necessite desse comportamento.
- Links de zonas DNS Privadas e registros continuam sendo necessários para nomes privados do Azure.
- Os pontos de extremidade do resolvedor dependem de redes acessíveis, servidores DNS de destino e tráfego DNS permitido.
