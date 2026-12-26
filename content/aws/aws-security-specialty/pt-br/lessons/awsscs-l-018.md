---
id: awsscs-l-018
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: pt-br
title: Proteja as origens e controle taxas abusivas de solicitações
summary: Combine controles de taxa na borda com restrições de acesso à origem para impedir que clientes públicos contornem o ponto de inspeção
  previsto.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - exceed a specified number of requests in a single minute
  - you can associate it with your resources to begin providing protection for them
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront?
  checked: '2026-12-13'
  expect:
  - origin server stores the original, definitive version
  - keeping objects private and controlling who accesses them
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
Uma empresa de venda de ingressos observa picos automatizados contra sua API de pesquisa durante a venda de ingressos para um evento popular. O CloudFront atende o nome de host público, o AWS WAF está associado à distribuição e um Application Load Balancer ainda tem um nome DNS público. A equipe de segurança precisa reduzir a pressão causada por solicitações abusivas e, ao mesmo tempo, garantir que os clientes não alcancem a origem sem passar pelos controles da borda.
:::

## O que você precisa saber

### Controles de taxa são controles de solicitações

O AWS WAF oferece suporte a regras que contam ou bloqueiam solicitações que atendem a critérios correspondentes e excedem uma taxa especificada em um único minuto. Uma regra baseada em taxa é útil para detectar comportamento de alto volume em toda a aplicação ou em uma rota mais específica. O limite de taxa é um parâmetro de controle, não uma definição universal de abuso. Uma página de pesquisa movimentada pode ter uma taxa normal diferente da de um endpoint de login. Defina os limites com base no tráfego observado, no comportamento do negócio e nos requisitos de resposta a incidentes.

Os critérios de agregação afetam o que a regra considera um solicitante. Se o tráfego for agrupado de forma muito abrangente, muitos usuários atrás de uma infraestrutura de rede compartilhada poderão ser tratados em conjunto. Se o agrupamento for muito restrito, um cliente abusivo poderá distribuir a atividade por várias identidades ou formatos de solicitação. Selecione os critérios com base na arquitetura e na origem confiável da identidade do cliente. Não confie em um cabeçalho de encaminhamento fornecido pelo cliente, a menos que a borda o substitua ou valide conforme projetado.

A limitação de taxa não é autenticação, autorização nem uma mitigação completa de DDoS. Ela pode ajudar a gerenciar padrões de solicitações na camada da aplicação, mas o tráfego distribuído sofisticado pode variar os endereços de origem, e grandes ataques à camada de rede exigem proteções contra DDoS e arquitetura de serviço apropriadas. Uma ação de bloqueio pode afetar usuários legítimos, portanto, teste no modo de contagem e examine os clientes e caminhos que seriam afetados.

### Mantenha a origem atrás da borda

O CloudFront usa uma origem como fonte definitiva quando o conteúdo não está disponível em um cache de borda adequado. Se essa origem puder ser acessada diretamente, um cliente poderá enviar tráfego a ela sem passar pelo CloudFront e pelo WAF associado. Assim, uma ACL de borda cobre apenas uma das rotas para a aplicação. O projeto de segurança deve verificar se a origem aceita solicitações somente pela distribuição prevista ou por fontes explicitamente aprovadas.

Para uma origem do Amazon S3, controles de conteúdo privado e mecanismos de acesso à origem do CloudFront podem limitar o acesso direto aos objetos. Para uma origem personalizada, como um balanceador de carga, restrinja a acessibilidade de entrada e valide o caminho das solicitações à origem. O projeto exato depende de o serviço estar voltado para a internet, de como as verificações de integridade operam e de quais caminhos administrativos precisam permanecer disponíveis. Evite controles que confiem em um valor público reutilizável de cabeçalho como única prova de que a solicitação veio do CloudFront, pois os clientes podem falsificar cabeçalhos comuns, a menos que o projeto proteja esse segredo e o alterne.

### Entenda o armazenamento em cache e as rotas dinâmicas

O armazenamento em cache do CloudFront pode reduzir as solicitações que chegam à origem, mas o comportamento do cache deve corresponder aos dados e à semântica da aplicação. Ativos estáticos públicos geralmente podem ser armazenados em cache. Respostas personalizadas, APIs autenticadas e registros que mudam rapidamente podem exigir políticas de cache diferentes ou nenhum armazenamento em cache. Uma regra do WAF avalia solicitações no recurso protegido; ela não é substituída por um acerto de cache. Não presuma que uma resposta em cache significa que a solicitação nunca foi avaliada pelos controles da borda.

Proteger apenas um caminho de alto tráfego pode deixar outras rotas expostas. Faça o inventário dos nomes de host, comportamentos, caminhos de API, origens alternativas e registros de origem diretos. Considere se uma segunda distribuição ou um nome de host legado contorna a ACL prevista. Uma alteração de DNS, por si só, não fecha uma origem que continua acessível publicamente.

| Elemento do projeto | Finalidade de segurança | Validação |
|---|---|---|
| Regra do WAF baseada em taxa | Detectar ou limitar taxas elevadas de solicitações que atendem aos critérios definidos | Compare as correspondências no modo de contagem com o tráfego normal de pico |
| Associação ao CloudFront | Aplicar a ACL da Web selecionada à distribuição | Confirme a distribuição e o escopo previstos |
| Restrição de acesso à origem | Impedir que o tráfego direto contorne a borda | Tente acessar a origem diretamente, de forma controlada, a partir de uma fonte de teste aprovada |
| Comportamento de cache | Reduzir a carga na origem para conteúdo adequado | Confirme que respostas privadas ou dinâmicas não são compartilhadas incorretamente |
| Proteções do Shield | Abordar ameaças de DDoS que vão além de uma única regra da aplicação | Confirme que o serviço e o plano de resposta correspondem ao modelo de ameaças |

## Como funciona na prática

O engenheiro de segurança primeiro lista a distribuição da loja, os comportamentos da API, o balanceador de carga e todos os registros DNS que resolvem diretamente para a origem. Ele analisa o grupo de segurança do balanceador de carga e o caminho do listener e, em seguida, cria um teste controlado a partir de uma rede aprovada para determinar se o acesso direto é bem-sucedido. Ele não testa contra ambientes de produção de outros clientes. Se houver acessibilidade direta, planeja uma restrição de origem que permita o tráfego iniciado pelo CloudFront e as verificações de integridade necessárias, removendo o acesso público amplo.

Para a regra de taxa da API, a equipe começa com uma ação de contagem e um limite baseado no pico de tráfego conhecido. Ela limita o escopo da regra ao caminho de pesquisa e aos métodos relevantes e avalia a agregação com base em uma identidade de cliente validada. A equipe compara as correspondências do WAF com as métricas da aplicação e o comportamento dos clientes. Se o tráfego legítimo do evento ultrapassar o limite, ajusta o escopo ou o plano de capacidade, em vez de aumentar o limite sem análise. Depois, testa a regra revisada no ambiente de preparação e, em produção, no modo de contagem.

Antes de aplicar as regras, a equipe verifica todos os caminhos alternativos: o domínio principal, o nome de host da API, o nome de host antigo, o nome DNS da origem e as verificações operacionais de integridade. Ela usa registros para confirmar qual rota tratou cada solicitação. Quando a restrição de origem é implantada, a equipe de segurança verifica se o tráfego da distribuição continua funcionando e se as solicitações diretas falham conforme previsto. O monitoramento abrange contagens de bloqueios, erros da origem e latência da aplicação. O registro da alteração documenta as etapas para reverter tanto a ACL quanto a política de rede da origem.

Uma sequência operacional é:

1. Faça o inventário de cada nome de host público, distribuição, comportamento e origem.
2. Verifique se cada caminho de solicitação compatível usa a distribuição e a ACL previstas.
3. Restrinja o acesso direto à origem usando controles adequados ao tipo de origem.
4. Observe as correspondências da regra de taxa no modo de contagem durante um tráfego representativo.
5. Teste os fluxos de trabalho dos clientes e as verificações de integridade aprovadas antes de ativar os bloqueios.
6. Monitore as decisões da borda e a integridade da origem após a propagação.

A sequência é importante porque uma restrição de origem agressiva pode causar uma interrupção mesmo quando o WAF está configurado corretamente. Por outro lado, um WAF bem ajustado é ineficaz para solicitações que entram por uma rota de origem desprotegida. Altere a ACL e a política da origem de forma coordenada, com responsabilidades claras e critérios de reversão definidos.

:::predict O tráfego de busca está aumentando em picos, mas o ALB ainda tem um nome DNS público que contorna o CloudFront. A equipe deve confiar apenas em uma regra de limite de taxa do WAF?
Não. Primeiro estabeleça um caminho que restrinja o acesso direto à origem à distribuição do CloudFront pretendida, depois verifique tanto a rota pública pela borda quanto o comportamento do acesso direto à origem. Uma regra de limite de taxa pode reduzir a pressão de solicitações correspondentes na ACL web associada, mas não fecha uma rota independente até o ALB. Defina um limite específico para esse caminho com base no tráfego normal observado, avalie-o antes de bloquear e monitore as solicitações legítimas de busca e a carga da origem após a aplicação.
:::

:::warning Armadilhas comuns
- **Tratar um limite de taxa como universal.** Estabeleça as taxas normais por caminho e comportamento do cliente antes de aplicar bloqueios.
- **Confiar em cabeçalhos arbitrários de encaminhamento de IP do cliente.** Use somente valores de identidade estabelecidos por um caminho de proxy confiável.
- **Deixar a origem acessível publicamente.** Teste o acesso direto à origem e restrinja o acesso que contorna a borda.
- **Presumir que remover o DNS encerra o acesso.** Verifique a acessibilidade da rede e os listeners da origem de forma independente.
- **Armazenar conteúdo personalizado em cache como público.** Revise as chaves de cache, os cabeçalhos e o comportamento para respostas autenticadas ou dinâmicas.
- **Usar controles de taxa do WAF como único plano contra DDoS.** Combine os controles da aplicação com proteção contra DDoS adequada e resposta de capacidade.
:::

:::exam-lens Foco no exame
- Use uma regra do WAF baseada em taxa para contar ou bloquear solicitações correspondentes acima de uma taxa definida.
- Avalie os critérios de agregação e o risco de falsos positivos para clientes compartilhados.
- Garanta que o acesso à origem não possa contornar o CloudFront e sua ACL da Web.
- Diferencie a filtragem de solicitações da aplicação do armazenamento em cache e da mitigação de DDoS.
- Valide todos os nomes de host e caminhos da origem durante uma alteração de segurança.
:::

## Resumo

- Regras baseadas em taxa tratam taxas elevadas de solicitações que atendem a critérios especificados.
- Os limites e as escolhas de agregação devem corresponder ao tráfego real da aplicação.
- As origens do CloudFront são um limite de segurança separado que precisa ser restringido.
- O comportamento do cache deve refletir se as respostas são públicas, personalizadas ou dinâmicas.
- Teste os caminhos pela borda e os caminhos diretos à origem e, depois, monitore após a implantação.
