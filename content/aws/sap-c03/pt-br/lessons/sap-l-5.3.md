---
id: sap-l-5.3
exam: sap-c03
lang: pt-br
title: "Projetar soluções de observabilidade e monitoramento: métricas, logs, traces e SLOs"
summary: "['Sintomas vencem sinais vitais de infraestrutura para plantão.', 'Logs devem sobreviver às instâncias que os produziram.', 'Traces localizam a dependência que as métricas apenas suspeitam.', 'Orçamentos de erros convertem confiabilidade em governador de liberações.', 'Sinais de observabilidade são arquitetura precificada, como qualquer carga.']"
---

## Cenário

Um serviço de checkout falha devagar por quarenta minutos, enquanto os painéis mostram servidores verdes. A CPU está normal, ninguém rastreia qual dependência posterior desacelerou, os logs do aplicativo ficam em instâncias que foram substituídas, e o primeiro sinal do cliente é um post na rede social. Você precisa de um projeto de observabilidade, entre métricas, logs e traces, com objetivos de nível de serviço que digam aos operadores o que os usuários realmente vivenciam.

## O que você precisa saber

### Métricas e alarmes atrelados à experiência do usuário

O Amazon CloudWatch coleta métricas de serviços da AWS e de aplicativos, guarda-as com camadas de retenção, e alarme sobre violações de limite, detecção de anomalias e condições compostas. Métricas de serviço, como contagens de requisições do balanceador de carga, tempos de resposta dos destinos e taxas de 5XX, descrevem o comportamento voltado ao usuário melhor do que a CPU do host. Métricas personalizadas do aplicativo e o CloudWatch Embedded Metric Format permitem que o código emita sinais de negócio, como conclusões de checkout e percentis de latência de pagamento, no mesmo sistema de alarmes. O projeto de alarmes segue os sintomas que os usuários sentem: razão de erros, percentis de latência e saturação do recurso restritivo, com limites derivados dos objetivos de nível de serviço em vez de números redondos.

O projeto de painéis espelha as perguntas que os operadores fazem durante incidentes. Um painel de serviço mostra taxa de requisições, razão de erros, percentis de latência, integridade das dependências posteriores e marcadores de implantação numa única visão. Painéis de infraestrutura, como atividade do Auto Scaling e conexões a banco de dados, suportam o diagnóstico depois que os alarmes de sintoma disparam. Alarmes compostos suprimem tempestades de alarmes filhos quando uma condição pai conhecida os explica. O roteamento de alarmes alcança o plantão dono pelo SNS e por ferramentas de incidente, com links de runbook anexados, porque um alarme sem dono e sem runbook é uma notificação para ninguém.

### Logs que sobrevivem às instâncias e respondem a perguntas

Logs de aplicativo enviados para o CloudWatch Logs sobrevivem à substituição de instância e se agregam entre frotas para busca. Logs estruturados em JSON, com identificadores de correlação e campos de serviço, versão e tenant, tornam práticas as consultas entre serviços. O projeto de ingestão de logs controla o custo por períodos de retenção, filtros de métrica que extraem sinais contáveis de eventos de log, e filtros de assinatura que transmitem eventos selecionados para o armazenamento analítico ou ferramentas de segurança. O envio baseado em agente a partir de EC2 e do local, o FireLens para contêineres, e padrões de entrega de logs do Lambda cobrem as principais fontes. Logging de depuração de alto volume é amostrado ou controlado por nível, porque o custo de log e o atraso de ingestão são resultados de arquitetura.

O CloudTrail complementa os logs de aplicativo registrando a atividade de API para perguntas de segurança e auditoria, enquanto os VPC Flow Logs registram conversas de rede. As três classes de log respondem a perguntas diferentes de incidente, e pertencem a camadas de retenção ajustadas às necessidades de investigação. Dados sensíveis em logs são um defeito de projeto a prevenir, com disciplina de campo estruturado e mascaramento, porque logs são copiados amplamente e retidos por muito tempo. Filtros de métrica baseados em log podem transformar uma string específica de erro em um alarme, quando não existe métrica personalizada, o que é uma ponte pragmática enquanto a instrumentação adequada é construída.

### Rastreamento distribuído e mapas de serviço

O AWS X-Ray coleta traces que mostram o caminho de uma requisição entre serviços, com segmentos mostrando a latência posterior e os erros por salto. O mapa de serviço visualiza dependências e volume de tráfego, o que identifica a dependência lenta do cenário mais rápido do que as métricas de host. Regras de amostragem equilibram a completude dos traces contra custo e sobrecarga, mantendo traces de cabeça para visibilidade ampla, e amostragem de cauda para erros e requisições lentas, onde suportado. A instrumentação OpenTelemetry alimenta igualmente fornecedores e o X-Ray, então o investimento em tracing não fica preso a um único backend. Identificadores de trace propagados nos logs correlacionam uma requisição lenta entre logs, métricas e traces de serviços, durante a investigação.

O tracing detecta modos de falha que as métricas ocultam, como uma dependência lenta consumindo pools de threads, enquanto a CPU agregada permanece normal, e tempestades de novas tentativas entre dois serviços que inflam contagens sem erros. A detecção de anomalias sobre a latência dos traces e os padrões de erro faz emergir caminhos em degradação antes que os limites disparem. O projeto registra taxas de amostragem por serviço, retenção para traces, e convenções de identificador de correlação, como padrões de plataforma. A observabilidade é, por fim, governada por objetivos de nível de serviço e orçamentos de erros de propriedade das equipes de serviço, com painéis e alarmes gerados a partir das definições de SLO em vez de ajustados à mão por incidente.

### SLOs, orçamentos de erros e aprendizado operacional

Um objetivo de nível de serviço declara a meta de experiência do usuário, como 99,9 por cento de checkouts bem-sucedidos em trinta dias, ou latência p95 abaixo de 400 ms. O complemento é o orçamento de erros, a quantidade permitida de falhas que troca trabalho de confiabilidade por velocidade de recursos. Alarmes de taxa de queima em múltiplas janelas detectam o consumo rápido do orçamento durante incidentes, e tendências lentas de consumo antes que o objetivo mensal falhe. Marcadores de implantação e registros de mudança nos painéis permitem que os operadores separem incidentes de mudança ruim de incidentes de infraestrutura, em minutos. Revisões pós-incidente convertem lacunas de alarme em backlog de instrumentação de propriedade da equipe de serviço.

O custo de observabilidade é projetado como qualquer outro custo de carga. Resolução e retenção de métricas, volume de ingestão de logs, amostragem de traces e cardinalidade de métricas personalizadas carregam cada um cobranças que escalam com instrumentação descuidada. A disciplina de cardinalidade evita dimensões de alta cardinalidade por usuário ou por pedido nas métricas, reservando esses campos para logs e traces. Camadas de retenção correspondem às janelas de investigação de cada classe de sinal. O exame espera que respostas de observabilidade combinem métricas e alarmes do CloudWatch, logs centralizados, tracing distribuído, alertas baseados em SLO e retenção consciente de custo dos sinais, num único modelo operacional, com donos e runbooks anexados a todo alarme.

## Como funciona na prática

Instrumente o checkout com métricas de sintoma, logs estruturados centralizados e tracing do X-Ray, e depois alarme sobre a queima do SLO. O bloco de comandos cria um formato de alarme de latência e lista grupos de log do serviço.

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-p95-latency --namespace AWS/ApplicationELB --metric-name TargetResponseTime --statistic p95 --period 300 --threshold 0.4 --comparison-operator GreaterThanThreshold --evaluation-periods 2 --alarm-actions arn:aws:sns:us-east-1:111122223333:checkout-alerts --region us-east-1
aws logs describe-log-groups --log-group-name-prefix /checkout --region us-east-1
```

Passo 1: emita métricas de requisições, erros e latência por serviço, com dimensões de versão de implantação, e monte painéis chaveados pelo SLO do checkout em vez da utilização de host.

Passo 2: envie logs JSON estruturados para o CloudWatch Logs, com identificadores de correlação em cada registro, defina a retenção por classe de log, e crie filtros de métrica para as principais assinaturas de erro do aplicativo.

Passo 3: instrumente os serviços com tracing por X-Ray ou OpenTelemetry, configure a amostragem que retém erros e traces lentos, e propague identificadores de trace para os logs, para correlação entre sinais.

Passo 4: defina o SLO do checkout e o orçamento de erros, crie alarmes de taxa de queima em múltiplas janelas, roteados ao plantão dono, com links de runbook, e ensaie um game day de dependência lenta para provar o tempo de detecção.

### Comparação

| Sinal | Responde | Fique atento ao custo em |
| --- | --- | --- |
| Métricas e alarmes do CloudWatch | Os usuários estão tendo sucesso, e com que rapidez | Cardinalidade e retenção de métricas personalizadas |
| Logs centralizados | O que exatamente aconteceu nesta requisição | Volume de ingestão e janelas de retenção |
| Traces distribuídos | Qual salto consumiu o tempo | Taxa de amostragem em caminhos de alto volume |
| CloudTrail e logs de fluxo | Quem chamou o quê, e por onde o tráfego fluiu | Escopo de eventos de dados e volume de consultas |
| Alarmes de taxa de queima do SLO | Estamos gastando o orçamento de erros perigosamente | Proliferação de painéis sem donos |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Alarmar sobre CPU de host, enquanto os sinais de erro e latência voltados ao usuário ficam sem medição.
- Deixar logs de aplicativo em instâncias que o Auto Scaling substitui durante incidentes.
- Métricas personalizadas de alta cardinalidade, por usuário ou pedido, que explodem o custo sem percepção.
- Tracar com amostragem completa em todo caminho, independentemente do volume e do orçamento.
- Criar alarmes sem dono, runbook nem roteamento para a equipe de serviço.

## Foco do exame

- Alarme sobre métricas de sintoma do usuário, derivadas de SLOs.
- Envie logs estruturados centralmente, com identificadores de correlação e camadas de retenção.
- Trace requisições entre serviços para encontrar o salto lento.
- Roteie todo alarme para um dono, com link para runbook.
- Projete a retenção dos sinais e a cardinalidade pensando em custo, e também em percepção.

## Resumo

- Sintomas vencem sinais vitais de infraestrutura para plantão.
- Logs devem sobreviver às instâncias que os produziram.
- Traces localizam a dependência que as métricas apenas suspeitam.
- Orçamentos de erros convertem confiabilidade em governador de liberações.
- Sinais de observabilidade são arquitetura precificada, como qualquer carga.
