---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: pt-br
title: Configurar rotas, origens, TLS, cache e regras do Front Door
summary: Criar um caminho de solicitação do Front Door, do endpoint e domínio até as rotas e grupos de origem, e então aplicar TLS, cache, aceleração
  e regras de URL.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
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
Uma empresa regional de mídia está transferindo seu portal de clientes para o Azure Front Door. O chamado de mudança solicita um único nome de host global, duas origens Web em regiões separadas, HTTPS para os clientes e um redirecionamento do nome de host antigo. O gerente de lançamento também quer que os recursos estáticos sejam armazenados em cache perto dos usuários, enquanto as chamadas de API continuam chegando ao aplicativo. Você precisa montar o caminho da solicitação, do endpoint até o grupo de origem, e então configurar TLS e regras sem confundir o comportamento da borda com o comportamento do aplicativo.
:::

## O que você precisa saber

### O lugar do Front Door no caminho da solicitação

O Azure Front Door é um serviço global de entrega de aplicativos na camada HTTP. Um cliente resolve um endpoint do Front Door e se conecta a um ponto de presença de borda. O Front Door avalia a solicitação com base nos domínios, rotas, regras e configurações de origem definidos e, em seguida, encaminha a solicitação a uma origem quando ela não é atendida pelo cache. O usuário vê o nome de host público. O back-end recebe uma solicitação encaminhada pelo serviço Front Door. Isso é diferente de um balanceador de carga regional de camada 4, que distribui fluxos TCP ou UDP sem avaliar caminhos de URL ou nomes de host HTTP.

Trate a configuração como uma cadeia. Um endpoint fornece à implantação um nome acessível globalmente. Um domínio personalizado permite que o serviço responda a um nome de host controlado pela sua organização. Uma rota associa um ou mais domínios e padrões de caminho a um grupo de origem e define o comportamento de protocolo, encaminhamento e cache. Um conjunto de regras pode alterar solicitações selecionadas antes ou durante o roteamento. Uma origem é um endereço de back-end real. Um grupo de origem reúne origens e controla a seleção com base na integridade. Se faltar um elo, um back-end íntegro pode ficar inacessível pelo nome de host esperado.

O Front Door não é um servidor de aplicativos. Ele não corrige uma resposta do aplicativo, não torna mágico o acesso público a um back-end privado e não transforma um serviço com estado em um serviço sem estado. O aplicativo continua responsável pela autenticação, autorização, projeto de sessão e códigos de resposta corretos. O Front Door pode melhorar o ponto de entrada, a distribuição global, a aceleração e as políticas de borda. Mantenha essas responsabilidades separadas ao desenhar a arquitetura e depurar uma solicitação com falha.

### Selecionar a camada de acordo com os recursos necessários

O guia de estudo espera que você escolha uma camada com base nos requisitos. Compare os recursos solicitados em vez de escolher por hábito. A camada Standard destina-se a necessidades comuns de entrega de conteúdo e aceleração de aplicativos. A Premium adiciona recursos de segurança e conectividade privada, incluindo acesso à origem por meio do Private Link, quando compatível. A camada Premium é relevante quando a origem não deve aceitar ingresso público direto e o caminho da solicitação precisa usar uma conexão privada gerenciada. Confirme o tipo de origem e o suporte da região antes de garantir que uma combinação específica de origem privada esteja disponível.

A escolha da camada afeta mais do que o preço. Ela determina quais recursos podem ser configurados e qual limite de segurança pode ser aplicado. Uma origem pública pode ser restrita para aceitar tráfego do Front Door usando controles de proteção de origem compatíveis, mas isso não equivale a um endpoint privado. O Private Link fornece um caminho de rede privado para uma origem compatível. Se a política exigir que o serviço não tenha exposição à rede pública, documente esse requisito específico e selecione um projeto Premium compatível. Se a origem já for privada, atrás de um balanceador de carga interno ou de um serviço de plataforma compatível, verifique a integração específica da origem antes de criar a rota.

### Origens e grupos de origem

Uma origem é o destino com o qual o Front Door se comunica. Dependendo do tipo de origem compatível, ela pode ser um nome de host ou endereço de um serviço de aplicativo, endpoint de armazenamento ou outro back-end. O nome de host da origem, o nome do certificado, o cabeçalho de host HTTP e o nome do listener do back-end têm funções relacionadas, mas distintas. Para HTTPS, o certificado apresentado pela origem precisa ser válido para o nome que o Front Door usa para validar a conexão com o back-end. O cabeçalho de host enviado ao aplicativo também precisa corresponder à forma como o aplicativo roteia as solicitações. Uma incompatibilidade pode causar uma falha de TLS, exibir um site padrão ou gerar um erro do aplicativo, mesmo quando o DNS e a conectividade de rede funcionam.

Um grupo de origem é um conjunto lógico de back-ends. Ele pode ter sondas de integridade e configurações de balanceamento de carga. As verificações de integridade ajudam o Front Door a evitar o envio de novas solicitações a uma origem não íntegra. Elas não comprovam que todas as transações dos clientes funcionam. Uma sonda que solicita `/health` pode passar enquanto uma rota de finalização de compra que depende do banco de dados falha. Escolha um caminho leve que reflita uma prontidão significativa sem fazer com que uma falha transitória de dependência remova todas as origens. Configure deliberadamente o protocolo, o caminho, o intervalo e a resposta esperada da sonda e, em seguida, observe os logs do back-end durante um teste controlado.

Prioridades e pesos resolvem problemas diferentes de distribuição. A prioridade expressa a ordem de failover. O peso influencia a distribuição de tráfego entre origens elegíveis com a mesma prioridade. Se duas origens devem compartilhar a carga normal, defina a prioridade e os pesos relativos pretendidos. Se uma delas for de espera, use uma preferência menor por meio da configuração de prioridade compatível. O estado de integridade continua fazendo parte da elegibilidade. Não dependa do peso para enviar tráfego a uma origem primária não íntegra.

### Rotas correspondem às solicitações

Uma rota associa um domínio a padrões de caminho e a um grupo de origem. A solicitação precisa corresponder ao domínio configurado e ao comportamento de caminho para ser encaminhada conforme esperado. Uma rota para `/images/*` pode direcionar solicitações de imagens a um grupo de origem de armazenamento, enquanto `/api/*` pode apontar para o grupo do aplicativo. A ordem das rotas e os padrões sobrepostos merecem revisão, pois uma correspondência ampla pode capturar solicitações destinadas a um comportamento mais específico. Teste URLs representativas, incluindo o caminho raiz, um caminho aninhado, cadeias de consulta e um caminho desconhecido.

Uma rota também controla o tratamento do protocolo. Decida se as solicitações HTTP serão redirecionadas para HTTPS ou aceitas e defina o protocolo de encaminhamento para a origem. A terminação de HTTPS na borda significa que a conexão do cliente ao Front Door é criptografada. O TLS de ponta a ponta também criptografa a conexão do Front Door à origem. Para credenciais de clientes ou dados confidenciais, habilite HTTPS nos dois trechos. A terminação de TLS na borda não significa que a conexão com o back-end será criptografada automaticamente.

Domínios personalizados exigem comprovação de controle e configuração de DNS. O registro DNS público direciona o nome personalizado ao endpoint do Front Door usando o tipo de registro compatível. O domínio precisa estar associado ao endpoint e à rota relevantes. O provisionamento e a validação do certificado têm estados próprios. Uma alteração de DNS pode levar tempo para aparecer nos caches, portanto, verifique o registro autoritativo e o estado do domínio no Front Door em vez de alterar repetidamente configurações de rota sem relação com o problema.

### Regras, cache e aceleração

Um conjunto de regras trata de transformações de solicitações ou respostas com base em condições. Os usos comuns incluem redirecionamentos, reescritas de URL, alterações de cabeçalho e mudanças seletivas no comportamento de roteamento. Um redirecionamento instrui o cliente a fazer uma nova solicitação para outra URL. Uma reescrita altera a URL usada para o roteamento até a origem, mantendo estável a URL exibida ao cliente. Escolha entre os dois conforme o navegador deva exibir e solicitar o novo endereço. Um redirecionamento pode afetar favoritos e caches do cliente. Uma reescrita é útil quando o caminho do back-end difere do caminho público.

O cache é adequado quando uma resposta pode ser reutilizada com segurança em solicitações posteriores. Imagens estáticas, scripts versionados e downloads públicos são opções comuns. Em geral, respostas personalizadas de contas e dados transacionais que mudam rapidamente não devem ser armazenados em cache sem uma chave de cache e uma política de resposta projetadas cuidadosamente. O comportamento do cache interage com os cabeçalhos de resposta da origem e com as configurações da rota. Um acerto no cache pode ocultar um problema de implantação ou configuração da origem durante um teste. Use um objeto de teste exclusivo ou uma limpeza controlada do cache ao validar uma resposta alterada e nunca presuma que uma resposta bem-sucedida da borda comprova que houve uma nova solicitação à origem.

A aceleração de tráfego reduz a distância ou o custo de rede entre o usuário e o aplicativo por meio da rede global de borda. A aceleração não reduz o próprio tempo de processamento do aplicativo nem corrige uma consulta lenta ao banco de dados. Meça o caminho completo, incluindo o DNS do cliente, a resposta da borda, o tempo da origem e as dependências do aplicativo. Não descreva a aceleração como garantia de menor latência para todos os usuários ou todas as solicitações.

### Comparar as decisões

| Requisito | Escolha de configuração | Motivo |
| --- | --- | --- |
| Um ponto de entrada público para o aplicativo em várias regiões | Endpoint do Front Door com uma rota | Ponto de entrada HTTP global e seleção de origem |
| O caminho da URL direciona solicitações a diferentes back-ends | Rotas separadas ou comportamento de regras | O Front Door pode avaliar propriedades da solicitação HTTP |
| O endereço do navegador deve mudar para uma URL substituta | Regra de redirecionamento | O cliente recebe uma resposta de redirecionamento |
| O caminho do back-end muda enquanto a URL pública permanece | Regra de reescrita | O cliente continua usando a URL original |
| A origem não deve expor ingresso público | Origem Private Link compatível com Premium | Usa uma conexão privada para tipos de origem compatíveis |
| Um script público imutável pode ser reutilizado | Cache de rota configurado para esse conteúdo | Solicitações repetidas podem ser atendidas na borda |
| Resposta de API específica do cliente | Desabilitar ou controlar rigorosamente o cache | Evita servir a resposta de um usuário a outro |

## Como funciona na prática

Suponha que `portal.contoso.example` forneça a interface do cliente. O aplicativo tem duas origens, `portal-east.azurewebsites.net` e `portal-west.azurewebsites.net`. Uma origem de armazenamento fornece recursos versionados em `/assets/`. A rota pública envia `/assets/*` a um grupo de origem de armazenamento e os demais caminhos ao grupo de origem do aplicativo. Ambas as origens do aplicativo usam HTTPS. A origem east é a principal e west deve assumir em caso de failover.

Primeiro, crie o perfil do Front Door na camada que atenda aos requisitos de segurança da origem e de entrega. Crie um endpoint e, em seguida, defina os dois grupos de origem. Adicione cada origem do aplicativo com o nome de host correto e o cabeçalho de host do back-end. Defina HTTPS para o protocolo da origem e valide o nome do certificado. Configure as prioridades das origens east e west para representar o comportamento principal e de failover. Adicione um caminho de sonda de integridade, como `/ready`, somente depois que a equipe do aplicativo confirmar que ele reflete a prontidão para o tráfego de clientes.

Em seguida, adicione o domínio personalizado. Conclua a validação de domínio solicitada pelo serviço, crie o registro DNS usando o valor do endpoint e aguarde até que o domínio seja aceito. Associe o domínio à rota apropriada. Não faça a primeira sonda com uma mudança de DNS em produção. Teste com o endpoint gerado ou um nome de host de preparação, inspecione o estado do domínio e da rota no Front Door e, em seguida, use um cliente para solicitar tanto o caminho raiz quanto um caminho de API aninhado.

Crie o comportamento das rotas como um mapeamento que possa ser revisado. A rota do aplicativo inclui o domínio personalizado, o grupo de origem do aplicativo e os padrões de caminho pretendidos. A rota dos recursos inclui `/assets/*`, o grupo de origem de armazenamento e um comportamento de cache adequado a arquivos versionados imutáveis. Habilite o redirecionamento para HTTPS se as solicitações HTTP sem criptografia sempre precisarem passar para a URL segura. Crie um conjunto de regras separado para o redirecionamento do nome de host antigo e confirme que a URL de destino é absoluta e usa HTTPS.

Uma sequência de validação útil é testar cabeçalhos de resposta, status e logs do back-end em vez de confiar em uma única renderização da página:

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

A primeira resposta deve chegar à rota do aplicativo. A resposta da API não deve ser armazenada em cache inesperadamente. O recurso versionado pode exibir cabeçalhos relacionados ao cache após solicitações repetidas, dependendo do comportamento de cache configurado e da resposta. Nos logs do aplicativo, verifique o host e o caminho encaminhados. No monitoramento do Front Door, compare a integridade da origem e os resultados das solicitações. Se a origem retornar um erro de certificado, verifique o nome de host da origem, o assunto do certificado TLS e o cabeçalho de host do back-end. Se o tráfego chegar à origem errada, inspecione a correspondência de rotas e a prioridade do grupo de origem antes de alterar o DNS.

Para o nome de host legado, teste o redirecionamento separadamente. Um redirecionamento permanente pode ser memorizado pelos navegadores, portanto, comece com um domínio de teste temporário ou use um cliente que não retenha o estado do redirecionamento. Confirme o valor de `Location` e, em seguida, verifique a rota de destino. Se usar uma reescrita, confirme que o endereço do navegador permanece inalterado e que a origem recebe o caminho reescrito esperado pelo aplicativo.

:::predict Uma rota do portal de mídia serve `/assets/*` de um grupo de origens de armazenamento e `/api/*` de duas origens regionais de aplicação. Após uma implantação, usuários relatam ativos desatualizados, enquanto as respostas da API continuam atuais. O que a equipe deve inspecionar primeiro?
Inspecione o comportamento de cache da rota de ativos e os cabeçalhos de resposta do ativo versionado exato. Depois determine se o teste recebeu um acerto no cache de borda. O Front Door pode servir uma resposta em cache sem buscar novamente na origem, então uma resposta bem-sucedida não prova que a origem de armazenamento tem o novo objeto. Compare um ativo com versão exclusiva ou use o procedimento controlado de limpeza de cache da equipe e confirme se a rota envia `/assets/*` ao grupo de origens de armazenamento pretendido. Verifique a API separadamente, pois essas respostas não devem herdar as suposições de cache de ativos estáticos. Se a origem também devolver conteúdo desatualizado em uma verificação direta controlada, investigue a implantação. Se somente a resposta da borda estiver desatualizada, revise a capacidade de cache e as configurações da rota antes de alterar prioridades de origem ou DNS.
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "Rastrear uma resposta de ativo desatualizada",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "Após uma implantação do portal, `/assets/app.js` parece antigo no endpoint Front Door. A origem de armazenamento tem uma nova compilação. O que o engenheiro deve inspecionar primeiro?",
      "choices": [
        {
          "label": "Alterar a prioridade da origem antes de verificar a rota do ativo.",
          "verdict": "avoid",
          "outcome": "A preferência de failover é alterada sem evidência de problema na saúde da origem.",
          "explain": "O sintoma se refere a conteúdo de ativo em cache, não à elegibilidade da origem."
        },
        {
          "label": "Verificar o comportamento de cache da rota, os cabeçalhos de resposta e se o teste recebeu um acerto de cache na borda.",
          "verdict": "best",
          "outcome": "A equipe pode distinguir a entrega em cache de um problema na implantação da origem.",
          "explain": "Um acerto de cache pode retornar conteúdo sem buscar novamente na origem.",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "A API da mesma versão retorna dados atuais. Como a equipe deve validar a rota da API enquanto investiga o cache do ativo?",
      "choices": [
        {
          "label": "Testar um caminho de API e inspecionar separadamente sua rota, os cabeçalhos de resposta e os logs do backend.",
          "verdict": "best",
          "outcome": "O roteamento da API é verificado sem presumir o comportamento de cache de ativos estáticos.",
          "explain": "Rotas diferentes e semânticas de resposta diferentes podem ter configurações de cache distintas."
        },
        {
          "label": "Presumir que a resposta da API prova que a solicitação do ativo chegou recentemente ao armazenamento.",
          "verdict": "avoid",
          "outcome": "Evidência de uma rota é aplicada incorretamente a outra.",
          "explain": "Os caminhos de ativo e API usam comportamentos de rota e cache diferentes."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Tratar o Front Door como um balanceador de carga de camada 4. Use-o para roteamento na camada HTTP e use um serviço de camada 4 quando o requisito for distribuir TCP ou UDP brutos.
- Selecionar uma camada antes de documentar os requisitos de segurança da origem. Verifique se o Private Link é necessário e se o tipo de origem escolhido é compatível.
- Definir um nome de host de origem e deixar inconsistente o cabeçalho de host do aplicativo. Verifique separadamente a validação do nome TLS e o roteamento de hosts virtuais do aplicativo.
- Usar uma sonda de integridade superficial que informa que o processo existe enquanto o aplicativo não consegue atender às solicitações. Escolha e teste um endpoint de prontidão com o responsável pelo aplicativo.
- Armazenar em cache respostas personalizadas ou transacionais. Defina a possibilidade de cache de acordo com a semântica da resposta e verifique os cabeçalhos e o comportamento da chave de cache.
- Confundir redirecionamento com reescrita. Um redirecionamento altera o destino da solicitação do cliente; uma reescrita altera o que o Front Door envia à origem.
:::

:::exam-lens Foco no exame
- Associar requisitos de entrega HTTP global ao Front Door e diferenciá-lo do balanceamento regional de camada 4.
- Selecionar uma camada de acordo com os recursos de segurança e entrega necessários, incluindo conectividade privada compatível com a origem.
- Rastrear endpoint, domínio personalizado, rota, grupo de origem e origem como objetos de configuração separados.
- Escolher o comportamento de integridade, prioridade e peso da origem para atender às necessidades de distribuição normal e failover.
- Diferenciar TLS na borda de TLS de ponta a ponta e selecionar redirecionamento ou reescrita com base no comportamento visível ao cliente.
- Decidir quais respostas podem ser armazenadas em cache e reconhecer que a aceleração não corrige o processamento lento do aplicativo.
:::

## Resumo

- O Front Door fornece entrega global de aplicativos HTTP por meio de endpoints, domínios, rotas, grupos de origem e origens.
- As rotas correspondem às solicitações e selecionam grupos de origem; os grupos de origem definem a integridade do back-end e o comportamento de seleção.
- A prioridade representa a preferência de failover, enquanto o peso controla a distribuição relativa entre origens elegíveis.
- O HTTPS do cliente até a borda não criptografa, por si só, a conexão da borda até a origem.
- Redirecionamentos alteram o destino do cliente, enquanto reescritas alteram o caminho da solicitação à origem.
- Armazene em cache somente conteúdo cuja reutilização seja segura para os usuários do aplicativo e para a semântica da resposta.
