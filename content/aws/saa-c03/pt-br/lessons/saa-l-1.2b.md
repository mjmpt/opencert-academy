---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: pt-br
title: "Proteção de aplicações na borda: AWS WAF, Shield, CloudFront e autorização de API"
summary: "Escolha um controle de borda, verifique uma implantação gradual do AWS WAF e mantenha a autorização da aplicação vinculada às permissões do chamador."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Uma mudança de proteção no checkout bloqueia clientes legítimos
Uma empresa de ingressos adiciona um grupo de regras do AWS WAF antes da próxima venda. Um teste em homologação sinaliza uma solicitação legítima de checkout. O ponto de entrada público do CloudFront deve continuar roteando solicitações válidas, e detalhes privados de pedidos devem permanecer acessíveis apenas ao cliente autenticado correto. O ticket de mudança exige evidências separadas para o filtro, o caminho de origem e a autorização do cliente.
:::

## Decida qual controle trata cada solicitação

| Requisito | Serviço ou controle | Verificação |
|---|---|---|
| Inspecionar e aplicar políticas a solicitações HTTP | Pacote de proteção do AWS WAF, também chamado de web ACL | Regras observadas, escopo, prioridade, ação e recurso associado pretendido |
| Mitigar classes de eventos distribuídos de negação de serviço | AWS Shield | Cobertura do endpoint protegido e qualquer escopo de proteção Advanced selecionado |
| Armazenar conteúdo reutilizável em cache e rotear solicitações para a origem | CloudFront | Comportamento, restrição de acesso à origem e resposta ao cliente |
| Autenticar usuários e emitir tokens de aplicação | Amazon Cognito user pool ou outro provedor de identidade compatível | Login, emissor, público-alvo e escopo de token pretendido |
| Aplicar a permissão do chamador para o pedido específico | Autorizador do API Gateway e autorização da aplicação | Testes positivos e negativos da operação protegida |

O AWS WAF avalia solicitações web enviadas a um recurso compatível associado. Um pacote de proteção pode conter AWS Managed Rules, regras personalizadas e regras baseadas em taxa. A prioridade e a ação da regra afetam o resultado. Se a equipe tiver uma distribuição do CloudFront e um endpoint Regional separado, confirme qual recurso está associado ao pacote de proteção pretendido. Teste o caminho real da solicitação. A restrição de acesso à origem do CloudFront e as regras do WAF na borda tratam controles diferentes. Configure a origem para aceitar o caminho de conexão pretendido e verifique isso como parte da implantação. Para uma origem ALB, use uma restrição de origem documentada pela AWS adequada à arquitetura em vez de presumir que os clientes sempre usarão o endereço do CloudFront.

O AWS Shield Standard fornece proteções básicas automáticas para serviços compatíveis da AWS. O AWS Shield Advanced atende requisitos adicionais de proteção contra DDoS para recursos cobertos quando configurado adequadamente. Verifique as condições do serviço e os ativos protegidos reais antes de depender de uma proteção ou capacidade de resposta específica. Um evento volumétrico distribuído e uma regra de autorização de API mal configurada exigem evidências e responsáveis distintos.

## Introduza a filtragem em etapas

Comece com tráfego válido comum de homologação representando checkout, login, busca no catálogo e solicitações esperadas de parceiros. Revise o [guia de testes do AWS WAF](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html) e inspecione as novas regras em modo de contagem (count) antes de aplicá-las. Inclua a revisão de implantação em produção recomendada pela AWS assim que o comportamento em homologação for compreendido. O modo count mostra correspondências sem a ação de bloqueio daquela regra. Outra regra de encerramento ainda pode decidir a solicitação. Revise correspondências, códigos de status, latência e o efeito exato da mudança antes de ativar uma ação de bloqueio.

Regras baseadas em taxa agregam solicitações usando critérios configurados, janela de avaliação, limite de solicitações e ação. Decida o que a agregação representa para o site. Por exemplo, muitos clientes reais podem compartilhar um endereço corporativo de internet, portanto um limite apenas por endereço que parece aceitável em um teste individual pode surpreender um cliente empresarial. Conte solicitações típicas de janelas de compra em amostras aprovadas e revise se elas cruzam o limite proposto. Escolha a combinação de proteções que atende aos requisitos de implantação e registre o motivo.

Mantenha uma reversão controlada para o último conjunto de regras aprovado e verifique quais regras existentes ainda devem ser aplicadas após a reversão. Um teste que verifica apenas o código de status esperado pode perder um redirecionamento ou uma falha retornada pela origem. Registre se a resposta veio do controle de borda, do autorizador de API ou do serviço de negócio. Compare o resultado visível ao cliente e seus sinais correspondentes de observabilidade.

## Inspecione a configuração em etapas com a AWS CLI documentada

A [referência get-web-acl da AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html) usa nome, ID, escopo e Região para localizar um pacote de proteção do WAF. Para um pacote com escopo CloudFront, use `CLOUDFRONT` e `us-east-1` na chamada da CLI. Para uma associação Regional, use sua Região e `REGIONAL`. Esta versão somente leitura pressupõe um pacote de treinamento existente. Substitua o nome e o ID de exemplo.

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

Registre se a regra pretendida usa ação count ou ação de aplicação. Ao inspecionar um grupo de regras gerenciadas, verifique tanto a substituição do grupo quanto quaisquer substituições individuais de ação de regra na configuração completa. A projeção acima mostra a configuração em nível de grupo. Confirme qual distribuição ou recurso Regional usa o pacote inspecionado. Se o pacote estiver correto mas a associação de destino apontar para outro, a etapa pretendida da implantação não estará ativa na rota testada. Use carimbos de data e hora correspondentes entre métricas do WAF e o serviço protegido para comparar mudanças.

## Autorize o cliente separadamente da filtragem de solicitações

Para uma HTTP API do API Gateway, um autorizador JWT pode verificar o emissor, o público-alvo e as declarações de token relevantes de um provedor de identidade. Configure escopos de autorização obrigatórios na rota protegida quando apropriado. Para a API de detalhes de pedidos, um cliente autenticado corretamente só tem permissão para recuperar seu próprio pedido. A aplicação deve impor essa decisão de propriedade específica do recurso. Teste um cliente válido recuperando seu pedido sintético, um cliente de teste conectado solicitando um pedido que não lhe pertence e uma solicitação sem a autenticação necessária. Armazene resultados de testes sem registrar tokens ou dados sensíveis de pedidos.

Mantenha explícitos os comportamentos de checkout, catálogo e conta protegida. Armazene em cache ativos públicos versionados quando apropriado e configure respostas privadas para evitar compartilhamento de dados específicos de clientes. Teste se o estado de autorização esperado chega à aplicação quando comportamento de cache e opções de solicitação à origem estão envolvidos. Um teste positivo é uma compra sintética real e visualização de conta sob os controles atualizados. Um teste negativo confirma que uma identidade de teste fora do escopo não pode ver os dados. Execute ambos no exercício controlado de liberação antes de ativar regras de bloqueio e após o próximo ajuste de configuração.

:::exam-lens Escolha o controle que toma a decisão solicitada
O WAF filtra solicitações web, o Shield trata proteção contra DDoS e o CloudFront atende a borda e o caminho de origem. Um autorizador de token verifica o acesso à rota da API, enquanto a aplicação continua decidindo quais registros o cliente autenticado pode acessar.
:::

## Escolha um limite de promoção e um gatilho de reversão

Antes de introduzir uma nova regra do WAF, capture solicitações permitidas por rota, status de resposta e número de correspondências do WAF. Mantenha o mesmo escopo Regional ou CloudFront para observação e aplicação. Revise correspondências durante um intervalo movimentado e um intervalo tranquilo. Inclua uma solicitação de checkout via navegador e uma solicitação entre serviços com cliente aprovado. Um falso positivo no caminho de confirmação do pedido pode contar como incidente grave de negócio mesmo quando a taxa geral de erros permanece estável.

Entregue ao responsável pela mudança uma lista de verificação curta. Confirme o nome e a prioridade da regra, revise solicitações amostradas com tratamento adequado de dados sensíveis, registre o horário de liberação e identifique quem pode restaurar o comportamento count revisado. Após a promoção, compare a contagem do WAF com respostas de borda e logs da aplicação. Se uma solicitação válida começar a falhar, identifique primeiro a camada que a rejeitou. Ajuste o escopo restrito da regra após reprodução em ambiente de treinamento e repita os testes de solicitações permitidas antes de promover novamente.
