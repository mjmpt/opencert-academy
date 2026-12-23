---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: pt-br
title: "Escalonamento e balanceamento de carga: Auto Scaling, tipos de ELB e estratégias"
summary: "Escolha um sinal de escalonamento e um balanceador de carga, e verifique se a nova capacidade chega antes de a venda de ingressos precisar dela."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A demanda de ingressos chega antes de os novos servidores estarem prontos
Um site de venda de ingressos para shows para de responder no início de uma venda. Sua única instância EC2 está saturada. O ticket de liberação pede várias instâncias e capacidade suficiente antes de os clientes chegarem. A mesma empresa também executa um serviço de jogos TCP cujos parceiros precisam de endereços fixos. As equipes devem escolher um balanceador para cada carga e testar o escalonamento em relação aos tempos de chegada.
:::

## Escale onde uma nova cópia possa aceitar trabalho

Aumentar o tamanho de uma instância dá mais CPU ou memória a um servidor. Isso ajuda cargas que exigem um único processo ou mais memória, mas mantém a instância como um único limite de falha. Uma camada web sem estado pode escalar horizontalmente adicionando destinos em diferentes AZs. Guarde sessões ou outro estado em serviços compartilhados se um usuário precisar mudar entre destinos. Verifique sistemas posteriores antes de elevar o tamanho máximo da frota. Mais instâncias web geram mais conexões simultâneas ao banco e chamadas ao serviço de estoque de ingressos.

Um grupo do EC2 Auto Scaling gerencia a contagem de instâncias entre suas capacidades mínima e máxima. Ele tenta atingir a capacidade desejada usando as sub-redes e a configuração de inicialização selecionadas. Use um modelo de inicialização (launch template) para definir AMI, tipo de instância e configuração. Anexe um grupo de destino para registrar instâncias no balanceador e ative verificações de integridade adicionais apropriadas se o grupo precisar substituir instâncias que falhem nas verificações do ELB. Definir a capacidade desejada como doze é um pedido para levar a frota até lá. Iniciar e preparar instâncias leva tempo, e a AWS pode enfrentar restrições como capacidade, cotas e falta de endereços na sub-rede.

| Necessidade | Política ou ação | O que medir |
|---|---|---|
| Manter tráfego por destino próximo a um nível testado | Target tracking | Solicitações por destino e sucesso das solicitações conforme chegam destinos |
| Adicionar mais capacidade para violações maiores de alarme | Step scaling | Limites de alarme, tamanhos de ajuste e tempo de recuperação |
| Começar a preparar uma venda em horário conhecido | Scheduled scaling | Destinos prontos antes da chegada dos clientes |
| Preparar um padrão recorrente baseado em histórico | Predictive scaling | Qualidade da previsão, com controles dinâmicos para demanda inesperada |

## Combine o balanceador de carga com o tráfego

Use um Application Load Balancer para um checkout HTTP que roteia solicitações por hostname ou caminho. Ele pode encaminhar checkout e estoque para grupos de destino diferentes. Use um Network Load Balancer para o tráfego TCP de jogos que exige endereços estáveis. Um NLB voltado para a internet pode usar um Elastic IP por AZ habilitada. Para um dispositivo de rede virtual que exige integração com Gateway Load Balancer, avalie o GWLB separadamente. O Classic Load Balancer é uma opção legada para implantações existentes.

O balanceamento entre zonas (cross-zone load balancing) altera quais destinos cada nó do balanceador pode escolher. Quando desativado, o nó seleciona apenas destinos registrados na sua AZ. O ALB ativa o balanceamento entre zonas no nível do balanceador, com ajustes de grupo de destino que podem substituí-lo em grupos aplicáveis. No NLB, inspecione a configuração e garanta disponibilidade e capacidade em cada AZ habilitada. Nos dois projetos, teste a falha de uma AZ no nível de tráfego que os destinos restantes precisam suportar. Use o nome DNS normal do serviço para incluir DNS e cache.

## Aplique uma política de contagem de solicitações em um grupo de treinamento

O exemplo 3 do [guia de políticas de escalonamento da AWS CLI](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html) usa `ALBRequestCountPerTarget` e desativa a redução (scale-in) para essa política. Esta adaptação usa um alvo de treinamento de 500 solicitações por minuto por destino. Faça um teste de carga para definir o valor adequado à aplicação real. Salve o JSON como `ticket-target-tracking.json` e substitua as partes de exemplo em `ResourceLabel` pelos sufixos ARN correspondentes da mesma associação ALB existente.

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

O comando a seguir cria ou atualiza a política em um ambiente isolado. Use um grupo que já tenha o grupo de destino anexado. Mantenha um registro de limpeza ou reversão se o grupo for compartilhado.

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

`ResourceLabel` identifica o balanceador e seu grupo de destino. Uma contagem total de solicitações não cai apenas porque o grupo dobrou de tamanho. Solicitações por destino caem quando o grupo adiciona destinos enquanto a demanda total permanece igual, tornando a métrica adequada ao target tracking quando o trabalho por solicitação é razoavelmente uniforme. Se poucas solicitações forem caras e fizerem buscas pesadas de assentos, compare a correlação das métricas com a latência antes de escolher. Para processos de fila, a idade da tarefa mais antiga mede a espera do usuário enquanto o backlog por processo ativo reflete a pressão de escalonamento.

Compare o valor alvo com uma estimativa de capacidade. Com chegada constante de 6.000 solicitações por minuto e doze destinos íntegros com carga igual, a média é 500 solicitações por minuto por destino. Se três destinos ficarem indisponíveis, os nove restantes recebem cerca de 667 solicitações por minuto cada sob as mesmas suposições simplificadoras. Doze cobre o caso médio normal. Se for preciso sobreviver à falha simultânea de três destinos mantendo os sobreviventes perto de 500, provisione ao menos quinze antes da falha. Confira a estimativa frente à distribuição observada entre AZs e à latência dos endpoints mais ocupados.

## Meça a prontidão antes e depois do pico

Este passo a passo é um ensaio ilustrativo de venda baseado em target tracking e escalonamento agendado do EC2 Auto Scaling. Ele mostra uma mudança de capacidade pré-venda seguida da resposta à demanda real.

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "Chegue ao horário de venda com destinos prontos",
  "caption": "Linha do tempo simulada usando os guias de escalonamento agendado e target tracking do AWS Auto Scaling.",
  "trademark": "Amazon EC2 e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "nodes": [
    {"id": "schedule", "label": "Agendar", "sub": "08:30 UTC"},
    {"id": "ready", "label": "Verificar destinos íntegros", "sub": "08:37 UTC"},
    {"id": "sale", "label": "Início das vendas", "sub": "09:00 UTC"},
    {"id": "drain", "label": "Drenar após a venda", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "Aumente a capacidade planejada", "note": "A ação agendada eleva a capacidade mínima e desejada antes do pico conhecido.", "activeNodes": ["schedule"]},
    {"label": "Verifique a prontidão de tráfego", "note": "A equipe confirma que os destinos aquecidos atendem um checkout sintético e confere a capacidade entre AZs.", "activeNodes": ["ready"]},
    {"label": "Acompanhe a demanda real", "note": "A métrica de solicitações pode acionar escala adicional para fora até o limite configurado do grupo.", "activeNodes": ["sale"]},
    {"label": "Restaure a linha de base com cuidado", "note": "A política de exemplo apenas escala para fora. Reduza o piso agendado e use a redução planejada após a demanda cair.", "activeNodes": ["drain"]}
  ]
}
```

Um destino pode passar na verificação de integridade antes de concluir todas as tarefas de inicialização. Meça o tempo desde a inicialização até desempenho estável e defina o default instance warmup de acordo. Períodos de carência e aquecimento tratam preocupações diferentes. O período de carência protege uma nova instância contra substituição prematura ao entrar em serviço. O aquecimento afeta como o escalonamento dinâmico incorpora novas instâncias e pode evitar redução prematura. Confirme que os destinos ficam íntegros e que o checkout respeita o orçamento de latência durante a transição.

Ao fim do pico, verifique se o plano de scale-in preserva o trabalho ativo. Um atraso de cancelamento de registro no grupo de destino dá tempo para o tráfego em andamento concluir. Verifique conexões longas e operações em segundo plano do servidor. Como a política de exemplo desativa o scale-in, a equipe precisa de um plano separado de redução após o evento. Reduzir o mínimo depois permite a redução, mas não força sozinho a frota atual a voltar a esse mínimo. Registre quem ou o que definirá a nova capacidade desejada e acompanhe as verificações pós-venda.

No registro do ensaio, inclua a capacidade desejada solicitada, a contagem de destinos íntegros registrados e o resultado de uma transação concluída de ingresso. Essas observações distinguem inicialização atrasada de destino com falha e de serviço posterior de estoque saturado. Capture-as nos mesmos carimbos de data e hora durante o scale-out e após a redução planejada. Altere uma configuração por vez para que a próxima execução mostre se houve melhora na prontidão ou na resposta ao cliente.

:::exam-lens Escolha sinal de escalonamento, modelo de tempo e protocolo
Um agendamento prepara um evento conhecido. Target tracking ajusta à demanda observada por unidade de capacidade. Escolha ALB para roteamento HTTP e NLB para o requisito TCP com endereços estáticos indicado. Verifique destinos utilizáveis, capacidade sobrevivente entre AZs e uma solicitação de cliente concluída antes de decidir que o projeto resolveu o incidente.
:::
