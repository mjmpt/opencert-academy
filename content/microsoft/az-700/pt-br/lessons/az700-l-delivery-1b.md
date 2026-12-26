---
id: az700-l-delivery-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: pt-br
title: Use o Traffic Manager e o Gateway Load Balancer para caminhos de entrega distintos
summary: Escolha a seleção de endpoints por DNS para aplicações globais e o encadeamento transparente de appliances para inspeção inline, depois
  planeje o comportamento de integridade e failover.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/traffic-manager/traffic-manager-routing-methods
  title: Traffic Manager routing methods (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Each Traffic Manager profile applies one routing method
  - determines which endpoint to return in the DNS response
  - Priority routing when you want to use
  - Weighted traffic-routing method allows you to distribute traffic evenly
- url: https://learn.microsoft.com/en-us/azure/load-balancer/gateway-overview
  title: Gateway Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - designed for high performance and high availability scenarios
  - high availability scenarios with third-party Network Virtual Appliances
  - provides the bump-in-the-wire technology you need to
  - maintains flow stickiness to a specific instance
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
Uma empresa de mídia opera duas plataformas Web regionais e deseja uma migração controlada do datacenter para o Azure. Separadamente, sua equipe de segurança precisa inspecionar o tráfego de uma aplicação pública por meio de um appliance de firewall de um fornecedor, sem alterar as rotas da aplicação. Essas solicitações parecem tratar de balanceamento de carga, mas exigem dois mecanismos diferentes: seleção de respostas DNS e encadeamento transparente de appliances de rede.
:::

## O que você precisa saber

### O Traffic Manager retorna respostas DNS

O Azure Traffic Manager é um serviço de distribuição de tráfego baseado em DNS. Um cliente resolve o nome de um perfil, e a resposta DNS identifica um endpoint. O Traffic Manager não fica no caminho dos pacotes nem atua como proxy para a sessão HTTP ou TCP subsequente. Depois que o cliente obtém o endereço do endpoint, ele se conecta diretamente a esse serviço. Essa distinção é importante para endpoints privados, TLS, cache e expectativas de failover. Uma decisão de DNS pode influenciar uma nova conexão, mas não pode mover uma sessão TCP estabelecida para outra região.

Um perfil usa um método de roteamento por vez. O método Prioridade retorna o endpoint íntegro com a prioridade mais alta, sendo adequado para failover ativo-passivo. A seleção Ponderada retorna endpoints de acordo com os pesos configurados e permite uma implantação gradual ou o redirecionamento de tráfego. O método Desempenho escolhe um endpoint com base no local da consulta DNS e nas regiões do Azure configuradas. O método Geográfico mapeia locais de consulta para endpoints para atender a requisitos de localização ou residência de dados. O método Multivalor retorna vários endpoints IP íntegros, enquanto o método Sub-rede mapeia intervalos de endereços IP de origem para endpoints selecionados. Perfis aninhados podem combinar métodos quando um único método não é suficiente.

O cache DNS influencia a distribuição observada. Os resolvedores recursivos e os dispositivos dos clientes armazenam respostas em cache de acordo com o comportamento do TTL do DNS. Um perfil ponderado não significa que cada solicitação HTTP seja amostrada de forma independente. Portanto, uma população pequena atrás de um único resolvedor recursivo pode observar uma distribuição diferente dos pesos configurados. Planeje as medições com base nas respostas DNS e no comportamento real dos clientes, e evite prometer uma porcentagem precisa de solicitações quando o cache e as conexões persistentes afetam os resultados.

O monitoramento de endpoints verifica um protocolo e uma porta configurados e, para HTTP ou HTTPS, um caminho. Um endpoint degradado é excluído das respostas, e uma alternativa disponível é retornada de acordo com o método do perfil. O monitoramento HTTPS verifica se há um certificado, mas não valida sua cadeia de confiança nem o nome do host. Uma sondagem de integridade bem-sucedida não comprova que todo o fluxo de trabalho do usuário funciona. Escolha um endpoint leve que represente a prontidão do serviço e garanta que as regras de firewall permitam a origem do monitoramento.

### O Gateway Load Balancer encadeia appliances

O Gateway Load Balancer integra Network Virtual Appliances de terceiros compatíveis ao caminho do tráfego. As funções típicas incluem inspeção de firewall, prevenção contra invasões, análise de pacotes ou espelhamento de tráfego. O recurso consumidor referencia um frontend do Gateway Load Balancer. Esse encadeamento envia o tráfego pela camada de appliances sem exigir que as equipes de aplicação adicionem uma rota definida pelo usuário para o próprio Gateway Load Balancer.

O serviço preserva a simetria do fluxo mantendo cada fluxo associado a uma instância específica do appliance. Isso é importante porque muitos firewalls com estado esperam que as duas direções de uma comunicação passem pela mesma instância. O Gateway Load Balancer usa encapsulamento VXLAN entre o serviço e o pool de appliances. O NVA precisa ser projetado para as interfaces de túnel e para o comportamento de tráfego compatível. O encadeamento não é simplesmente outra regra de balanceamento de carga de frontend, e não inspeciona o conteúdo da aplicação por conta própria. O NVA selecionado fornece a função de inspeção.

O Gateway Load Balancer é diferente de um Load Balancer regional ou entre regiões. Sua função é inserir serviços de NVA. Também é diferente do Application Gateway, que é um proxy reverso com reconhecimento de HTTP e pode rotear por host ou caminho. Não selecione o Gateway Load Balancer para distribuir uma carga de trabalho Web entre regiões, nem selecione o Traffic Manager para forçar cada pacote a passar por um appliance inline transparente.

### Compare os serviços

| Necessidade | Serviço | Ponto de decisão |
| --- | --- | --- |
| Selecionar um endpoint regional para um cliente DNS | Traffic Manager | Método de roteamento e integridade do endpoint |
| Distribuir fluxos TCP ou UDP entre backends regionais | Load Balancer | Frontend, regra, pool e sondagem |
| Inserir um NVA de terceiros compatível em linha | Gateway Load Balancer | Encadeamento do consumidor e suporte a túnel pelo appliance |
| Rotear HTTPS por nome do host ou caminho da URL | Application Gateway | Listener e regra de roteamento de solicitações |
| Redirecionar novos usuários durante uma falha regional | Traffic Manager ou LB entre regiões | Seleção por DNS versus frontend global de Camada 4 |

## Como funciona na prática

A empresa tem `east.contoso.example` e `west.contoso.example` como endpoints Web públicos. Durante a migração, ela quer que 10 percent das respostas DNS direcionem usuários ao endpoint do Azure, enquanto as demais direcionam ao datacenter existente. O operador cria um perfil ponderado com os dois endpoints habilitados e verificados, atribui pesos que representam a preferência de resposta desejada e configura verificações de integridade para um caminho estável de prontidão. Em seguida, a equipe compara as respostas DNS reais de vários resolvedores recursivos antes de aumentar a participação do Azure.

Para manutenção planejada, a equipe pode usar um perfil de prioridade. O endpoint de produção recebe a prioridade mais alta, e o backup recebe a prioridade seguinte. O monitoramento de endpoints é habilitado para que um endpoint primário degradado não seja retornado para novas consultas DNS. O plano de mudança considera as respostas armazenadas em cache: os usuários podem continuar se conectando a um endpoint retornado anteriormente até que o resolvedor atualize o registro. Reduzir um TTL pode ajudar em transições futuras, mas as alterações precisam ser feitas com antecedência suficiente para que os valores já armazenados em cache expirem.

A equipe da plataforma de segurança implanta um conjunto de dimensionamento de NVA e um Gateway Load Balancer. O frontend da aplicação pública é configurado para ser encadeado ao frontend do Gateway Load Balancer. A equipe responsável pelos appliances valida se as instâncias processam o tráfego encapsulado necessário, preservam as informações de origem esperadas e encaminham as duas direções pela mesma instância do appliance. Um teste controlado envia um fluxo conhecido, confirma a inspeção na telemetria do appliance e verifica se a resposta da aplicação retorna pelo caminho simétrico.

A transferência operacional identifica quem é responsável por cada sinal de integridade. O responsável pela aplicação mantém o endpoint de prontidão. A equipe de rede controla a configuração do perfil DNS e o monitoramento dos endpoints. A equipe de segurança gerencia a capacidade dos appliances, as atualizações de assinaturas e as decisões de política de falha aberta ou fechada no produto do fornecedor. Esses limites evitam que uma verificação de integridade DNS seja confundida com uma comprovação de que o firewall inline está íntegro.

:::predict Um perfil Traffic Manager ponderado está configurado para enviar uma pequena parcela das respostas DNS a um novo endpoint do Azure, mas um escritório de teste ainda chega ao datacenter antigo. O endpoint está saudável. O que a pessoa operadora deve verificar antes de mudar os pesos?
Confira as respostas DNS retornadas por vários resolvedores recursivos, além do TTL e do estado do cache observado nos clientes do escritório. O Traffic Manager retorna informações do endpoint no DNS; não faz proxy de cada solicitação nem redistribui sessões existentes. Um resolvedor que atende muitos clientes pode manter uma resposta antiga, portanto um endpoint saudável e os pesos configurados não garantem que cada solicitação ou escritório veja imediatamente a proporção esperada. Confirme o método do perfil, o estado do endpoint e a configuração de monitoramento, e então compare respostas DNS novas com conexões reais dos clientes. Para manutenção regional, considere as respostas em cache e conexões existentes durante a janela de mudança. Só altere os pesos depois de entender se a diferença se deve ao cache DNS, à localização do resolvedor ou à seleção do endpoint.
:::
```oca-lab
{
  "id": "az700-delivery1b-dns-routing-v1",
  "type": "branch",
  "title": "Verificar a seleção de tráfego DNS",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "Um perfil Traffic Manager ponderado está saudável, mas clientes de vários escritórios ainda chegam ao endpoint antigo. O que a pessoa operadora deve comparar primeiro?",
      "choices": [
        {
          "label": "Comparar as respostas DNS e o comportamento do TTL entre os resolvedores dos escritórios.",
          "verdict": "best",
          "outcome": "A equipe pode identificar respostas armazenadas em cache ou desiguais entre resolvedores.",
          "explain": "O Traffic Manager retorna respostas DNS, e o cache do resolvedor influencia a distribuição observada.",
          "next": "failover"
        },
        {
          "label": "Alterar a regra de backend do Load Balancer para forçar cada solicitação a ir para o Azure.",
          "verdict": "avoid",
          "outcome": "Uma configuração do caminho de pacotes é alterada sem tratar da seleção DNS.",
          "explain": "O Traffic Manager não faz proxy da conexão subsequente."
        }
      ]
    },
    "failover": {
      "prompt": "O endpoint principal agora aparece degradado. O que a pessoa responsável pela mudança deve dizer aos usuários sobre o tempo de failover?",
      "choices": [
        {
          "label": "Novas respostas DNS podem preferir a alternativa saudável, enquanto respostas em cache e sessões existentes podem persistir.",
          "verdict": "best",
          "outcome": "O plano de manutenção considera os caches de resolvedores e as conexões ativas.",
          "explain": "A seleção DNS afeta resoluções e conexões futuras, não uma sessão já estabelecida."
        },
        {
          "label": "Todas as sessões TCP ativas migram imediatamente para o backup.",
          "verdict": "avoid",
          "outcome": "O plano promete uma migração de pacotes que o DNS não executa.",
          "explain": "O Traffic Manager não faz parte do caminho dos pacotes."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Tratar o Traffic Manager como um proxy reverso. Ele retorna respostas DNS; os clientes se conectam diretamente aos endpoints.
- Esperar que o roteamento ponderado controle cada solicitação. O cache DNS e as sessões persistentes afetam as participações observadas.
- Usar o monitoramento HTTPS como validação de certificado. A Microsoft documenta que a sondagem verifica a presença do certificado, não sua validade.
- Supor que o failover DNS transfere conexões ativas. Ele afeta a seleção de endpoints para consultas e conexões DNS posteriores.
- Selecionar o Gateway Load Balancer para distribuição regional genérica em vez de inserção transparente de NVA.
- Rotejar uma direção para contornar um appliance com estado. Valide o tratamento simétrico dos fluxos e a integridade do appliance antes de encadear em produção.
:::

:::exam-lens Foco no exame
- Diferencie a seleção de endpoints baseada em DNS do proxy de pacotes e da distribuição de Camada 4.
- Associe os métodos de roteamento prioridade, ponderado, desempenho, geográfico, multivalor e sub-rede aos requisitos.
- Considere o monitoramento de endpoints e o cache DNS ao descrever o failover.
- Identifique o Gateway Load Balancer como um serviço de inserção transparente para NVAs de terceiros.
- Reconheça as considerações sobre simetria do appliance e túnel VXLAN em um projeto com Gateway Load Balancer.
:::

## Resumo

- O Traffic Manager escolhe qual endpoint aparece nas respostas DNS.
- Um perfil tem um método de roteamento, com perfis aninhados disponíveis para compor comportamentos.
- O monitoramento de integridade e o cache DNS influenciam o tempo de failover e a distribuição observada.
- O Gateway Load Balancer encadeia appliances compatíveis ao caminho do tráfego.
- A inspeção com estado exige fluxos simétricos e configuração de túnel compatível com o appliance.
- Escolha o serviço com base no ponto em que ocorre a decisão: DNS, Camada 4, HTTP ou caminho de appliance inline.
