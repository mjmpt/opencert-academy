---
id: az700-l-private-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-2
lang: pt-br
title: Controle o acesso a serviços do Azure com pontos de extremidade de serviço e políticas de ponto de extremidade
summary: Use pontos de extremidade de serviço de sub-rede para identificar o tráfego confiável da rede virtual e, em seguida, restrinja o acesso
  compatível ao Azure Storage com políticas de ponto de extremidade de serviço.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoints-overview
  title: Azure virtual network service endpoints overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - secure and direct connectivity to Azure services over an optimized route
  - secure critical Azure service resources exclusively to your virtual networks
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies-overview
  title: Virtual network service endpoint policies for Azure Storage (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Endpoint policies allow you to specify the Azure Storage accounts
  - restricts access to all the other storage accounts
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies
  title: Create and associate service endpoint policies (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - enable service endpoint for Azure Storage
  - Create a service endpoint policy to allow access only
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
Uma equipe regional de análise executa workers em lote em uma sub-rede e grava relatórios no Azure Storage. Os workers também precisam ler uma conta de configuração compartilhada. Uma análise de segurança constatou que a sub-rede pode acessar outras contas do Storage na mesma região, criando um caminho evitável para exfiltração de dados. A alteração de rede deve restringir a sub-rede às contas aprovadas sem alterar os aplicativos para usar endereços de ponto de extremidade privado.
:::

## O que você precisa saber

### Pontos de extremidade de serviço identificam uma sub-rede para um serviço do Azure

Um ponto de extremidade de serviço é habilitado para um serviço em uma sub-rede de rede virtual. Ele estende a identidade da sub-rede até esse serviço do Azure compatível pela rede de backbone do Azure. Quando uma carga de trabalho se conecta ao ponto de extremidade público do serviço, o Azure pode associar o tráfego à rede virtual e à sub-rede de origem. Em seguida, o recurso de serviço pode usar o firewall de rede para permitir essa sub-rede e negar outras origens de rede.

Isso altera a identidade de rede usada pelo firewall do serviço. Não coloca um endereço IP privado da conta do Storage na rede virtual. O aplicativo continua usando o nome de host normal do serviço e o endereço do ponto de extremidade público. O tráfego permanece na rede da Microsoft depois de sair da rede virtual, mas o modelo de ponto de extremidade de serviço não deve ser descrito como um ponto de extremidade privado nem como um mecanismo de tradução de endereços.

Os pontos de extremidade de serviço são configurados por sub-rede e serviço. Habilitar um ponto de extremidade para Microsoft.Storage não concede acesso automaticamente a todas as contas de armazenamento. Isso disponibiliza a identidade da sub-rede para regras de acesso de rede compatíveis. O firewall da conta de armazenamento ainda precisa de uma regra que permita a rede virtual ou a sub-rede pretendida. Uma sub-rede pode ter vários pontos de extremidade de serviço para diferentes serviços do Azure.

As políticas de ponto de extremidade de serviço adicionam um segundo controle, mais restrito, para o Azure Storage. Uma política associada à sub-rede pode especificar IDs de recursos do Storage permitidos. Sem esse filtro, um ponto de extremidade de serviço e uma regra do firewall do Storage com escopo para uma rede virtual ainda podem permitir acesso a contas do Storage além da lista aprovada, dependendo das regras de rede configuradas na conta. A política restringe o tráfego de saída da sub-rede aos recursos do Storage configurados. Considere-a um limite de saída e mantenha o firewall da conta do Storage alinhado com o mesmo projeto de rede aprovado.

### Separe os controles conforme o local de aplicação

A sub-rede hospeda a configuração do ponto de extremidade e a política de ponto de extremidade de serviço. A conta de destino do Storage tem sua própria configuração de acesso à rede. Esses controles respondem a perguntas diferentes. A política da sub-rede especifica quais recursos compatíveis do Storage o tráfego dessa sub-rede pode alcançar. O firewall de destino especifica quais redes podem alcançar essa conta. Ambos os lados devem permitir o fluxo pretendido.

As políticas de ponto de extremidade são específicas de cada serviço. O recurso de política documentado abrange o Azure Storage. Não presuma que o mesmo objeto de política filtre Key Vault, SQL Database ou tráfego arbitrário da Internet. Para destinos que precisam de endereçamento privado ou comportamento de DNS privado, avalie o Private Link e os pontos de extremidade privados separadamente. Para o tráfego geral da sub-rede, use grupos de segurança de rede, roteamento e outros controles de saída adequados.

| Controle | Aplicado em | Decisão principal | Endereçamento visto pelo aplicativo |
| --- | --- | --- | --- |
| Ponto de extremidade de serviço | Sub-rede e firewall do serviço de destino | Esta sub-rede é uma origem de rede permitida? | Ponto de extremidade público e nome de host do serviço |
| Política de ponto de extremidade de serviço | Sub-rede | Quais recursos compatíveis do Storage esta sub-rede pode alcançar? | Ponto de extremidade público e nome de host do serviço |
| Ponto de extremidade privado | Sub-rede da rede virtual e recurso do Private Link | Os clientes podem acessar o serviço por meio do ponto de extremidade privado? | IP privado por meio do projeto de DNS do ponto de extremidade |
| Grupo de segurança de rede | Sub-rede ou interface de rede | Quais fluxos de IP, protocolo e porta são permitidos? | Não fornece uma lista de permissões de recursos específica do serviço |

Uma política de ponto de extremidade é útil quando uma sub-rede precisa de conectividade por ponto de extremidade de serviço, mas não deve ter acesso amplo às contas do Storage. Um ponto de extremidade privado é uma opção diferente, para quando o projeto exige um caminho por IP privado até um recurso de serviço específico. Não escolha com base apenas na palavra "privado" em um requisito. Determine se o requisito trata da identidade da sub-rede, dos recursos de destino permitidos ou do endereçamento privado.

### Definições de política e escopo do recurso

Uma política de ponto de extremidade de serviço contém definições que identificam um serviço e os recursos de serviço permitidos pela política. Para o Storage, as entradas de recursos usam IDs de recursos do Azure. Isso é mais preciso do que uma marca de serviço de NSG, como uma marca regional do Storage. Uma marca de serviço pode agrupar um conjunto amplo de endereços de serviço; ela não identifica uma única conta. Uma definição de política pode especificar as contas aprovadas.

A política não substitui a identidade nem a autorização de dados. Um caminho de rede permitido não concede acesso a blobs a uma identidade gerenciada ou a um usuário. Da mesma forma, permissões RBAC corretas não fazem funcionar um caminho de rede bloqueado. A acessibilidade da rede e a autorização do plano de dados continuam sendo verificações separadas. Planeje ambas ao solucionar problemas de um aplicativo que recebe um erro de autorização ou conectividade.

## Como funciona na prática

Considere que a sub-rede `analytics` em `vnet-data-east` tenha duas contas do Storage aprovadas: `streporting` e `stconfig`. A alteração se limita a essa sub-rede. Primeiro, registre as configurações atuais de ponto de extremidade e política da sub-rede, confirme que as duas contas do Storage pertencem ao ambiente pretendido e identifique os destinos atuais dos aplicativos. Alterações no acesso à rede podem interromper cargas de trabalho, então agende uma janela de mudança e mantenha a configuração anterior para reversão.

Habilite o ponto de extremidade de serviço Microsoft.Storage na sub-rede. No portal do Azure, abra a rede virtual, escolha Subnets, abra `analytics` e selecione Microsoft.Storage em service endpoints. Salve a sub-rede. Em seguida, crie uma política de ponto de extremidade de serviço com uma definição para os IDs de recursos do Storage aprovados. Associe essa política a `analytics`. A sequência exata no portal pode variar conforme a interface evolui, então verifique a configuração resultante da sub-rede em vez de confiar apenas em uma notificação de salvamento bem-sucedido.

Uma sequência ilustrativa da CLI do Azure é:

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

A política e suas definições devem existir antes da associação. Uma definição usa um ID de recurso, não o nome de exibição de uma conta. Um exemplo de ID de recurso é:

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

O identificador acima é ilustrativo. Substitua-o pelos valores reais de assinatura, grupo de recursos e conta da implantação. Valide se o serviço da definição de política é Microsoft.Storage e se cada ID de recurso corresponde a uma conta aprovada. Não copie um identificador de exemplo para produção.

Em seguida, configure as regras de acesso à rede de cada conta do Storage para aceitar a rede virtual ou a sub-rede conforme exigido pelo projeto. A política de ponto de extremidade, por si só, não é a regra do firewall de destino. Confirme se a identidade gerenciada da carga de trabalho ou outra identidade aprovada tem as permissões de dados necessárias. Teste leituras de `stconfig` e gravações em `streporting`. Depois, teste uma solicitação controlada a uma conta não aprovada e confirme que a política de rede a bloqueia.

A verificação deve observar tanto o caminho permitido esperado quanto o caminho negado. Confira a associação do ponto de extremidade e da política à sub-rede, a configuração de rede do Storage e os logs do aplicativo. Se uma solicitação válida à conta falhar, investigue a resolução de DNS, a seleção de rota, as regras do firewall do Storage, a associação da política e a autorização da identidade como camadas separadas. Evite regras amplas de permissão temporária durante o diagnóstico. Se uma for necessária em um processo de mudança aprovado, remova-a antes de encerrar a mudança.

### Exemplo de sequência de decisão

1. O requisito diz que uma sub-rede deve acessar uma conta do Storage pelo caminho do ponto de extremidade de serviço. Habilite Microsoft.Storage nessa sub-rede.
2. O requisito especifica uma lista de contas aprovadas. Adicione os IDs de recursos dessas contas à definição da política de ponto de extremidade.
3. A conta do Storage deve aceitar a sub-rede. Configure a regra de rede da conta de acordo.
4. A carga de trabalho ainda precisa de direitos no plano de dados. Atribua e verifique sua função de dados do Storage ou outra autorização aprovada.
5. Teste uma conta permitida e uma conta não listada a partir da mesma sub-rede.

Essa sequência mantém os controles explícitos. Uma conexão funcional com uma conta aprovada não comprova que o destino não aprovado está bloqueado. Uma solicitação bloqueada, por si só, não comprova que a conta esperada está autorizada corretamente.

:::predict Uma sub-rede de armazenamento usa service endpoint e a NSG permite a carga, mas o teste alcança contas de armazenamento além das duas aprovadas para a aplicação. Que controle adicional deve ser verificado?
Confira a política de service endpoint do Azure Storage aplicada à sub-rede e confirme que ela nomeia somente recursos aprovados. O service endpoint identifica a sub-rede para o serviço; não a limita, por si só, a duas contas. Teste o acesso a uma conta aprovada e a outra não aprovada, registrando ambos os resultados. Mantenha separadas as evidências de DNS, rota, NSG e política do serviço para não confundir caminho bem-sucedido com autorização de recurso.
:::

```oca-lab
{
  "id": "az700-storage-endpoint-policy-scope",
  "type": "branch",
  "title": "Restrinja o acesso do service endpoint ao armazenamento aprovado",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A sub-rede da aplicação tem o service endpoint do Azure Storage habilitado, mas o teste alcança contas além das duas aprovadas. O que o responsável deve alterar?",
      "choices": [
        {
          "label": "Adicione permissões NSG mais amplas para as contas aprovadas e presuma que elas limitam o destino do serviço de armazenamento.",
          "verdict": "avoid",
          "outcome": "A alteração da NSG não expressa a lista de recursos permitidos do Azure Storage exigida.",
          "explain": "NSGs filtram fluxos de rede. Use a política compatível de service endpoint para definir recursos e mantenha a NSG como controle de fluxo separado."
        },
        {
          "label": "Aplique à sub-rede uma política de service endpoint que permita somente os recursos de armazenamento aprovados e teste destinos permitidos e negados.",
          "verdict": "best",
          "outcome": "O serviço identifica a sub-rede e a política restringe o escopo dos recursos de armazenamento permitidos.",
          "explain": "O service endpoint sozinho não restringe a sub-rede a contas selecionadas. A política adiciona esse limite; verifique acesso positivo e negativo.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Após associar a política, o lote aprovado ainda falha e a conta não relacionada é negada. O que verificar antes de mudar a lista de permissões?",
      "choices": [
        {
          "label": "Adicione temporariamente todas as contas de armazenamento para concluir o lote e revise a política depois.",
          "verdict": "avoid",
          "outcome": "A alteração temporária remove o limite investigado e pode permanecer em vigor.",
          "explain": "Não amplie o acesso para ocultar uma incompatibilidade de configuração. Mantenha a lista aprovada enquanto verifica a sub-rede de origem e a associação da política."
        },
        {
          "label": "Confirme que a carga usa a sub-rede onde endpoint e política estão configurados e verifique os identificadores dos recursos aprovados.",
          "verdict": "best",
          "outcome": "O responsável pode encontrar uma incompatibilidade de posicionamento ou identificador sem ampliar acesso a outras contas.",
          "explain": "A política se aplica à sub-rede e ao escopo de recursos configurados. Confira caminho de origem e identificadores aprovados antes de editar a lista."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar um ponto de extremidade de serviço como um ponto de extremidade privado.** O aplicativo continua se conectando ao nome de host do serviço e ao ponto de extremidade público. Escolha o Private Link quando o requisito envolver endereçamento de ponto de extremidade privado.
- **Presumir que apenas o ponto de extremidade bloqueia o acesso à conta.** Configure o firewall do serviço de destino. O ponto de extremidade fornece a identidade da sub-rede para esse controle.
- **Usar uma marca de serviço regional como lista de permissões de contas.** Uma marca regional pode representar muitos endereços de serviço. Use as definições de recurso compatíveis da política de ponto de extremidade para criar uma lista de permissões de recursos do Storage.
- **Associar uma política à sub-rede errada.** A política filtra o tráfego da sub-rede associada a ela. Verifique a rede virtual e a sub-rede exatas após a implantação.
- **Presumir que a permissão de rede concede acesso aos dados.** Os controles de rede e a autorização do Storage são separados. Verifique ambas as camadas.
- **Aplicar por analogia o recurso de política do Storage a outro serviço.** Verifique se o serviço é compatível com políticas de ponto de extremidade antes de projetar a solução com base nesse recurso.
:::

:::exam-lens Foco no exame
- Reconheça que um ponto de extremidade de serviço associa a identidade de uma sub-rede ao tráfego destinado a serviços do Azure compatíveis.
- Diferencie o ponto de extremidade de serviço de um ponto de extremidade privado pelo modelo de endereçamento e conexão.
- Selecione uma política de ponto de extremidade de serviço quando o acesso de saída ao Azure Storage precisar ser limitado a recursos nomeados.
- Identifique a associação à sub-rede e o firewall de destino como pontos de configuração distintos.
- Mantenha a filtragem de rede separada da autorização de dados baseada em identidade.
:::

## Resumo

- Um ponto de extremidade de serviço estende a identidade da sub-rede até um serviço do Azure compatível pela rede de backbone do Azure.
- Com um ponto de extremidade de serviço, o nome de host do serviço e o ponto de extremidade público continuam em uso.
- Uma política de ponto de extremidade de serviço pode restringir a saída da sub-rede a recursos específicos do Azure Storage.
- Configure tanto o lado da sub-rede quanto as regras de rede da conta do Storage.
- Valide um destino permitido e um destino não listado.
- O acesso à rede não substitui a autorização de dados do Storage.
