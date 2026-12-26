---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: pt-br
title: Desenhar e configurar políticas de WAF do Azure
summary: Posicione políticas de WAF no ponto correto de aplicação HTTP, ajuste regras gerenciadas e personalizadas e passe da detecção à prevenção
  com evidências dos logs.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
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
Uma empresa varejista opera uma loja pública pelo Azure Front Door e um aplicativo regional de pedidos atrás do Application Gateway. Uma revisão de segurança exige proteções gerenciadas contra ataques comuns à Web, mas a equipe do aplicativo usa parâmetros de consulta personalizados que podem gerar falsos positivos. A equipe precisa escolher o posicionamento correto do WAF, ajustar o comportamento da política com segurança e associar as políticas ao listener ou endpoint pretendido.
:::

## O que você precisa saber

### O que um WAF avalia

Um firewall de aplicativo Web inspeciona solicitações HTTP em busca de padrões associados a ataques na camada de aplicativo. As políticas do Azure WAF contêm o modo de operação, conjuntos de regras gerenciadas, regras personalizadas e exclusões. As regras gerenciadas fornecem lógica de detecção mantida pelo fornecedor para ameaças comuns. Regras personalizadas expressam condições específicas do aplicativo, como restrições de endereço IP de origem ou atributos da solicitação. Exclusões impedem que componentes selecionados da solicitação sejam inspecionados por regras gerenciadas específicas quando um falso positivo confirmado afeta o tráfego legítimo.

Uma exclusão é uma exceção restrita, não uma forma de desativar a proteção globalmente. Identifique a regra, a variável de correspondência e o seletor exatos que produzem um falso positivo. Confirme que o aplicativo realmente precisa da entrada excluída. Mantenha a exceção limitada à menor política aplicável e registre o motivo de sua existência. Exclusões amplas podem ocultar conteúdo malicioso em campos que ainda precisam ser inspecionados.

### Posicionamento do Front Door e do Application Gateway

O Azure Front Door é um serviço global de borda adequado para aplicativos voltados à Internet que precisam de entrada HTTP global e entrega na borda. Sua política de WAF é associada a recursos do Front Door, como um domínio ou endpoint de rota, de acordo com o escopo da política. O Application Gateway é um serviço regional de entrega de aplicativos, e seu WAF protege o tráfego que passa por esse gateway. Sua política de WAF pode ser associada no escopo do gateway, do listener ou da regra baseada em caminho. O escopo determina quais solicitações herdam a política.

Escolha o local do WAF que corresponda ao caminho real da solicitação. Se os usuários entrarem pelo Front Door e depois chegarem a uma origem do Application Gateway, ambos os serviços poderão fazer parte do caminho, mas cada política protegerá o tráfego em seu próprio ponto de aplicação. Não trate uma política de WAF como um filtro de rede independente que protege um back-end que os usuários podem alcançar por outra rota desprotegida. Restrinja caminhos alternativos quando a arquitetura exigir inspeção.

### Modos de detecção e prevenção

O modo de detecção avalia as solicitações e registra correspondências sem bloqueá-las. Use-o durante o ajuste inicial ou ao investigar um possível falso positivo. Ele não oferece proteção ativa. O modo de prevenção executa a ação configurada para as solicitações correspondentes, que geralmente inclui bloqueio e registro. Planeje uma transição controlada: observe o tráfego real, revise os logs, ajuste somente exclusões ou configurações de regra justificadas e, em seguida, habilite a prevenção com monitoramento e um plano de reversão.

Não conclua que uma política está protegendo o tráfego apenas porque ela existe. A política precisa estar habilitada, associada ao escopo de recurso correto e no caminho do tráfego. Confirme as configurações de diagnóstico e revise o destino correto dos logs do WAF. Uma política no modo de detecção pode registrar correspondências semelhantes a ataques e ainda permitir que a solicitação chegue ao aplicativo. Esse comportamento é útil durante os ajustes, mas não atende a um requisito de bloquear essas solicitações.

### Conjuntos de regras gerenciadas e regras personalizadas

Os conjuntos de regras gerenciadas e suas versões disponíveis dependem do produto e do nível do WAF. Consulte a documentação atual do produto antes de selecionar um conjunto de regras. Um conjunto de regras mais recente pode melhorar a cobertura, mas também pode alterar as correspondências e aumentar os falsos positivos. Prepare as mudanças no conjunto de regras no modo de detecção, examine os logs e teste o comportamento representativo do aplicativo antes de passar à prevenção.

As regras gerenciadas e as regras personalizadas têm finalidades diferentes. As regras gerenciadas detectam padrões de ataque conhecidos nos componentes das solicitações. As regras personalizadas codificam políticas locais, como permitir uma faixa conhecida de um parceiro ou bloquear um método não permitido. A ordem de avaliação e a ação dessas regras são importantes. Uma regra personalizada de permissão pode afetar a aplicação de inspeções posteriores, dependendo do produto e da semântica da regra. Consulte a documentação específica de regras do Front Door ou do Application Gateway, em vez de presumir que uma regra com o mesmo rótulo se comporte da mesma forma nos dois produtos.

### Comparar decisões de política

| Necessidade | WAF do Front Door | WAF do Application Gateway |
| --- | --- | --- |
| Proteger um ponto de entrada HTTP global | Associar a política ao escopo do Front Door que recebe o domínio ou a rota | Não é o ponto de aplicação global na borda |
| Proteger um listener de gateway regional | Pode inspecionar antes, na borda, mas não substitui o escopo do gateway | Associar a política ao escopo do gateway, listener ou caminho conforme necessário |
| Observar possíveis falsos positivos | O modo de detecção registra correspondências e permite as solicitações | O modo de detecção registra correspondências e permite as solicitações |
| Bloquear solicitações correspondentes | O modo de prevenção aplica as ações configuradas | O modo de prevenção aplica as ações configuradas |
| Isentar um campo confirmado da solicitação | Configurar uma exclusão restrita na política | Configurar uma exclusão restrita na política |

## Como funciona na prática

A equipe da loja começa com uma política de WAF do Front Door no modo de detecção. A API de pedidos atrás do Application Gateway tem sua própria política porque o listener regional também é um ponto de entrada direto para o tráfego aprovado de parceiros. A equipe de segurança identifica um argumento de consulta chamado `searchText` que aciona uma regra gerenciada para um formato de consulta legado documentado.

Use o portal para criar a política para o produto correto, selecione um conjunto de regras gerenciadas adequado e compatível com o nível implantado e comece no modo de detecção. Associe a política do Front Door ao domínio ou à rota do Front Door pretendidos. Para o Application Gateway, selecione o gateway, o listener ou a regra de caminho que realmente trata a solicitação. Evite aplicar uma política no nível do listener a um host sem relação cujos requisitos sejam diferentes.

Um ciclo seguro de ajustes é assim:

1. Envie tráfego normal da loja e da API pelo ponto de aplicação do WAF. Verifique se a origem não pode ser acessada por um caminho público não previsto.
2. Habilite os logs de diagnóstico e registre o horário, o caminho da solicitação, a regra correspondente, a ação e o escopo da política para cada evento relatado.
3. Reproduza a solicitação legítima em um ambiente de teste e confirme qual componente preciso da solicitação acionou a correspondência.
4. Adicione uma exclusão restrita para a variável e o seletor exatos somente se o aplicativo exigir isso. Não isente toda a cadeia de consulta para silenciar uma única correspondência.
5. Teste novamente tanto a solicitação legítima quanto solicitações representativas semelhantes a ataques. Um teste que confirme somente a solicitação de negócio pode deixar passar uma ampliação indevida da exceção.
6. Passe ao modo de prevenção depois que os responsáveis aceitarem as evidências dos logs e as exclusões. Monitore as solicitações bloqueadas e mantenha um procedimento de reversão.

Uma política do Application Gateway pode ser criada pelo portal ou por recursos ARM/Bicep. Uma declaração simplificada de recurso mostra o conceito de associação. Valores de produção, como o tipo e a versão do conjunto de regras, precisam corresponder aos valores atualmente compatíveis com o gateway implantado.

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

Esse recurso de política ainda precisa de uma configuração de regras gerenciadas e de uma associação ao escopo pretendido do Application Gateway. Revise a versão da API e o esquema na documentação atual da Microsoft antes da implantação. Uma declaração incompleta de política não é uma configuração de WAF pronta para produção.

Quando uma solicitação for bloqueada após a mudança para o modo de prevenção, correlacione a solicitação do cliente com o log do WAF e a regra correspondente. Se o evento for legítimo, identifique o ajuste seguro mais restrito. Se for malicioso, mantenha o bloqueio e use o log como evidência do incidente. Verifique separadamente a resposta do aplicativo, pois um 403 também pode ter origem na autorização do aplicativo ou em outro proxy.

### Caso trabalhado: revisão do ajuste de WAF

Mantenha precisas as evidências da solicitação: produto, listener ou rota, origem, horário, caminho, regra correspondente, ação e componente indicado no log. Front Door e Application Gateway podem inspecionar a solicitação, portanto identifique qual ponto de aplicação gerou o evento. Uma resposta bem-sucedida na borda não comprova que o gateway regional aceitou a mesma solicitação, e uma exceção de uma política não se aplica a outra.

O modo de detecção ajuda a observar correspondências durante o ajuste, mas não as bloqueia. O modo de prevenção pode bloquear uma solicitação legítima quando uma regra gerenciada interpreta um campo específico da aplicação como suspeito. Reproduza a solicitação em teste, determine se a aplicação precisa do campo e limite qualquer exceção ao menor seletor e à política. Teste uma solicitação normal e outra representativa de ataque. Revise o resultado com responsáveis pela aplicação e segurança antes de promover a mudança. Se as evidências não confirmarem falso positivo, mantenha a proteção e investigue o comportamento da aplicação.
:::predict Uma política WAF do Application Gateway em modo de prevenção bloqueia um webhook de parceiro, enquanto solicitações do Front Door à loja funcionam. O log cita uma regra gerenciada e um campo específico. O que verificar antes de mudar a política?
Confirme que a solicitação entrou pelo listener esperado do Application Gateway, examine a regra e o campo correspondentes e reproduza o webhook legítimo em ambiente controlado. Se a aplicação precisar do campo, considere somente uma exceção restrita à variável e ao seletor confirmados, depois teste solicitações legítimas e semelhantes a ataque. Mantenha separadas as evidências do Front Door, pois as políticas protegem pontos diferentes. Não desative globalmente o conjunto de regras gerenciadas para restaurar uma solicitação.
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "Ajuste um falso positivo de WAF sem enfraquecer a política",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "No modo de detecção, o log WAF do Application Gateway mostra correspondência de regra gerenciada em `searchText` para um webhook de parceiro válido. O que o responsável deve fazer antes de ativar a prevenção?",
      "choices": [
        {
          "label": "Reproduza a solicitação válida, confirme o campo necessário e teste uma exceção restrita e solicitações semelhantes a ataque.",
          "verdict": "best",
          "outcome": "O responsável pode ajustar o conflito confirmado e verificar se padrões maliciosos continuam detectáveis.",
          "explain": "Exceções devem se limitar à menor variável e seletor confirmados. Valide tráfego de negócio e entrada semelhante a ataque antes de mudar a aplicação.",
          "next": "second"
        },
        {
          "label": "Desative o conjunto de regras gerenciadas porque uma solicitação válida correspondeu a ele.",
          "verdict": "avoid",
          "outcome": "A mudança remove proteções mais amplas sem comprovar que todo tráfego correspondente é seguro.",
          "explain": "Um falso positivo isolado não justifica desativar detecção gerenciada sem relação. Reproduza a solicitação e identifique primeiro a regra e variável exatas."
        }
      ]
    },
    "second": {
      "prompt": "A exceção foi testada. O que verificar antes de declarar que o WAF protege a loja e a rota do parceiro?",
      "choices": [
        {
          "label": "Confie no nome do recurso de política e em uma resposta bem-sucedida da loja como prova das duas rotas.",
          "verdict": "avoid",
          "outcome": "A rota do parceiro pode continuar desprotegida mesmo quando a solicitação da loja funciona.",
          "explain": "A existência da política não comprova associação ou aplicação a cada caminho. Valide cada escopo de produto e as evidências da solicitação correspondente."
        },
        {
          "label": "Verifique a associação da política nos escopos reais do Front Door e do Application Gateway e confirme que nenhum caminho direto não pretendido contorna a inspeção.",
          "verdict": "best",
          "outcome": "A revisão confirma que cada caminho de solicitação alcança a política prevista para seu ponto de aplicação.",
          "explain": "Uma política WAF protege somente o tráfego que chega ao escopo associado. Confira a rota e o listener reais e teste qualquer caminho alternativo até a origem."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Manter uma política de produção no modo de detecção.** A detecção registra correspondências, mas permite as solicitações. Passe à prevenção quando os ajustes estiverem concluídos e o requisito de bloqueio estiver ativo.
- **Criar uma política sem associá-la.** Verifique o escopo da política no endpoint real do Front Door ou no listener e na rota do Application Gateway.
- **Presumir que a política de borda protege o acesso direto à origem.** Revise as rotas públicas alternativas e feche os caminhos que contornam o ponto de aplicação pretendido.
- **Adicionar uma exclusão ampla para um falso positivo.** Isente somente o componente exato da solicitação e a regra que foram validados.
- **Copiar uma escolha de conjunto de regras entre produtos sem verificar a compatibilidade.** Confirme o nível, o produto e a versão atual do conjunto de regras.
- **Tratar uma solicitação bloqueada como prova de que o WAF a bloqueou.** Correlacione horários, política, regra e logs de diagnóstico antes de alterar a configuração.
:::

:::exam-lens Foco no exame
- Selecionar o posicionamento do WAF do Front Door ou do Application Gateway com base na arquitetura do tráfego.
- Diferenciar o modo de detecção do modo de prevenção e explicar o efeito nas solicitações.
- Configurar uma política com regras gerenciadas, regras personalizadas e exclusões de escopo restrito.
- Escolher o escopo de associação de política adequado para domínios, gateways, listeners ou caminhos.
- Diagnosticar um falso positivo usando os logs do WAF antes de ajustar a política.
:::

## Resumo

- As políticas de WAF contêm o modo, as regras e as exclusões.
- O modo de detecção observa e registra. O modo de prevenção aplica as ações configuradas.
- O Front Door e o Application Gateway protegem pontos diferentes de um caminho HTTP.
- O escopo de associação da política determina quais solicitações recebem proteção.
- Ajuste falsos positivos com evidências e exclusões restritas.
- Confirme que os caminhos diretos à origem não contornam o WAF pretendido.
