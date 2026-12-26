---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: pt-br
title: Aplicar e solucionar problemas de controles de segurança de rede do Azure
summary: Use NSGs e ASGs para filtrar o tráfego das cargas de trabalho, diagnosticar decisões com a verificação de fluxo de IP e escolher adequadamente
  os recursos de segurança do Bastion e do VNet Manager.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
Uma empresa de software tem três camadas de aplicação distribuídas por várias redes virtuais do Azure. Uma nova implantação coloca máquinas virtuais Web e de API em sub-redes diferentes, e a verificação de integridade da API falha após uma alteração em um grupo de segurança de rede. A equipe de segurança também quer que administradores se conectem a máquinas Linux e Windows sem deixar portas públicas de gerenciamento abertas. Você precisa localizar a regra que está bloqueando o tráfego, corrigir a política e descrever quais controles se aplicam local e centralmente.
:::

## O que você precisa saber

### Grupos de segurança de rede filtram fluxos

Um grupo de segurança de rede (NSG) contém regras de segurança de entrada e saída. Uma regra corresponde a propriedades do tráfego, como origem, destino, protocolo, intervalo de portas, direção e ação de acesso. A prioridade determina a ordem de avaliação. Uma prioridade numérica menor é avaliada antes de uma prioridade numérica maior. Quando uma regra correspondente determina a ação, as regras posteriores não a substituem. Portanto, uma regra de permissão específica posicionada depois de uma regra de negação mais abrangente talvez nunca seja avaliada.

O Azure fornece regras padrão em um NSG. Regras personalizadas podem ter precedência sobre essas regras padrão quando suas prioridades são avaliadas primeiro. Examine o conjunto efetivo de regras, em vez de considerar apenas as entradas personalizadas no recurso. Os NSGs podem ser associados a uma sub-rede e a uma interface de rede. Quando os dois níveis se aplicam, o tráfego precisa passar pelos controles relevantes em ambos. Uma permissão em um nível não cancela uma negação em outro.

O comportamento com estado é importante ao analisar um fluxo. Se uma conexão de entrada for permitida, o tráfego de resposta dessa conexão será tratado como parte do fluxo estabelecido. Não conclua que toda direção inversa exige uma regra de entrada ampla correspondente. Para novas conexões iniciadas na direção inversa, avalie separadamente as regras dessa direção.

### Grupos de segurança de aplicativos fazem as regras acompanharem as funções

Um grupo de segurança de aplicativos (ASG) permite referenciar interfaces de rede de máquinas virtuais por função da aplicação em regras de NSG. Em vez de repetir endereços IP privados que mudam em várias regras, coloque as interfaces em grupos como `asg-web` e `asg-api` e use esses grupos como origens ou destinos nas regras compatíveis. Uma regra pode especificar que as cargas de trabalho Web podem acessar as cargas de trabalho de API na porta da aplicação, enquanto o restante do tráfego de entrada continua negado.

ASGs não são firewalls por si só. São referências a grupos usadas pelas regras de NSG. Eles simplificam as políticas para cargas de trabalho que mudam ou aumentam de escala, mas as interfaces de rede e as regras ainda precisam estar configuradas corretamente. Confirme se as interfaces estão associadas aos ASGs pretendidos e se a regra usa a direção e a porta de destino corretas.

Para implantar, crie o NSG, adicione as regras de entrada ou saída aprovadas e associe o NSG à sub-rede ou interface de rede pretendida. Adicione interfaces de rede a um ASG somente quando elas pertencerem à mesma rede virtual que as interfaces existentes do grupo. Em seguida, referencie o grupo em uma regra de NSG. Confira tanto a associação da regra quanto a associação das interfaces ao grupo. Uma regra escrita corretamente não tem efeito em uma VM fora do escopo ou que não pertença ao ASG referenciado.

### Diagnostique antes de alterar regras

A verificação de fluxo de IP no Network Watcher avalia um fluxo específico, no formato de uma tupla de cinco elementos, de acordo com a configuração efetiva de segurança de rede de uma máquina virtual. Você informa a direção, o protocolo, os endereços local e remoto e as portas. O resultado indica se o tráfego testado foi permitido ou negado e identifica a regra responsável. É um diagnóstico pontual para a VM e o fluxo informados. Ele não comprova a integridade da aplicação, a resolução de nomes bem-sucedida nem a existência de um processo em escuta.

As regras de segurança efetivas mostram as regras aplicadas a uma interface de rede depois que o Azure combina as associações relevantes de NSG e as regras padrão. Use esse recurso quando precisar inspecionar o conjunto completo de regras. A solução de problemas de conexão do Network Watcher pode ajudar a diagnosticar a conectividade de forma mais ampla. Para registros contínuos de tráfego, use os logs de fluxo da rede virtual. Você pode escolher como destino uma rede virtual, uma sub-rede ou uma interface de rede e selecionar uma conta de armazenamento para os registros. O provedor de recursos Microsoft.Insights precisa estar registrado para habilitar o registro em log. Um registro de fluxo fornece dados sobre o tráfego de rede e informações de avaliação que ajudam a localizar fluxos inesperados ou negados. Interprete juntos o horário, os endereços de origem e destino, as portas, o protocolo, a direção e o contexto da decisão. Use o registro para investigar tendências ou confirmar o tráfego observado, não para substituir o teste da decisão atual do NSG com a verificação de fluxo de IP.

O fluxo de trabalho no portal é Network Watcher, Logs, Flow logs, Create. Selecione Virtual network como tipo de log, escolha o destino, selecione a conta de armazenamento, configure a retenção quando disponível, revise e crie. Os logs de fluxo de NSG têm aposentadoria programada para 30 de setembro de 2027. A Microsoft documenta a migração para logs de fluxo da rede virtual. Por isso, novos projetos devem usar o recurso atual de registro de fluxo de VNet quando ele atender aos requisitos de monitoramento.

### O Bastion altera o caminho de acesso administrativo

O Azure Bastion oferece acesso às máquinas virtuais por navegador ou cliente nativo, usando os endereços IP privados delas. O administrador se conecta ao serviço Bastion, que alcança a VM de destino dentro da rede virtual. Isso evita atribuir um endereço IP público a cada VM e expor diretamente o SSH ou o RDP à Internet. O NSG e o roteamento da VM ainda precisam permitir o fluxo de gerenciamento pretendido do Bastion até a VM. O Bastion não elimina a necessidade de identidade com privilégio mínimo, autorização adequada ou configuração segura da carga de trabalho.

Mantenha as funções distintas: o Bastion é um serviço de conectividade administrativa, não um balanceador de carga geral para aplicações nem um substituto do NSG. Ele fornece um caminho de acesso controlado para administradores. Use NSGs para controlar os fluxos de rede e controles de identidade para decidir quem pode iniciar uma sessão do Bastion.

### As regras de administração de segurança do VNet Manager fornecem uma política central

O Azure Virtual Network Manager pode aplicar regras de administração de segurança em grupos de rede selecionados. Essas regras são avaliadas antes das regras de NSG e oferecem as ações Allow, Always Allow e Deny. Deny interrompe o fluxo antes da avaliação do NSG. Always Allow permite o fluxo e interrompe as avaliações seguintes do NSG. Allow encaminha o tráfego para avaliação do NSG, onde ele ainda pode ser negado. A função dessas regras é aplicar controles centrais em escopos de rede gerenciados. Os NSGs continuam sendo úteis para filtrar cargas de trabalho específicas. Se uma regra central negar um fluxo, uma permissão local no NSG não fará esse fluxo funcionar.

| Necessidade | Controle principal | O que avalia ou fornece | Indício de diagnóstico |
| --- | --- | --- | --- |
| Permitir uma porta entre camadas de cargas de trabalho | NSG, opcionalmente com ASGs | Propriedades do fluxo e grupos por função da aplicação | A verificação de fluxo de IP identifica uma regra correspondente |
| Evitar manter listas de IPs de VMs nas regras das camadas | ASGs referenciados por regras de NSG | Associação de interfaces de rede a grupos de aplicações | Inspecione as associações ao ASG e as regras efetivas |
| Negação central em redes virtuais gerenciadas | Regra de administração de segurança do VNet Manager | Política central antes da avaliação do NSG | Revise o escopo e a ação da regra de administração |
| Proteger o acesso administrativo a uma VM | Azure Bastion com controles de rede da VM | Caminho da sessão até o endereço privado da VM | Confira a configuração do Bastion e as regras aplicadas à VM |
| Inspecionar as regras aplicadas à interface de uma VM | Regras de segurança efetivas | Regras combinadas dos NSGs aplicáveis | Compare a lista efetiva com as associações esperadas |

## Como funciona na prática

Suponha que `vm-web-01`, no endereço `10.20.1.4`, precise chamar `vm-api-01`, no endereço `10.20.2.5`, pela porta TCP 8443. A política do NSG deve permitir esse fluxo específico e negar tráfego de entrada não relacionado. Antes de editar, identifique se o NSG está na sub-rede da API, na NIC da API ou em ambas. Inspecione as regras efetivas da NIC da API e registre todas as regras de administração de segurança do VNet Manager que se aplicam ao grupo de rede dela.

No portal, abra Network Watcher, escolha IP flow verify, selecione a máquina virtual da API e sua interface de rede. Em seguida, informe a direção de entrada, TCP, o IP local `10.20.2.5`, a porta local `8443`, o IP remoto `10.20.1.4` e a porta de origem do cliente usada no teste. O resultado identifica a regra que permitiu ou negou o fluxo. Se indicar uma regra de negação, compare a prioridade e o escopo dessa regra com o requisito aprovado de comunicação da Web para a API. Não adicione uma permissão ampla de `VirtualNetwork` ou `Internet` apenas para que a verificação seja aprovada.

Uma regra de NSG pode usar ASGs para representar a relação entre as camadas. Por exemplo, uma regra de entrada no lado da API pode definir `asg-web` como origem e `asg-api` como destino, com TCP e porta de destino 8443. As interfaces precisam pertencer a esses grupos. Se a regra usar endereços explícitos, documente como as alterações de endereço serão mantidas. Mantenha uma política de negação separada para todas as outras origens, de acordo com a política da organização.

Depois da alteração aprovada da regra, execute novamente a verificação de fluxo de IP para a mesma tupla. Em seguida, teste o caminho real da aplicação. Confirme se o DNS resolve o nome da API para o endereço pretendido, se o processo da API está escutando na porta 8443 e se os firewalls do host e a autorização da aplicação permitem a solicitação. A verificação de fluxo de IP responde apenas sobre a avaliação de segurança de rede do Azure para os dados informados. Ela não confirma que o serviço está íntegro.

Para uma sessão de gerenciamento, implante ou use o Azure Bastion no projeto da rede virtual de destino. O usuário seleciona a VM e se conecta por meio do Bastion usando o endereço privado da VM. Remova os endereços IP públicos desnecessários e as regras de gerenciamento direto pela Internet somente depois de confirmar o caminho pelo Bastion e os requisitos operacionais de acesso. Se o VNet Manager aplicar uma regra de negação permanente ao fluxo de gerenciamento, inspecione essa política central antes de ajustar o NSG da VM. Uma alteração local no NSG não pode substituir uma negação central avaliada primeiro.

### Uma ordem disciplinada para solucionar problemas

1. Confirme os endereços de origem e destino, o protocolo, as portas e a direção do fluxo da aplicação que está falhando.
2. Execute a verificação de fluxo de IP na VM de destino e registre o nome da regra e a ação.
3. Inspecione as regras de segurança efetivas e as associações de NSG da sub-rede e da NIC.
4. Verifique se uma regra de administração de segurança do VNet Manager se aplica antes das regras do NSG.
5. Altere somente a regra que entra em conflito com o requisito de comunicação aprovado.
6. Teste novamente o fluxo exato e, em seguida, valide o DNS, o roteamento, o firewall do host, o processo em escuta e a autorização da aplicação.

Essa ordem mantém o diagnóstico vinculado à conexão real. Ela também evita adicionar regras para tráfego não relacionado ou confundir uma decisão de permissão de rede com uma aplicação íntegra.

:::predict O IP flow verify informa que a NSG permite o fluxo da API, mas o pacote não chega ao serviço. A VNet pertence a um grupo de rede com regras de segurança gerenciadas centralmente. O que verificar antes de editar a NSG?
Revise o escopo e a ação da regra administrativa de segurança aplicável do VNet Manager e compare as regras efetivas da interface da API com o fluxo pretendido. Uma negação central é avaliada antes das regras NSG, então uma permissão local não a substitui. Se a avaliação permitir o fluxo, continue com rota, firewall do host, listener e aplicação. Preserve a tupla e o resultado exatos em vez de adicionar regra NSG ampla.
:::

:::warning Erros comuns
- **Interpretar a prioridade ao contrário.** Prioridades numéricas menores de NSG são avaliadas primeiro. Confira a ordem efetiva das regras antes de inserir uma nova.
- **Verificar apenas um NSG.** Associações à sub-rede e à NIC podem afetar o mesmo fluxo. Revise as regras efetivas na interface de destino.
- **Usar ASGs como se fossem firewalls independentes.** ASGs apenas fornecem referências a grupos de aplicações para as regras. Crie ou atualize as regras de NSG que os utilizam.
- **Supor que a verificação de fluxo de IP testa a aplicação.** Ela verifica a decisão de segurança do Azure para o fluxo informado. Verifique separadamente o DNS, o roteamento, o firewall do host e a integridade do serviço.
- **Abrir SSH ou RDP para a Internet por conveniência.** Prefira o Bastion ou um caminho privado de gerenciamento aprovado e mantenha apenas os fluxos necessários.
- **Tentar substituir uma política central com uma permissão de NSG.** As regras de administração de segurança do VNet Manager são avaliadas antes dos NSGs. Revise o escopo e a ação delas.
- **Projetar nova telemetria em torno de logs de fluxo de NSG que serão aposentados.** Confira a aposentadoria anunciada para 30 de setembro de 2027 e avalie os logs de fluxo de VNet para novos projetos.
:::

:::exam-lens Foco no exame
- Determine qual regra de NSG corresponde a um fluxo considerando direção, endereços, protocolo, porta e prioridade.
- Use ASGs para expressar relações entre cargas de trabalho sem codificar fixamente o endereço de cada VM.
- Interprete a verificação de fluxo de IP e as regras de segurança efetivas sem tratá-las como testes de integridade da aplicação.
- Selecione o Bastion para oferecer acesso administrativo sem expor diretamente o gerenciamento de VMs públicas.
- Reconheça que as regras de administração de segurança do VNet Manager são avaliadas antes das regras de NSG.
- Considere a aposentadoria dos logs de fluxo de NSG ao escolher recursos de monitoramento.
:::

## Resumo

- NSGs filtram fluxos de rede de entrada e saída usando regras priorizadas.
- ASGs permitem que regras de NSG referenciem interfaces de rede por função da aplicação.
- A verificação de fluxo de IP identifica a regra de permissão ou negação correspondente ao fluxo testado.
- As regras efetivas mostram a política de NSG aplicada a uma interface de rede.
- O Bastion fornece conectividade administrativa aos endereços privados das VMs.
- As regras de administração de segurança do VNet Manager são aplicadas centralmente antes dos NSGs.
- Os logs de fluxo de NSG têm uma data documentada para aposentadoria: 30 de setembro de 2027.
