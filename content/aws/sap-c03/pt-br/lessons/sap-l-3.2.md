---
id: sap-l-3.2
exam: sap-c03
lang: pt-br
title: "Otimizar custos de transferência de dados e de rede: caminhos de saída, NAT e endpoints"
summary: "['O caminho decide o preço mais do que o volume isoladamente.', 'Endpoints de gateway mantêm o tráfego do S3 fora dos caminhos NAT e de internet.', 'O NAT cobra por hora mais por GB processado.', 'O CloudFront converte saídas repetidas em acertos de cache na borda.', 'Fluxos entre AZs e entre Regions carregam os próprios medidores de transferência.']"
---

## Cenário

Uma carga move 60 TB por mês do S3 para clientes, servidores web em sub-redes privadas buscam correções pelos NAT gateways, e o financeiro vê cobranças separadas de transferência regional, processamento NAT e saída para a internet que ninguém consegue explicar. Um projeto bem-intencionado roteou todo o tráfego do S3 pelos NAT gateways em cada zona. Você precisa de um projeto de caminho de dados que envie cada fluxo pela rota correta mais barata.

## O que você precisa saber

### Onde as cobranças de transferência realmente surgem

As cobranças da AWS diferem por caminho. A transferência de dados para fora, para a internet, carrega preço de saída, e o CloudFront pode reduzir tanto o custo de saída da origem quanto a latência para conteúdo distribuível. Transferências entre instâncias EC2 em Availability Zones diferentes na mesma Region carregam cobranças entre AZs, então camadas conversadoras divididas entre zonas pagam pelo tráfego que cruza zonas. A transferência entre Regions carrega preço de saída por GB, então replicação e cópias de backup são precificadas por distância e volume. O tráfego para serviços da AWS por endpoints de VPC na rede da AWS evita caminhos de saída para a internet, e endpoints de gateway para S3 e DynamoDB não carregam cobrança horária de endpoint dentro do modelo de tabela de rotas. A conectividade privada por NAT e Direct Connect muda o tratamento de saída para caminhos híbridos de maneiras que o exame testa com cuidado.

O erro do cenário é desconhecer o caminho: o tráfego do S3 a partir de sub-redes privadas roteado pelos NAT gateways paga cobranças horárias e de processamento do NAT, mais possivelmente o tratamento de saída para a internet, enquanto um endpoint de VPC de gateway para o S3 na tabela de rotas mantém esse tráfego na rede da AWS, sem travessia pelo NAT. Endpoints de interface custam por hora mais processamento por GB, então são justificados por necessidades de privacidade e de política, e não como uma economia geral para serviços que têm endpoints de gateway. Respostas de custo devem nomear o caminho de cada fluxo: origem, destino, entrada da tabela de rotas, gateway ou endpoint atravessado, e medidor aplicado.

A qualidade do inventário de fluxos decide se os redesenhos de transferência se sustentam. Os VPC Flow Logs amostram conversas de rede e podem ser consultados por sub-rede, NAT gateway e destino, enquanto os relatórios de custo precificam os caminhos resultantes por medidor, e unir as duas visões distingue caminhos acidentais caros do volume legítimo de saída. Logs de acesso a servidor do S3 e relatórios de distribuição do CloudFront completam o quadro para caminhos de entrega de objetos, mostrando razões de acerto em cache que explicam se a saída caiu porque o conteúdo foi para a borda ou porque a demanda caiu. A análise sazonal impede que um mês calmo valide um redesenho que um mês de pico vai punir, então mudanças de caminho são medidas ao longo de um ciclo representativo de tráfego, incluindo o lote de fim de mês. Chamadas conversadoras entre zonas merecem atenção particular porque raramente aparecem como uma linha nomeada que os engenheiros reconhecem, porém se acumulam dentro das cobranças de transferência entre AZs, proporcionais ao volume de chamadas e à carga útil. Mudanças de posicionamento que colocam as camadas juntas por zona, ou que agrupam chamadas para reduzir idas e voltas, atacam esse medidor diretamente. O hábito profissional é uma revisão trimestral de fluxos, em que os principais caminhos de transferência por custo são nomeados, precificados e justificados pelo requisito ou redesenhados, com alarmes sobre os medidores que se movem primeiro quando os caminhos regridem.

### NAT gateways e arquitetura de saída

NAT gateways dão às sub-redes privadas acesso de saída à internet para correção, repositórios de pacotes e APIs de terceiros. Eles cobram por hora por gateway e por GB processado, então colocar um NAT gateway por zona permite disponibilidade a um custo previsível, enquanto um único NAT gateway compartilhado economiza custo horário e adiciona um ponto de falha, além de cobranças entre zonas. Projetos centralizados de saída que forçam todas as zonas e contas pelo NAT em uma VPC central simplificam inspeção e política, mas concentram cobranças de processamento e podem fazer o tráfego voltar em U, de forma cara. O exame espera que candidatos pesem necessidades de inspeção contra custo de processamento e acoplamento de falha, em vez de centralizar por padrão.

Reduzir o volume processado pelo NAT costuma ser maior do que otimizar a contagem horária. Pulls de imagens de contêiner, atualizações de sistema operacional e chamadas a APIs de terceiros a partir de sub-redes privadas, tudo processa pelo NAT. Espelhe repositórios dentro da VPC, guarde em cache downloads de pacotes, e use endpoints de VPC para serviços da AWS para encolher o tráfego do NAT. A saída para a internet para downloads de clientes pertence ao CloudFront ou a camadas públicas projetadas para isso, e não empurrada acidentalmente por caminhos privados de NAT. Gateways somente de saída IPv6 evitam cobranças de processamento NAT para fluxos IPv6 de saída em projetos de pilha dupla. Cada redução é uma decisão de rota e de posicionamento visível nos logs de fluxo e nos relatórios de custo.

### Entrega de conteúdo e posicionamento regional para o custo de transferência

O Amazon CloudFront guarda conteúdo em cache em localizações de borda perto dos usuários, as buscas à origem caem bruscamente, e a saída de origem do S3 para o CloudFront, dentro do tratamento de preços da AWS, pode ser mais barata do que a saída direta para a internet para cada cliente. Respostas dinâmicas ainda alcançam a origem, então o CloudFront ajuda mais com ativos guardáveis em cache, mídia e downloads de software. O AWS Global Accelerator direciona o tráfego pela backbone da AWS até endpoints escolhidos, o que melhora a latência e pode mudar os caminhos de transferência, embora seja principalmente um mecanismo de desempenho e disponibilidade, e não uma ferramenta pura de desconto de saída. Colocar computação e armazenamento na mesma Region que os usuários e os dados remove a transferência entre Regions dos caminhos quentes.

Projetos de replicação seguem a mesma contabilidade. A replicação entre Regions para durabilidade e recuperação de desastres paga saída sobre o volume replicado e armazenamento no destino, o que é correto quando os objetivos de recuperação exigem, e desperdiçador quando uma restauração de backup atende ao objetivo a um custo recorrente menor. O DataSync pelo Direct Connect trata a transferência híbrida de modo diferente da transferência pela internet, então o projeto de movimentação híbrida em massa inclui a escolha do link. A resposta profissional de transferência inventaria os fluxos, precifica cada caminho, e redesenha primeiro os caminhos acidentais caros: travessia pelo NAT para tráfego de serviços da AWS, conversa entre zonas, downloads públicos sem cache e volumes de replicação além do requisito de recuperação.

## Como funciona na prática

Corrija primeiro as tabelas de rotas: endpoints de gateway para S3 e DynamoDB, NAT zonal apenas para a saída verdadeira para a internet, e CloudFront para downloads de clientes. O bloco de comandos cria um endpoint de VPC de gateway para o S3.

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Gateway --service-name com.amazonaws.us-east-1.s3 --route-table-ids rtb-0123456789abcdef0 --region us-east-1
```

Passo 1: inventarie os fluxos a partir dos VPC Flow Logs e dos relatórios de custo, por caminho: acesso ao S3 a partir de sub-redes privadas, downloads de correção pelo NAT, downloads de clientes a partir do S3, chamadas entre camadas em AZs diferentes, e replicação entre Regions. Precifique cada caminho a partir dos medidores da fatura.

Passo 2: adicione endpoints de gateway para S3 e DynamoDB às tabelas de rotas privadas e remova a rota NAT que ainda captura esse tráfego. Confirme que o acesso ao S3 a partir de uma instância privada funciona com a rota NAT retirada em uma sub-rede de teste.

Passo 3: coloque os downloads voltados ao cliente atrás do CloudFront, com o S3 como origem e políticas de cache ajustadas à mutabilidade dos ativos. Mantenha os caminhos dinâmicos de API diretos e meça a saída da origem antes e depois.

Passo 4: mantenha um NAT gateway por zona para a saída verdadeira, encolha o volume do NAT com um espelho interno de pacotes, e alarme sobre GBs processados pelo NAT e sobre a transferência entre AZs, para que regressões de caminho apareçam na fatura em dias.

### Comparação

| Fluxo | Caminho acidental caro | Caminho ciente de custo |
| --- | --- | --- |
| Sub-rede privada para o S3 | Pelo processamento do NAT gateway | Endpoint de VPC de gateway na tabela de rotas |
| Downloads de mídia por clientes | Saída direta para a internet a partir do S3 por requisição | Cache de borda do CloudFront com origem S3 |
| Correção de servidores privados | Downloads completos repetidos pelo NAT | Espelho interno e janelas programadas de atualização |
| Camadas conversadoras entre zonas | Transferência entre AZs em cada chamada | Posicionamento local à zona ou camadas consolidadas |
| Cópias de backup entre Regions | Replicação completa contínua por padrão | Cópias de backup ajustadas aos objetivos de recuperação |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Rotear o tráfego do S3 pelos NAT gateways porque a rota padrão da sub-rede privada aponta para lá.
- Criar endpoints de interface para S3 e DynamoDB onde endpoints de gateway bastam.
- Centralizar o NAT para inspeção sem precificar a concentração de processamento.
- Atender downloads guardáveis em cache diretamente da origem a clientes distantes, a cada requisição.
- Replicar continuamente entre Regions quando backups programados atendem ao objetivo de recuperação.

## Foco do exame

- Inventarie todo fluxo por caminho e medidor antes de redesenhar rotas.
- Use endpoints de gateway para o tráfego para S3 e DynamoDB a partir de sub-redes privadas.
- Use o CloudFront para cortar a saída da origem em conteúdo distribuível.
- Mantenha o NAT zonal para a saída verdadeira e encolha o volume processado dele.
- Associe o volume de replicação aos objetivos de recuperação em vez de máximos por padrão.

## Resumo

- O caminho decide o preço mais do que o volume isoladamente.
- Endpoints de gateway mantêm o tráfego do S3 fora dos caminhos NAT e de internet.
- O NAT cobra por hora mais por GB processado.
- O CloudFront converte saídas repetidas em acertos de cache na borda.
- Fluxos entre AZs e entre Regions carregam os próprios medidores de transferência.
