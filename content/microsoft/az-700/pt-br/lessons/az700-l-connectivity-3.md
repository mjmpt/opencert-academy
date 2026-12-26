---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: pt-br
title: Modelos de circuito do ExpressRoute, dimensionamento e resiliência
summary: Associe um requisito de conectividade privada a um modelo do ExpressRoute, uma camada de circuito e um design resiliente.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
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
Um hospital regional está migrando seus sistemas de agendamento de pacientes para o Azure. A equipe de rede precisa de conectividade privada previsível a partir de dois datacenters, acesso ao Azure em outra região geopolítica para recuperação e um design capaz de resistir à indisponibilidade de um provedor ou de um local de peering. A equipe de compras recebeu propostas para ExpressRoute Local, Standard, Premium e ExpressRoute Direct, mas esses nomes descrevem decisões diferentes.
:::

## O que você precisa saber

### Os modelos de conectividade descrevem a conexão com o provedor

Um circuito do ExpressRoute é uma conexão lógica de Camada 3 entre uma rede do cliente e a Microsoft, por meio de um provedor de conectividade ou de um modelo direto com suporte. O circuito não é um cabo físico que o Azure instala no datacenter. Você seleciona um modelo de conectividade com base no ponto em que a borda do cliente se conecta à rede da Microsoft e em qual parte fornece a conexão cruzada.

Os arranjos comuns com provedores incluem uma VPN IP any-to-any, Ethernet ponto a ponto e uma conexão cruzada virtual por meio de um ponto de troca em uma instalação de colocation. Em cada caso, o provedor precisa oferecer suporte ao local do ExpressRoute e à largura de banda do circuito solicitados. O provedor provisiona o próprio lado, enquanto o Azure expõe o recurso de circuito e sua chave de serviço. Uma chave de serviço identifica o circuito para provisionamento. Ela não é uma senha e não deve ser tratada como uma credencial de segurança.

O ExpressRoute Direct é um modelo diferente de conexão. O cliente se conecta à Microsoft em um local de peering com suporte, usando portas dedicadas. O Direct pode oferecer maior capacidade agregada e dá ao cliente mais controle sobre a criação de circuitos na porta. Também transfere mais responsabilidades operacionais ao cliente, incluindo conectividade física, utilização das portas e planejamento de redundância. Uma porta Direct não substitui a verificação da disponibilidade regional nem das opções exatas de largura de banda na documentação atual.

### Separe a camada do circuito da largura de banda

A largura de banda do circuito é a capacidade configurada e compartilhada pelos peerings habilitados nesse circuito. Isso não significa que cada peering receba essa capacidade total de forma independente. A taxa de transferência dos aplicativos pode ser menor devido à sobrecarga do protocolo, à capacidade do gateway, aos limites locais, ao controle de tráfego do provedor ou ao uso intenso de um circuito compartilhado.

A camada do SKU controla o alcance geográfico e os recursos relacionados. A camada Local destina-se à conectividade com uma região do Azure associada ao local de ExpressRoute próximo. A Standard oferece conectividade dentro da região geopolítica associada ao local de peering. A Premium amplia o alcance para além de fronteiras geopolíticas e oferece suporte a um limite maior de rotas. Essas opções não criam um circuito físico adicional. Se o design precisar de alcance entre regiões, selecione a camada apropriada e verifique o suporte da região de destino e do serviço antes da implementação.

O ExpressRoute Direct não é simplesmente uma camada superior. Direct descreve o modelo de conexão física. Local, Standard e Premium descrevem o alcance do circuito. Não selecione Direct apenas porque uma carga de trabalho precisa de conectividade entre regiões geográficas e não presuma que Premium ofereça diversidade física.

### Diferencie a redundância integrada da resiliência do local

Um circuito do ExpressRoute tem conexões redundantes com roteadores de borda da Microsoft no local de peering. Isso protege contra a falha de um único dispositivo de borda da Microsoft. Não protege contra a indisponibilidade de um provedor, a perda do roteador do cliente, um problema no prédio ou a perda do local de peering. Portanto, um único circuito não equivale a um design completo de recuperação de desastres.

Para cargas de trabalho com requisitos de alta disponibilidade, avalie um segundo circuito em outro local do ExpressRoute, um caminho de provedor diferente, equipamentos de borda do cliente diversos e caminhos independentes de energia ou de edifício. A Microsoft recomenda dois circuitos em dois locais de peering para máxima resiliência. Um caminho VPN separado também pode fornecer uma rota de backup, mas sua capacidade e seu comportamento de roteamento devem fazer parte do plano de recuperação. Um circuito redundante que compartilha o mesmo conduíte ou ponto de agregação do provedor pode não oferecer a independência física pretendida.

### Global Reach, FastPath e Direct resolvem problemas diferentes

O Global Reach conecta instalações do cliente por meio de circuitos do ExpressRoute, permitindo que o tráfego passe entre sites locais pela rede da Microsoft. Isso não significa que todas as redes virtuais do Azure sejam conectadas automaticamente e não aumenta, por si só, a largura de banda do circuito.

O FastPath é uma opção para determinadas conexões de gateway do ExpressRoute. Ele permite que o tráfego elegível alcance recursos da rede virtual sem atravessar o caminho de dados do gateway da rede virtual. Verifique os SKUs de gateway com suporte, a configuração do circuito e os limites do recurso antes de depender dele. O FastPath não elimina a necessidade de uma conexão de gateway nem torna todas as rotas elegíveis.

O ExpressRoute Direct fornece ao cliente portas dedicadas para conexão com a Microsoft. Não é o recurso que conecta duas redes locais. Esse caso de uso corresponde ao Global Reach. A camada Premium é a opção a avaliar para alcance entre regiões geográficas, enquanto circuitos redundantes em locais separados atendem à resiliência contra falhas no local.

| Requisito | Opção de design a avaliar | O que não garante |
| --- | --- | --- |
| Região do Azure próxima e modelo local de transferência de dados | Camada Local do circuito em um local com suporte | Resiliência contra falha do local |
| Alcance entre regiões em uma área geopolítica | Camada Standard | Alcance além de fronteiras geopolíticas |
| Alcance além de fronteiras geopolíticas | Camada Premium e requisitos de limite de rotas | Diversidade adicional de caminhos físicos |
| Conectar dois sites do cliente pela Microsoft | Global Reach em circuitos elegíveis | Conectividade com VNet do Azure por si só |
| Ignorar o caminho de dados elegível do gateway | Suporte e pré-requisitos do FastPath | Conectividade universal sem gateway |
| Conexão com porta dedicada e alta capacidade | ExpressRoute Direct | Recuperação de desastres automática |
| Resistir à perda do local de peering | Circuitos independentes em locais distintos | Independência se os caminhos do provedor convergirem |

### Planeje o roteamento e o alcance dos serviços

O ExpressRoute usa o Border Gateway Protocol para trocar rotas dinamicamente. O caminho de peering privado é usado para os espaços de endereço da rede virtual do Azure. O peering da Microsoft destina-se a serviços públicos da Microsoft com suporte e exige seu próprio planejamento de roteamento e endereçamento. Escolha apenas os peerings que correspondem ao requisito. Habilitar o peering da Microsoft não disponibiliza uma rota privada de VNet por esse peering.

O provedor, a camada do circuito e o local de peering limitam os destinos que o tráfego pode alcançar. A arquitetura deve listar os prefixos de origem e destino, os anúncios de rota e os caminhos de failover esperados. Confirme que os espaços de endereço não se sobrepõem às redes conectadas. O BGP não torna seguros prefixos sobrepostos e ambíguos. Para um design de recuperação, documente qual rota será retirada quando um circuito falhar e qual caminho alternativo deverá assumir o tráfego.

## Como funciona na prática

O hospital tem um datacenter primário próximo de um local do ExpressRoute com suporte e um datacenter de recuperação em outra região metropolitana. As cargas de trabalho do Azure são executadas em duas regiões. A análise começa pelos requisitos, não por uma suposição de SKU.

1. Liste as regiões do Azure e os serviços da Microsoft que cada local precisa alcançar. Indique se o tráfego precisa cruzar uma fronteira geopolítica.
2. Pergunte aos provedores quais locais de peering e caminhos físicos eles podem fornecer a partir de cada local. Solicite evidências de diversidade de caminhos, não apenas duas sessões BGP.
3. Estime o pico de tráfego nos dois sentidos. Inclua picos de replicação, backups, carga de failover e crescimento. Compare essa estimativa com a capacidade do circuito e a taxa de transferência do gateway.
4. Selecione Local, Standard ou Premium conforme o requisito de alcance geográfico. Avalie Direct somente se o modelo de conexão e operação exigir portas dedicadas.
5. Posicione dois circuitos em locais de peering separados para o caminho de alta criticidade. Sempre que possível, use caminhos distintos de provedor e de borda do cliente.
6. Defina o peering privado, os anúncios BGP, a autenticação e os filtros de rota com as duas equipes de rede. Confirme que cada lado anuncia somente os prefixos pretendidos.
7. Teste a retirada de um circuito durante uma janela de mudança planejada. Registre a convergência, o impacto nos aplicativos e a rota que transporta o tráfego após o failover.

Um registro de design conciso poderia ser assim:

```text
Principal: circuito ER no local A, Premium, peering privado
Recuperação: circuito ER no local B, Premium, peering privado
Caminhos do provedor: fisicamente diversos, confirmados pelo provedor
Regiões do Azure: West Europe e East US
Prefixos locais: 10.40.0.0/16, 10.52.0.0/16
Teste de failover: retirar a sessão BGP principal do cliente e observar a rota de recuperação
```

A lista de prefixos é ilustrativa. Substitua-a por prefixos sem sobreposição aprovados pelo plano de endereçamento IP da empresa. O design está incompleto até que os responsáveis concordem sobre anúncios de rota, capacidade do circuito, escolha do gateway, responsabilidades do provedor e critérios de aceitação do failover.

### Inspecione o inventário de circuitos com a CLI do Azure

Use a operação de listagem da CLI, que é somente leitura, para comparar os circuitos planejados com o inventário da assinatura. O comando não cria nem altera recursos.

```bash
az network express-route list --resource-group rg-network --output table
```

Substitua o grupo de recursos pelo ambiente aprovado. Compare os nomes dos circuitos, locais, camadas e estados do provedor com o registro de design. Essa verificação é um dos elementos da análise, não uma prova de que os caminhos do provedor são fisicamente diversos.

:::predict O hospital precisa de conectividade privada de dois datacenters, acesso ao Azure em outra região geopolítica e resiliência a falha de provedor ou local de peering. Quais decisões de ExpressRoute devem ser separadas?
Selecione o nível do circuito e a largura de banda para alcance e capacidade, avalie ExpressRoute Direct somente se o modelo de portas dedicadas for adequado e projete resiliência separada de circuitos e locais para as falhas indicadas. Confirme o alcance entre regiões e teste o roteamento; a redundância de um circuito não protege contra a falha de todo local do provedor.
:::

:::warning Armadilhas comuns
- Tratar as duas conexões com as bordas da Microsoft em um circuito como proteção contra a indisponibilidade de um provedor ou local. Use locais separados e caminhos diversos quando o requisito incluir essas falhas.
- Confundir Premium com ExpressRoute Direct. Premium é uma camada de alcance; Direct é um modelo de conectividade física.
- Presumir que a largura de banda do circuito está disponível de forma independente para cada peering. Ela é compartilhada, e a taxa de transferência de ponta a ponta tem outras limitações.
- Selecionar uma camada apenas pelo nome de uma região. Verifique o local de peering, as regiões do Azure associadas e as fronteiras geográficas na documentação atual.
- Habilitar o Global Reach quando o requisito real for acesso à VNet. O Global Reach conecta sites do cliente; o acesso à VNet usa o peering do circuito e uma conexão de gateway.
- Considerar um circuito resiliente porque ele tem sessões BGP redundantes. Valide a independência dos caminhos do provedor, da borda do cliente e do local.
:::

:::exam-lens Foco no exame
- Escolher entre modelos de conectividade de provedor e ExpressRoute Direct com base no requisito de conexão.
- Diferenciar o alcance de Local, Standard e Premium.
- Associar Global Reach e FastPath aos casos de uso pretendidos.
- Projetar resiliência com circuitos e locais de peering separados.
- Considerar a largura de banda compartilhada do circuito, o roteamento BGP e o planejamento de prefixos.
:::

## Resumo

- O ExpressRoute é uma conexão privada de Camada 3 fornecida por um provedor ou por uma conexão Direct.
- A camada do circuito define o alcance; a largura de banda do circuito define a capacidade compartilhada.
- A redundância integrada das bordas não cobre todos os domínios de falha.
- Locais separados e caminhos independentes são essenciais para máxima resiliência.
- Global Reach, FastPath e Direct atendem a necessidades arquitetônicas distintas.
- Documente os prefixos anunciados e teste o failover em condições controladas.
