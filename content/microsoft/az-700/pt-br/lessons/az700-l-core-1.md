---
id: az700-l-core-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: pt-br
title: Planejar espaços de endereços de rede do Azure e layouts de sub-rede
summary: Escolha intervalos de endereços sem sobreposição, dimensione sub-redes considerando as reservas do Azure e as necessidades dos serviços,
  e planeje recursos de IP público para garantir conectividade e resiliência.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-faq
  title: Virtual Network FAQ (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A virtual network is a representation of your own network in the
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-addresses
  title: Public IP addresses (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Public IP addresses allow Internet resources to communicate inbound to Azure resources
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
Uma empresa regional de distribuição está migrando seu aplicativo de armazém para o Azure. O intervalo proposto, 10.40.0.0/16, se sobrepõe a uma rede parceira que será conectada por VPN, e o rascunho do plano de sub-redes não deixa espaço para a implantação de pontos de extremidade privados. Você deve revisar o plano de endereçamento antes de a landing zone ser implantada.
:::

## O que você precisa saber

### Comece pela propriedade dos endereços e pela conectividade

Uma rede virtual do Azure (VNet) é um limite de endereçamento privado para recursos como máquinas virtuais. Seu espaço de endereços consiste em um ou mais prefixos CIDR. As sub-redes dividem esse espaço em prefixos menores e definem o limite de posicionamento de cargas de trabalho e de determinados serviços de rede do Azure. Uma VNet não torna roteáveis redes com endereços sobrepostos. Se uma VNet precisar se comunicar com outra VNet, uma rede local ou uma parceira, os prefixos devem ser planejados para que a seleção de rotas não seja ambígua.

Faça um inventário de todas as redes que podem se conectar agora ou no futuro: VNets de hub e spoke, intervalos locais, redes de filiais, intervalos de parceiros, ambientes emparelhados e pools de endereços usados por contêineres ou dispositivos de rede. Registre as alocações atuais e os intervalos futuros reservados. Uma sobreposição pode fazer o emparelhamento ou o roteamento por VPN falhar, mesmo quando cada lado está configurado corretamente nos demais aspectos. A tradução de endereços de rede às vezes pode resolver uma sobreposição inevitável, mas acrescenta complexidade operacional. Ela não deve ser a solução padrão no lugar de um plano de alocação claro.

Use um intervalo privado grande o suficiente para o crescimento esperado, mas não aloque um prefixo enorme sem entender o impacto nas tabelas de rotas e na governança. O Azure permite adicionar intervalos de endereços a uma VNet existente, sujeito a restrições dos serviços, mas redimensionar uma sub-rede não é uma operação simples no local quando há recursos nela. Planeje a alocação inicial considerando o posicionamento futuro dos serviços.

### Calcule os endereços utilizáveis, não apenas o tamanho do prefixo

Um prefixo CIDR descreve o bloco total de endereços. Em IPv4, um /24 contém 256 endereços e um /27 contém 32. O Azure reserva cinco endereços em cada sub-rede. Os quatro primeiros e o último endereço não podem ser atribuídos a recursos. Portanto, um /27 tem 27 endereços atribuíveis, e não 32. Isso é importante para sub-redes pequenas usadas por dispositivos de rede, hosts de salto ou serviços de integração.

Planeje considerando o número de interfaces de rede ou instâncias de serviço, não apenas o número de máquinas virtuais visíveis no primeiro dia. Uma máquina virtual pode ter várias NICs e configurações de IP privado. Os serviços da plataforma podem consumir endereços ao aumentar a escala ou durante atualizações. Algumas sub-redes delegadas e alguns serviços de rede gerenciados têm requisitos mínimos de prefixo. Confirme os requisitos atuais específicos de cada serviço antes de definir os limites da sub-rede.

Um projeto comum separa sub-redes por função e política: cargas de trabalho de aplicativos, serviços de dados, gerenciamento, firewall ou dispositivo virtual de rede, e pontos de extremidade privados. Isso cria locais claros para aplicar grupos de segurança de rede e tabelas de rotas. Evite criar uma sub-rede para cada máquina virtual. Uma segmentação excessivamente estreita dificulta o gerenciamento de endereços e a revisão de políticas sem melhorar automaticamente a segurança.

### Mantenha as sub-redes dentro da VNet e sem sobreposição

Cada prefixo de sub-rede deve caber em um intervalo de endereços atribuído à sua VNet. Sub-redes na mesma VNet não podem se sobrepor. Quando duas VNets são emparelhadas, seus espaços de endereços não podem se sobrepor. Uma VNet pode ter vários prefixos de endereço, o que pode permitir crescimento ou migração, mas esses prefixos ainda precisam ser exclusivos em relação às redes conectadas.

Um layout de hub e spoke geralmente reserva um intervalo maior para o hub e aloca intervalos distintos para os spokes. Por exemplo, um hub pode usar 10.60.0.0/20, enquanto os spokes de cargas de trabalho usam intervalos /20 separados, como 10.60.16.0/20 e 10.60.32.0/20. Em cada VNet, divida os espaços em sub-redes usando limites que deixem espaço para o crescimento dos serviços. Não copie este exemplo como padrão universal. Os intervalos reais devem ser verificados na fonte oficial de verdade de IPAM da organização.

### Selecione recursos de IP público de forma deliberada

Um recurso de IP público fornece um endereço roteável pela Internet que pode ser associado a recursos compatíveis do Azure. Ele é separado do endereço privado atribuído dentro de uma VNet. Use um endereço público somente quando o projeto exigir um ponto de extremidade voltado para a Internet ou um padrão de saída específico. A exposição pública deve vir acompanhada dos controles adequados de serviço, filtragem e monitoramento.

Os endereços IP públicos têm SKU, versão IP, método de atribuição e preferência de roteamento. O SKU Standard é a escolha padrão atual para a maioria dos novos projetos. Os IPs públicos do SKU Basic foram desativados em 30 de setembro de 2025, portanto um novo plano de implantação não deve depender do Basic. A atribuição estática mantém o endereço estável durante a vida útil do recurso. A atribuição dinâmica pode mudar quando um recurso é interrompido ou excluído e recriado, dependendo do recurso e da configuração. Se o firewall de um parceiro incluir um endereço em uma lista de permissões, uma alocação estável é importante.

As opções de implantação com redundância de zona ou específicas de zona afetam a resiliência nas regiões compatíveis. Um IP público com redundância de zona pode ser atendido por várias zonas de disponibilidade; um endereço zonal é associado a uma zona específica. Verifique a disponibilidade regional e o suporte a zonas do serviço associado antes de escolher. Um endereço público resiliente, por si só, não torna o aplicativo resiliente. O frontend, o backend, as sondas de integridade e o projeto de failover também precisam tolerar a falha de uma zona ou instância.

### Compare as decisões de alocação

| Escolha de projeto | Use quando | Verifique antes da aprovação |
| --- | --- | --- |
| Prefixo de VNet maior | Várias sub-redes e cargas de trabalho futuras precisam de espaço | Sobreposição com redes conectadas e escala de rotas |
| Sub-rede menor | Um serviço de escopo restrito tem uma necessidade de endereços conhecida e estável | Os cinco endereços IPv4 reservados pelo Azure e os mínimos dos serviços |
| IP público estático | Registros DNS, listas de permissões de parceiros ou entrada estável dependem do endereço | Compatibilidade do SKU, suporte regional e de zona |
| IP público dinâmico | O consumidor não exige um endereço que permaneça fixo | Se a interrupção, a implantação novamente ou a reatribuição muda o endereço |
| Prefixo adicional de VNet | A alocação existente precisa de expansão planejada | Sobreposição com emparelhamento e VPN, restrições de posicionamento de sub-redes |

## Como funciona na prática

A equipe de rede tem 10.80.0.0/16 disponível para uma nova região de produção. O datacenter usa 10.0.0.0/8, portanto essa opção se sobrepõe e deve ser rejeitada. O IPAM confirma que 172.22.0.0/16 não está sendo usado em nenhuma conexão atual ou planejada. A equipe aloca 172.22.0.0/20 para o hub e 172.22.16.0/20 para o primeiro spoke de aplicativos. O spoke precisa de uma sub-rede de aplicativos, uma sub-rede de pontos de extremidade privados e espaço para uma futura sub-rede de integração.

Um /24 oferece 256 endereços IPv4 no total e 251 endereços atribuíveis pelo Azure. É generoso para a primeira camada do aplicativo, mas pode ser desnecessariamente amplo se a sub-rede for destinada apenas a um pequeno conjunto fixo de dispositivos. Um /27 oferece 32 endereços no total e 27 atribuíveis. A equipe verifica a escala planejada e os requisitos dos serviços antes de selecionar um prefixo. Ela não considera o número de máquinas virtuais na implantação inicial como a estimativa completa de capacidade.

O Azure CLI a seguir cria a VNet e duas sub-redes iniciais. Ele usa prefixos explícitos para que os revisores possam comparar o plano implantado com o registro do IPAM. O exemplo é ilustrativo e pressupõe que o grupo de recursos exista e que a região ofereça suporte aos serviços planejados.

```bash
az network vnet create \
  --resource-group rg-network-prod \
  --name vnet-prod-east \
  --location eastus \
  --address-prefixes 172.22.16.0/20 \
  --subnet-name snet-app \
  --subnet-prefixes 172.22.16.0/24

az network vnet subnet create \
  --resource-group rg-network-prod \
  --vnet-name vnet-prod-east \
  --name snet-private-endpoints \
  --address-prefixes 172.22.17.0/24
```

Antes da implantação, o revisor verifica os intervalos no IPAM e confirma que nenhuma sub-rede existente usa um dos prefixos. A sub-rede de pontos de extremidade privados é separada intencionalmente porque seus requisitos de política de rede podem ser diferentes dos da sub-rede de aplicativos. Em vez de criar uma sub-rede vazia sem responsável ou finalidade, a equipe registra o bloco reservado 172.22.18.0/24 para futura integração.

Se um aplicativo voltado para a Internet precisar de um frontend estável, a equipe cria um IP público estático Standard e o associa ao serviço de entrada escolhido. Um endereço estável simplifica o DNS e as listas de permissões de parceiros, mas o recurso de IP público precisa ser compatível com esse serviço e essa região. A revisão da implantação também verifica se há um frontend com redundância de zona disponível e se o backend tem failover independente baseado em integridade.

:::predict O intervalo VNet proposto `10.40.0.0/16` se sobrepõe a um intervalo de parceiro que precisa de conexão VPN, enquanto o IPAM confirma que `172.22.0.0/16` está livre. Que decisão de endereço o revisor deve exigir antes da implantação?

Rejeite o intervalo sobreposto e use o plano não sobreposto aprovado `172.22.0.0/16`. Aloque prefixos distintos de hub e spoke, mantenha uma sub-rede separada para Private Endpoints e registre um bloco reservado para integração futura. Antes da aprovação, confira no IPAM todos os intervalos atuais e planejados de parceiros, filiais, contêineres e VNets.
:::

```oca-lab
{
  "id": "az700-core1-address-plan-v1",
  "type": "branch",
  "title": "Resolva o conflito do plano de endereços",
  "start": "overlap",
  "nodes": {
    "overlap": {
      "prompt": "O rascunho `10.40.0.0/16` se sobrepõe a um intervalo de parceiro necessário para VPN. O que o revisor deve fazer?",
      "choices": [
        {
          "label": "Mantenha `10.40.0.0/16` porque o parceiro usa outro grupo de recursos.",
          "verdict": "avoid",
          "outcome": "A colisão de endereços continua e pode tornar ambígua a seleção de rotas.",
          "explain": "Limites de grupo de recursos não mudam o roteamento de endereços nem removem a sobreposição."
        },
        {
          "label": "Rejeite a sobreposição e aprove outro intervalo somente depois que o IPAM confirmar todas as conexões planejadas.",
          "verdict": "best",
          "outcome": "O plano da VNet pode se conectar sem rotas ambíguas para o parceiro.",
          "explain": "O candidato sobreposto conflita com um peer VPN identificado. O IPAM e o inventário completo de conexões determinam se há alternativa.",
          "next": "capacity"
        }
      ]
    },
    "capacity": {
      "prompt": "O IPAM confirma que `172.22.0.0/16` está livre. O que o plano final deve registrar?",
      "choices": [
        {
          "label": "Atribua todo o intervalo a uma sub-rede de aplicação e reveja os limites de serviço depois da implantação.",
          "verdict": "avoid",
          "outcome": "Necessidades de serviços dedicados e crescimento futuro ficariam sem um limite revisado.",
          "explain": "O tamanho e a finalidade da sub-rede devem ser planejados antes da implantação, incluindo requisitos de política de Private Endpoint e escala esperada."
        },
        {
          "label": "Aloque prefixos revisados de hub e spoke, reserve uma sub-rede separada para Private Endpoint e documente espaço para integração futura.",
          "verdict": "best",
          "outcome": "O plano aprovado reserva espaço explícito para serviços de rede atuais e planejados.",
          "explain": "O exemplo da lição usa intervalos `/20` distintos para hub e spoke e reserva um `/24` para integração, em vez de criar uma sub-rede sem responsável."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Contar todos os endereços de uma sub-rede como atribuíveis. Subtraia do total de cada sub-rede os cinco endereços IPv4 reservados pelo Azure.
- Planejar apenas o lado do Azure de uma VPN. Faça o inventário dos intervalos de parceiros, filiais, contêineres e VNets futuras antes de selecionar os prefixos.
- Permitir que prefixos de sub-rede se sobreponham porque estão em grupos de recursos diferentes. Os limites de grupos de recursos não alteram o roteamento IP.
- Usar um IP público quando um ponto de extremidade privado ou uma entrada gerenciada atender melhor ao requisito. O acesso público amplia a superfície de ataque e pode complicar os controles.
- Escolher um endereço dinâmico para um ponto de extremidade incluído na lista de permissões de um parceiro. Use uma alocação estável quando o consumidor depender de um endereço fixo.
- Presumir que apenas um IP público com redundância de zona garante a disponibilidade do aplicativo. Confirme também o projeto de failover do frontend e do backend.
:::

:::exam-lens Foco no exame
- Calcule a capacidade IPv4 atribuível depois de descontar os cinco endereços reservados pelo Azure.
- Identifique a sobreposição de endereços entre VNets e redes conectadas como um bloqueio de projeto.
- Escolha prefixos de endereço que deixem espaço para sub-redes e para o crescimento planejado dos serviços.
- Diferencie os espaços de endereços da VNet dos prefixos menores atribuídos às sub-redes.
- Selecione o comportamento estático ou dinâmico, zonal ou com redundância de zona, do IP público conforme a dependência declarada e a necessidade de resiliência.
:::

## Resumo

- Faça o inventário de todas as redes conectadas e planejadas antes de atribuir prefixos às VNets.
- Mantenha sem sobreposição os espaços de endereços das VNets e suas sub-redes.
- O Azure reserva cinco endereços IPv4 em cada sub-rede.
- Dimensione as sub-redes considerando a escala esperada dos serviços e os requisitos mínimos documentados.
- Use recursos de IP público somente para um requisito definido de entrada ou saída.
- Compatibilize o SKU do IP público, o método de atribuição e a escolha de zona com o serviço e seus consumidores.
