---
id: sap-l-4.2b
exam: sap-c03
lang: pt-br
title: "Implementação de recuperação de desastres: failover de DNS, dados entre Regions e runbooks de recuperação"
summary: "['O TTL de DNS decide com que rapidez os clientes honram o failover.', 'Verificações de integridade devem sondar a prontidão real, e não a abertura da porta.', 'A promoção sem cerca arrisca dados de cérebro dividido.', 'Runbooks sob controle de mudanças vencem a recuperação improvisada.', 'O retorno à Region primária faz parte do projeto.']"
---

## Cenário

Um projeto de standby morno existe no papel em uma segunda Region. Durante o exercício anual, o DNS ainda apontava para o primário com falha por vinte minutos, o banco de dados do standby estava atrasado em relação a mudanças de esquema da produção, e os operadores improvisaram etapas de promoção a partir de mensagens de chat. Você precisa de disciplina de implementação para failover de tráfego, promoção de dados e runbooks automatizados, que torne a recuperação um procedimento ensaiado.

## O que você precisa saber

### Failover de tráfego com verificações de integridade e projeto de TTL

O roteamento de failover do Route 53 devolve um registro primário enquanto a verificação de integridade dele passa, e um registro secundário quando ela falha. As verificações de integridade podem sondar um endpoint por HTTPS, TCP ou HTTP, com limites e intervalos de requisição que decidem a velocidade de detecção. Verificações de integridade calculadas combinam verificações filhas, para que condições especializadas, como duas Regions falhando ao mesmo tempo, possam ser expressas. O achatamento de CNAME no ápice e registros de alias para balanceadores de carga e distribuições mantêm os nomes estáveis entre mudanças de endpoint. Valores de TTL em registros de failover controlam por quanto tempo os clientes guardam em cache a resposta primária, então um TTL de cinco minutos pode prender usuários depois de uma decisão correta de DNS, enquanto um TTL muito curto aumenta o volume de consultas ao Route 53.

O Global Accelerator oferece outro formato de failover, com um endereço anycast fixo e grupos de endpoints, cujos pesos e integridade determinam o direcionamento, sem dependência de TTL de DNS. Escolher entre o failover do Route 53 e o Global Accelerator é uma decisão de latência, comportamento do cliente e tipo de endpoint que o exame testa. De qualquer forma, o failover deve ser exercitado com clientes reais, porque caches de resolvedor e pools de conexão de aplicativos podem manter o tráfego em um endpoint com falha depois que as respostas DNS mudam. A drenagem de conexões e o comportamento de nova tentativa dos clientes pertencem aos critérios do exercício.

O ajuste de TTL e de verificação de integridade interage com o comportamento do cliente de maneiras que os exercícios devem medir em vez de presumir. Aplicativos móveis e bibliotecas guardam DNS em cache agressivamente além dos TTLs do resolvedor, em algumas pilhas, pools de conexão mantêm endpoints mortos abertos, e conexões HTTP de longa duração sobrevivem totalmente a mudanças de DNS. Exercícios de failover com clientes reais e padrões de conexão semelhantes aos de produção expõem esses comportamentos, após os quais os projetos adicionam tempos limite de drenagem de conexões, configuração de nova tentativa dos clientes e sessões mais curtas, onde a carga permite. Limites de verificação de integridade trocam velocidade de detecção por failover falso, porque uma regra agressiva de três falhas durante um evento transitório de perda de pacotes pode mover o tráfego de produção para uma Region standby desnecessariamente, e criar o problema de cerca de cérebro dividido sob carga. Verificações de integridade calculadas ajudam casos compostos, como exigir tanto a integridade do aplicativo quanto a prontidão do banco de dados antes de declarar o primário como falho. Runbooks de promoção também precisam de critérios de aborto, porque promover com um atraso além do orçamento de RPO troca indisponibilidade por perda de dados que o negócio pode rejeitar se o primário retornar minutos depois. Registrar separadamente o tempo de detecção, o tempo de decisão, a duração da promoção e a recuperação observada pelo cliente mostra qual fase domina cada exercício, e o trabalho de melhoria mira a fase dominante em vez da tela mais visível.

### Promoção de dados sem improviso

A promoção de dados entre Regions segue o mecanismo de replicação por armazenamento. Uma réplica de leitura é promovida a primária autônoma, clusters secundários de bancos de dados globais do Aurora são gerenciados por controles de failover, a replicação do S3 se torna autoritativa para leituras na Region de recuperação, e as gravações de tabelas globais do DynamoDB continuam na Region sobrevivente. A deriva de esquema e de configuração entre Regions é a falha silenciosa do cenário, prevenida implantando as duas Regions a partir dos mesmos templates de infraestrutura e do mesmo pipeline de migração, para que as versões de esquema avancem juntas. Runbooks de promoção declaram a ordem exata, consultas de verificação, limites de atraso que abortam a promoção, e o ponto sem retorno após o qual a reversão significa ressincronizar o primário antigo.

O risco de cérebro dividido deve ser tratado explicitamente. Se a Region primária for particionada em vez de destruída, gravações nas duas Regions podem divergir. Cercar o primário antigo por retirada de DNS, isolamento por grupo de segurança e revogação de credenciais antes de promover o standby evita gravações duplicadas. Para projetos ativo-ativo, o modelo de consistência aceita janelas de divergência por projeto. A implementação profissional de DR nomeia as etapas de cerca, os portões de promoção e o procedimento de ressincronização para o retorno à Region primária, porque uma recuperação que cria dois primários trocou uma interrupção por corrupção de dados.

### Runbooks, automação e cadência de exercícios

Runbooks de automação do Systems Manager codificam as etapas de promoção com portões de aprovação, novas tentativas e notificações. Pipelines de infraestrutura implantam ambientes de recuperação de forma idêntica à produção, e exercícios programados rodam por combinações de falha: perda de zona, perda de Region, restauração de corrupção de dados, e failover só de DNS. Cada exercício registra o tempo de detecção, o tempo de decisão, a duração da promoção, o atraso de dados na promoção e o tempo de recuperação voltado ao usuário, em relação aos objetivos. Achados viram chamados, com donos, e a versão do runbook usada no exercício é registrada, para que o próprio procedimento fique sob controle de mudanças.

A prontidão operacional também cobre as pessoas. A equipe de plantão precisa de credenciais temporárias pré-autorizadas para a conta de recuperação, templates ensaiados de comunicação para clientes e reguladores, e acesso a painéis na Region de recuperação. Controles de raio de impacto do game day impedem que um exercício se torne um incidente. O exame espera respostas de DR que combinem a escolha de estratégia da lição anterior com essas mecânicas de implementação: DNS com verificações de integridade, replicação medida, promoção cercada, runbooks automatizados e objetivos exercitados.

## Como funciona na prática

Automatize a promoção como um runbook, cerque o primário antigo, e exercite o failover de DNS mais o de dados juntos. O bloco de comandos cria o formato de parâmetros da verificação de integridade do Route 53 usada para o endpoint primário.

```bash
aws route53 create-health-check --caller-reference payments-primary-2026 --health-check-config Type=HTTPS,FullName=payments.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,RequestInterval=30,MeasureLatency=true
```

Passo 1: publique registros de failover com um TTL de trinta a sessenta segundos, verificações de integridade sondando o endpoint real de prontidão, e alarmes sobre mudanças de estado da verificação de integridade para o canal de incidentes.

Passo 2: implante as duas Regions a partir de um único pipeline, com migrações de esquema aplicadas aos armazenamentos de dados do standby no mesmo cronograma, e alarme continuamente sobre o atraso de replicação em relação ao orçamento de RPO.

Passo 3: codifique a promoção em um runbook de automação do Systems Manager: cerque o primário, verifique o atraso, promova os armazenamentos de dados, escale a camada standby, mude o peso do DNS, execute testes de fumaça, e notifique os interessados em cada portão.

Passo 4: exercite trimestralmente, com cenários rotativos, cronometre cada fase, e arquive as lacunas como mudanças de pipeline ou de runbook. Ensaie o retorno à Region primária depois do exercício, incluindo a ressincronização das gravações feitas na Region standby.

### Comparação

| Elemento de recuperação | Falha que previne | Evidência dos exercícios |
| --- | --- | --- |
| Registros de failover com TTL curto | Usuários com cache em um endpoint primário com falha | Duração do failover medida pelo cliente |
| Verificações de integridade calculadas | Failover falso em uma única sonda | Linha do tempo dos estados da verificação de integridade |
| Cerca antes da promoção | Gravações de cérebro dividido em duas Regions | Registro de isolamento do primário antigo |
| Mesmo pipeline nas duas Regions | Deriva de esquema no standby | Relatório de paridade de versões de implantação |
| Runbook automatizado de promoção | Etapas improvisadas sob pressão | Log cronometrado de execução do runbook |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Definir um TTL longo em registros de failover e culpar o DNS quando os usuários permanecem no endpoint com falha.
- Promover um standby cujo esquema está atrasado em relação à produção, por migrações não aplicadas.
- Promover sem cercar um primário particionado, criando gravações divergentes.
- Manter as etapas de promoção em mensagens de chat em vez de runbooks versionados.
- Exercitar apenas a restauração do banco de dados, enquanto o DNS e o escalonamento do aplicativo ficam não testados.

## Foco do exame

- Acione o failover de tráfego com verificações de integridade e valores curtos de TTL.
- Implante e migre as duas Regions a partir de um único pipeline, para evitar deriva.
- Cerque o primário antigo antes de promover o standby.
- Codifique a promoção, os testes de fumaça e as notificações em runbooks de automação.
- Exercite o caminho completo e registre os objetivos alcançados por fase.

## Resumo

- O TTL de DNS decide com que rapidez os clientes honram o failover.
- Verificações de integridade devem sondar a prontidão real, e não a abertura da porta.
- A promoção sem cerca arrisca dados de cérebro dividido.
- Runbooks sob controle de mudanças vencem a recuperação improvisada.
- O retorno à Region primária faz parte do projeto.
