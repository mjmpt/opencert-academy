---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: pt-br
title: Roteamento do hub virtual e dispositivos virtuais de rede
summary: Controle tabelas de rotas, propagação e caminhos de NVA de terceiros do Virtual WAN para um trânsito previsível na nuvem.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
Uma empresa de software conecta VNets de desenvolvimento, produção e serviços compartilhados a um hub do Virtual WAN. Um firewall NVA de terceiros inspeciona o tráfego entre camadas de aplicativos selecionadas e um data center conectado ao ExpressRoute. Após uma atualização de rota, um spoke consegue chegar ao data center, mas o tráfego de retorno não chega. O engenheiro de rede precisa inspecionar a associação de rotas, a propagação e o comportamento do próximo salto sem enviar todos os prefixos pelo NVA.
:::

## O que você precisa saber

### O roteador do hub fornece trânsito

Um hub virtual contém um roteador gerenciado pela Microsoft que trata do roteamento entre gateways conectados e redes virtuais. Ele pode fornecer trânsito entre VNets e gateways conectados. A tabela de rotas do hub representa os destinos e os próximos saltos usados pelos recursos conectados ao hub. Ela não substitui a análise das rotas na NIC do spoke, no NVA, no roteador local e na sub-rede do aplicativo.

O roteamento do hub virtual usa tabelas de rotas e rótulos de rota para determinar quais rotas estão associadas a uma conexão e quais rotas ela propaga. A associação controla a tabela de rotas usada pelo tráfego que entra por uma conexão. A propagação controla quais tabelas de rotas aprendem os prefixos da conexão. São operações distintas. Uma conexão pode usar uma tabela de rotas enquanto suas rotas são propagadas para outras.

### Associação e propagação de rotas criam políticas

Comece pelos requisitos de tráfego. Decida quais VNets, filiais e gateways devem se comunicar diretamente, quais devem passar por inspeção e quais devem ficar isolados. Em seguida, defina tabelas e rótulos de rota para representar esses grupos. Evite uma arquitetura em que todas as conexões compartilhem uma tabela padrão apenas por ser a configuração inicial mais simples.

Uma rota contém um prefixo de destino e informações de próximo salto. Quando várias rotas correspondem, a rota selecionada depende da especificidade do prefixo e do comportamento de roteamento. Uma rota propagada que não está na tabela esperada não pode transportar tráfego. Uma rota que aponta para um NVA ainda pode falhar se o NVA não tiver uma rota de retorno, uma política de segurança bloquear o fluxo ou o dispositivo não estiver configurado para o modelo de integração escolhido.

Planeje caminhos simétricos quando houver inspeção com estado. Se o fluxo de ida atravessar o NVA, mas a resposta o contornar, o firewall poderá descartar a sessão. Para cada fluxo necessário, rastreie a origem, o destino, o próximo salto de ida e o próximo salto de retorno. Confirme se a rota nas duas extremidades é consistente com a política de inspeção.

### Integre um NVA para caminhos selecionados na nuvem

O Virtual WAN oferece suporte à integração de NVA de terceiros em um hub virtual para padrões de conectividade e segurança. O modelo de implantação e os produtos compatíveis determinam como o dispositivo é provisionado, dimensionado e gerenciado. Siga as instruções de integração atuais do fornecedor e a matriz de suporte da Microsoft para o produto escolhido. Não presuma que uma VM genérica colocada em um hub tenha a mesma integração de roteamento gerenciado que uma oferta de NVA compatível.

O caminho do NVA pode ser usado para inspecionar tráfego de filial para VNet, de VNet para VNet ou outros fluxos aprovados, dependendo da arquitetura e da configuração. Defina as classes de tráfego antes de alterar a propagação. Encaminhe pelo dispositivo somente os destinos relevantes. Mantenha o tráfego de gerenciamento e de integridade acessível e forneça caminhos de retorno explícitos. Se o NVA executar NAT de origem, documente como isso afeta os logs, as listas de permissões e a solução de problemas.

### Diagnostique começando pelo estado das rotas

Quando um spoke não consegue alcançar um destino, primeiro confirme se a conexão da VNet está provisionada e associada à tabela de rotas pretendida. Verifique se o prefixo de destino aparece nessa tabela e se o próximo salto selecionado corresponde à arquitetura. Em seguida, inspecione a rota e a política do NVA, o gateway downstream ou o roteador local e a rota de retorno. As rotas efetivas em uma NIC de VM ajudam a determinar se as rotas da sub-rede, as rotas do sistema ou as UDRs alteram o caminho esperado.

O Network Watcher e as ferramentas de solução de problemas de conexão podem ajudar a isolar problemas de caminho no Azure, mas não comprovam que uma política de dispositivo de terceiros permite o fluxo. Correlacione as evidências de rota com os logs de sessão do dispositivo e as capturas de pacotes, quando aprovadas. Registre os horários e os detalhes da tupla de cinco elementos para que as equipes do Azure e do fornecedor possam comparar as evidências.

| Conceito de configuração | Efeito | Pergunta de diagnóstico |
| --- | --- | --- |
| Associação da tabela de rotas | Seleciona a tabela usada por uma conexão | Quais rotas essa origem usa? |
| Propagação de rotas | Anuncia as rotas de uma conexão nas tabelas | Quais tabelas aprenderam o prefixo de destino? |
| Rótulo de rota | Agrupa o comportamento de propagação das conexões | A conexão pretendida está nesse grupo de propagação? |
| Próximo salto NVA | Envia o tráfego selecionado por um dispositivo | O dispositivo tem rotas de ida e de retorno? |
| Política de segurança | Permite ou nega fluxos no dispositivo | Os logs mostram a regra e a sessão esperadas? |

## Como funciona na prática

O engenheiro escolhe uma VM de origem específica na VNet de desenvolvimento e um endereço de serviço no data center. Ele inspeciona a tabela de rotas associada à conexão da VNet e verifica se o prefixo do data center está presente. A rota selecionada deve apontar para o NVA para essa classe de tráfego. Em seguida, ele inspeciona a própria tabela de rotas do NVA e confirma se há uma rota para o caminho conectado ao ExpressRoute.

Na direção de retorno, o engenheiro verifica se o roteador do data center tem uma rota para o prefixo de desenvolvimento pelo caminho pretendido do hub. Ele verifica se a resposta percorrerá o mesmo caminho de inspeção com estado. Caso contrário, corrige a propagação ou a política de rotas usando a topologia aprovada. Ele valida a conexão com uma conexão TCP controlada e correlaciona o fluxo com o log de sessão do NVA.

O registro de solução de problemas deve capturar caminhos específicos:

```text
Fluxo: 10.30.4.12:ephemeral -> 10.90.8.25:443
Associação do spoke: rt-app-inspection
Rota de destino: 10.90.0.0/16 via NVA do hub
Rota de saída do NVA: 10.90.0.0/16 via caminho ExpressRoute
Rota de retorno: 10.30.0.0/16 pelo mesmo caminho de inspeção do hub
Evidência: rota efetiva da VM, tabela de rotas do hub, log de sessão do NVA
```

Os valores são exemplos. Use endereços aprovados e evite incluir conteúdo sensível de pacotes em um chamado. Após uma alteração, teste as duas direções e um segundo fluxo de aplicativo. Verifique se prefixos não relacionados continuam usando os caminhos pretendidos. Salve as tabelas de rotas anteriores e posteriores para que uma reversão possa restaurar as configurações anteriores de associação ou propagação.

### Listar tabelas de rotas com a CLI do Azure

Use o comando de tabela de rotas do hub para inspecionar as tabelas de políticas disponíveis. Esta é uma consulta somente leitura.

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

Em seguida, inspecione a tabela relevante e compare seus prefixos e próximos saltos com o fluxo de tráfego pretendido. A consulta da CLI não valida a política de segurança própria do NVA nem o roteamento de retorno.

:::predict O fluxo `10.30.4.12:ephemeral -> 10.90.8.25:443` seleciona `rt-app-inspection` e um próximo salto de destino pelo NVA do hub, mas a spoke não recebe resposta. Que evidências de caminho o operador deve comparar em seguida?

Verifique a rota de saída do NVA para `10.90.0.0/16`, as evidências de sessão do dispositivo e a rota de retorno para `10.30.0.0/16` pelo mesmo caminho de inspeção com estado. Compare a tabela de rotas do hub e a rota efetiva da VM com o fluxo pretendido antes de mudar propagação ou associação. A rota de ida, sozinha, não mostra se o pacote de retorno usou o caminho compatível.
:::

:::warning Erros comuns
- Confundir associação com propagação. Uma seleciona a tabela de uma conexão; a outra controla onde as rotas dela são aprendidas.
- Enviar todos os prefixos por um NVA sem revisar a capacidade ou as rotas de retorno. Restrinja a inspeção ao tráfego necessário.
- Presumir que a visibilidade de rotas do Azure comprova que um pacote passou pelo dispositivo. Verifique as evidências da política e da sessão do NVA.
- Ignorar o roteamento assimétrico por um firewall com estado. Rastreie as duas direções.
- Implantar um modelo de dispositivo genérico sem suporte e esperar integração gerenciada com o hub. Confirme o produto compatível e o método de implantação.
- Depurar apenas pela VM de origem. Inspecione também o hub, o NVA e a rota de retorno no lado do destino.
:::

:::exam-lens Foco no exame
- Explicar o roteamento do hub virtual usando tabelas, associações, propagação e rótulos.
- Identificar a tabela de rotas e o próximo salto que devem tratar um fluxo.
- Integrar um NVA de terceiros compatível para conectividade na nuvem.
- Diagnosticar rotas ausentes e caminhos de retorno assimétricos.
- Manter a inspeção seletiva e verificar o efeito em rotas não relacionadas.
:::

## Resumo

- O roteador do hub fornece trânsito entre gateways e VNets conectados.
- A associação e a propagação controlam partes diferentes do comportamento das rotas.
- A integração do NVA depende do modelo de implantação compatível.
- A inspeção com estado exige analisar os caminhos de ida e de retorno.
- Use em conjunto tabelas de rotas, rotas efetivas e logs do dispositivo.
- Valide as alterações restritas nas duas direções e guarde as evidências para reversão.
