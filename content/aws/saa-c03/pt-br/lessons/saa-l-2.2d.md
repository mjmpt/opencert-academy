---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: pt-br
title: "Infraestrutura imutável, automação, cotas e monitoramento para confiabilidade"
summary: "Libere uma frota reproduzível e verifique a substituição, a capacidade da Região em espera e a saúde da aplicação."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ninguém consegue reproduzir a frota de checkout de produção
Engenheiros corrigiram três servidores de checkout separadamente e os deixaram com versões diferentes de bibliotecas. Uma liberação só volta atrás após duas horas porque a equipe precisa reconstruir versões antigas de pacotes. Em outro exercício, a Região em espera não consegue iniciar a frota de substituição planejada. A próxima mudança precisa comprovar implantação repetível, capacidade atingível em espera e um alarme de checkout que detecte impacto ao cliente.
:::

## Torne as instâncias substituíveis e registre a mudança

Crie uma Amazon Machine Image (AMI) a partir de uma receita versionada, teste-a e registre seu ID de imagem e manifesto de compilação. O EC2 Image Builder pode gerenciar a compilação. Para um grupo do Auto Scaling, aponte uma versão numerada de launch template para essa AMI. Separe configuração da aplicação e dados duráveis da imagem. Uma substituição deve descobrir as configurações corretas sem herdar uma edição local esquecida. Um launch template saudável anterior e sua AMI permitem reconstruir aquela liberação. Mudanças de esquema de banco precisam de plano próprio de reversão porque substituir instâncias não reverte transações nem esquemas.

Coloque rede, balanceador, grupo e alarmes no CloudFormation para que revisores comparem a pilha declarada com a solicitação de mudança. Use um change set para ver se um recurso será adicionado, modificado, removido ou substituído antes da atualização. Substituir um banco ou componente de rede exige checagem separada de indisponibilidade e dados. Um change set pré-visualiza mudanças; a atualização ainda pode falhar durante a execução. Acompanhe eventos de pilha e saúde da aplicação.

Use detecção de desvio (drift detection) para identificar propriedades compatíveis que divergem dos valores esperados. Defina explicitamente propriedades importantes e verifique a cobertura. `NOT_CHECKED` indica que a verificação não determinou a configuração atual daquele recurso. Pacotes do sistema operacional ficam em outra camada: compare a versão ou manifesto real com a imagem aprovada. Após correção manual de emergência, atualize a definição fonte e gere nova imagem.

## Defina uma condição de parada para substituição

Um instance refresh do EC2 Auto Scaling substitui instâncias em série. A configuração desejada pode fixar uma nova versão de launch template. Percentuais mínimo e máximo saudável determinam quanta capacidade o refresh mantém ou adiciona. O instance warmup dá tempo para o novo destino estabilizar antes de continuar. Escolha com base em registro, inicialização e carregamento de cache. Anexe um alarme significativo do CloudWatch e confirme dados recentes. A reversão automática exige configuração desejada compatível e versão suportada de launch template. O [procedimento de instance refresh](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html) descreve os pré-requisitos.

Por exemplo, com dez destinos onde nove aquecidos suportam o pico, um mínimo saudável de 90 representa nove de dez. Isso não deixa folga se outra instância falhar durante a mudança. Planeje janela de menor risco ou provisione margem antes. Confira o impacto do máximo saudável em lançamentos extras e IPs livres na sub-rede. Teste em um pequeno grupo com solicitação representativa antes de avançar.

Separe integridade de destino do ALB e alarme de negócio. A integridade de destino decide se um destino recebe novas solicitações. Um canário de checkout decide se um cliente externo conclui login, adiciona item de treinamento e grava o pedido. Um caminho de saúde verde com checkouts falhando indica dependência não exercitada pelo teste simples. Use identidade dedicada e dados isolados.

## Leia a cota aplicada na Região em espera

O [exemplo Service Quotas da AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html) usa `get-service-quota` com o código EC2 Standard On-Demand. Execute esta adaptação somente leitura na conta e Região de recuperação. A Região de treinamento é a Irlanda. Para outra categoria ou opção de compra, encontre o código adequado antes de consultar.

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

O exemplo abaixo ilustra um resultado projetado em ambiente isolado. A cota conta vCPUs. `Value` é a cota aplicada, enquanto o uso atual é medido separadamente.

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

Suponha que instâncias existentes consumam 40 vCPUs e o exercício exija oito instâncias adicionais de quatro vCPUs nessa categoria. O plano precisa de 32 vCPUs e restam 24: registre o déficit de oito vCPUs e adicione margem para picos de refresh. Um aumento aprovado eleva o limite permitido. Para capacidade EC2 garantida em AZ específica, avalie uma reserva de capacidade. Verifique também IPs livres, cotas do balanceador e capacidade das dependências.

Repita a verificação na mesma conta e Região imediatamente antes do exercício. O ambiente principal pode ter acumulado aumentos que não existem em um ambiente de recuperação mais novo. Se destinos antigos e novos rodarem juntos durante a liberação, inclua ambos no cálculo. Mantenha o ID de solicitação de aumento aberto até verificar o valor aplicado.

## Trabalhe do alarme até a dependência

* Use métricas e alarmes do Amazon CloudWatch para detectar aumento de erros de checkout, latência ou falta de transações bem-sucedidas, incluindo dimensões de serviço e Região.
* Use CloudWatch Logs Insights e rastreamento distribuído para achar a operação lenta. Nova instrumentação pode enviar traces ao AWS X-Ray com OpenTelemetry. Os SDKs e o daemon do X-Ray entraram em modo de manutenção em fevereiro de 2026, então use o caminho de migração documentado pela AWS.
* Use atividade de API do AWS CloudTrail e eventos de pilha do CloudFormation para achar mudanças perto do alarme. Use eventos do AWS Health para eventos de serviço ou mudanças agendadas.
* Para limitação de cota em tráfego normal, use backoff medido com jitter limitado ao prazo de negócio. Distribua solicitações independentes via fila quando couber processamento assíncrono.

Uma aplicação legada de servidor único ainda pode iniciar substituição a partir de imagem conhecida com grupo Auto Scaling de tamanho um. Instâncias EC2 compatíveis também contam com recuperação automática para falha de hardware subjacente. A AWS distingue recuperação automática simplificada da ação configurada no CloudWatch. Ambas tratam falha de instância; perder a AZ exige capacidade e dados em outro lugar. Meça separadamente tempo de alarme, tempo de substituição e primeiro checkout bem-sucedido.

No registro de liberação, guarde ID da imagem, versão do launch template, carimbos de data e hora e ID do pedido sintético. Teste a reversão com esse registro.

:::exam-lens Vincule cada ferramenta à evidência que ela produz
Use change set para inspecionar mudanças planejadas do CloudFormation, drift detection para comparar propriedades implantadas compatíveis e imagem repetível para substituir nós de aplicação. Verifique cota aplicada e uso real na Região de destino antes do exercício. Use métrica de fluxo de cliente para comprovar recuperação e traces ou eventos para explicar o tempo.
:::
