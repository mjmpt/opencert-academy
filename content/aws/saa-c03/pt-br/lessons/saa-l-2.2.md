---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: pt-br
title: "Fundamentos de alta disponibilidade: Regiões, zonas de disponibilidade, Route 53 e remoção de pontos únicos de falha"
summary: "Projete arquiteturas que sobrevivem a falhas de componentes e zonas de disponibilidade usando múltiplas AZs, balanceamento de carga, verificações de integridade e roteamento do Route 53."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Um portal de sinistros perdeu sua única zona de disponibilidade
Uma seguradora executa seu portal e banco de dados MySQL em uma única instância EC2. Uma falha de energia tira o portal do ar por cinco horas. O ticket de mudança pede que os clientes continuem enviando sinistros se uma única zona de disponibilidade falhar. O negócio visa 99,95 por cento de disponibilidade anual. Os analistas também precisam saber claramente se um sinistro enviado próximo a uma falha foi registrado.
:::

## Acompanhe o sinistro do navegador ao armazenamento durável

Uma Região contém várias zonas de disponibilidade (AZs). Uma instância EC2 e um volume EBS de AZ única ficam cada um em uma única AZ. Uma sub-rede pertence a uma AZ, então escolher duas sub-redes na mesma AZ fornece apenas duas faixas de rede no mesmo limite de falha. Um Application Load Balancer (ALB) e um grupo do EC2 Auto Scaling podem abranger sub-redes em AZs diferentes. No caminho de dados, uma implantação de instância RDS Multi-AZ fornece uma espera em outra AZ. Use o endpoint do banco em vez de salvar o endereço atual da instância. Mantenha uploads em uma classe do S3 que armazene dados com redundância entre AZs. Para serviços autogerenciados que dependem de armazenamento em bloco, o EBS também oferece volumes Multi-AZ em configurações compatíveis. Planeje recuperação de computação e aplicação separadamente do failover do volume.

O portal precisa sobreviver no nível de um sinistro, incluindo envio de documento e registro correspondente no banco. Um cliente que perde a resposta HTTP após o commit pode tentar novamente. Um ID de envio gerado pelo cliente permite buscar a primeira tentativa em vez de abrir duplicata. O estado da sessão também precisa sobreviver à troca de destino. Se um navegador reconectar a qualquer instância, ela precisa encontrar a sessão em armazenamento compartilhado ou validá-la pela solicitação do cliente.

Procure dependências fora do caminho óbvio do navegador ao banco. O portal pode precisar chamar um serviço externo de verificação de endereço. Com NAT gateways públicos zonais, dê a cada AZ seu próprio gateway e rota local. Como alternativa, quando o Regional NAT gateway se encaixa, um único ID regional fornece saída entre AZs. No modo automático, o gateway se expande às AZs com carga presente. O [guia do usuário da VPC](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html) explica ambos os modos e layouts de roteamento. Teste chamadas de saída em cada sub-rede sobrevivente considerando listas de permissões posteriores.

## Reserve capacidade antes da falha

Suponha que testes de carga mostrem pico de 180 solicitações por segundo e capacidade segura de 90 solicitações por segundo por AZ em três AZs. A frota normalmente atende 60 por segundo por AZ. Se uma AZ parar, as duas AZs saudáveis atendem 90 cada, cobrindo o pico exatamente sob essas premissas. Adicione margem para tráfego desigual, implantação simultânea e contenção de conexões no banco. Busque continuar atendendo com a capacidade saudável existente enquanto a AZ afetada deixa de contribuir. Iniciar nova instância pode demorar mais do que a aplicação tolera.

Com 99,95 por cento de disponibilidade anual, o orçamento ilustrativo é cerca de 4 horas e 23 minutos em um ano de 365 dias. O incidente de cinco horas já o excede. Um cálculo aproximado para dependências independentes em série (99,99 por cento web e 99,95 por cento banco) dá cerca de 99,94 por cento no geral. Isso mostra por que melhorar uma camada que raramente falha traz pouco efeito se a recuperação mais lenta é o banco. Um SLA de produto é medido sob seus próprios termos. Para acompanhar o portal, conte transações bem-sucedidas de sinistro em sonda externa e telemetria de produção.

:::predict Uma frota de três AZs precisa de 180 req/s no pico. Cada AZ suporta 75. Ela pode perder uma AZ no pico?
As duas AZs sobreviventes suportam juntas 150 solicitações por segundo. Aumente a capacidade pré-provisionada por AZ, reduza a carga de pico ou permita um modo degradado definido que coloque a demanda dentro da capacidade.
:::

## Inspecione o grupo de destino durante a mudança

Adapte o primeiro [exemplo target-health da AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples) para um listener de sinistros em ambiente isolado. O comando é somente leitura. Substitua o ARN do grupo de destino e use sua Região. Conta e identificadores são ilustrativos.

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

A saída simulada abaixo projeta ID de destino, estado e motivo conforme o esquema. Destinos saudáveis não têm código de motivo. O segundo destino retornou código fora do seletor de sucesso configurado.

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

Se todos os destinos recém-implantados retornarem redirecionamento no caminho de integridade, verifique porta, caminho e códigos aceitos. Confirme que o caminho testa prontidão real. Sonde a transação completa separadamente para que falhas de banco continuem visíveis. Se todos os destinos de um grupo estiverem não saudáveis nas AZs habilitadas, o ALB pode abrir em modo fail open e rotear para eles. Ver solicitações chegando em destino não saudável durante falha geral é portanto possível. Diagnostique os códigos em vez de ampliar o seletor apenas para deixar o painel verde.

## Escolha uma decisão DNS para cada endpoint

Verificações de destino respondem se um ALB deve enviar solicitações a um backend específico. O Route 53 seleciona a resposta DNS. Quando um alias do Route 53 aponta para um ALB com `EvaluateTargetHealth`, cada grupo de destino associado com destinos registrados precisa ter um destino saudável, e um grupo associado sem destinos é considerado não saudável. Antes de anexar um grupo em um rollout, revise o efeito no alias de qualquer grupo vazio. Para um par de failover, mantenha um secundário saudável e teste sua integridade separadamente dos destinos individuais do ALB.

Um resolvedor recursivo pode continuar devolvendo resposta em cache após o Route 53 mudar a escolha. A aplicação também precisa tratar novas tentativas e conexões existentes. Meça tanto com o resolvedor normal quanto com nova consulta DNS durante o exercício. Um endpoint de manutenção deve informar se sinistros podem ser aceitos. Uma página saudável reduz confusão em queda regional, enquanto atender à meta exige pilha de recuperação funcional.

| Requisito DNS | Política Route 53 | Decisão operacional |
|---|---|---|
| Usar endpoint de backup quando o primário ficar não saudável | Failover | Verifique o comportamento na falha primária, inclusive se o secundário também falhar |
| Deslocar parte das respostas DNS durante uma mudança | Weighted | Confirme taxas reais porque o cache DNS separa pesos de volume |
| Preferir a Região com menor latência para o usuário | Latency | Implante pilhas prontas nas Regiões candidatas |
| Mapear usuários a um endpoint por localização geográfica | Geolocation | Forneça registro padrão para locais sem correspondência específica |

## Execute o teste de aceitação de uma AZ

Use um exercício aprovado em ambiente isolado para tirar de serviço os destinos de uma AZ. Registre destinos saudáveis por AZ, taxa de sucesso dos sinistros, tempo de recuperação e IDs de teste. Compare resultados de upload e banco para cada sinistro aceito. Inclua uma chamada de saída para detectar dependências de rota esquecidas. Depois restaure a AZ e confirme o retorno da capacidade saudável antes da próxima falha. Recuperação regional exige exercício separado.

:::exam-lens Ajuste o limite de implantação à interrupção
Várias instâncias em uma AZ melhoram a redundância de instância. Sobreviver à perda de uma AZ exige capacidade pronta e caminho de dados sobrevivente em outra AZ. A integridade do ALB controla a seleção de destinos, enquanto a do Route 53 controla a seleção DNS. Escolha a política e o mecanismo adequados à falha descrita.
:::
