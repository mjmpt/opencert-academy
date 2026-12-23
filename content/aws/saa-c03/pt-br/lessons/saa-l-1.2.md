---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: pt-br
title: "Projeto seguro de VPC: sub-redes, grupos de segurança, ACLs de rede, NAT e endpoints"
summary: "Projete uma VPC de três camadas e verifique os caminhos de comunicação aprovados separadamente dos caminhos de rede que devem permanecer bloqueados."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Uma aplicação de relatórios migra para sub-redes privadas
Um varejista substitui um único servidor por um Application Load Balancer público, destinos de aplicação privados e uma camada isolada de PostgreSQL. O ticket de mudança permite que clientes acessem apenas o balanceador de carga. Os destinos de aplicação precisam alcançar o banco de dados e o S3. Um operador deve provar que o fluxo aprovado funciona e que o acesso direto aos recursos privados de aplicação e banco de dados permanece restrito.
:::

## Defina os caminhos de rede esperados antes de escrever regras

Crie sub-redes separadas para o balanceador de carga, a aplicação e o banco de dados nas AZs necessárias para a meta de disponibilidade. Uma sub-rede pública tem uma rota para um internet gateway para tráfego de internet. O acesso à internet também depende de endereçamento e regras de rede. Coloque lá apenas recursos que precisem desse caminho público. Destinos de aplicação podem usar endereços IP privados atrás do ALB. Uma sub-rede de banco de dados pode usar uma tabela de rotas isolada quando precisar de conectividade interna da VPC e nenhum caminho geral para a internet.

| Origem | Destino | O que o projeto permite |
|---|---|---|
| Clientes | Listener público do ALB | O ponto de entrada HTTPS da aplicação |
| ALB | Destinos de aplicação | O tráfego esperado da aplicação e de verificação de integridade |
| Destinos de aplicação | Endpoint PostgreSQL | O listener do banco de dados vindo da camada de aplicação aprovada |
| Destinos de aplicação | S3 | Operações de objeto necessárias pelo endpoint pretendido e com função restrita |
| Operador de relatórios | Interface administrativa | Um método de acesso aprovado com permissões de curta duração e auditadas |

Use security groups para descrever o tráfego esperado entre camadas. Um security group de banco de dados pode permitir o listener PostgreSQL necessário vindo do security group atribuído à aplicação. Isso elimina a necessidade de atualizar a regra do banco toda vez que instâncias em sub-redes privadas mudam. Verifique o protocolo e a porta do serviço no ticket antes de adicionar a regra. Revise também as regras de saída na origem. Quando o tráfego é permitido, o rastreamento de conexão do security group permite o tráfego de resposta correspondente. Em uma network ACL de sub-rede, o tráfego de retorno ainda precisa de regras na direção apropriada porque a ACL não mantém estado.

## Mantenha distintos os papéis de sub-rede e de recurso

Uma network ACL avalia regras ordenadas no limite da sub-rede. Use números de regra menores para casos que devem ser avaliados antes e verifique a primeira regra correspondente em ambas as direções. A resposta a uma conexão de cliente usa portas diferentes da porta de escuta do serviço. Se você usar ACLs personalizadas, leve em conta o caminho de resposta esperado pelos clientes. Um security group combina as regras de permissão aplicáveis ao recurso e rastreia o tráfego correspondente. O projeto pode usar ambos, com uma política de sub-rede consistente e permissões precisas de recurso entre grupos.

Suponha que a aplicação consiga abrir uma conexão com o banco de dados de uma AZ, mas não de outra. Compare os security groups de origem, ACLs de sub-rede e associações de rota nas duas AZs. Verifique quem é dono do endpoint do banco e qual sub-rede hospeda o gravador atual. Se a negação vier de uma lista de permissões documentada do banco, atualize apenas o grupo de aplicação ou a política de sub-rede pretendida. Ampliar todas as regras de entrada pode fazer a solicitação funcionar enquanto expõe serviços não relacionados. Preserve um registro claro do caminho específico que precisou de correção.

## Escolha um caminho privado de serviço ou saída controlada

Um gateway endpoint pode rotear tráfego de uma VPC para serviços compatíveis, como S3 e DynamoDB, sem exigir um NAT gateway para esse tráfego. Associe-o às tabelas de rotas de sub-rede relevantes e confirme que o processo usa a Região e o endpoint de serviço aplicáveis. A carga de trabalho ainda precisa de permissões do IAM e de recurso. Use um interface endpoint quando esse for o método de acesso privado compatível para outro serviço. Confirme as interfaces de rede do endpoint, comportamento DNS, chamadores permitidos e qualquer política de endpoint aplicável. Uma rede conectada não prova permissão para ler um objeto.

Para conexões IPv4 de saída para a internet, avalie um projeto de NAT gateway zonal ou um Regional NAT gateway elegível. Garanta que as AZs sobreviventes mantenham um caminho de saída aprovado durante uma falha. Uma instância privada pode então iniciar tráfego para um serviço externo aprovado sem exigir um endereço público de entrada. Para uma carga de trabalho que precise apenas de acesso IPv6 de saída, revise o roteamento de egress-only internet gateway para sua sub-rede IPv6 e regras de rede. Um banco de dados sem dependência de internet pode permanecer isolado. Dê a cada camada de aplicação a saída específica necessária e verifique serviços dependentes em vez de adicionar automaticamente uma rota padrão ampla.

## Inspecione um resultado aprovado do Reachability Analyzer

O [exemplo do Reachability Analyzer na AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples) distingue uma análise concluída com sucesso de um caminho alcançável. Seu exemplo usa `ENI_SG_RULES_MISMATCH` quando as regras do security group selecionado não permitem a porta especificada. A adaptação somente leitura a seguir consulta uma análise para um caminho isolado, como uma interface de aplicação de teste até uma interface de banco de dados de treinamento. Substitua o ID de análise ilustrativo. Use a Região em que a análise foi executada.

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

Esta projeção ilustrativa mostra que a análise terminou e seu caminho modelado ficou bloqueado. Ela não mostra o estado do listener do banco nem o resultado de uma consulta SQL autenticada.

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

Dê sequência inspecionando o security group afetado e comparando-o com o ticket. O Reachability Analyzer modela o caminho configurado. Execute uma verificação separada da aplicação a partir do destino de teste aprovado após a mudança de política. Uma conexão bem-sucedida precisa tanto de um caminho de rede quanto de um serviço operacional e autorizado. Registre qual origem e destino foram analisados, o protocolo escolhido e o resultado de uma conexão normal da aplicação. Use um segundo teste negativo aprovado para confirmar que a sub-rede pública não pode abrir uma sessão direta de banco de dados. Teste ambos preservando o limite de falha esperado.

:::exam-lens Distinga roteamento, filtragem de tráfego e acesso de aplicação
Tabelas de rotas escolhem um próximo salto. Security groups e network ACLs controlam tráfego em escopos diferentes e tratam tráfego de retorno de forma distinta. Caminhos de endpoint e políticas do IAM abordam decisões separadas sobre como alcançar um serviço e o que um principal pode fazer ao chegar lá.
:::

## Teste o caminho de retorno durante o ensaio

Registre origem, destino, protocolo e porta de destino para cada teste positivo. Inclua o caminho de resposta do cliente na revisão dos controles de sub-rede sem estado. Um fluxo de ida saudável com uma resposta descartada parece um serviço inacessível para o cliente. Um endpoint privado e uma aplicação em execução podem existir enquanto um controle de sub-rede ainda impede que a solicitação esperada funcione.

Teste a conexão da instância de aplicação selecionada após a análise de configuração. Verifique se a negociação TLS tem sucesso com o hostname de serviço pretendido e se a aplicação recebe a resposta esperada de uma solicitação de treinamento permitida. Se a aplicação vir um erro de autorização, verifique a identidade e as políticas de endpoint. Se ocorrer tempo limite esgotado, revise a resolução DNS e o caminho de rede registrado para aquela origem. Mantenha um teste da rota bloqueada da borda até o banco de dados no registro de mudança.

Para a implantação, altere uma camada por vez e mantenha as regras revisadas anteriores disponíveis. Verifique as solicitações e a integridade dos destinos do balanceador após cada mudança. Uma configuração que funciona em uma AZ ainda pode falhar quando outra AZ com associação de sub-rede diferente atende à solicitação.
