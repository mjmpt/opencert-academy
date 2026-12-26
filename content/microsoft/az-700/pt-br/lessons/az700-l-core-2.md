---
id: az700-l-core-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: pt-br
title: Configurar a resolução de nomes da VNet e as zonas DNS
summary: Escolha o DNS fornecido pelo Azure ou um DNS personalizado para uma VNet, configure o comportamento de resolução de nomes e use zonas
  DNS públicas e privadas para o namespace adequado.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-name-resolution-for-vms-and-role-instances
  title: Azure Virtual Network name resolution (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure virtual networks support multiple name resolution methods
- url: https://learn.microsoft.com/en-us/azure/dns/private-dns-overview
  title: Azure Private DNS overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Private DNS manages and resolves domain names in the virtual network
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
Uma organização varejista transfere uma camada Web e um banco de dados para uma nova VNet spoke. Os servidores Web conseguem resolver sites públicos, mas não conseguem resolver o nome privado do banco de dados, enquanto os usuários das filiais ainda dependem de um servidor DNS local para nomes internos. Você precisa de um projeto de resolução de nomes que funcione no Azure e atravesse o limite híbrido.
:::

## O que você precisa saber

### O DNS é uma dependência separada da capacidade de alcançar um IP

Uma rota bem-sucedida não garante que um aplicativo consiga encontrar seu destino. A resolução de nomes traduz um nome como `orders-db.internal.example` em um endereço. Um cliente pode ter conectividade de rede e ainda assim falhar porque consulta o resolvedor errado, não tem um link para a zona ou recebe um registro para o endpoint incorreto.

Por padrão, as máquinas virtuais do Azure usam o DNS fornecido pelo Azure para a resolução de nomes. O DNS fornecido pelo Azure pode resolver nomes de host dentro de uma VNet e nomes públicos. O resolvedor da plataforma Azure usa o endereço especial 168.63.129.16. Esse endereço é um IP virtual da plataforma, não um endereço de VM comum para configurar em uma sub-rede. A resolução de nomes fornecida pelo Azure é conveniente para cenários básicos de VNet, mas não torna automaticamente zonas privadas locais arbitrárias visíveis para as cargas de trabalho do Azure.

Uma VNet pode usar DNS fornecido pelo Azure ou endereços IP de servidores DNS personalizados. A configuração do servidor DNS se aplica às VMs na VNet. Quando a configuração DNS da VNet muda, as VMs existentes talvez precisem renovar a concessão DHCP ou ser reiniciadas antes de usar a nova configuração do resolvedor. As VMs novas recebem essa configuração durante a configuração de rede. Planeje a alteração como uma atualização que afeta os clientes, não apenas como uma edição de propriedade no portal.

### Escolha entre DNS fornecido pelo Azure e DNS personalizado

Use o DNS fornecido pelo Azure quando as cargas de trabalho precisarem de resolução simples de nomes de host da VNet e de nomes públicos, sem necessidade de consultar uma plataforma central de DNS corporativo. Use DNS personalizado quando a organização precisar de encaminhamento condicional específico, namespaces de diretório integrados, filtragem ou uma política centralizada de resolução. Um resolvedor personalizado pode ser uma VM de servidor DNS, um servidor local acessível por meio da conectividade ou o Azure DNS Private Resolver.

Quando uma VNet usa servidores DNS personalizados, esses servidores precisam estar acessíveis e configurados para resolver todos os namespaces necessários. Um servidor que conhece apenas as zonas corporativas pode interromper as consultas públicas se não encaminhar zonas desconhecidas para um resolvedor recursivo adequado. Da mesma forma, um resolvedor que conhece nomes públicos, mas não as zonas privadas do Azure, impede que os aplicativos encontrem os endereços de serviços privados. Documente o caminho da consulta para cada namespace.

### Zonas DNS públicas

As zonas públicas do Azure DNS hospedam registros autoritativos publicados no sistema DNS público. Criar uma zona pública no Azure, por si só, não delega um domínio ao Azure. O registrador do domínio ou a zona DNS pai precisa apontar seus registros de servidores de nomes para os servidores de nomes atribuídos à zona do Azure DNS. Até que essa delegação exista, os resolvedores externos podem continuar consultando o provedor autoritativo anterior.

Um registro público deve apontar os clientes para o endpoint público pretendido. Para um serviço com um frontend público estável, um registro A ou AAAA pode referenciar um endereço. Um conjunto de registros de alias pode referenciar recursos do Azure compatíveis e, nos casos permitidos, evitar um endereço codificado diretamente. Os registros DNS não criam o recurso de destino nem concedem acesso à rede. O endpoint precisa existir, aceitar o tráfego e usar um certificado que corresponda ao nome de host solicitado quando houver TLS.

### Zonas DNS privadas e links de VNet

As zonas DNS privadas do Azure fornecem resolução de nomes dentro de redes virtuais vinculadas, sem expor esses registros à hierarquia DNS pública. Uma zona privada é útil para a descoberta de serviços entre cargas de trabalho privadas e para mapear um nome de serviço privado para o endereço de um endpoint privado. É necessário vincular uma zona privada a uma VNet antes que as VMs nela possam resolver registros dessa zona usando o DNS fornecido pelo Azure.

Uma zona DNS privada pode ser vinculada a várias VNets, inclusive a VNets em assinaturas diferentes, quando as permissões e a configuração permitem. O link da VNet estabelece o escopo da resolução. Ele não faz o emparelhamento das VNets, não cria rotas nem autoriza conexões de aplicativos. Uma VM pode resolver um nome privado e ainda assim não conseguir alcançar o endereço se não houver um caminho de rede ou uma permissão de firewall.

O registro automático é uma propriedade de um link de zona privada que permite registrar automaticamente registros de VMs compatíveis. Não é um mecanismo geral de registro para todos os recursos do Azure. Uma zona privada usada para DNS de Private Endpoint tem seu próprio padrão de integração. Não habilite o registro automático apenas porque a zona é privada. Siga os nomes de zona e os padrões de vinculação documentados para o serviço, a fim de evitar conflitos entre registros.

### Entenda o caminho da resolução

Para uma VM do Azure que usa o DNS fornecido pelo Azure, uma consulta por um nome de zona privada recebe resposta quando a zona relevante está vinculada à VNet e o registro existe. Se a VNet usa DNS personalizado, os clientes enviam a consulta para esse servidor. Em seguida, o servidor personalizado precisa de um caminho de encaminhamento ou hospedagem para resolver o namespace privado do Azure. Vincular a zona privada não redireciona automaticamente consultas de um servidor DNS personalizado arbitrário.

Uma arquitetura DNS geralmente precisa de mais de um namespace: registros públicos para clientes, registros privados para endpoints de serviços internos e registros corporativos gerenciados localmente. Decida qual resolvedor é autoritativo para cada zona e qual encaminha consultas para outro resolvedor. Evite criar a mesma zona privada de forma independente em vários locais com registros inconsistentes. Cópias autoritativas conflitantes levam a respostas diferentes conforme o caminho do cliente.

### Compare os tipos de zona e as opções de resolvedor

| Opção | Visibilidade e função | Uso comum |
| --- | --- | --- |
| DNS fornecido pelo Azure | Resolvedor da plataforma Azure para consultas de nomes da VNet e nomes públicos | Cargas de trabalho básicas do Azure sem políticas personalizadas |
| Servidor DNS personalizado | Resolvedor escolhido pela organização e configurado na VNet | Zonas corporativas, encaminhamento condicional ou controles centralizados |
| Zona pública do Azure DNS | Registros públicos autoritativos após a configuração da delegação | Registros de domínios acessíveis pela internet |
| Zona DNS privada do Azure | Registros privados visíveis por meio de VNets vinculadas | Nomes internos e registros de endpoints privados |
| DNS Private Resolver | Endpoints gerenciados de entrada e saída para encaminhamento DNS | Resolução híbrida sem operar VMs DNS |

## Como funciona na prática

A equipe de varejo escolhe uma zona privada chamada `internal.example` para os registros das cargas de trabalho e a vincula à VNet do aplicativo. O DNS fornecido pelo Azure continua configurado para a VNet. A equipe cria um registro A para `orders-db.internal.example` apontando para o endereço privado do banco de dados e valida a resolução a partir de uma VM na VNet vinculada. Separadamente, confirma que uma rota e uma regra de segurança de rede permitem que o aplicativo se conecte a esse endereço.

Um link de VNet pode ser criado com a CLI do Azure. O exemplo pressupõe que os dois recursos já existam e que o operador tenha permissão para vincular a VNet à zona.

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

A escolha de `registration-enabled` é intencional. A zona é usada para registros de aplicativos e registros de endpoints privados, não para o registro automático de nomes de host de VMs. Em seguida, o administrador de DNS cria ou gerencia os conjuntos de registros necessários usando o fluxo de trabalho documentado para a zona. Um teste em uma VM do Azure usa `nslookup orders-db.internal.example` e verifica tanto o registro retornado quanto o resolvedor que respondeu.

Para os usuários das filiais, a organização não pode presumir que vincular uma zona privada à VNet do Azure altere o comportamento do DNS local. O projeto precisa fornecer um caminho de encaminhamento, que a próxima lição aborda com o Azure DNS Private Resolver. Durante a implantação, teste cada classe de cliente: uma VM do Azure que usa o DNS fornecido pelo Azure, uma VM que usa a configuração DNS personalizada atual e uma estação de trabalho local. Uma consulta bem-sucedida em um cliente não comprova que os outros caminhos de consulta estejam configurados.

Para um domínio público de clientes, a equipe hospeda a zona pública no Azure DNS somente depois de coordenar a delegação dos servidores de nomes autoritativos. Ela verifica o registro público por meio de um resolvedor externo e confirma que o endpoint de destino e o certificado TLS estão prontos. Os registros privados e públicos podem usar nomes relacionados, mas a equipe trata suas zonas autoritativas e a visibilidade para os clientes como decisões de projeto separadas.

:::predict A camada web resolve nomes públicos, mas uma VM na nova spoke não resolve `orders-db.internal.example`; o banco tem o endereço privado `10.22.4.10`. O que o responsável pelo DNS deve verificar primeiro?

Confirme que a zona DNS privada `internal.example` contém o registro A pretendido e está vinculada à VNet da aplicação. Resolva o nome em uma VM dessa VNet; depois verifique roteamento e segurança de rede separadamente se o endereço privado retornado não estiver acessível. Resolver nomes públicos não comprova que o registro da zona privada ou o vínculo da VNet existe.
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "Separe a resolução privada de nomes da conectividade",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "Nomes públicos são resolvidos pela spoke, mas `orders-db.internal.example` não. Qual é a melhor primeira verificação de DNS?",
      "choices": [
        {
          "label": "Verifique o registro A em `internal.example`, confirme que a zona está vinculada à VNet da aplicação e teste a resolução nela.",
          "verdict": "best",
          "outcome": "O resultado mostra se a VM recebe o endereço privado pretendido do banco.",
          "explain": "Um registro de zona privada fica visível para uma VNet por meio do vínculo apropriado; o sucesso do DNS público não comprova que a configuração privada existe.",
          "next": "path"
        },
        {
          "label": "Substitua o projeto DNS da VNet por um registro público para o banco privado.",
          "verdict": "avoid",
          "outcome": "A mudança exporia um projeto de resolução incorreto e não daria visibilidade à zona privada.",
          "explain": "O cenário exige resolução privada de nomes para o endereço privado de um banco."
        }
      ]
    },
    "path": {
      "prompt": "A VM vinculada agora resolve o nome para `10.22.4.10`, mas a conexão da aplicação ainda falha. Que evidências a equipe deve verificar em seguida?",
      "choices": [
        {
          "label": "Adicione outra cópia do mesmo registro A antes de verificar o caminho de rede.",
          "verdict": "avoid",
          "outcome": "O registro duplicado não trata da conexão com o endereço já resolvido.",
          "explain": "Depois que o endereço esperado é resolvido, a questão restante é conectividade de rede, não dados DNS duplicados."
        },
        {
          "label": "Revise a rota efetiva e a regra de segurança de rede aplicável ao fluxo entre aplicação e banco.",
          "verdict": "best",
          "outcome": "A equipe pode distinguir um sucesso de DNS de uma falha de conectividade separada.",
          "explain": "Uma resposta privada correta não comprova uma rota permitida nem uma conexão TCP."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Presumir que a configuração DNS cria rotas. A resolução retorna um endereço; o roteamento e as regras de firewall ainda controlam se o cliente consegue alcançá-lo.
- Alterar a configuração do servidor DNS de uma VNet e esperar que todas as VMs em execução mudem imediatamente. Planeje uma atualização de DHCP ou a reinicialização da VM, conforme aplicável.
- Vincular uma zona DNS privada e esperar que um servidor DNS personalizado a consulte automaticamente. Configure um caminho de encaminhamento para os clientes que usam resolvedores personalizados.
- Criar uma zona pública sem atualizar a delegação do domínio pai ou do registrador. A zona não é autoritativa na internet até que seja delegada.
- Habilitar o registro automático de uma zona privada para um caso de uso que exige registros explícitos de serviço. Use o comportamento de registro adequado à finalidade da zona.
- Presumir que o DNS fornecido pelo Azure resolva todos os namespaces privados corporativos. Forneça um projeto de encaminhamento personalizado ou gerenciado para essas zonas.
:::

:::exam-lens Foco no exame
- Escolha entre DNS fornecido pelo Azure e DNS personalizado de acordo com as origens dos nomes e os requisitos de política.
- Diferencie zonas autoritativas públicas de zonas privadas vinculadas a VNets.
- Identifique o que um link de VNet faz e o que não faz.
- Selecione o registro automático apenas para cenários compatíveis de registro de VMs.
- Trace o caminho do resolvedor quando clientes do Azure e locais precisarem dos mesmos nomes privados.
:::

## Resumo

- A resolução de nomes é uma dependência independente do roteamento de rede.
- O DNS fornecido pelo Azure é o resolvedor padrão da VNet; o DNS personalizado exige um caminho de consulta completo.
- As zonas DNS públicas precisam de delegação do domínio para se tornarem autoritativas externamente.
- As zonas DNS privadas resolvem nomes por meio de VNets vinculadas e permanecem separadas do DNS público.
- Os links de zona não criam conectividade nem reconfiguram servidores DNS personalizados arbitrários.
- Teste a resolução em cada caminho de cliente após qualquer alteração de DNS.
