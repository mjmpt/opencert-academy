---
id: awsscs-l-016
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: pt-br
title: Posicione controles de borda no limite das solicitações
summary: Escolha e associe proteções do AWS WAF em uma borda pública de aplicação e, em seguida, valide o efeito sem interromper o tráfego legítimo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - fine-grained control over all of the HTTP(S) web requests
  - test and tune them in a staging or testing environment
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront?
  checked: '2026-12-13'
  expect:
  - worldwide network of data centers called edge locations
  - specify origin servers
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
Um varejista regional disponibiliza sua loja virtual pelo Amazon CloudFront, com um Application Load Balancer como origem. Durante uma promoção, aumentam acentuadamente as tentativas de preenchimento de credenciais e as sondagens de injeção, enquanto o suporte ao cliente informa que algumas solicitações normais de checkout já estão falhando. O engenheiro de segurança precisa aplicar controles às solicitações na borda pública, preservar o caminho até a origem e comprovar que as novas regras não bloquearão compradores legítimos.
:::

## O que você precisa saber

### Defina o limite

O Amazon CloudFront aceita solicitações dos visualizadores em pontos de presença e obtém conteúdo de uma origem configurada quando não tem uma cópia em cache utilizável. Um pacote de proteção, também chamado de lista de controle de acesso à Web ou web ACL, aplica regras do AWS WAF a solicitações HTTP ou HTTPS de recursos compatíveis. As distribuições do CloudFront são recursos compatíveis. A web ACL pode avaliar atributos da solicitação, como IP de origem, país, strings, expressões regulares e tamanho dos componentes da solicitação. Uma regra expressa uma condição de correspondência e uma ação. Isso separa a lógica de detecção da decisão de permitir, bloquear, contar ou usar uma ação de desafio.

A borda é útil porque uma solicitação pode ser avaliada antes de chegar à origem da aplicação. Isso, por si só, não torna a origem privada. Se o load balancer continuar diretamente acessível, um cliente poderá contornar o CloudFront e sua associação ao WAF. Restrinja o acesso direto à origem usando um controle de arquitetura apropriado e verifique se as verificações de integridade e os caminhos administrativos aprovados continuam funcionando. Não confie no fato de o nome de host da distribuição ser difícil de descobrir.

### Escolha o escopo do recurso

Ao criar uma web ACL, selecione o tipo de recurso e o escopo correspondentes à implantação. Recursos no escopo do CloudFront são gerenciados pelo contexto global do CloudFront, enquanto recursos regionais, como um Application Load Balancer, usam a Região do recurso. Uma incompatibilidade de escopo pode tornar uma ACL indisponível para associação, mesmo quando suas regras parecem corretas. Em seguida, a web ACL é associada ao recurso protegido. Grupos de regras reutilizáveis permitem que uma equipe mantenha lógica compartilhada, enquanto regras no nível da ACL podem implementar exceções específicas da aplicação.

A ação padrão é importante. Se nenhuma regra encerrar a avaliação, a ação padrão determina o resultado. Uma ação padrão permissiva com regras direcionadas de bloqueio é comum em um site público existente, mas exige critérios de correspondência selecionados com cuidado. Uma ação padrão restritiva pode reduzir a exposição, mas talvez negue caminhos ou clientes essenciais se as regras de permissão estiverem incompletas. Modele todo o caminho da solicitação, incluindo recursos estáticos, APIs, callbacks e sondagens de monitoramento, antes de alterar a ação padrão.

### Ajuste antes de aplicar

A AWS recomenda testar as alterações em preparação ou em um ambiente de teste e, em seguida, executar as regras de produção no modo de contagem antes de habilitar o bloqueio. O modo de contagem revela correspondências enquanto permite que a solicitação continue. Compare as correspondências com os logs da aplicação e os fluxos de negócios conhecidos. Um grupo de regras gerenciadas pode identificar padrões comuns, mas uma correspondência pode ser um falso positivo para uma solicitação válida da aplicação. Após investigação, podem ser apropriadas declarações de restrição de escopo, exclusões ou uma regra mais específica. Evite desativar um grupo de proteção inteiro para corrigir um falso positivo específico.

As atualizações de configuração do WAF não ficam necessariamente visíveis em todos os lugares ao mesmo tempo. A AWS documenta que a propagação pode levar de segundos a minutos; durante esse período, locais diferentes podem aplicar temporariamente versões diferentes. Portanto, um plano de alteração deve incluir observação após a implantação, e os responsáveis pela resposta a incidentes não devem presumir que uma reversão imediata já chegou a todos os pontos de presença. Registre o horário da alteração, a versão da regra, os identificadores observados das solicitações e os caminhos afetados.

### Diferencie as proteções de borda

O AWS WAF é um controle de inspeção e filtragem de solicitações para tráfego HTTP(S). O CloudFront é uma rede de entrega de conteúdo e um ponto de entrada para aplicações. O AWS Shield oferece proteção contra ataques distribuídos de negação de serviço. Esses serviços podem se complementar, mas respondem a perguntas diferentes. Uma regra do WAF que bloqueia um URI malicioso não substitui o planejamento de capacidade nem a resposta a DDoS. O cache de uma CDN pode reduzir a carga na origem para conteúdo armazenável em cache, mas não torna a lógica dinâmica da aplicação imune a abuso.

| Controle | Função principal | Pergunta operacional |
|---|---|---|
| CloudFront | Encaminhar e servir conteúdo por pontos de presença | Qual comportamento de origem e cache atende a esta solicitação? |
| web ACL do AWS WAF | Corresponder atributos de solicitações HTTP(S) e executar ações configuradas | Quais solicitações devem ser contadas, desafiadas, permitidas ou bloqueadas? |
| AWS Shield | Proteção contra DDoS para recursos compatíveis da AWS | Como o impacto de ataques volumétricos ou no nível do protocolo é mitigado? |
| Restrição de acesso à origem | Limitar o acesso direto à origem da aplicação | Os clientes podem contornar o caminho de borda previsto? |

## Como funciona na prática

O engenheiro começa com uma distribuição de preparação que espelha os comportamentos de produção. Ele identifica a distribuição do CloudFront, confirma sua origem e os nomes de domínio alternativos e cria uma web ACL no escopo do CloudFront. Adiciona um grupo de regras gerenciadas e uma regra limitada baseada em taxa para um caminho de login sensível. Durante a avaliação inicial, as ações são definidas como contagem. A equipe envia solicitações representativas pelo nome de host de preparação, incluindo caminhos de checkout, login, API e conteúdo estático.

Em seguida, o engenheiro compara as solicitações amostradas e os logs do WAF com os logs de acesso da aplicação. Ele observa uma correspondência de regra em um campo JSON de checkout usado pela aplicação. Em vez de desativar o grupo inteiro, documenta o campo e ajusta o escopo da inspeção ou adiciona uma exceção cuidadosamente delimitada. A exceção não deve abranger o endpoint de login nem caminhos sem relação com o problema. A equipe repete a validação em preparação e analisa o conjunto de correspondências resultante.

Para produção, o engenheiro associa a ACL testada à distribuição, inicialmente mantém as novas detecções no modo de contagem e observa um ciclo de negócios representativo. Se as contagens corresponderem apenas a tráfego malicioso conhecido, a equipe altera as ações direcionadas para bloqueio em uma janela programada. Monitora as taxas de erro, os relatos de clientes, as métricas do WAF e os logs da origem. O tíquete da alteração registra a ação antiga e a nova, os caminhos testados, o procedimento de reversão e o tempo necessário para a propagação.

Uma revisão de infraestrutura como código deve deixar explícitos o escopo e a associação. O trecho a seguir é ilustrativo e não representa uma ACL completa pronta para implantação. O recurso usa o escopo do CloudFront e faz referência ao ARN de uma ACL definida anteriormente.

```hcl
resource "aws_wafv2_web_acl_association" "storefront" {
  resource_arn = aws_cloudfront_distribution.storefront.arn
  web_acl_arn  = aws_wafv2_web_acl.edge.arn
}
```

A sintaxe do provedor e dos recursos pode mudar, portanto valide o esquema exato do recurso em relação à versão do provedor da AWS em uso. A revisão de segurança também deve inspecionar as regras da web ACL, a ação padrão, o escopo, a configuração de registro em log e as restrições à origem. A associação, por si só, não demonstra que uma regra seja eficaz ou segura.

:::predict As solicitações de finalização de compra já estão falhando durante a promoção, e a regra WAF proposta corresponde tanto a sondagens quanto a algumas solicitações normais. A equipe deve mudar a regra diretamente para bloqueio?
Não. Mantenha a regra candidata em modo de contagem ou em outro estado de avaliação sem bloqueio enquanto revisa solicitações amostradas e registros em busca de correspondências legítimas da finalização de compra. Confirme o escopo e a associação da ACL, identifique a condição exata correspondente e teste solicitações representativas de clientes. Restrinja ou exclua a condição somente quando as evidências sustentarem a alteração, depois implante pelo processo de mudança e monitore tanto as solicitações bloqueadas quanto a integridade do serviço. A origem é um limite separado, portanto verifique sua restrição independentemente do ajuste da regra de borda.
:::

:::warning Armadilhas comuns
- **Associar o escopo errado.** Verifique se o serviço protegido exige escopo do CloudFront ou Regional antes de criar a ACL.
- **Bloquear na primeira observação.** Use a preparação e o modo de contagem em produção para encontrar falsos positivos antes de aplicar o bloqueio.
- **Presumir que a origem está protegida pela associação.** Teste se o load balancer aceita solicitações públicas diretas e restrinja os caminhos de contorno.
- **Usar uma exceção ampla para um falso positivo.** Delimite as exclusões à regra, ao caminho ou ao componente da solicitação específico que foi investigado.
- **Esperar propagação global instantânea.** Monitore durante o intervalo de propagação documentado e verifique o comportamento nos locais relevantes.
- **Tratar o WAF como proteção completa contra DDoS.** Adeque o controle à ameaça e inclua o Shield e as considerações sobre capacidade da origem quando apropriado.
:::

:::exam-lens Foco no exame
- Selecione uma web ACL quando os controles precisarem inspecionar atributos de solicitações HTTP(S) e agir com base neles.
- Associe o escopo da ACL do CloudFront ou Regional ao recurso protegido.
- Use o modo de contagem e testes representativos para reduzir o risco de falsos positivos.
- Diferencie a entrega do CloudFront, a filtragem de solicitações do WAF e a proteção contra DDoS do Shield.
- Verifique se uma origem exposta não pode contornar os controles de borda previstos.
:::

## Resumo

- O CloudFront encaminha solicitações dos visualizadores por pontos de presença e recupera conteúdo de origens configuradas.
- As web ACLs do AWS WAF aplicam regras de correspondência de solicitações a recursos compatíveis, incluindo o CloudFront.
- Teste as novas regras em preparação e no modo de contagem antes de habilitar o bloqueio em produção.
- O escopo, a ação padrão, a associação e a acessibilidade da origem afetam o resultado de segurança.
- A propagação pode levar de segundos a minutos, portanto observe as alterações após a implantação.
