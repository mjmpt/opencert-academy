---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: pt-br
title: Integrar endpoints privados com DNS e redes híbridas
summary: Planeje DNS privado, encaminhamento de resolvedores, rotas e acesso local a endpoints privados, preservando os nomes de host dos serviços.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
Um fabricante tem um endpoint privado para uma conta do Azure Storage em sua VNet de produção. Um sistema de build local acessa o Azure pela conectividade privada do ExpressRoute, mas o nome de host do Storage ainda é resolvido para um endereço público na rede de build. A equipe de segurança bloqueia o acesso público, então os builds falham, apesar de a conectividade com a VNet funcionar. Você precisa corrigir a resolução de DNS e verificar todo o caminho a partir da rede local sem alterar as strings de conexão da aplicação.
:::

## O que você precisa saber

### A conectividade de endpoints privados tem dois planos

O endpoint cria uma interface IP privada em uma sub-rede e se conecta a um serviço do Azure compatível ou a um serviço do Private Link. O caminho de rede transporta pacotes até esse endereço. O DNS informa ao cliente qual endereço usar para o nome de host do serviço. Ambos precisam estar corretos. Um cliente pode ter uma rota válida para o IP privado e ainda falhar porque resolve o endereço público do serviço. Por outro lado, o DNS pode retornar o endereço privado enquanto uma rota ausente ou um caminho de rede bloqueado impede a conexão.

Em muitos serviços do Azure, as aplicações continuam usando o mesmo FQDN público do serviço. O DNS público retorna uma cadeia CNAME, e uma zona DNS privada substitui a resolução dentro das redes virtuais vinculadas para que a cadeia seja resolvida para o endereço do endpoint privado. Isso preserva as strings de conexão da aplicação e a validação do nome TLS. Não substitua o nome de host do serviço por um IP na configuração da aplicação. O certificado do serviço é emitido para o nome de host, não para o endereço privado.

A zona DNS privada deve usar o nome de zona específico do serviço documentado pela Microsoft. Um grupo de zonas no endpoint privado pode manter alinhadas as associações entre o endpoint e o registro DNS. Vincular a zona a uma VNet permite que clientes que usam a resolução DNS do Azure dessa VNet recebam o registro privado. A NIC do endpoint contém os detalhes do FQDN e do endereço privado necessários para verificar o registro. Uma entrada no arquivo hosts é útil para um teste pontual, mas não é um projeto de DNS para produção.

### Planeje o DNS para clientes híbridos

Clientes locais não consultam automaticamente uma zona DNS privada do Azure. A consulta DNS precisa chegar a um caminho de resolução que possa responder usando a zona vinculada do Azure. Uma abordagem usa o Azure DNS Private Resolver com um endpoint de entrada em uma VNet acessível por VPN ou ExpressRoute. O DNS local encaminha condicionalmente o sufixo DNS privado do serviço para o IP de entrada do resolvedor. Outro projeto compatível usa servidores DNS no Azure capazes de resolver a zona privada. A arquitetura precisa incluir tanto o caminho da consulta quanto o caminho dos dados.

Mantenha o encaminhamento específico. Um encaminhador condicional para a zona de Private Link do serviço deve apontar para o resolvedor do Azure que consegue acessar a zona vinculada. Não encaminhe todas as consultas DNS públicas para um resolvedor isolado, a menos que a arquitetura DNS ofereça suporte explícito a recursão e resolução pública. Evite substituir uma zona pública ainda necessária para outros endpoints sem um plano para encaminhar esses registros. Uma substituição ampla pode impedir que clientes não relacionados resolvam o serviço corretamente.

A resolução DNS e a autorização são independentes. Uma consulta pública pode revelar um CNAME que aponta para um namespace de Private Link, mas não revela o endereço do endpoint privado nem concede acesso ao serviço. O serviço pode rejeitar uma conexão porque o acesso à rede pública está desabilitado, um firewall exclui o chamador, um endpoint privado não foi aprovado ou a identidade da aplicação não tem permissão. Diagnostique a camada que falhou em vez de tratar o DNS como um controle de acesso.

### Caminho de rede local

Para acesso híbrido, a rede cliente precisa de uma rota para o IP do endpoint privado pela VNet conectada do Azure. VPN ou ExpressRoute fornece o transporte, enquanto a divulgação de rotas, as rotas definidas pelo usuário e a política de firewall determinam a acessibilidade. VNets pareadas podem fornecer trânsito somente quando o projeto oferece suporte a isso. O pareamento não fornece automaticamente trânsito arbitrário por outra VNet. Confirme a rota efetiva a partir da rede cliente e confirme que a política de segurança permite o destino e a porta do serviço.

Um endpoint privado usa um IP da sub-rede de sua VNet. Planeje para que o intervalo de endereços seja acessível e não se sobreponha às redes locais. Se houver vários endpoints, mantenha seus endereços no prefixo anunciado da VNet e garanta que o roteamento não envie o destino para outro site. Um teste de conexão de uma VM do Azure na mesma VNet não é prova suficiente de que um cliente local tem a mesma rota ou resposta DNS.

As políticas de endpoint privado e os controles de segurança de rede precisam ser compreendidos para a sub-rede e o serviço de destino. O endpoint fornece conectividade privada, mas as configurações de acesso à rede do serviço e a aprovação da conexão do endpoint também são importantes. Um endpoint público desabilitado pode ser compatível com acesso privado bem-sucedido quando o endpoint privado, o DNS, a rota e a autorização da aplicação estão corretos.

### Solucione problemas por camada

Comece pelo FQDN exato do serviço usado pela aplicação. Consulte-o a partir do host local afetado e registre toda a cadeia CNAME e o endereço final. Compare essa resposta com o endereço da NIC do endpoint privado. Se retornar um endereço público, inspecione o encaminhamento condicional, a acessibilidade do resolvedor, o estado do vínculo da zona privada e o registro do grupo de zonas. Não comece adicionando uma entrada estática no arquivo hosts que oculte o problema subjacente do resolvedor.

Se o nome for resolvido para um endereço privado, teste a rota e o transporte. Confirme que a tabela de roteamento local inclui a sub-rede do endpoint privado pelo caminho de conexão com o Azure. Verifique os firewalls e NSGs, quando aplicável. Em seguida, teste a porta do serviço de destino e verifique o estado da conexão do endpoint. Por fim, teste a autenticação e a autorização do serviço usando o nome de host normal. Essa sequência separa falhas de DNS, roteamento, aprovação do endpoint, política de rede do serviço e identidade.

| Sintoma | Camada provável | Primeira verificação |
| --- | --- | --- |
| O host é resolvido para um IP público | Encaminhamento DNS ou vínculo da zona | Consulte a partir do cliente afetado e inspecione o encaminhador condicional |
| O host é resolvido para um IP privado, mas há timeout | Rota ou filtragem de rede | Rota efetiva, caminho de VPN ou ExpressRoute e política de firewall |
| A conexão TCP funciona, mas o serviço nega a solicitação | Aprovação do endpoint, política do serviço ou identidade | Estado da conexão, firewall do serviço e permissões da aplicação |
| Incompatibilidade do nome TLS | A aplicação usou um IP ou nome de host incorreto | Restaure o FQDN do serviço e verifique o nome do certificado |
| A VM do Azure funciona, mas o acesso local falha | DNS ou roteamento híbrido | Compare a resposta do resolvedor e a rota a partir da rede local |

## Como funciona na prática

O sistema de build se conecta a `stbuild01.blob.core.windows.net`. O endpoint privado está na sub-rede `snet-private` da `vnet-prod`. O endpoint tem um endereço privado em `10.50.8.0/24`. A zona DNS privada específica do serviço está vinculada à `vnet-prod`, e o grupo de zonas DNS do endpoint cria o registro esperado. A VM do Azure nessa VNet resolve o nome de host do Storage para o endereço do endpoint privado.

A equipe de DNS implanta um endpoint de entrada do Azure DNS Private Resolver em uma sub-rede de resolvedores acessível. A equipe registra seu IP privado e confirma que ele está acessível a partir da rede local pela conectividade privada do ExpressRoute. O DNS local adiciona um encaminhador condicional para o sufixo de Private Link pertinente, direcionado a esse endpoint de entrada. A equipe não encaminha todos os nomes da Internet para ele. Após a replicação, o host de build consulta seu servidor DNS configurado e confirma que o resultado é o IP privado do endpoint.

A equipe de rede verifica se o prefixo da sub-rede do endpoint privado é anunciado ou roteado de outra forma para o datacenter e se não há sobreposição com outro intervalo local. O firewall permite que a sub-rede de build acesse o serviço de Storage pelo protocolo e pela porta documentados. A conexão do endpoint privado está aprovada, e a política de rede da conta de Storage está configurada para o acesso privado pretendido. A ferramenta de build continua usando o nome de host original do Storage, preservando a validação TLS.

A validação registra cada etapa:

```text
nslookup stbuild01.blob.core.windows.net
# Confirme que a resposta final é o endereço do endpoint privado.

tracert 10.50.8.12
# Confirme que o caminho entra na rota privada esperada do Azure.

curl -I https://stbuild01.blob.core.windows.net/
# Confirme que o serviço responde pelo hostname e pela política.
```

Os comandos são exemplos de diagnóstico. A API do Storage pode retornar uma resposta de autorização para uma solicitação não autenticada mesmo quando o DNS e o transporte funcionam. Essa resposta é diferente de um timeout ou de um erro de resolução de nomes. Registre no chamado de mudança o resolvedor, o endereço retornado, o resultado do TCP, a aprovação do endpoint e o resultado da identidade da aplicação. Se o DNS estiver correto, mas a rota falhar, envolva a equipe responsável pelo caminho de rede. Se o transporte funcionar, mas o serviço negar o acesso, verifique o firewall do serviço, o estado da conexão do endpoint e as permissões da identidade.

:::predict Um cliente híbrido consegue rotear até a sub-rede do private endpoint, mas `nslookup` no resolvedor local ainda retorna um endereço público para o serviço de armazenamento. O que a equipe de rede deve verificar em seguida?
Rastreie o caminho DNS do cliente local pelo resolvedor configurado e pelas regras de encaminhamento até os dados DNS privados do Azure. Confirme que registros da zona privada e vínculos do resolvedor estão visíveis ao cliente e compare a resposta com uma consulta feita na VNet conectada. Uma rota ao private endpoint não força a resolução privada do nome do serviço. Não fixe o IP do endpoint em vez de usar o projeto de resolução compatível.
:::

:::warning Armadilhas comuns
- Presumir que uma zona DNS privada de uma VNet fica automaticamente visível para o DNS local. Configure um resolvedor acessível e o encaminhamento condicional.
- Codificar o IP privado diretamente na aplicação. Mantenha o nome de host do serviço para o TLS e o roteamento do serviço.
- Tratar um CNAME público como prova de que o tráfego usa o caminho público do serviço. Siga toda a cadeia de resolução e inspecione a resposta final.
- Tratar a resolução DNS bem-sucedida como autorização. Verifique separadamente a aprovação do endpoint, a política de rede do serviço e a identidade.
- Testar somente de uma VM do Azure. Repita os testes de DNS e rota a partir da rede cliente local real.
- Substituir uma zona DNS pública ativa por uma zona privada sem considerar os outros registros e clientes.
:::

:::exam-lens Foco no exame
- Planejar vínculos de zonas DNS privadas e grupos de zonas para a resolução de nomes dos endpoints.
- Conectar o DNS local às zonas privadas do Azure por meio de um resolvedor compatível e do encaminhamento condicional.
- Rastrear a rota do cliente híbrido até o endereço do endpoint privado por VPN ou ExpressRoute.
- Distinguir falhas de DNS, de rota, de aprovação do endpoint, do firewall do serviço e de autorização da identidade.
- Preservar o FQDN do serviço para manter válidos o TLS e o comportamento da conexão da aplicação.
:::

## Resumo

- Um endpoint privado precisa tanto de uma rota de rede privada quanto de uma resposta DNS correta.
- As zonas DNS privadas fornecem o endereço privado enquanto os clientes mantêm o FQDN normal do serviço.
- Clientes locais precisam encaminhar consultas DNS para um resolvedor do Azure que consiga acessar a zona vinculada.
- VPN ou ExpressRoute, rotas e política de firewall transportam o tráfego até a sub-rede do endpoint.
- A resolução de nomes não aprova o endpoint nem autoriza o acesso aos dados.
