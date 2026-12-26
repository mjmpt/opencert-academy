---
id: awsscs-l-005
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: pt-br
title: Selecione e correlacione logs de rede e de workloads
summary: Associe fontes de logs de rede e de aplicações a uma investigação e, em seguida, centralize e consulte os registros sem confundir dados
  ausentes com atividade benigna.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Determine and configure appropriate log sources based on network design, threats, and attacks
  - Use AWS services to normalize, parse, and correlate logs
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is Amazon CloudWatch Logs? (AWS)
  checked: '2026-12-13'
  expect:
  - centralize the logs from all of your systems, applications, and AWS services
  - CloudWatch Logs also supports querying your logs with a powerful query language
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html
  title: Validating CloudTrail log file integrity (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - modified, deleted, or unchanged
  - does not validate the integrity of the files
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
Uma plataforma de pagamentos detecta repetidas falhas de login seguidas por conexões bem-sucedidas de uma rede desconhecida. O CloudTrail mostra uma alteração de função, mas a equipe de resposta a incidentes não consegue determinar qual endpoint de serviço foi acessado nem se a aplicação aceitou as solicitações. O responsável pelos logs precisa combinar registros de rede, DNS, balanceador de carga e aplicação, documentando o que cada fonte pode ou não comprovar.
:::

## O que você precisa saber

### Escolha logs do caminho de rede

Comece pela pergunta que a investigação precisa responder. O VPC Flow Logs registra informações sobre o tráfego IP de e para interfaces de rede em uma VPC. Ele pode ajudar a identificar endereços de origem e destino, portas, protocolo, contagens de pacotes e bytes, e se o tráfego foi aceito ou rejeitado. Um registro de fluxo não é uma captura de pacotes. Ele não mostra o caminho HTTP, o corpo da solicitação, a identidade do usuário nem a decisão exata da regra de firewall em todos os contextos. Use-o para delimitar as comunicações de rede e correlacioná-las com registros no nível do serviço.

O Transit Gateway Flow Logs ajuda a investigar o tráfego que atravessa um transit gateway. O registro de consultas do Route 53 Resolver fornece informações sobre consultas DNS das VPCs configuradas. Essas são fontes separadas porque o projeto de roteamento determina por onde passam o tráfego e a resolução de nomes. Se um workload usa saída centralizada, inspecione a origem dos fluxos nas interfaces de rede e no gateway relevantes. Se um cliente usa um resolvedor personalizado, os logs de consultas do Resolver talvez não representem as consultas feitas por esse caminho. Mapeie a arquitetura de rede real antes de selecionar os logs.

Aplicações e serviços de borda acrescentam detalhes diferentes. Um log de acesso do balanceador de carga pode mostrar metadados no nível da solicitação, como destino, caminho, status e duração, conforme sua configuração. Os logs do CloudFront ajudam a revisar solicitações de visualizadores na borda. O registro de acesso ou de execução do API Gateway pode ajudar na solução de problemas de API, sujeito à configuração e às permissões. Os logs da aplicação devem incluir um identificador de solicitação ou de rastreamento que possa ser associado aos logs do serviço. Evite registrar senhas, tokens de acesso ou dados pessoais desnecessários na saída da aplicação.

### Centralize, retenha e analise

O CloudWatch Logs pode coletar logs de serviços e aplicações da AWS em grupos e fluxos de logs. Ele oferece suporte a pesquisas e consultas do CloudWatch Logs Insights, filtros de métricas, controles de retenção e recursos de proteção de dados. Para operações com várias contas, a centralização do CloudWatch Logs pode replicar logs selecionados entre contas e regiões. A classe de um grupo de logs afeta os recursos disponíveis; escolha-a com base na necessidade de suporte completo a recursos ou principalmente de acesso infrequente a custo mais baixo. A retenção é uma configuração deliberada: caso contrário, os logs permanecem indefinidamente. Alinhe-a aos requisitos de investigação e conformidade.

O S3 é adequado para arquivos duráveis e pode alimentar o Athena ou outras ferramentas de data lake. O CloudWatch Logs é útil para pesquisas operacionais interativas e alertas. O OpenSearch pode indexar e correlacionar registros no momento da consulta ou da ingestão, enquanto um data lake pode reter grandes conjuntos de dados brutos. Escolha com base na latência das consultas, nas necessidades de esquema, na retenção, na separação de acesso e no volume esperado. Copiar todos os dados para todos os destinos aumenta o custo e cria mais caminhos de acesso a proteger.

### A correlação exige campos confiáveis

Logs de diferentes serviços usam nomes de campos, carimbos de data e hora, identificadores de conta e formatos distintos. Normalize apenas campos que tenham significado consistente. Mantenha os registros originais disponíveis para verificar as transformações. Uma chave de correlação, como um ID de solicitação, só é útil se cada etapa a propagar e se o valor não puder ser facilmente confundido entre solicitações. Carimbos de data e hora exigem cuidado: os serviços podem registrar o horário do evento, da ingestão ou da entrega. Preserve todos eles quando possível e considere diferenças de fuso horário e de relógio.

A ausência de registros pode indicar que uma fonte não estava habilitada, que um filtro excluiu o evento, que permissões impediram a entrega ou que o evento seguiu outro caminho de rede. Também pode indicar atraso na ingestão. Antes de concluir que a atividade não ocorreu, valide a configuração da fonte, o status de entrega dos logs, o escopo dos seletores, a retenção e o intervalo da consulta. A validação de integridade do CloudTrail pode ajudar a identificar alterações nos arquivos entregues pelo CloudTrail, mas não demonstra que o VPC Flow Logs ou os logs da aplicação tiveram cobertura completa.

| Fonte | Melhor evidência para | Limitação importante |
|---|---|---|
| VPC Flow Logs | Metadados do tráfego de interfaces de rede e resultados de aceitação ou rejeição | Não mostra o conteúdo dos pacotes nem a identidade da aplicação |
| Logs de consultas do Route 53 Resolver | Consultas DNS processadas pelos caminhos configurados do Resolver | Não mostra consultas feitas por resolvedores personalizados não relacionados |
| Logs de acesso do balanceador de carga ou da borda | Metadados de solicitações no limite do serviço configurado | Inclui apenas os campos habilitados e retidos por esse serviço |
| Logs da aplicação | Ação de negócio e resultado específico da aplicação | Depende da qualidade do código e da seleção segura dos campos |

## Como funciona na prática

No incidente de pagamentos, a equipe primeiro esboça o caminho: cliente, CloudFront, Application Load Balancer, serviço privado e banco de dados. Ela registra quais contas e regiões são proprietárias de cada componente. A equipe confirma o registro de acesso do CloudFront e do balanceador de carga, os IDs de solicitação da aplicação, o VPC Flow Logs nas interfaces relevantes e o registro de consultas do Resolver para as VPCs que usam DNS fornecido pela Amazon. Antes de confiar nos dados, a equipe verifica se as permissões de entrega e a retenção do armazenamento estão ativas.

Um analista começa pelo intervalo de tempo suspeito e pelo endereço de origem. Uma consulta do CloudWatch Logs Insights pode restringir eventos estruturados da aplicação pelo ID de solicitação:

```text
fields @timestamp, requestId, principal, action, result, sourceIp
| filter sourceIp = "203.0.113.42"
| sort @timestamp asc
| limit 100
```

Os nomes de campos acima são um exemplo de esquema de aplicação, não campos integrados a todas as fontes de logs. Se os logs não forem estruturados, a equipe precisa analisar a mensagem ou emitir JSON estruturado. Em seguida, o analista procura o mesmo ID de solicitação nos logs de acesso e o compara com os registros de fluxo próximos à conexão. Um registro de fluxo pode estabelecer que uma comunicação de rede foi aceita ou rejeitada, mas é necessário o log de acesso para associar uma solicitação HTTP a um caminho e a um status.

A equipe consulta os logs do Resolver em busca do nome de destino durante o mesmo intervalo. Uma resposta DNS ajuda a explicar como um nome de host foi resolvido, mas não comprova que o cliente se conectou àquele endereço. O analista verifica a conexão de rede subsequente e o registro de acesso do serviço. Quando os registros usam semânticas distintas para os carimbos de data e hora, a equipe amplia o intervalo de correlação e documenta a incerteza em vez de exigir uma correspondência exata de horários.

Se os logs forem arquivados no S3, o engenheiro de dados de segurança define uma estratégia de particionamento por conta, região, serviço e data, quando esses campos estiverem disponíveis. O Athena pode consultar o arquivo sem mover os objetos brutos para um índice de pesquisa separado. O esquema precisa considerar variações nos formatos de logs dos serviços. Para campos consultados com frequência, formatos estruturados e partições podem reduzir a quantidade de dados examinados. Um pipeline de SIEM ou OpenSearch pode ser adequado quando a correlação rápida entre fontes é uma necessidade operacional definida.

O líder do incidente registra a declaração de cobertura junto com as descobertas: quais contas e regiões foram incluídas, quais fontes estavam ativas, por quanto tempo os registros foram retidos, se houve erros de entrega relatados e quais eventos estavam fora do escopo de eventos de dados ou de rede selecionado. Se a equipe encontrar uma lacuna, ela abre uma alteração controlada no registro, testa com um evento benigno e verifica a entrega. Isso é mais seguro do que tratar a ausência de resultados em uma consulta como prova de que a atividade nunca ocorreu.

Para investigações recorrentes, a equipe pode usar filtros de métricas do CloudWatch Logs para padrões bem definidos e alarmes para taxas que exigem atenção imediata. Um filtro só é tão bom quanto o formato e a seleção dos eventos. Valores de alta cardinalidade, como IDs de solicitação, geralmente pertencem às dimensões das consultas, não necessariamente às dimensões das métricas. Um caminho separado de retenção de logs brutos preserva o contexto quando uma métrica resumida aciona um alerta. Os alertas e o armazenamento de evidências devem ser projetados em conjunto, mas atendem a etapas diferentes da resposta.

:::predict O CloudTrail registra uma alteração de função após uma atividade de login incomum, mas a equipe de resposta não consegue confirmar o endpoint nem a aceitação pela aplicação. Que evidências devem ser correlacionadas?
Correlacione a identidade e a atividade de API do CloudTrail com os fluxos de rede dos VPC Flow Logs, a atividade de DNS dos logs de consulta do Route 53 Resolver, as solicitações processadas nos logs de acesso do balanceador de carga e a aceitação nos registros da aplicação. Deixe explícitos os limites de cada fonte; nenhum registro isolado comprova toda a sequência.
:::

:::warning Armadilhas comuns
- **Esperar que os logs de fluxo revelem conteúdo HTTP.** Use registros de acesso do serviço e da aplicação como evidência no nível da solicitação.
- **Habilitar apenas o CloudTrail.** Adicione fontes de rede e de workloads com base na arquitetura real e na questão de segurança.
- **Associar registros apenas com base em horários aproximados.** Prefira identificadores propagados e preserve o contexto dos carimbos de data e hora.
- **Presumir que os logs do Resolver cobrem todos os caminhos DNS.** Confirme qual resolvedor processa as consultas de cada workload.
- **Copiar todos os logs para todos os serviços de análise.** Selecione destinos de pesquisa e arquivo que atendam às necessidades operacionais.
- **Interpretar a ausência de resultados como prova de que não houve atividade.** Verifique a configuração, a integridade da entrega, os filtros, a retenção e a cobertura do período.
:::

:::exam-lens Foco no exame
- Selecione logs de VPC, transit gateway, DNS, borda e aplicação com base no caminho do tráfego.
- Explique o que os metadados de fluxo podem mostrar e o que não permitem determinar.
- Escolha entre análise interativa no CloudWatch Logs e análise arquivada com base no S3.
- Identifique análise sintática, normalização, carimbos de data e hora e identificadores de correlação como questões que envolvem várias fontes.
- Valide a configuração e a entrega dos logs antes de interpretar uma pesquisa sem resultados.
:::

## Resumo

- Cada fonte de logs responde a uma parte diferente da investigação.
- A topologia de rede e os caminhos dos resolvedores determinam quais logs de rede são relevantes.
- O CloudWatch Logs oferece pesquisa operacional centralizada; o S3 oferece padrões de análise durável.
- A correlação depende de identificadores confiáveis, do significado dos campos e da interpretação dos carimbos de data e hora.
- A integridade da entrega e da retenção deve fazer parte da análise das evidências.
- Uma consulta sem resultados não prova que não houve atividade até que a cobertura da fonte seja estabelecida.
