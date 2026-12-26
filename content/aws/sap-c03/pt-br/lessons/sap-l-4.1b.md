---
id: sap-l-4.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.1
lang: pt-br
title: 'Execução de migração: ferramentas de replicação, migração de dados e planejamento de virada'
summary: Viradas de teste são a migração, a virada de produção é a repetição do desempenho. O DMS mantém os destinos atuais por replicação de
  mudanças após a carga completa. O agendamento do DataSync protege links restritos. A fonte da verdade se move exatamente uma vez, na virada.
  A reversão permanece disponível até a aceitação ser registrada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
  title: AWS Transform MGN getting started (AWS)
  checked: 2026-12-10
  expect:
  - migration
- url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
  title: What is AWS Database Migration Service (AWS)
  checked: 2026-12-10
  expect:
  - database migration service
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
- url: https://docs.aws.amazon.com/snowball/latest/developer-guide/what-is-AWS-Snowball.html
  title: What is Snowball Edge (AWS Snowball Edge Developer Guide)
  checked: 2026-12-10
  expect:
  - snowball edge
- url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
  title: AWS Snowball Edge availability change
  checked: 2026-12-23
  expect:
  - no longer available to new customers
  - Data Transfer Terminal
- url: https://aws.amazon.com/data-transfer-terminal/
  title: AWS Data Transfer Terminal (AWS)
  checked: 2026-12-10
  expect:
  - data transfer terminal
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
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
Um fabricante migra 40 servidores e um banco de dados de 6 TB para a AWS em três ondas. O link de rede satura durante o primeiro teste de replicação, o plano de virada do banco de dados presume um fim de semana sem ensaios, e compartilhamentos de arquivos chegam sem verificações de integridade. Você precisa de projeto de execução para replicação de servidores, migração de banco de dados e movimentação de dados de arquivos, com virada e reversão ensaiadas por onda.
:::

## O que você precisa saber

### Replicação de servidores com serviços de migração de aplicativos

A replicação do serviço de migração de aplicativos da AWS replica continuamente os servidores de origem para a AWS, para que uma virada lance instâncias migradas com indisponibilidade mínima após testes. Agentes de replicação nos servidores de origem transmitem mudanças no nível de bloco, instâncias de teste validam os aplicativos na rede da AWS, e a virada promove uma instância testada, enquanto os sistemas de origem se tornam o caminho de reversão até a desativação ser aprovada. Ensaios são o núcleo do método: cada onda executa uma virada de teste, com os donos dos aplicativos verificando função, desempenho e integrações antes da janela de produção. O throttling de largura de banda protege links de produção durante a replicação, e agendar a replicação inicial em janelas calmas evita a saturação vista no cenário.

As ferramentas de migração de servidores atendem padrões rehost, em que a carga se move em grande parte sem alterações. Sub-rede de destino, tipo de instância, funções do IAM e tags são padronizados em templates de lançamento, para que as ondas se repitam mecanicamente. A automação pós-lançamento aplica correção, agentes de monitoramento e padrões de configuração que a landing zone espera. Restrições de licença para sistemas operacionais comerciais e bancos de dados devem ser resolvidas por carga antes que a replicação comece, porque uma replicação tecnicamente bem-sucedida de uma carga sem licença é uma falha de programa descoberta na auditoria.

Métricas de ensaio de virada revelam riscos que diagramas de arquitetura ocultam. O atraso de replicação no ensaio de virada prevê a exposição à perda de dados em produção, o desempenho da instância de teste prevê se os formatos de destino são adequados, e a duração do teste de fumaça prevê se a janela de manutenção é realista. Equipes que registram esses números por onda podem ajustar throttling, formatos de instância e comprimentos de janela a partir da evidência, enquanto equipes que registram apenas sucesso ou falha repetem as mesmas surpresas na escala de produção. O controle de mudanças de esquema merece o mesmo rigor, porque equipes de aplicativo sob pressão de prazo requisitam mudanças de esquema no meio da migração que quebram tarefas de replicação de maneiras detectadas só na validação. Um congelamento de mudanças comunicado como um portão de onda, com exceções de emergência roteadas pelos donos do banco de dados, protege o investimento em replicação. A verificação de licenças também pertence ao ensaio, confirmando as posições de licenciamento no destino antes da virada, em vez de descobrir restrições comerciais quando o tráfego de produção chega. O ensaio de reversão completa o conjunto, cronometrando o caminho de retorno com a mesma honestidade do caminho de ida. Ondas que passam por esses portões carregam risco medido para a produção, que é a diferença entre uma fábrica de migração e uma sequência de fins de semana esperançosos.

### Migração de banco de dados com replicação contínua

O AWS Database Migration Service migra bancos de dados entre mecanismos e do local para a AWS usando replicação contínua a partir de um endpoint de origem, por uma instância de replicação, até um destino. Carga completa mais captura de dados de mudança mantém o destino atual enquanto a origem continua atendendo a produção. A conversão de esquema para movimentações heterogêneas, regras de validação para contagens de linhas e checksums, e o tratamento de objetos grandes e tipos não suportados são projetados e testados antes da virada. O DMS Serverless remove o dimensionamento da instância de replicação do operador em muitos casos, enquanto a seleção de destino entre alvos compatíveis com RDS, Aurora e DynamoDB segue a decisão de padrão tomada na avaliação.

O sequenciamento da virada protege os dados. As gravações do aplicativo são interrompidas ou drenadas conforme o plano, o atraso de replicação é levado a zero e verificado, strings de conexão e DNS mudam para o destino, testes de fumaça rodam, e a origem permanece disponível para reversão até que a aceitação de negócio passe. Uma virada ensaiada mede o atraso máximo, a indisponibilidade do aplicativo e o tempo de reversão, que se tornam os números do portão de onda. A deriva de esquema durante a janela de migração é controlada pelo congelamento de mudanças no esquema de origem, porque uma mudança de coluna no meio da migração pode quebrar tarefas de replicação de maneiras que surgem na virada.

### Movimentação de dados de arquivos e objetos em escala

O AWS DataSync move dados de arquivos e objetos entre armazenamento no local e serviços da AWS, com agendamento, limites de largura de banda, criptografia em trânsito e verificação de integridade. Ele atende sincronizações contínuas e movimentação em massa agendada por links existentes. Para movimentações únicas muito grandes, onde o tempo ou o custo da transferência por rede é inviável, dispositivos de transferência física, historicamente da família AWS Snow, moveram dados offline, e a orientação atual da AWS direciona clientes novos para o DataSync para transferências online e para o Data Transfer Terminal para transferência física segura, então a disponibilidade e a opção física correta devem ser confirmadas no momento do projeto em vez de presumidas de material de estudo mais antigo. Inventário do S3 e operações em lote validam contagens de chegada e checksums para migrações de objetos.

O projeto de movimentação de dados declara a fonte da verdade por fase. Antes da virada, a origem é autoritativa e o destino é uma cópia verificada por contagens e amostragens. Durante a virada, as gravações se movem uma vez para o destino, com a origem congelada. Após a aceitação, o destino é autoritativo e a desativação da origem segue a aprovação de retenção. O orçamento de largura de banda faz parte do plano: cargas iniciais, taxas contínuas de mudança e deltas de virada são medidos separadamente, porque um link que atende deltas diários ainda pode falhar na janela da carga inicial. A verificação de integridade fecha o ciclo, já que uma transferência que apenas relatou sucesso, sem validação de linhas, objetos ou checksums, não provou a migração.

## Como funciona na prática

Ensaie cada onda: replique, teste a virada em um cronograma com os donos presentes, meça o atraso e a reversão, depois vire a produção. O bloco de comandos descreve tarefas de replicação do DMS, para que atraso e status possam ser condicionados antes da virada.

```bash
aws dms describe-replication-tasks --filters Name=replication-task-status,Values=running --region us-east-1
aws datasync list-task-executions --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

Passo 1: meça o tamanho da carga inicial, a taxa diária de mudança e a largura de banda disponível por onda. Agende a replicação inicial em janelas calmas, aplique throttling para proteger o tráfego de produção, e confirme que o link sustenta deltas contínuos com margem.

Passo 2: configure replicação de servidores e tarefas do DMS, com validação ativada. Execute viradas de teste em sub-redes de destino isoladas, verifique os aplicativos com os donos, e registre o atraso de replicação, a duração do teste e os defeitos por onda.

Passo 3: congele mudanças no esquema de origem dentro da janela de virada, drene as gravações conforme o runbook, leve o atraso de replicação a zero, mude o DNS e a configuração de conexão, e execute testes de fumaça contra verificações combinadas.

Passo 4: mantenha a reversão até que a aceitação de negócio passe e a janela de reversão expire por registro de decisão. Desative as origens apenas depois que as obrigações de retenção e de licença forem satisfeitas, e arquive a evidência da onda contra o portão de prontidão.

### Comparação

| Necessidade de movimentação | Padrão de ferramenta | Portão antes da virada |
| --- | --- | --- |
| Elevação e deslocamento de servidores | Replicação contínua de servidores para instâncias de teste | Virada de teste verificada pelo dono do aplicativo |
| Mudança de mecanismo de banco de dados | Carga completa do DMS mais replicação contínua | Zero atraso e regras de validação aprovadas |
| Compartilhamentos de arquivos e massa de objetos | Sincronização agendada do DataSync com verificação | Contagens de objetos e checksums correspondem |
| Transferência offline muito grande | Opção de transferência física confirmada como atual | Disponibilidade do dispositivo verificada no momento do projeto |
| Reversão de onda | Origem retida até a aceitação passar | Reversão ensaiada, com etapas cronometradas |

:::predict Um ensaio do banco de dados registra atraso de replicação diferente de zero, a pessoa responsável pela aplicação não concluiu os testes smoke no destino e a origem continua disponível. A equipe deve transferir o tráfego de produção?
Não. Mantenha a origem como referência, resolva ou considere o atraso de replicação e conclua os testes smoke da pessoa responsável em um ensaio. Faça o cutover somente quando os gates acordados de atraso, validação e rollback forem aprovados, mantendo a origem até a aprovação.
:::

:::warning Armadilhas comuns
- Virar a produção em um plano de fim de semana que nunca foi ensaiado com os donos presentes.
- Saturar o link de produção com replicação inicial sem throttling durante o horário comercial.
- Mudar o esquema do banco de dados de origem no meio da migração e quebrar tarefas de replicação.
- Declarar sucesso de transferência pelo status do trabalho, sem validação por contagens ou checksums.
- Partir da disponibilidade de dispositivos de transferência física, com base em material antigo, para um projeto novo.
:::

:::exam-lens Foco do exame
- Replique continuamente e ensaie viradas de teste por onda.
- Use carga completa do DMS mais captura de mudanças, com validação, para bancos de dados.
- Orçe a largura de banda para cargas iniciais separadamente dos deltas contínuos.
- Verifique a integridade por contagens, checksums e testes de fumaça do dono.
- Condicione a virada à evidência de atraso, ensaio e reversão.
:::

## Resumo

- Viradas de teste são a migração, a virada de produção é a repetição do desempenho.
- O DMS mantém os destinos atuais por replicação de mudanças após a carga completa.
- O agendamento do DataSync protege links restritos.
- A fonte da verdade se move exatamente uma vez, na virada.
- A reversão permanece disponível até a aceitação ser registrada.
