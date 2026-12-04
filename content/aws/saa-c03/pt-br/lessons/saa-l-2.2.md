---
id: saa-l-2.2
exam: saa-c03
lang: pt-br
title: "Fundamentos de alta disponibilidade: Regiões, Zonas de Disponibilidade, Route 53 e eliminação de pontos únicos de falha"
summary: "Projete arquiteturas que sobrevivam à falha de componentes e de Zonas de Disponibilidade, usando várias AZs, balanceamento de carga, verificações de integridade e roteamento do Route 53."
---

## Cenário

Uma seguradora regional roda seu portal de sinistros em uma única instância EC2, com um banco MySQL local em uma única Zona de Disponibilidade. No mês passado, a AZ teve um evento de energia, e o portal ficou fora do ar por cinco horas. Agora o negócio define uma meta de 99,95% de disponibilidade para o portal e pede que você liste cada ponto único de falha e os elimine do projeto, sem migrar para uma segunda nuvem.

## O que você precisa saber

### Disponibilidade e tolerância a falhas

A **disponibilidade** é a parcela do tempo em que um sistema está funcionando. Costuma ser expressa em porcentagem: 99,9% permite cerca de 8,8 horas de indisponibilidade por ano, 99,95% cerca de 4,4 horas, e 99,99% cerca de 53 minutos. A **alta disponibilidade (HA)** significa que o sistema continua funcionando, talvez com uma interrupção breve, quando um componente falha. A **tolerância a falhas** vai além: o sistema continua sem interrupção e sem perda de dados, normalmente a um custo maior. A **resiliência** inclui recuperar-se de falhas e de desastres. A disponibilidade esperada de um sistema formado por componentes em série é o produto das disponibilidades deles, então cada dependência extra no caminho da requisição reduz a disponibilidade total. Componentes redundantes em paralelo a aumentam.

### Infraestrutura global da AWS

Uma **Região** é uma área geográfica com várias **Zonas de Disponibilidade (AZs)** isoladas. Uma AZ é um ou mais data centers com energia, refrigeração e redes independentes, conectados às outras AZs da Região por enlaces de baixa latência. A maioria dos projetos distribui uma carga de trabalho em pelo menos duas AZs de uma Região, e entre Regiões somente quando o negócio exige recuperação de desastres regional ou latência global. As **Local Zones** e as **Wavelength Zones** levam a infraestrutura para cidades e redes de telecomunicações. Alguns serviços são zonais (uma instância EC2, um volume EBS, uma sub-rede, um gateway NAT), alguns são regionais por natureza e distribuem-se pelas AZs automaticamente (S3, DynamoDB, SQS, Lambda, ELB), e alguns são globais (IAM, Route 53, CloudFront).

### Pontos únicos de falha a procurar

| Componente | Projeto frágil | Projeto resiliente |
|---|---|---|
| Computação | Uma instância | ASG em 2 ou mais AZs, atrás de um balanceador de carga |
| Banco de dados | Instância em uma única AZ | RDS Multi-AZ, Aurora com réplicas, DynamoDB |
| Balanceador de carga | Um proxy único gerenciado por você | ELB (gerenciado, multi-AZ) |
| Caminho de saída | Um gateway NAT | Um gateway NAT por AZ |
| DNS | Um único servidor DNS | Route 53 |
| Armazenamento | Instance store ou um único volume EBS | S3, EFS (multi-AZ) ou dados de bloco replicados |
| Conectividade | Uma VPN ou um enlace Direct Connect | Dois enlaces, idealmente em locais separados |
| Pessoas e processos | Passos de recuperação manuais | Runbooks automatizados e testados |

### Elastic Load Balancing e verificações de integridade

Um balanceador de carga envia tráfego somente para alvos saudáveis nas AZs habilitadas. Se uma AZ falha, o balanceador deixa de usar os alvos dela, e o grupo do Auto Scaling lança substitutos nas AZs restantes. Garanta que as AZs restantes tenham capacidade suficiente para absorver a carga: com duas AZs, cada uma deve conseguir carregar 100% do pico, ou use três AZs e mantenha cada uma em cerca de 67%. As verificações de integridade devem testar as dependências de forma superficial: uma verificação que chama o banco pode causar uma falha em cascata se o banco ficar lento, enquanto uma verificação que só confirma que o processo está ativo pode continuar enviando tráfego para uma instância quebrada. Escolha com cuidado.

### Amazon Route 53

O Route 53 é um serviço de DNS altamente disponível, com verificações de integridade. Políticas de roteamento:

| Política | Comportamento | Uso |
|---|---|---|
| Simples | Um registro, um ou mais valores | Um único recurso |
| Ponderada | Divide o tráfego por proporção | Migrações graduais, blue/green, testes A/B |
| Por latência | Roteia para a Região com a menor latência | Aplicações globais com pilhas regionais |
| Failover | Ativo-passivo. Primário enquanto estiver saudável, senão secundário | Recuperação de desastres, site de contingência estático |
| Geolocalização | Pela localização do usuário | Localização de conteúdo, conformidade |
| Geoproximidade | Pela distância, com viés | Deslocar carga entre Regiões |
| Resposta com múltiplos valores | Até oito registros saudáveis | Distribuição simples no lado do cliente |
| Baseada em IP | Pelo CIDR do cliente | Roteamento por provedor ou rede corporativa |

As **verificações de integridade** monitoram endpoints, outras verificações ou alarmes do CloudWatch. Os **registros de alias** apontam para recursos da AWS (ELB, CloudFront, site S3, API Gateway) sem cobrança por consulta e funcionam no apex da zona. Um TTL baixo acelera o failover, porque os resolvedores guardam as respostas pelo tempo do TTL. O Route 53 Application Recovery Controller acrescenta controles de roteamento e verificações de prontidão para failovers complexos.

### Projetando para a falha

Considere que os componentes vão falhar. Use timeouts, novas tentativas com recuo exponencial e jitter, disjuntores (circuit breakers) e degradação graciosa (servir conteúdo em cache ou reduzido). Use a **estabilidade estática** (static stability): um sistema que continua operando sem precisar chamar APIs do plano de controle durante uma falha, por exemplo, mantendo a capacidade já em execução em cada AZ, em vez de depender do lançamento de novas instâncias em uma emergência. Pratique com game days e, quando for adequado, com o AWS Fault Injection Service.

## Como funciona na prática

Redesenho do portal de sinistros:

1. Crie duas sub-redes privadas adicionais em mais duas AZs e um modelo de execução para a aplicação.
2. Coloque um ASG em três AZs (mínimo 3, máximo 9), registrado em um grupo de destino do ALB. Defina a verificação de integridade do balanceador para um caminho leve `/health`.
3. Substitua o MySQL local pelo RDS Multi-AZ (próxima lição). Armazene os documentos enviados no S3.
4. Crie um gateway NAT em cada AZ e uma tabela de rotas por AZ, apontando para o próprio gateway NAT.
5. Crie um registro de alias no Route 53 para o ALB. Crie um segundo conjunto de registros para um site estático de manutenção no S3, como failover secundário, vinculado a uma verificação de integridade do Route 53 sobre o ALB.
6. Execute um game day: pare todas as instâncias de uma AZ e confirme que o portal continua no ar e que o ASG se rebalanceia.

Uma verificação de integridade de failover do Route 53 pela CLI:

```bash
aws route53 create-health-check --caller-reference portal-2026-11 \
  --health-check-config Type=HTTPS,FullyQualifiedDomainName=portal.example.com,ResourcePath=/health,RequestInterval=30,FailureThreshold=3
```

Estimando a disponibilidade: se a camada web (três AZs) tem 99,99%, a camada de banco (Multi-AZ) tem 99,95%, e elas estão em série, a disponibilidade combinada é de cerca de 99,94%. Por isso a camada de banco define o resultado aqui.

## Armadilhas comuns

- **Duas AZs dimensionadas com 60% cada.** Se uma falhar, a outra precisa absorver 120%. Planeje a capacidade para a perda de uma AZ.
- **Uma dependência compartilhada escondida no caminho da requisição.** Um gateway NAT, um servidor de licenças ou um encaminhador DNS únicos anulam a redundância.
- **Verificações de integridade profundas demais ou superficiais demais.** Ajuste-as para detectar falhas reais sem causar cascatas.
- **TTL alto em registros de failover.** Os clientes mantêm a resposta antiga por minutos ou horas.
- **Multi-Região por padrão.** Isso aumenta custo e complexidade. Use-a quando os requisitos exigirem.
- **Nunca testar o failover.** Planos de recuperação não testados costumam falhar.

## Foco do exame

- Identifique os pontos únicos de falha e proponha a substituição gerenciada e multi-AZ.
- Escolha uma política de roteamento do Route 53 para necessidades de failover, latência, ponderação ou geografia.
- Decida entre multi-AZ (disponibilidade) e multi-Região (recuperação de desastres ou latência).
- Relacione as metas de disponibilidade à arquitetura.
- Dimensione a capacidade para sobreviver à perda de uma AZ.

## Resumo

- Disponibilidade é a parcela do tempo em que um sistema funciona. Dependências em série a reduzem, e a redundância a aumenta.
- Regiões contêm AZs isoladas. Distribua as camadas em pelo menos duas, de preferência três.
- O ELB com verificações de integridade e um grupo do Auto Scaling substituem alvos com falha automaticamente.
- O Route 53 oferece failover com verificação de integridade, e roteamento ponderado, por latência e geográfico.
- Crie um gateway NAT por AZ e elimine os outros pontos únicos de falha escondidos.
- Teste as falhas regularmente.
