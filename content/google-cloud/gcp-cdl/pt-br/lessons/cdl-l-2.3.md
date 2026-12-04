---
id: cdl-l-2.3
exam: gcp-cdl
lang: pt-br
title: "Analytics inteligente e streaming: Looker, BigQuery, Pub/Sub, Dataflow e Managed Service for Apache Spark"
summary: "Como o Looker leva dados governados a todas as equipes, por que analytics de streaming em tempo real importa e quais produtos do Google Cloud constroem pipelines de dados modernos."
---

## Cenário

Uma empresa de transporte por aplicativo vê erros de preço dinâmico nas noites de sexta. Motoristas reclamam que o app mostrava alta demanda em um bairro quando os passageiros estavam em outro. A causa é simples: os relatórios de demanda são gerados uma vez por noite com os dados do dia anterior. Enquanto isso, gerentes de cada cidade mandam e-mails à equipe de dados pedindo planilhas personalizadas, e a equipe tem três semanas de fila. O chefe de operações escreve ao diretor de dados: "Precisamos de dados de demanda ao vivo, e os gerentes de cidade precisam responder às próprias perguntas."

Duas ideias resolvem isso: **analytics de streaming** para dados ao vivo e **business intelligence (BI)** que qualquer pessoa possa usar com segurança.

## O que você precisa saber

### O Looker e a democratização dos dados

O **Looker** é a plataforma de business intelligence do Google Cloud. Sua ideia central é uma **camada semântica**, escrita em uma linguagem de modelagem chamada **LookML**. Especialistas em dados definem as métricas de negócio uma vez, como "passageiro ativo" ou "corrida concluída", e o Looker gera o SQL para cada pergunta.

Democratizar dados significa que mais pessoas podem explorar e usar dados sem escrever SQL nem esperar a equipe de dados. O Looker faz isso mantendo todos nas mesmas definições. Um gerente de cidade filtra corridas por bairro e hora; o número bate com o que finanças vê, porque os dois usam o mesmo modelo.

### BigQuery com Looker

O Looker consulta os dados onde eles estão, então com o BigQuery ele lê o warehouse diretamente em vez de copiar extrações. O guia do exame destaca três valores:

- **Relatórios e dashboards em tempo real** sobre dados recentes no BigQuery.
- **Exploração self-service** para usuários de negócio, sobre métricas governadas.
- **Integração dos dados em fluxos de trabalho**, como envios agendados, alertas quando uma métrica passa de um limite ou insights embutidos em outras aplicações.

### Por que o streaming em tempo real importa

O processamento em lote coleta dados e os processa depois, por exemplo toda noite. O **streaming** processa eventos continuamente, à medida que chegam. Muitas decisões perdem valor a cada minuto de atraso:

- Preço e equilíbrio de demanda em transporte por aplicativo ou no varejo.
- Detecção de fraude em pagamentos com cartão.
- Monitoramento de máquinas e sensores para evitar falhas.
- Personalização de uma oferta enquanto o cliente ainda está no app.

Analytics em tempo real permite que a empresa reaja enquanto o evento ainda importa.

### Produtos que modernizam pipelines de dados

- O **Pub/Sub** é um serviço de mensagens assíncrono e escalável. Produtores (como o app do passageiro) publicam mensagens de eventos em um tópico; assinantes as recebem. Ele desacopla sistemas, para que o app não espere o processamento posterior, e absorve picos.
- O **Dataflow** é um serviço totalmente gerenciado de processamento em streaming e em lote, baseado no modelo de código aberto **Apache Beam**. Ele limpa, enriquece, agrega e agrupa eventos em janelas, e grava os resultados em repositórios como o BigQuery. Escala os workers automaticamente.
- O **Managed Service for Apache Spark** roda o Apache Spark e ferramentas de código aberto relacionadas (como Hadoop) como serviço gerenciado. Serve a equipes que já têm jobs Spark e querem movê-los sem reescrever, ou que precisam do ecossistema Spark para processamento de dados e machine learning. (Este serviço se chamava antes Dataproc.)
- O **BigQuery** guarda e analisa os resultados, incluindo dados recebidos continuamente por streaming.

| Produto | Papel no pipeline | Escolha quando |
|---|---|---|
| Pub/Sub | Ingerir e entregar mensagens de eventos | Muitos produtores enviam eventos; você precisa de desacoplamento |
| Dataflow | Processar streams e lotes (Apache Beam) | Você precisa de transformação gerenciada e com escala automática |
| Managed Service for Apache Spark | Rodar cargas Spark e Hadoop | Código Spark existente ou habilidades em Spark |
| BigQuery | Armazenar e analisar | Análise SQL sobre dados grandes e recentes |
| Looker | Modelar, visualizar, compartilhar | BI self-service governado e dashboards |

### Lote e streaming lado a lado

O streaming não substitui o lote em todo lugar. Relatórios financeiros mensais, resumos fiscais anuais e o treinamento de modelos grandes podem rodar em lote, porque ninguém precisa da resposta em segundos e jobs em lote costumam ser mais baratos. Um bom desenho faz uma pergunta por caso de uso: com que rapidez o valor desta resposta cai? Se a resposta é "em minutos", use streaming. Se é "pode esperar até amanhã", o lote serve. O Dataflow ajuda aqui porque o mesmo modelo de pipeline do Apache Beam funciona nos dois modos, então a equipe não precisa aprender duas ferramentas.

### Quem usa o quê

Engenheiros de dados constroem e operam os pipelines com Pub/Sub, Dataflow e Managed Service for Apache Spark. Analistas e modeladores de dados escrevem o LookML que define as métricas compartilhadas. Usuários de negócio abrem dashboards e explorações no Looker, configuram alertas e agendam relatórios. Executivos veem os mesmos números na reunião semanal. Cada grupo trabalha no seu nível, e todos leem os mesmos dados governados no BigQuery. É isso que o exame quer dizer com analytics inteligente agregando valor a toda a empresa.

## Como funciona na prática

A equipe de dados desenha um pipeline de demanda ao vivo.

```text
Rider app / driver app
   | trip_requested, driver_location events
   v
Pub/Sub topic: ride-events
   v
Dataflow streaming job
   + drop malformed events
   + map GPS to district
   + count requests and free drivers per district, 1-minute windows
   v
BigQuery table: demand_by_district (updated every minute)
   v
Looker
   + LookML model: "open requests", "available drivers", "demand ratio"
   + dashboard per city, auto refresh
   + alert: demand ratio > 2.0 for 5 minutes -> notify city ops
```

### O que mudou para o negócio

O preço dinâmico agora lê dados de um minuto atrás em vez de dados de ontem. Os gerentes de cidade abrem o próprio dashboard no Looker e filtram por bairro e hora. A fila da equipe de dados diminui porque as pessoas respondem às próprias perguntas com definições compartilhadas.

### Onde o Spark entra

A empresa também tem um job Spark antigo que calcula notas de motoristas toda semana. Reescrevê-lo não é prioridade, então ele vai para o Managed Service for Apache Spark como está, lendo e gravando tabelas do BigQuery. A compatibilidade com código aberto protege o investimento.

## Armadilhas comuns

- **Tratar BI como apenas gráficos.** O valor do Looker são métricas governadas e compartilhadas e a integração a fluxos de trabalho, não só visuais.
- **Usar lote onde minutos importam.** Se a decisão expira rápido, use streaming.
- **Confundir Pub/Sub com processamento.** O Pub/Sub move mensagens; o Dataflow as transforma.
- **Reescrever jobs Spark que funcionam sem motivo.** O Managed Service for Apache Spark os roda como estão.
- **Copiar dados em muitas extrações.** Consultar o BigQuery diretamente evita cópias desatualizadas e conflitantes.

## Foco do exame

- Explicar como o Looker democratiza dados por meio de um modelo semântico compartilhado.
- Descrever o valor do Looker sobre o BigQuery: dashboards em tempo real, self-service e integração a fluxos de trabalho.
- Explicar por que analytics de streaming importa para decisões sensíveis ao tempo.
- Associar Pub/Sub, Dataflow e Managed Service for Apache Spark a seus papéis no pipeline.

## Resumo

- O Looker dá a todos acesso governado aos dados por meio de modelos LookML.
- Looker sobre BigQuery entrega dashboards recentes, alertas e insights embutidos.
- O streaming processa eventos quando acontecem; o lote processa depois.
- O Pub/Sub ingere eventos, o Dataflow os processa, o BigQuery armazena e analisa.
- O Managed Service for Apache Spark roda cargas Spark e Hadoop existentes.
