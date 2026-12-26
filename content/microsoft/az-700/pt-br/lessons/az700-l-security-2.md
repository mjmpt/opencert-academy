---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: pt-br
title: Implantar e gerenciar o Azure Firewall e hubs seguros
summary: Selecione tipos de regra, modelos de implantação e escopos de política do Azure Firewall e valide o roteamento e o gerenciamento pelo
  Firewall Manager.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/firewall/overview
  title: Azure Firewall overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Firewall is a cloud-native, intelligent network firewall security service
  - It's a fully stateful firewall as a service
  - 'Azure Firewall is available in three SKUs: Basic, Standard, and Premium'
- url: https://learn.microsoft.com/en-us/azure/firewall/tutorial-firewall-deploy-portal
  title: Deploy and configure Azure Firewall using the Azure portal (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - create a simplified single virtual network with two subnets
  - Configure an application rule to allow access to www.google.com
  - The www.google.com request should succeed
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
Uma seguradora regional está migrando um aplicativo de sinistros para o Azure. A segurança exige inspeção de tráfego de saída, publicação controlada de tráfego de entrada e um modelo de política que possa ser revisado centralmente. A equipe de rede tem uma VNet de hub e várias spokes de cargas de trabalho, mas as regras estão distribuídas entre appliances separados e é difícil auditar os tíquetes de alteração. Esta lição seleciona um design compatível do Azure Firewall e aplica uma política no escopo adequado.
:::

## O que você precisa saber

### Função do firewall e caminhos de tráfego

O Azure Firewall é um serviço gerenciado de segurança de rede com estado. Ele filtra o tráfego de acordo com regras de rede, de aplicativo e de inteligência contra ameaças configuradas. A inspeção com estado significa que os pacotes de retorno de uma conexão permitida são rastreados como parte desse fluxo. Ele não é um firewall de host, e colocá-lo em um hub não força automaticamente todos os pacotes das spokes a passar por ele. As rotas precisam direcionar o tráfego pretendido ao firewall, e o firewall precisa ter regras que permitam o fluxo.

Separe os requisitos por classes de tráfego antes de escolher as regras. As regras de rede correspondem a condições de endereço, protocolo e porta. As regras de aplicativo dão suporte a HTTP, HTTPS e outros protocolos de aplicativo compatíveis para tráfego de saída, usando destinos como nomes de domínio totalmente qualificados. As regras NAT traduzem destinos de entrada. Esses tipos de regra respondem a perguntas diferentes. Uma regra de rede é apropriada para um endereço privado e uma porta fixos; uma regra de aplicativo é mais clara quando o requisito menciona um ponto de extremidade de serviço aprovado. Não use uma regra ampla de permissão de rede apenas por ser rápida de escrever.

As políticas do Azure Firewall oferecem um local reutilizável para gerenciar grupos de regras e configurações. Uma política pode ser associada a um firewall e pode herdar de uma política pai, permitindo uma linha de base central e uma política regional mais específica. Os grupos de coleções de regras estabelecem a organização administrativa e as prioridades. Dentro de uma coleção, a ordem das regras e a ação determinam se o tráfego é permitido ou negado. Revise a política efetiva e sua herança quando uma alteração local parecer não ter efeito. O Azure Firewall Manager coordena políticas e implantações em firewalls e hubs virtuais seguros. O firewall faz a inspeção; o Manager é o plano de gerenciamento para organizar implantações e políticas.

### Selecionar o modelo de implantação

Em geral, um design de hub e spoke coloca um firewall no hub e direciona a saída das spokes por ele usando rotas definidas pelo usuário. O hub precisa da AzureFirewallSubnet documentada, e o intervalo de endereços deve atender aos requisitos de implantação da configuração de firewall selecionada. Mantenha as sub-redes das cargas de trabalho separadas da sub-rede do firewall. Para certas configurações de gerenciamento, talvez seja necessária uma sub-rede de gerenciamento dedicada. Valide os requisitos atuais de dimensionamento e SKU na página de implantação antes de aprovar um plano de endereçamento.

A seleção do SKU depende dos recursos necessários e do perfil de tráfego. Compare os recursos disponíveis, o comportamento de escala, as necessidades de disponibilidade e o modelo operacional com os requisitos do projeto. Não presuma que todos os recursos do firewall estejam disponíveis em todos os SKUs ou que uma escolha de recurso possa ser alterada sem consequências para a implantação. Consulte a comparação atual de SKUs da Microsoft antes de selecionar um para produção. O Firewall Manager também pode implantar o Azure Firewall em um hub do Azure Virtual WAN como um hub virtual seguro. Essa arquitetura é gerenciada pelos fluxos de trabalho do Virtual WAN e do Manager, não tratando o hub virtual como uma sub-rede comum de VNet.

### Escopo da política e controle operacional

Use uma política pai para controles que precisam ser aplicados de maneira consistente, como destinos de saída aprovados ou configurações de inteligência contra ameaças. Associe uma política filha quando uma região precisar de regras adicionais específicas para uma carga de trabalho. Documente o responsável por cada grupo de coleções de regras, sua prioridade e o tíquete ou serviço que justifica cada regra. Uma política central reduz a divergência, mas não substitui a revisão de rotas, os diagnósticos nem o controle de alterações.

Os logs e as métricas do firewall são evidências operacionais importantes. Envie dados de diagnóstico a um destino compatível, como o Log Analytics, quando a investigação e os alertas exigirem isso. Confirme se as categorias de diagnóstico e o destino estão habilitados. Uma implantação bem-sucedida, por si só, não comprova que o caminho de roteamento passa pelo firewall nem que a equipe de operações consegue ver um fluxo negado.

### Comparar opções comuns

| Requisito | Controle apropriado | Motivo |
| --- | --- | --- |
| Permitir que uma carga de trabalho de uma spoke acesse uma porta de serviço privada | Regra de rede | O destino é um endereço e uma porta de transporte |
| Permitir tráfego de saída para serviços Web especificados | Regra de aplicativo | A política pode especificar nomes de aplicativos de destino |
| Publicar um serviço por meio de endereçamento de entrada traduzido | Regra NAT | O endereço ou a porta de destino é traduzido |
| Aplicar uma linha de base a vários firewalls gerenciados | Política do Firewall com o Manager | O gerenciamento central de políticas oferece suporte à administração consistente |
| Inspecionar tráfego em um hub do Virtual WAN | Implantação de hub virtual seguro | O firewall está integrado à arquitetura do hub do Virtual WAN |

## Como funciona na prática

Um tíquete de alteração solicita que a spoke de sinistros acesse uma API de fornecedor por HTTPS e exige que uma linha de base central permaneça em vigor. Primeiro, a equipe de rede confirma que a rota da spoke envia o tráfego padrão da Internet ao firewall do hub. Em seguida, cria ou seleciona uma política, adiciona uma regra de aplicativo com escopo restrito, associa a política e testa o caminho real.

O Azure CLI a seguir ilustra a criação de uma política e de um grupo de coleções de regras. Os nomes de recursos e os parâmetros dos comandos devem ser conferidos com a versão instalada do módulo do Azure CLI usada no ambiente de alteração. O exemplo usa uma regra de aplicativo para um destino HTTPS especificado, em vez de liberar tráfego TCP de saída indiscriminado.

```bash
az network firewall policy create \
  --resource-group rg-network \
  --name claims-policy \
  --location eastus

az network firewall policy rule-collection-group create \
  --resource-group rg-network \
  --policy-name claims-policy \
  --name claims-egress \
  --priority 300
```

No portal ou em um modelo de implantação compatível com a versão, adicione ao grupo uma coleção de regras de aplicativo com ação de permissão, endereço de origem da sub-rede de sinistros, protocolo HTTPS na porta 443 e FQDN da API do fornecedor. Associe a política resultante ao firewall. O exemplo intencionalmente não inventa o nome do host do fornecedor. O responsável pelo tíquete precisa fornecer o ponto de extremidade exato, e a equipe de aplicativos precisa confirmar se são usados redirecionamentos ou pontos de extremidade secundários.

Siga estas etapas de validação em sequência:

1. Inspecione a tabela de rotas efetiva em uma interface de rede de uma carga de trabalho de sinistros. Verifique se a rota padrão ou o prefixo necessário mais específico aponta para o IP privado do firewall.
2. Confirme se a política do firewall está associada ao firewall pretendido e se a regra está no grupo de coleções esperado.
3. Verifique se a sub-rede de origem corresponde ao endereço real da carga de trabalho e se o nome do host de destino corresponde à solicitação do aplicativo.
4. Revise os diagnósticos do firewall para o período do teste. Um registro de negação pode identificar uma incompatibilidade de política; a ausência de um registro pode indicar que a rota contorna o firewall ou que os diagnósticos não estão configurados.
5. Teste separadamente a resolução do aplicativo e o TLS. Um fluxo permitido pelo firewall não comprova que o DNS, os certificados ou o serviço remoto estejam íntegros.

Para um hub seguro do Virtual WAN, o fluxo de trabalho é diferente. Crie ou selecione o hub virtual, habilite a funcionalidade de hub seguro pelo Firewall Manager, escolha as configurações de implantação do firewall, associe uma política e, em seguida, configure a intenção de roteamento ou o roteamento do hub para que as classes de tráfego desejadas passem pela inspeção. Confirme qual tráfego é roteado pelo hub seguro e qual permanece local. Isso evita a suposição equivocada de que a associação de uma política, por si só, altera todas as rotas.

### Caso trabalhado: revisão de evidências do firewall

Uma rota até o firewall é apenas parte da comprovação. Confira a rota efetiva da NIC da carga para o destino exato e confirme que o próximo salto aponta ao firewall pretendido. Verifique a associação da política esperada e se o grupo de coleções de regras e as prioridades estão ativos. Uma regra correta em uma política de rascunho não tem efeito se a política não estiver associada ao firewall que recebe o tráfego. Confirme endereço de origem e FQDN de destino da solicitação, incluindo redirecionamentos ou nomes secundários documentados.

Use uma janela de teste curta e controlada e compare o horário da solicitação da carga com os diagnósticos do firewall. Se houver negação, registre a regra e o fluxo exato antes de pedir mudança restrita. Se não houver evento, verifique se os diagnósticos incluem as categorias relevantes e se a rota realmente atravessou o firewall. Após mudança aprovada, teste o mesmo nome novamente e examine o evento de rede e a resposta da aplicação. Um evento permitido no firewall não comprova sucesso de DNS, TLS ou serviço do fornecedor.
:::predict A sub-rede de claims tem rota para o firewall do hub, mas sua solicitação HTTPS à API do fornecedor expira e não aparece evento de negação no log. O que verificar antes de ampliar a regra?
Confirme a rota efetiva da origem, a associação da política do firewall, as configurações de diagnóstico e o host e protocolo exatos do destino da regra de aplicação. A ausência de negação pode indicar que o tráfego contornou o firewall ou que os diagnósticos não cobrem o intervalo do teste. Compare uma solicitação com horário aos logs do firewall e da aplicação antes de mudar a política. Não substitua um destino nomeado por acesso TCP de saída amplo.
:::

:::warning Armadilhas comuns
- **Tratar a implantação de um firewall como inserção automática no tráfego.** Verifique as rotas efetivas e a configuração de roteamento do hub para cada fluxo pretendido.
- **Usar uma regra de rede para todos os destinos Web.** Prefira uma regra de aplicativo quando a política tratar de serviços Web especificados e o protocolo tiver suporte.
- **Colocar recursos de cargas de trabalho na sub-rede do firewall.** Mantenha dedicada a sub-rede exigida pelo firewall e valide o dimensionamento de endereços conforme as orientações atuais de implantação.
- **Editar uma política filha sem verificar a herança.** Inspecione a cadeia de políticas pai e filha e a prioridade efetiva antes de alterar uma regra.
- **Confundir o Manager com o plano de dados.** O Firewall Manager organiza e gerencia implantações; o Azure Firewall avalia o tráfego.
- **Presumir que a conectividade bem-sucedida comprova a inspeção.** Verifique as rotas e os logs. Uma carga de trabalho pode alcançar um destino por um caminho que contorna o firewall.
:::

:::exam-lens Foco no exame
- Associar um requisito de tráfego a uma regra de rede, de aplicativo ou NAT.
- Selecionar um SKU compatível do firewall com base nos recursos documentados e nas necessidades de implantação.
- Distinguir as responsabilidades da política do firewall das responsabilidades do Firewall Manager.
- Descrever um caminho de rota de hub e spoke que encaminha o tráfego pelo Azure Firewall.
- Reconhecer que hubs seguros do Virtual WAN exigem a configuração adequada de implantação e roteamento.
:::

## Resumo

- O Azure Firewall é um serviço gerenciado de segurança de rede com estado.
- As rotas determinam se o tráfego chega ao firewall para inspeção.
- As regras de rede, de aplicativo e NAT atendem a diferentes necessidades de correspondência e tradução.
- A Política do Firewall armazena regras e configurações; o Firewall Manager coordena o gerenciamento.
- Um hub seguro do Virtual WAN precisa da política de firewall e da configuração de roteamento corretas.
- Valide separadamente as rotas efetivas, o escopo da política, os diagnósticos e o comportamento do aplicativo.
