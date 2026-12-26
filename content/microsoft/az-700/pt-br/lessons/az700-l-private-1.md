---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: pt-br
title: Publicar um serviço com o Azure Private Link service
summary: Criar um serviço Private Link no lado do provedor, atrás de um Standard Load Balancer, gerenciar aprovações e planejar a conexão do ponto
  de extremidade do consumidor.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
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
Uma plataforma financeira expõe uma API de relatórios consumida por aplicativos em várias assinaturas do Azure. Atualmente, a equipe do serviço publica um ponto de extremidade público e compartilha chaves de acesso com cada consumidor. A equipe de segurança quer que cada consumidor se conecte pela própria rede virtual e que o provedor aprove cada conexão. Você é responsável por projetar o lado do provedor com o Azure Private Link service e explicar o fluxo de trabalho do ponto de extremidade privado do consumidor.
:::

## O que você precisa saber

### Funções do consumidor e do provedor

O Azure Private Link fornece conectividade privada entre uma rede virtual do consumidor e um serviço com suporte. Um ponto de extremidade privado é uma interface de rede na rede virtual do consumidor com um endereço IP privado. Ele representa o serviço para os clientes nessa rede. O consumidor inicia a conexão. O provedor não recebe uma rota geral para a rede do consumidor, e a conexão flui em uma direção, do consumidor para o serviço.

Para serviços da plataforma Azure, o consumidor seleciona um recurso com suporte e um sub-recurso de destino ao criar o ponto de extremidade. Para um serviço pertencente à sua organização ou a um parceiro, o provedor pode publicar um Private Link service atrás de um Standard Load Balancer. Os consumidores criam pontos de extremidade privados usando a ID do recurso ou o alias do serviço. Esse modelo permite que redes de consumidores separadas acessem o provedor sem emparelhar cada VNet de consumidor nem expor o aplicativo como um serviço público.

Um Private Link service não é o mesmo recurso que um ponto de extremidade privado. O provedor cria o serviço e controla a aceitação das conexões. O consumidor cria o ponto de extremidade e controla sua colocação na sub-rede local e a integração com o DNS. Mantenha essas responsabilidades separadas em diagramas e procedimentos operacionais. O provedor deve compartilhar o alias ou URI do recurso por um canal externo e definir quem pode aprovar solicitações. O consumidor deve confirmar que o destino é legítimo antes de solicitar acesso.

### Criar o serviço do provedor

A arquitetura padrão do provedor coloca o aplicativo atrás de um Azure Standard Load Balancer. O Private Link service referencia uma configuração de IP de front-end nesse balanceador de carga e usa uma configuração de IP NAT de uma sub-rede do provedor. O tráfego do consumidor chega ao serviço com origem no conjunto de endereços NAT. Portanto, o aplicativo deve tratar esses endereços de origem como parte do caminho do Private Link service, sem presumir que o endereço original do cliente esteja visível no back-end.

Planeje a capacidade da sub-rede NAT e a propriedade dos endereços antes de criar o serviço. A Microsoft recomenda disponibilizar pelo menos oito endereços IP NAT na sub-rede para uma implantação padrão. Os endereços NAT não são os endereços dos pontos de extremidade do consumidor. Eles são usados no lado do provedor para o tráfego traduzido. Evite sobreposição ou reutilização casual deles em projetos sem relação. Se o serviço for implantado em várias configurações de front-end ou tiver um grande volume de conexões, avalie os requisitos documentados de dimensionamento e de sub-rede para a topologia real.

Depois que o serviço é criado, o Azure gera um alias globalmente exclusivo. Compartilhe esse alias ou URI do recurso com os consumidores autorizados. Configure cuidadosamente as permissões de visibilidade e de aprovação automática. Um serviço pode permitir que assinaturas específicas o vejam ou solicitem acesso, enquanto a aprovação determina se uma conexão solicitada poderá ser usada. A aprovação manual é útil quando cada locatário precisa passar por uma análise. A aprovação automática pode reduzir o trabalho operacional para um conjunto confiável de assinaturas, mas deve ser limitada às identidades pretendidas.

O provedor pode inspecionar as conexões de pontos de extremidade privados recebidas e aprová-las ou rejeitá-las. Um ponto de extremidade em estado pendente ou rejeitado não pode transportar tráfego do aplicativo. A aprovação não equivale à autorização do aplicativo. Depois de conectado, o aplicativo ainda precisa de suas próprias verificações de identidade, tokens, certificados ou outros controles. Estar em uma rede privada não prova que um chamador deve acessar dados financeiros.

### Planejar o ponto de extremidade do consumidor

Antes da implantação, selecione a VNet e a sub-rede onde ficará a interface de rede do ponto de extremidade. O ponto de extremidade deve estar na mesma região e assinatura que sua VNet. Verifique as políticas da sub-rede e a capacidade de endereços. Cada ponto de extremidade consome um endereço privado dessa sub-rede durante todo o seu ciclo de vida. O serviço de destino pode expor vários sub-recursos, como um ponto de extremidade de um serviço de armazenamento específico. Selecionar o sub-recurso errado pode criar uma interface de rede válida que não alcança o componente de aplicativo pretendido.

O consumidor fornece uma ID do recurso ou alias, um sub-recurso de destino, um método de conexão e uma mensagem de solicitação opcional. Se o consumidor não tiver permissão para aprovar a conexão no lado do provedor, use o fluxo de trabalho de aprovação manual e inclua na mensagem uma referência ao ambiente, à carga de trabalho e ao contato. Verifique o estado da conexão resultante. Somente uma conexão aprovada pode ser usada para enviar tráfego.

É possível acessar um ponto de extremidade privado pela própria VNet, por VNets emparelhadas de forma adequada e por ambientes locais conectados via VPN ou ExpressRoute. O roteamento e o DNS precisam funcionar. Um endereço privado, por si só, não garante que o cliente resolva o nome do host do serviço para esse endereço. A configuração de DNS é abordada na lição complementar, mas deve fazer parte do projeto do ponto de extremidade desde o início.

### Comparar os padrões de ponto de extremidade de serviço e Private Link service

| Design | Configuração do provedor | Configuração do consumidor | Resultado de rede |
| --- | --- | --- | --- |
| Acesso privado a Azure PaaS | Recurso do Azure com suporte | Ponto de extremidade privado para o recurso e o sub-recurso | Interface com IP privado na VNet do consumidor |
| Serviço compartilhado da organização | Standard Load Balancer e Private Link service | Ponto de extremidade privado usando alias ou ID do recurso | Caminho privado do consumidor para o serviço do provedor |
| Ponto de extremidade de serviço | Ponto de extremidade de serviço habilitado na sub-rede e firewall do serviço atualizado | Sem NIC de ponto de extremidade ou aprovação do provedor | A identidade da VNet acessa o ponto de extremidade público do serviço pela rede do Azure |
| Emparelhamento de VNet | Espaços de endereços das VNets e políticas de emparelhamento | Relacionamento de emparelhamento nas duas redes | Alcance em nível de rede entre as VNets emparelhadas |

Use um Private Link service quando o provedor precisar expor seu próprio serviço de forma privada a muitas VNets de consumidores com conexões independentes. Use pontos de extremidade de serviço quando o requisito for acessar um serviço do Azure com suporte, controlado pela identidade da sub-rede, e não exigir um ponto de extremidade com IP privado. Use o emparelhamento quando a conectividade entre redes exigir acesso roteado amplo. Esses padrões resolvem problemas distintos de confiança e roteamento.

## Como funciona na prática

O provedor financeiro tem `vnet-provider` e um aplicativo atrás do Standard Load Balancer `slb-reporting`. O aplicativo escuta na porta de back-end do balanceador de carga. O provedor cria um Private Link service usando o front-end pretendido do balanceador de carga e uma sub-rede NAT dedicada. A equipe aloca endereços NAT suficientes, confirma que eles não se sobrepõem às rotas do provedor e configura o serviço para exigir aprovação manual de novos locatários.

O responsável pelo serviço copia o alias gerado para o chamado de integração do consumidor. O engenheiro do consumidor verifica o alias pelo canal autorizado do provedor, cria um ponto de extremidade privado em `vnet-finance-app`, seleciona o sub-recurso de destino documentado e fornece uma mensagem de solicitação como `finance-prod reporting API change 1842`. Antes de aprovar, o provedor verifica a assinatura, o solicitante e o ambiente pretendido. As duas equipes aguardam até que o estado da conexão passe a aprovado e o provisionamento do ponto de extremidade seja concluído.

O provedor valida a integridade do back-end e a autorização do aplicativo. O consumidor valida a resolução de nomes e acessa a API usando o nome de host de serviço habitual. Não substitui o nome de host por um IP codificado, pois isso ignoraria o failover baseado em DNS e o comportamento de validação do nome no certificado. O teste do consumidor deve se originar da VNet ou de uma rede conectada que consiga rotear até o ponto de extremidade privado.

Um bom registro de aceitação contém a ID do recurso do ponto de extremidade, o recurso de destino, o sub-recurso, o IP privado, o resultado do DNS, o estado da aprovação, o intervalo NAT do provedor e uma solicitação autenticada bem-sucedida ao aplicativo. Também contém um teste negativo mostrando que um ponto de extremidade não aprovado não consegue se conectar. O provedor monitora as solicitações de conexão e rejeita solicitações desatualizadas ou não reconhecidas. Quando um consumidor é desativado, as duas equipes coordenam a remoção do ponto de extremidade e a limpeza da conexão.

Um diagrama de rede simples é:

```text
Aplicativo consumidor -> IP do endpoint privado do consumidor -> malha Private Link
             -> IP NAT do provedor -> Standard Load Balancer -> instâncias do serviço
```

As setas mostram a direção da conexão. Elas não significam que o provedor pode iniciar uma sessão na VNet do consumidor. Se um revisor de segurança solicitar o endereço de origem original do consumidor no back-end, explique o comportamento NAT do lado do provedor e use a identidade do aplicativo ou outro sinal de identidade do cliente com suporte independente para atribuição.

:::predict Um private endpoint consumidor tem IP privado e o cliente resolve o nome do serviço para esse IP, mas a conexão do provedor ainda está Pending. A equipe da aplicação deve investigar primeiro o listener do serviço?
Primeiro verifique com os dois responsáveis a aprovação do lado do provedor e o provisionamento do endpoint. A aprovação Pending significa que a conexão ainda não pode ser usada, mesmo que o consumidor tenha interface de rede e resposta DNS. Confirme recurso, assinatura e ambiente pretendido pelo canal aprovado. Após a aprovação, teste uma solicitação autenticada e guarde o estado da conexão como evidência de aceitação.
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "Verifique a aprovação do provedor e a autorização do consumidor",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O endpoint do consumidor tem IP privado e o DNS resolve para ele, mas a conexão do provedor está Pending. O que os responsáveis pelo onboarding verificam primeiro?",
      "choices": [
        {
          "label": "Confirme com o provedor o recurso e a assinatura de destino, obtenha aprovação e aguarde o provisionamento da conexão.",
          "verdict": "best",
          "outcome": "A conexão passa pelo limite de aprovação previsto pelo provedor antes do teste da aplicação.",
          "explain": "O provedor controla a publicação do serviço e a aceitação da conexão. A interface de rede e a resposta DNS do consumidor não comprovam que a conexão esteja utilizável.",
          "next": "second"
        },
        {
          "label": "Substitua o endpoint por uma rota pública para que a aplicação alcance o serviço imediatamente.",
          "verdict": "avoid",
          "outcome": "O consumidor contorna a conexão privada pretendida enquanto a solicitação do provedor continua pendente.",
          "explain": "Uma solicitação pendente não é uma conexão aprovada. Confirme recurso e solicitante pelo canal aprovado e aguarde aprovação e provisionamento do provedor."
        }
      ]
    },
    "second": {
      "prompt": "A conexão está Approved e a solicitação da API chega ao serviço, que retorna erro de autorização. O que as duas equipes verificam em seguida?",
      "choices": [
        {
          "label": "Aprove todas as solicitações pendentes de consumidores porque a conectividade por IP privado prova que os clientes são confiáveis.",
          "verdict": "avoid",
          "outcome": "Consumidores não verificados podem ganhar um caminho enquanto o erro de autorização da aplicação continua sem solução.",
          "explain": "A localização em rede privada não comprova identidade nem permissão do chamador. Aprove somente a conexão pretendida e aplique autorização da aplicação separadamente."
        },
        {
          "label": "Revise a identidade da aplicação e a decisão de autorização da solicitação; mantenha o caminho do private endpoint.",
          "verdict": "best",
          "outcome": "As equipes separam conectividade de rede da decisão de acesso da aplicação ao serviço.",
          "explain": "Private Link fornece conectividade privada, não autorização da aplicação. Verifique a identidade do chamador e as permissões do serviço sem ampliar o acesso de rede."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Chamar o recurso do provedor de ponto de extremidade privado. O provedor publica um Private Link service; o consumidor cria o ponto de extremidade privado.
- Usar um Basic Load Balancer na arquitetura padrão do Private Link service. O caminho de serviço documentado exige um Standard Load Balancer.
- Tratar os IPs NAT como endereços dos pontos de extremidade do consumidor. Eles são endereços de origem traduzidos do lado do provedor.
- Esquecer que a aprovação pendente bloqueia o tráfego. Verifique o estado da conexão nos dois lados.
- Presumir que o provedor pode iniciar conexões com consumidores. O consumidor inicia a conexão unidirecional.
- Usar a conectividade privada como único controle de autorização. Aplique também a identidade do aplicativo e o privilégio mínimo.
:::

:::exam-lens Foco no exame
- Distinguir o Private Link service do lado do provedor do ponto de extremidade privado do lado do consumidor.
- Identificar o Standard Load Balancer e a sub-rede NAT do provedor na arquitetura padrão do serviço.
- Usar o alias ou a ID do recurso e o sub-recurso de destino correto para a conexão do consumidor.
- Interpretar os estados de conexão pendente, aprovado, rejeitado e desconectado.
- Escolher Private Link service, ponto de extremidade de serviço ou emparelhamento de VNet de acordo com o escopo exigido e o limite de confiança.
:::

## Resumo

- O Private Link service permite que um provedor ofereça seu próprio serviço de forma privada às VNets dos consumidores.
- Uma implantação padrão usa Standard Load Balancer e uma configuração de IP NAT do lado do provedor.
- Os consumidores criam pontos de extremidade privados e iniciam conexões usando uma ID do recurso ou alias.
- O provedor controla a aprovação das solicitações, enquanto o aplicativo continua controlando a autorização dos usuários.
- Planeje a capacidade de endereços, o sub-recurso de destino, o roteamento e o DNS antes da implantação em produção.
