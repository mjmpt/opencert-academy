---
id: sap-l-1.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.1
lang: pt-br
title: 'Projetar arquiteturas pensadas para a nuvem: princípios e o Well-Architected Framework'
summary: O projeto em nuvem substitui a capacidade fixa de pico por capacidade elástica que acompanha a demanda. Camadas sem estado, verificações
  de integridade e várias Availability Zones tornam suportável a falha de um componente. Os pilares do Well-Architected estruturam a revisão em
  operações, segurança, confiabilidade, desempenho, custo e sustentabilidade. Backups só contam quando uma restauração foi testada e cronometrada.
  Infrastructure as code torna a reconstrução em uma segunda Region um procedimento, e não um projeto.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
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
Um grupo de varejo mantém um portal de clientes em dois servidores físicos em um escritório. A cada promoção de dezembro o site fica lento até quase parar, uma única falha de disco já deixou o catálogo fora do ar por um dia, e a equipe compra hardware novo em fevereiro que depois fica ocioso por dez meses. A direção pede um projeto em nuvem que atenda o tráfego de pico sem capacidade permanente excedente, que sobreviva à falha de um componente sem um incidente com perda de dados e que possa ser reconstruído em uma segunda Region se a primeira ficar indisponível. Você precisa explicar quais princípios de projeto produzem esses resultados e como revisar o resultado.
:::

## O que você precisa saber

### Princípios de nuvem substituem premissas de servidor

O projeto tradicional parte de capacidade fixa: estima-se a carga de pico, compram-se servidores para esse pico e aceita-se o desperdício nos períodos calmos. O projeto em nuvem parte de sinais de demanda. A capacidade de computação, armazenamento e rede pode ser solicitada em minutos, liberada quando ficar ociosa e distribuída por Availability Zones, para que a falha de uma instalação não vire uma interrupção do aplicativo. Os seis princípios de projeto do Well-Architected que mais importam aqui são parar de adivinhar a capacidade, testar em produção em pequena escala, automatizar para que a mudança seja rotina, permitir arquiteturas evolutivas por baixo acoplamento, proteger-se com planos de continuidade ensaiados e levantar o perfil antes de otimizar. Cada princípio responde a um modo de falha visto no cenário: adivinhar a capacidade criou os servidores ociosos, a mudança manual atrasou a recuperação e um único disco definiu o raio de impacto.

Um segundo conjunto de hábitos separa o nativo em nuvem do apenas hospedado em nuvem. A infraestrutura é definida em código para que um ambiente inteiro possa ser recriado de forma idêntica. Os dados são tratados como um ativo com ciclo de vida, classificação e escolhas de replicação, e não como arquivos em um disco local. A segurança é incorporada às escolhas de identidade, rede e criptografia no momento do projeto, em vez de ser adicionada depois como compra de um firewall. As cargas de trabalho são observáveis por padrão, com métricas, logs e traces emitidos desde o início. Nada disso exige reescrever a lógica de negócio no primeiro dia. Uma carga com lift and shift ainda pode adotar balanceamento de carga gerenciado, posicionamento de dados Multi AZ e escalonamento automático mantendo o mesmo código do aplicativo. O exame espera que você reconheça essa distinção: mover um servidor sem alterações é uma etapa de migração, projetar para elasticidade e tolerância a falhas é o objetivo de arquitetura.

### O Well-Architected Framework como ferramenta de revisão

O AWS Well-Architected Framework organiza a revisão do projeto em pilares: Operational Excellence, Security, Reliability, Performance Efficiency, Cost Optimization e Sustainability. Operational Excellence cobre executar e monitorar sistemas, fazer mudanças pequenas e reversíveis e aprender com as falhas. Security cobre proteger dados, sistemas e ativos por identidade, detecção, proteção da infraestrutura e proteção de dados. Reliability cobre recuperar-se de falhas, escalar horizontalmente e parar de adivinhar a capacidade. Performance Efficiency cobre usar os recursos certos, adotar escala global em minutos, usar opções serverless onde elas se encaixam e experimentar cedo. Cost Optimization cobre gastar com sabedoria ao ajustar a oferta à demanda e analisar o custo por unidade de negócio. Sustainability cobre utilização, serviços gerenciados e escolhas sobre a vida útil do hardware.

Use o framework como uma lista de verificação durante o projeto, e não como uma nota a perseguir. Para cada pilar, nomeie a pergunta de projeto, o mecanismo da AWS que a responde e a evidência que você vai inspecionar. Para o portal de varejo, Reliability pergunta como o projeto se recupera da falha de infraestrutura e da falha de sistema distribuído. Os mecanismos são várias Availability Zones, verificações de integridade que removem uma instância com falha, substituição automática de instâncias e procedimentos de restauração testados. Performance Efficiency pergunta como a carga é atendida: um grupo de Auto Scaling atrás de um balanceador de carga, uma rede de entrega de conteúdo para os ativos estáticos do catálogo e capacidade de leitura em um banco de dados gerenciado. Cost Optimization pergunta o que acontece com o custo quando o tráfego cai depois da promoção: a capacidade se contrai automaticamente. Sustainability segue o mesmo ponto de utilização, com menos hardware ocioso para alimentar e substituir.

### Projetar para falha e para mudança

A arquitetura em nuvem parte do princípio de que componentes falham. Um disco, uma Availability Zone, uma implantação ou uma Region pode ficar indisponível, então o projeto decide com antecedência o que o sistema faz em seguida. Camadas de aplicativo sem estado podem ser substituídas livremente, porque qualquer instância pode atender qualquer requisição. Os dados com estado são replicados por um serviço gerenciado, copiados em um cronograma com restaurações testadas, ou ambos. As implantações são pequenas e reversíveis, porque uma mudança grande mistura muitas causas de falha em um único incidente. Feature flags e separação de ambientes permitem testar uma mudança em uma fatia do tráfego antes da liberação completa. Esse é o sentido prático de projetar para falha: o caminho de falha é projetado, exercitado e monitorado, e não improvisado durante uma interrupção.

Restam concessões, e o exame as testa. Projetos ativos Multi Region melhoram o tempo de recuperação, mas adicionam custo de replicação de dados, decisões de consistência e complexidade operacional. Serviços serverless eliminam o gerenciamento de capacidade, mas introduzem limites de concorrência, comportamento de cold start e novos formatos de custo em taxas altas de requisições. Bancos de dados gerenciados reduzem o trabalho operacional, mas limitam parte da personalização em comparação com instâncias autogerenciadas. Uma boa resposta nomeia a restrição que impõe a escolha: objetivos de tempo de recuperação e ponto de recuperação, orçamento de latência, necessidades de consistência de dados, habilidades da equipe ou teto de custo. Evite respostas que adicionam uma segunda Region, um segundo banco de dados ou uma fila a todo cenário por padrão. Adicione o mecanismo que o requisito declarado realmente exige e diga o que ele custa em complexidade.

## Como funciona na prática

Trabalhe o redesenho do portal como um registro de revisão. O bloco de comandos lista a visão de carga de trabalho do Well-Architected que você criaria para a revisão, seguida das notas de projeto que ligam cada requisito ao seu mecanismo.

```bash
aws wellarchitected list-workloads --region us-east-1
aws wellarchitected get-workload --workload-id retail-portal-review --region us-east-1
```

Passo 1: nomeie os requisitos como objetivos, e não como produtos. O tráfego de pico deve ser atendido sem provisionamento manual, a falha de uma única instância ou disco não deve parar o catálogo, e a recuperação em uma segunda Region deve ser um procedimento ensaiado com metas combinadas de tempo de recuperação e ponto de recuperação.

Passo 2: coloque a camada sem estado do aplicativo atrás de um balanceador de carga em um grupo de Auto Scaling que abranja pelo menos duas Availability Zones. As verificações de integridade removem uma instância com falha e o grupo lança uma substituta. Os ativos estáticos do catálogo vão para uma rede de entrega de conteúdo, para que a capacidade de origem atenda apenas requisições dinâmicas.

Passo 3: coloque os dados relacionais em um serviço gerenciado com backups automáticos e uma opção Multi AZ para o banco de dados de produção. Teste a restauração em uma conta isolada antes da promoção, porque um backup não testado é apenas um ajuste de retenção. Defina a infraestrutura em templates para que o ambiente do portal possa ser reconstruído na segunda Region a partir do mesmo código.

Passo 4: revise o projeto pilar por pilar e registre um item de evidência por pilar: alarmes para o pilar operacional, configurações de identidade e criptografia para segurança, testes de falha para confiabilidade, resultados de teste de carga para desempenho e uma previsão de custo por mil pedidos para custo. A revisão termina com riscos residuais explícitos, como o atraso de replicação se um projeto ativo entre Regions for exigido depois.

### Comparação

| Requisito | Mecanismo de projeto | Evidência a inspecionar |
| --- | --- | --- |
| Atender picos de forma elástica | Grupo de Auto Scaling com acompanhamento de meta atrás de um balanceador de carga | Atividade de escalonamento e tempo de resposta durante o teste de carga |
| Sobreviver à falha de um componente | Duas ou mais Availability Zones com verificações de integridade | Tempo de substituição da instância após uma interrupção forçada |
| Recuperar dados após uma perda | Backups gerenciados mais procedimento de restauração testado | Duração da restauração em uma conta isolada |
| Reconstruir em uma segunda Region | Infrastructure as code com templates regionais | Tempo de implantação do template e resultado do teste de fumaça |
| Evitar custo de capacidade ociosa | Capacidade que se contrai após o pico | Custo por unidade de negócio em semanas calmas e de pico |

### Análise guiada: separe o pico sazonal do objetivo de recuperação

A queda de movimento do varejista em dezembro e os servidores ociosos durante todo o ano apontam para dois requisitos de arquitetura diferentes. O dimensionamento trata do aumento previsível, mas, por si só, não torna inofensiva uma falha de disco nem cria um caminho de recuperação em outra Region. Registre uma meta para o tempo de resposta no pico e um objetivo de recuperação separado para o catálogo e seus dados. Em seguida, teste a arquitetura com evidências de falha: uma verificação de integridade deve remover uma instância de aplicação não saudável, a capacidade substituta deve ser iniciada em outra Availability Zone e uma cópia restaurada do banco de dados deve poder ser usada em um ambiente de recuperação isolado. Para a questão sazonal, compare a atividade de dimensionamento e a latência no pico medido com a capacidade e o custo de fevereiro. Uma arquitetura que passa no teste de pico, mas mantém capacidade fixa em funcionamento o ano inteiro, não atende ao requisito de custo. Um backup que existe, mas nunca foi restaurado, não comprova a recuperação. Portanto, a análise deve relacionar a disponibilidade, as evidências de restauração e as medições de custo ao chamado original, em vez de aceitar um diagrama como comprovação.

:::predict O tráfego de dezembro é várias vezes maior que a linha de base de fevereiro, e o único banco de dados do catálogo está em um disco no escritório. Quais evidências a análise da arquitetura deve exigir antes de considerar a proposta resiliente e elástica?
Exija um teste de carga que mostre o nível de aplicação sendo dimensionado entre várias Availability Zones, com o tempo de resposta dentro do objetivo acordado, além de um teste de restauração a partir de backups gerenciados e um procedimento documentado para reconstruir tudo em uma segunda Region, validado por um teste básico bem-sucedido do catálogo. Compare a capacidade e o custo nos períodos de pico e de baixa para confirmar que a capacidade diminui depois da promoção.
:::

:::warning Armadilhas comuns
- Projetar para a carga média e comprar capacidade de pico permanente, o que recria o problema do servidor ocioso na nuvem.
- Tratar um cronograma de backup como prova de recuperabilidade sem jamais executar uma restauração.
- Adicionar uma fila, uma segunda Region ou uma reescrita serverless a todo problema, mesmo quando o requisito é um simples posicionamento Multi AZ.
- Revisar apenas o pilar Reliability e ignorar Operational Excellence, de modo que ninguém seja responsável por alarmes, controle de mudanças ou aprendizado com incidentes.
- Partir do princípio de que um serviço gerenciado elimina a necessidade de verificações de integridade, limites de capacidade e alarmes de custo.
:::

:::exam-lens Foco do exame
- Explique como parar de adivinhar a capacidade mais a automação muda um projeto para tráfego de pico.
- Associe cada requisito ao pilar responsável e nomeie o mecanismo e a evidência.
- Distinga um servidor hospedado em nuvem de uma arquitetura projetada para a nuvem.
- Declare as consequências para tempo de recuperação e ponto de recuperação quando uma segunda Region é proposta.
- Escolha o mecanismo menos complexo que atenda ao objetivo declarado.
:::

## Resumo

- O projeto em nuvem substitui a capacidade fixa de pico por capacidade elástica que acompanha a demanda.
- Camadas sem estado, verificações de integridade e várias Availability Zones tornam suportável a falha de um componente.
- Os pilares do Well-Architected estruturam a revisão em operações, segurança, confiabilidade, desempenho, custo e sustentabilidade.
- Backups só contam quando uma restauração foi testada e cronometrada.
- Infrastructure as code torna a reconstrução em uma segunda Region um procedimento, e não um projeto.
