---
id: saa-l-2.1d
exam: saa-c03
lang: pt-br
title: "Escalonamento e balanceamento de carga: Auto Scaling, tipos de ELB e estratégias de escalonamento"
summary: "Escolha o escalonamento horizontal ou vertical, configure políticas do Auto Scaling e escolha o tipo certo de Elastic Load Balancing."
---

## Cenário

Uma aplicação de venda de ingressos roda em uma única instância EC2 grande. Durante as vendas, a CPU chega a 100% e o site trava. Um engenheiro propõe comprar uma instância ainda maior. A arquiteta propõe várias instâncias menores atrás de um balanceador de carga, que se adicionam quando a carga sobe e saem quando ela cai, sem que nenhum cliente veja uma página de erro. Um segundo requisito: um serviço de jogos em tempo real, na mesma plataforma, precisa de um balanceador de carga que suporte milhões de conexões TCP com endereços IP estáticos.

## O que você precisa saber

### Escalonamento vertical e horizontal

O **escalonamento vertical** (scale up) significa uma instância maior: mais CPU, memória ou armazenamento. É simples, mas tem um limite máximo, exige parar e iniciar a instância para a maioria das mudanças e deixa um único ponto de falha. O **escalonamento horizontal** (scale out) adiciona mais cópias de um componente atrás de um balanceador de carga. Ele não tem praticamente teto, melhora a disponibilidade entre AZs e funciona melhor em camadas sem estado. Os bancos de dados são a exceção habitual: eles escalam primeiro para cima e, depois, para os lados, com réplicas de leitura, sharding ou motores distribuídos.

### Amazon EC2 Auto Scaling

Um **grupo do Auto Scaling** (ASG) mantém uma frota de instâncias EC2 entre um tamanho mínimo e um máximo, em torno de uma capacidade desejada. Ele substitui instâncias não saudáveis, distribui-as pelas sub-redes (AZs) que você escolher e as registra nos grupos de destino dos balanceadores de carga. Ele lança instâncias a partir de um **modelo de execução** (launch template), que define a AMI, o tipo de instância, os grupos de segurança e os dados de usuário (user data). Uma política de instâncias mistas combina capacidade On-Demand e Spot e vários tipos de instância.

Políticas de escalonamento:

| Política | Como funciona | Uso |
|---|---|---|
| Rastreamento de alvo (target tracking) | Mantém uma métrica perto de um alvo, como 50% de CPU média ou 1.000 requisições por alvo | A escolha padrão, a mais simples de operar |
| Escalonamento por etapas (step scaling) | Adiciona ou remove capacidade em etapas, conforme o tamanho do alarme | Controle fino das reações |
| Escalonamento simples (simple scaling) | Um ajuste por alarme, com período de espera (cooldown) | Legado, use as outras |
| Escalonamento programado (scheduled scaling) | Muda a capacidade em horários definidos | Picos previsíveis, como uma segunda-feira de manhã |
| Escalonamento preditivo (predictive scaling) | Usa aprendizado de máquina sobre o histórico para escalar antes da demanda | Ciclos diários ou semanais regulares |

Configurações úteis: **verificações de integridade** (status da EC2 por padrão, verificações do ELB quando o grupo fica atrás de um balanceador de carga), tempo de **aquecimento** (warm-up) para que uma instância nova não conte nas métricas antes de estar pronta, períodos de **espera** (cooldown), **atualização de instâncias** (instance refresh) para a substituição contínua após uma mudança de AMI, **ganchos de ciclo de vida** (lifecycle hooks) para executar ações na inicialização ou no encerramento, e **pools aquecidos** (warm pools) de instâncias pré-inicializadas para escalar para cima mais rápido. Boas métricas de escalonamento são a utilização de CPU, o número de requisições por alvo (`ALBRequestCountPerTarget`) e, para trabalhadores de fila, o backlog por instância com base na profundidade da fila SQS.

Outros serviços escalam com o **Application Auto Scaling**: serviços do ECS, capacidade do DynamoDB, réplicas do Aurora, concorrência provisionada do Lambda e outros.

### Elastic Load Balancing

O Elastic Load Balancing distribui o tráfego entre alvos em várias AZs e verifica a integridade deles. Existem quatro tipos.

| Tipo | Camada | Pontos fortes | Uso típico |
|---|---|---|---|
| Application Load Balancer (ALB) | 7 (HTTP, HTTPS, gRPC) | Roteamento por caminho e host, regras de cabeçalho e de consulta, redirecionamentos, autenticação com Cognito ou OIDC, WebSockets, alvos Lambda, WAF | Aplicações web, microsserviços, contêineres |
| Network Load Balancer (NLB) | 4 (TCP, UDP, TLS) | Taxa de transferência muito alta e baixa latência, um IP estático ou Elastic IP por AZ, preserva o IP do cliente, PrivateLink | Jogos, IoT, protocolos que não são HTTP, IPs fixos |
| Gateway Load Balancer (GWLB) | 3 (pacotes IP, GENEVE) | Inserção transparente de appliances virtuais de terceiros, como firewalls e inspeção | Appliances de segurança |
| Classic Load Balancer | 4 e 7 | Legado | Somente cargas de trabalho existentes |

Recursos comuns à família: **balanceamento entre zonas** (ativo por padrão no ALB, opcional no NLB, com possíveis cobranças de transferência de dados), **dreno de conexões** (atraso de desregistro) para terminar as requisições em andamento, **sessões fixas** (sticky sessions) com cookies (use somente quando o estado não puder ser externalizado), terminação TLS com certificados do ACM e **verificações de integridade** no nível do grupo de destino.

### Princípios de escalonamento que fazem a diferença

- Mantenha os servidores de aplicação **sem estado**. Coloque as sessões no ElastiCache ou no DynamoDB, e os arquivos no S3 ou no EFS.
- Escale com base em uma métrica que reflita o gargalo real.
- Distribua em pelo menos duas AZs. Configure o ASG para usar sub-redes em cada uma.
- Teste a redução de escala (scale in) com o mesmo cuidado que a ampliação. O encerramento precisa ser gracioso.
- Lembre-se dos limites a jusante: bancos de dados e APIs de terceiros também precisam de proteção contra uma frota que cresce.

## Como funciona na prática

Para a aplicação de ingressos:

1. Crie um modelo de execução a partir de uma AMI de referência (golden AMI), com a aplicação instalada e um script de dados de usuário que a inicie.
2. Crie um ALB em três sub-redes públicas, com um listener HTTPS, um certificado do ACM e um grupo de destino com verificação de integridade em `/health`.
3. Crie um ASG em três sub-redes privadas: mínimo 3, desejado 3, máximo 30, anexado ao grupo de destino, usando verificações de integridade do ELB.
4. Adicione uma política de rastreamento de alvo com CPU média de 50% e outra com `ALBRequestCountPerTarget` de 500.
5. Adicione uma ação programada que eleve o mínimo para 12, trinta minutos antes do horário conhecido da venda.
6. Crie um NLB com Elastic IPs para o serviço de jogos, um listener TCP na porta do jogo e um grupo de destino de servidores de jogo.

```bash
aws autoscaling put-scaling-policy --auto-scaling-group-name tickets-asg \
  --policy-name cpu50 --policy-type TargetTrackingScaling \
  --target-tracking-configuration '{"PredefinedMetricSpecification":{"PredefinedMetricType":"ASGAverageCPUUtilization"},"TargetValue":50.0}'

aws autoscaling put-scheduled-update-group-action --auto-scaling-group-name tickets-asg \
  --scheduled-action-name onsale --start-time 2026-12-01T08:30:00Z --min-size 12
```

Durante um pico, a contagem de requisições do ALB sobe, o rastreamento de alvo adiciona instâncias, elas passam na verificação de integridade após o aquecimento e começam a receber tráfego. Quando o pico termina, a redução de escala remove as instâncias após o atraso de desregistro.

## Armadilhas comuns

- **Escalar pela métrica errada.** A CPU não significa nada para uma camada limitada por E/S ou por fila. Use o número de requisições ou o backlog da fila.
- **Usar sessões fixas como estratégia de estado.** A perda de uma instância derruba as sessões, e a carga fica desigual.
- **Usar um ALB quando são necessários IPs estáticos.** Os IPs do ALB mudam. Use o NLB (ou o Global Accelerator na frente).
- **Uma única AZ no ASG.** A falha de uma AZ elimina toda a capacidade.
- **Redução de escala agressiva.** Períodos de espera curtos causam oscilação. Use rastreamento de alvo e um aquecimento sensato.
- **Sem aquecimento de instância nem período de tolerância de integridade.** Instâncias novas são marcadas como não saudáveis e substituídas em loop.

## Foco do exame

- Escolha o escalonamento horizontal para camadas sem estado e saiba onde o vertical ainda se aplica.
- Selecione a política certa: rastreamento de alvo, por etapas, programada ou preditiva.
- Associe o tipo de balanceador de carga ao requisito: roteamento na camada 7, TCP com IPs estáticos, inserção de appliances.
- Combine ASG, verificações de integridade do ELB e várias AZs para disponibilidade.
- Escale os trabalhadores pela profundidade da fila e mantenha as camadas sem estado.

## Resumo

- Escale horizontalmente as camadas sem estado e escale verticalmente os bancos até precisar de réplicas ou sharding.
- Grupos do Auto Scaling mantêm a capacidade entre um mínimo e um máximo, em várias AZs, a partir de um modelo de execução.
- O rastreamento de alvo é a política padrão. Escalonamento programado e preditivo tratam padrões conhecidos.
- O ALB roteia na camada 7, o NLB na camada 4 com IPs estáticos, e o GWLB insere appliances.
- Use verificações de integridade do ELB, aquecimento e dreno de conexões.
- Escolha métricas de escalonamento que reflitam o gargalo real.
