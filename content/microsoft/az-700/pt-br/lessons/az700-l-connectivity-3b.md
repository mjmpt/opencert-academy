---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: pt-br
title: Peerings, gateways e operações de rota do ExpressRoute
summary: Configure os peerings do circuito e a conexão do gateway, depois analise rotas, criptografia e detecção de falhas.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
Uma empresa de manufatura tem um circuito ExpressRoute ativo, mas sua nova VNet do Azure não consegue alcançar a rede da fábrica. O circuito aparece como provisionado, enquanto o provedor informa que o peering privado está ativo. O engenheiro precisa verificar o caminho por camadas, confirmar a conexão do gateway da VNet e corrigir o anúncio de rotas sem alterar o roteamento não relacionado dos serviços públicos da Microsoft.
:::

## O que você precisa saber

### Peerings são domínios de roteamento separados

Um circuito ExpressRoute pode habilitar o peering privado do Azure, o peering da Microsoft ou ambos. O peering privado transporta rotas para redes virtuais privadas do Azure conectadas por meio de um gateway ExpressRoute. O peering da Microsoft é destinado a serviços públicos da Microsoft compatíveis. Cada peering tem sessões BGP redundantes. O funcionamento do recurso de circuito, por si só, não comprova que o peering correto está configurado nem que as rotas estão sendo trocadas.

Trate os peerings como superfícies de projeto distintas. Para o peering privado, planeje as sub-redes do cliente e do lado do Azure necessárias à configuração do peering, os valores de ASN, as informações de VLAN fornecidas pelo provedor e os endereços BGP. Para o peering da Microsoft, verifique os serviços compatíveis, os requisitos de prefixos públicos e os filtros de rota na documentação atual da Microsoft. Evite anunciar um conjunto amplo de rotas internas ao peering dos serviços públicos da Microsoft.

### Um gateway conecta uma VNet ao peering privado

A VNet precisa de um gateway de rede virtual ExpressRoute e de um objeto de conexão que vincule esse gateway ao circuito. O circuito e a VNet podem estar em assinaturas separadas, desde que as permissões e a configuração necessárias estejam definidas. O provedor de conectividade precisa habilitar o circuito, e o peering privado deve ser configurado antes que a conexão seja útil.

A seleção do gateway é uma decisão de capacidade e recursos. Consulte as orientações atuais sobre SKUs de gateway para verificar a taxa de transferência, o dimensionamento e a elegibilidade para FastPath. Um circuito maior não faz automaticamente um gateway pequeno transportar a mesma taxa de tráfego. O limite de ponta a ponta é influenciado pelo circuito, pelo gateway, pelo provedor, pelo equipamento de borda do cliente e pelos padrões de carga de trabalho. Use medições e as orientações publicadas sobre SKUs, em vez de equiparar a largura de banda do circuito à taxa de transferência da aplicação.

### Os anúncios de rota determinam a conectividade

O BGP troca prefixos dinamicamente. O equipamento de borda do cliente anuncia as rotas locais à Microsoft, e o Azure anuncia os prefixos elegíveis da VNet ao cliente. Uma rota pode estar ausente porque a rede não foi anunciada, a VNet não está conectada, os espaços de endereço se sobrepõem ou um filtro de rota intermediário a rejeitou. Uma rota também pode existir, mas perder para uma rota mais específica ou preferencial.

Planeje os prefixos anunciados antes de criar a conexão. Mantenha o conjunto de rotas restrito às necessidades do negócio. Quando disponíveis, verifique as rotas efetivas e as rotas aprendidas nos dois lados. Se uma rota estiver ausente, compare o prefixo esperado com a tabela BGP real e o status da conexão do Azure. Não comece alterando a SKU do gateway se a rota nunca foi anunciada.

### Criptografia e BFD são controles adicionais

O ExpressRoute oferece conectividade privada, mas o transporte privado não significa, por si só, que o tráfego esteja criptografado de ponta a ponta. Se a política exigir criptografia, projete uma sobreposição, como IPsec sobre a conexão privada, e confirme as configurações compatíveis nas duas extremidades. A sobreposição consome recursos e pode alterar a MTU efetiva, então teste pacotes grandes e o comportamento da aplicação. Não descreva o circuito como criptografado apenas porque ele evita a internet pública.

A Detecção Bidirecional de Encaminhamento (BFD) ajuda a detectar falhas no caminho de encaminhamento entre pares compatíveis mais rapidamente do que esperar os temporizadores comuns de retenção do BGP. Ela precisa ser compatível e configurada em todo o trecho relevante do caminho. A BFD não repara um circuito com falha, e um protocolo de detecção não garante a recuperação da aplicação. Ainda é necessário testar a convergência de rotas, a capacidade alternativa e o comportamento de novas tentativas da carga de trabalho.

### Diagnostique a conexão em sequência

Faça uma verificação por camadas: provisionamento do circuito pelo provedor, status do circuito no Azure, status do peering pretendido, estado da sessão BGP, troca de rotas, provisionamento do gateway, status da conexão da VNet, rotas efetivas e, por fim, controles de segurança e comportamento da aplicação ao escutar conexões. Essa sequência separa um problema do plano de controle de um problema do plano de dados ou da aplicação.

| Sintoma | Primeira evidência a verificar | Camada provável |
| --- | --- | --- |
| O circuito não está provisionado | Estado do provisionamento pelo provedor e mapeamento da chave de serviço | Entrega do provedor |
| O peering está inativo | VLAN, ASN, endereços BGP e estado da sessão | Configuração do peering |
| O BGP está ativo, mas a sub-rede está inacessível | Prefixos anunciados e rotas efetivas | Roteamento |
| O circuito e as rotas parecem saudáveis, mas a VNet está desconectada | Estado do provisionamento do gateway e da conexão | Conexão do gateway do Azure |
| O tráfego pequeno funciona, mas transferências grandes param | MTU, fragmentação e comportamento da sobreposição | Encaminhamento de pacotes |
| O failover demora mais que o limite previsto | Compatibilidade com BFD, convergência de rotas e caminho alternativo | Operações de resiliência |

## Como funciona na prática

Na interrupção da fábrica, o engenheiro registra o prefixo da VNet afetada e um destino local que funciona. Ele verifica o recurso de circuito e confirma que o provedor concluiu o provisionamento. Em seguida, inspeciona o peering privado e verifica se as duas sessões BGP estão estabelecidas. A tabela de prefixos anunciados do roteador do cliente deve incluir os intervalos da fábrica, e o lado do Azure deve aprender as rotas pretendidas.

Depois, o engenheiro verifica se a VNet tem um gateway ExpressRoute e se a conexão faz referência ao circuito correto. Ele confirma que o espaço de endereço da VNet não se sobrepõe aos prefixos da fábrica. Em uma VM de teste, as rotas efetivas mostram se o prefixo local esperado aponta para o gateway de rede virtual. As regras de segurança de rede e as configurações do firewall do host só são verificadas depois que a rota é confirmada.

A solicitação de mudança deve especificar a rota esperada antes e depois da correção:

```text
Destino: 10.80.0.0/16
Próximo salto esperado no Azure: Virtual network gateway
Anúncio esperado: borda do cliente para peering privado
Validação: rota aprendida por BGP, rota efetiva da VM, verificação TCP da aplicação
Rollback: restaurar o filtro de prefixos aprovado anteriormente e verificar novamente a tabela BGP
```

Os prefixos acima são exemplos. Eles devem corresponder ao plano de endereçamento atribuído à organização. Se a criptografia for necessária, a equipe de rede documenta separadamente os endpoints do túnel, os algoritmos, a rotação de chaves e os testes de MTU usando o projeto compatível da Microsoft. O operador testa a BFD e o failover do circuito em uma janela planejada, medindo a perda de rotas e a recuperação da aplicação em vez de presumir que um indicador BGP verde comprove o sucesso.

### Inspecione um peering privado com a Azure CLI

Depois de selecionar a assinatura correta, consulte o estado do peering sem alterar a configuração:

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

Use o estado e os detalhes dos prefixos retornados junto com as evidências de BGP dos dois equipamentos de borda da rede. A consulta não comprova que o tráfego da aplicação tenha um caminho de retorno válido.

### Caso trabalhado: mantenha o diagnóstico no caminho de peering privado

O relatório do provedor confirma o circuito e o peering privado, mas a VNet precisa de sua própria conexão de gateway e da troca correta de rotas. Verifique o estado da conexão, a implantação do gateway e a rota efetiva para o prefixo da fábrica. Compare o prefixo anunciado pelo datacenter com o aprendido pelo Azure e confira o anúncio de retorno do intervalo da VNet. A rota pode estar ausente, ser mais específica que o esperado ou ser filtrada. Registre origem, destino e próximo salto antes de mudar a configuração. Não inclua o peering público da Microsoft neste diagnóstico privado; alterá-lo não corrige a ausência do gateway da VNet ou de uma rota privada e pode afetar serviços sem relação. Após uma correção delimitada, verifique as duas direções em pontos finais representativos e confirme que o roteamento público não relacionado permanece igual. Registre rotas aprendidas e resultados no chamado para reutilizar as verificações em futuras VNets.

:::predict O ExpressRoute está provisionado e o peering privado está ativo, mas uma nova VNet não alcança a fábrica; as rotas públicas não relacionadas da Microsoft devem permanecer intactas. O que rastrear?
Verifique a conexão do gateway ExpressRoute da VNet, a sub-rede do gateway e os anúncios de rota do peering privado; depois inspecione as rotas efetivas nas duas direções. Corrija somente o caminho ausente do prefixo privado e teste novamente a fábrica. Não altere o peering da Microsoft para esse sintoma.
:::

:::warning Armadilhas comuns
- Tratar o peering privado e o peering da Microsoft como intercambiáveis. Confirme a classe de tráfego mencionada no requisito.
- Presumir que um circuito ativo significa que uma VNet está conectada. Verifique o gateway e o objeto de conexão.
- Anunciar prefixos incorretos ou sobrepostos. Compare as tabelas BGP e as rotas efetivas com o IPAM.
- Selecionar um gateway somente com base na largura de banda do circuito. Avalie separadamente a capacidade do gateway e os pré-requisitos do FastPath.
- Afirmar que o ExpressRoute criptografa cargas úteis por padrão. Adicione e valide um projeto de criptografia quando a política exigir.
- Tratar a BFD como uma solução de resiliência completa. Ela detecta falhas; o roteamento alternativo e a recuperação da aplicação continuam necessários.
:::

:::exam-lens Foco do exame
- Escolher o peering privado, o peering da Microsoft ou ambos conforme os requisitos da carga de trabalho.
- Conectar uma VNet por meio de um gateway e de uma conexão ExpressRoute.
- Recomendar anúncios de rota e diagnosticar caminhos ausentes.
- Identificar quando a criptografia ou a BFD é necessária e o que cada uma oferece.
- Distinguir falhas do provedor, do circuito, do peering, do gateway, do roteamento e da segurança.
:::

## Resumo

- Os peerings são domínios de roteamento BGP distintos, cada um com sua própria configuração.
- O acesso privado à VNet exige peering privado e uma conexão de gateway.
- As rotas precisam ser anunciadas, aprendidas e selecionadas ao longo de todo o caminho.
- Quando exigida, a criptografia requer um projeto compatível explícito.
- A BFD pode melhorar a detecção de falhas, mas não oferece um caminho alternativo.
- Solucione problemas em sequência, do estado do provedor ao comportamento da aplicação.
