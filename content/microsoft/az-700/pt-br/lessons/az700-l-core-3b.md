---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: pt-br
title: Use Route Server e NAT Gateway para necessidades de rede distintas
summary: Troque rotas dinamicamente com NVAs compatíveis e forneça tradução gerenciada de endereços de origem para saída em sub-redes selecionadas.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
Uma empresa de mídia opera dois dispositivos virtuais de rede no hub que trocam rotas com cargas de trabalho do Azure. Uma janela de manutenção está se aproximando, e a equipe de rede quer parar de manter rotas estáticas em cada dispositivo. Uma sub-rede separada de aplicação precisa de endereços de origem previsíveis para conexões de saída, a fim de atender a uma lista de permissões de um fornecedor. Você precisa decidir onde o Azure Route Server se encaixa e se o NAT Gateway resolve o segundo requisito.
:::

## O que você precisa saber

### O Azure Route Server troca rotas

O Azure Route Server é um serviço gerenciado que permite o roteamento dinâmico entre um dispositivo virtual de rede e uma rede virtual do Azure. Ele usa o Border Gateway Protocol (BGP) para trocar rotas com dispositivos virtuais de rede compatíveis. O dispositivo anuncia prefixos ao Route Server, e o Route Server pode anunciar rotas da rede virtual do Azure ao dispositivo. Isso reduz a necessidade de manter manualmente listas de rotas no dispositivo quando os prefixos das redes conectadas mudam.

O Route Server é um serviço de troca de rotas do plano de controle. Ele não inspeciona pacotes, filtra tráfego, fornece tradução para saída à Internet nem substitui um firewall. O NVA continua responsável pelo encaminhamento e por qualquer política de segurança. Uma rota aprendida por BGP pode influenciar o conjunto de rotas, mas o plano de dados ainda exige um próximo salto válido, encaminhamento pelo dispositivo e seleção de rota compatível na sub-rede.

Um projeto comum coloca o Route Server e os NVAs em uma VNet de hub. O dispositivo estabelece uma conexão BGP com o Route Server. O projeto deve levar em conta a configuração BGP compatível com o fornecedor do dispositivo e os requisitos de implantação do Azure Route Server. A implantação tem uma sub-rede dedicada chamada AzureRouteServerSubnet, com o dimensionamento de endereços e as restrições de serviço exigidos. Não coloque cargas de trabalho sem relação com o serviço nessa sub-rede. Confirme os requisitos atuais de implantação antes de alocar o espaço de endereçamento do hub.

O Route Server é útil quando um NVA precisa aprender dinamicamente as rotas da VNet do Azure ou quando o Azure precisa aprender as rotas anunciadas pelo NVA. Ele não é necessário automaticamente em todo projeto de hub e spoke. Uma topologia pequena e fixa pode ser mais simples com UDRs. Uma topologia dinâmica, com prefixos ou dispositivos em mudança, pode se beneficiar da troca de rotas, desde que o NVA seja compatível com o comportamento BGP exigido.

### O NAT Gateway fornece tradução de endereços de origem para saída

O Azure NAT Gateway é um serviço gerenciado de conectividade de saída para uma sub-rede. Ele fornece tradução de endereços de rede de origem para fluxos de saída e usa endereços IP públicos associados ou um prefixo de IP público como endereço de origem externo. Isso é útil quando um serviço externo exige um conjunto estável de endereços de origem para uma lista de permissões. A associação à sub-rede determina qual tráfego das cargas de trabalho usa o NAT Gateway.

O NAT Gateway não aceita conexões de entrada não solicitadas. Ele não é um balanceador de carga, firewall de entrada nem substituto de um gateway VPN. Também não seleciona rotas arbitrárias por meio de um NVA. O roteamento e a tradução de saída são decisões relacionadas, mas distintas: uma rota determina o próximo salto, enquanto o NAT Gateway fornece tradução de saída para o tráfego compatível da sub-rede associada.

Um NAT Gateway pode usar vários endereços IP públicos ou um prefixo para oferecer capacidade de SNAT para saída. Isso torna explícito o conjunto de endereços de origem externos, mas o parceiro que os consome precisa permitir todos os endereços atribuídos. Se a estabilidade dos endereços for importante, evite depender de um endereço que a equipe possa desassociar posteriormente. Documente a responsabilidade e atualize as listas de permissões dos parceiros antes de alterar os recursos de IP público associados.

Quando uma sub-rede tem vários mecanismos de saída, determine qual deles controla o fluxo. A documentação do Azure identifica o NAT Gateway como o método de saída preferencial quando associado a uma sub-rede. Não deduza o caminho efetivo apenas com base em um diagrama. Verifique as tabelas de rotas, as associações de sub-rede, os requisitos do firewall e o endereço de origem observado pelo destino. Se a política exigir inspeção centralizada, encaminhe o tráfego pela arquitetura de firewall prevista e verifique se o NAT Gateway deve ficar na sub-rede da carga de trabalho ou em outro ponto de saída.

### Escolha com base no problema de encaminhamento

O Route Server trata da troca dinâmica de rotas entre o Azure e um NVA. O NAT Gateway trata da tradução de endereços de origem para saída e do SNAT escalável. Um firewall trata da inspeção e filtragem de políticas. Um gateway VPN ou ExpressRoute fornece conectividade privada com redes externas. Esses serviços podem coexistir, mas nenhum deve ser escolhido apenas porque a palavra rede aparece no requisito.

| Requisito | Serviço ou recurso adequado | O que não faz |
| --- | --- | --- |
| Trocar rotas dinamicamente com um NVA | Azure Route Server com BGP | Não inspeciona pacotes nem traduz endereços de origem |
| Fornecer a uma sub-rede endereços públicos de origem previsíveis para conexões de saída | NAT Gateway com recursos de IP público | Não aceita novos fluxos de entrada nem filtra o tráfego da aplicação |
| Inspecionar e permitir ou negar tráfego | Firewall ou NVA configurado | Não anuncia automaticamente todas as rotas sem configuração de roteamento |
| Acessar uma rede de site de forma privada | Gateway VPN ou ExpressRoute | Não fornece um conjunto geral de SNAT de saída para acesso à Internet |

## Como funciona na prática

A empresa de mídia usa 10.50.0.0/16 para as redes do hub e das cargas de trabalho. O fornecedor do NVA é compatível com BGP e anuncia uma rota resumida da filial. Os engenheiros implantam o Route Server na sub-rede dedicada do Route Server no hub, configuram o peer BGP do dispositivo e verificam se os prefixos esperados do Azure e da filial aparecem nos dois lados. Em seguida, inspecionam as rotas efetivas em uma NIC de carga de trabalho de teste para confirmar qual próximo salto foi selecionado para um destino na filial.

A aplicação de saída tem um requisito diferente. O fornecedor aceita tráfego somente de um endereço de origem público aprovado. A equipe cria um endereço IP público Standard ou um prefixo de IP público, cria um NAT Gateway, associa o recurso de endereço e associa o NAT Gateway à sub-rede da aplicação. Um teste controlado da aplicação confirma o endereço de origem público visto pelo fornecedor. A equipe registra o valor no chamado da lista de permissões antes de migrar as cargas de trabalho de produção.

Um fluxo de trabalho de CLI pode criar os recursos do NAT Gateway. Os nomes e a região devem corresponder ao plano de implantação:

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

O engenheiro valida as associações dos recursos no portal e testa uma conexão real de saída. Criar o NAT Gateway não comprova que a sub-rede correta o utiliza, que uma política de firewall permite a conexão nem que a lista de permissões de terceiros foi atualizada. Cada item exige uma verificação de aceitação separada.

Para o Route Server, verifique o estado do peering BGP e as rotas anunciadas no NVA. Em seguida, inspecione as rotas aprendidas pelo Azure e as rotas efetivas de uma VM na sub-rede prevista. Se a rota estiver presente, mas o tráfego falhar, verifique o encaminhamento do NVA e a política do firewall em vez de alterar o BGP repetidamente. Se uma UDR estática substituir a rota aprendida prevista, revise o projeto de rotas de forma deliberada e teste novamente a direção de retorno.

O registro da mudança deve distinguir as evidências do plano de controle das evidências do plano de dados. Uma sessão BGP em estado estabelecido comprova uma adjacência de roteamento, não a conectividade da aplicação. Uma associação do NAT Gateway comprova a configuração da sub-rede, não que uma conexão da aplicação seja bem-sucedida. Durante a janela de mudança, capture as saídas de rota, os logs do dispositivo e o endereço de saída observado para que o rollback tenha uma referência clara.

:::predict Dois NVAs de hub trocam rotas BGP com o Azure, e uma sub-rede de carga precisa de endereço de saída estável para uma lista permitida de fornecedor. Quais serviços atendem a esses requisitos separados?

Use Azure Route Server para trocar rotas dinamicamente com os NVAs compatíveis com BGP e depois verifique rotas aprendidas e efetivas. Use NAT Gateway com o recurso de IP público aprovado como endereço de origem de saída da sub-rede. Route Server não encaminha pacotes, e NAT Gateway não fornece conectividade de entrada nem substitui política de firewall.
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "Associe a troca de rotas e a identidade de saída às necessidades",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "O NVA do hub aceita BGP e a equipe quer parar de manter rotas estáticas em cada dispositivo. O que deve avaliar?",
      "choices": [
        {
          "label": "Implante Azure Route Server na sub-rede dedicada, configure o peer BGP e verifique prefixos anunciados e aprendidos.",
          "verdict": "best",
          "outcome": "A troca de rotas pode ser revisada com evidências do dispositivo e do Azure.",
          "explain": "Route Server troca rotas; o NVA continua encaminhando pacotes e aplicando sua própria política.",
          "next": "egress"
        },
        {
          "label": "Use NAT Gateway para distribuir as rotas BGP do NVA às cargas do Azure.",
          "verdict": "avoid",
          "outcome": "O requisito de troca de rotas continua sem solução.",
          "explain": "NAT Gateway fornece tradução de origem de saída, não é um serviço de troca de rotas BGP."
        }
      ]
    },
    "egress": {
      "prompt": "Uma sub-rede separada precisa de endereço público de origem previsível para uma lista permitida de fornecedor. Que configuração validar?",
      "choices": [
        {
          "label": "Associe NAT Gateway e seu IP ou prefixo público Standard aprovado à sub-rede da aplicação e confirme o endereço de saída observado.",
          "verdict": "best",
          "outcome": "O fornecedor pode permitir o endereço de origem realmente usado pela sub-rede.",
          "explain": "A associação do recurso e uma verificação de saída controlada confirmam a identidade de saída configurada."
        },
        {
          "label": "Conte com Route Server para estabilizar o endereço de origem de saída da sub-rede.",
          "verdict": "avoid",
          "outcome": "A troca de rotas, sozinha, não atende ao requisito de endereço de saída.",
          "explain": "Route Server troca rotas; ele não fornece tradução NAT de origem."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Tratar o Route Server como um dispositivo de encaminhamento de pacotes. O NVA ainda encaminha o tráfego e aplica a própria política.
- Implantar o Route Server sem verificar os requisitos da sub-rede dedicada. Reserve o espaço de endereçamento adequado antes que o hub fique lotado.
- Escolher o Route Server para um conjunto de rotas estático e pequeno que as UDRs podem gerenciar com clareza. Adeque o serviço às mudanças nas rotas e à responsabilidade operacional.
- Esperar que o NAT Gateway forneça conectividade de entrada. Ele é usado para fluxos de saída e tradução de endereços de origem.
- Presumir que o NAT Gateway substitui um firewall ou força o tráfego a passar por inspeção. Confirme separadamente o caminho de rota selecionado e o caminho de política.
- Atualizar uma lista de permissões de parceiro com um único endereço quando o NAT Gateway puder usar um conjunto de endereços. Coordene todos os endereços públicos associados.
:::

:::exam-lens Foco no exame
- Identifique a troca de rotas BGP entre um NVA e o Azure como o caso de uso do Route Server.
- Diferencie a troca dinâmica de rotas da inspeção e do encaminhamento de pacotes.
- Selecione o NAT Gateway quando uma sub-rede precisar de conectividade de saída gerenciada e endereços de origem públicos conhecidos.
- Descarte o NAT Gateway para acesso de entrada não solicitado ou filtragem de firewall.
- Verifique o aprendizado de rotas, as rotas efetivas, a associação da sub-rede e o caminho de retorno em verificações separadas.
:::

## Resumo

- O Route Server troca rotas com NVAs compatíveis usando BGP.
- O NVA continua encaminhando pacotes e aplicando a própria política.
- O NAT Gateway fornece tradução gerenciada de endereços de origem para saída em uma sub-rede associada.
- O NAT Gateway não fornece acesso de entrada nem substitui os controles de inspeção.
- Valide a configuração do plano de controle e o comportamento do tráfego real de forma independente.
