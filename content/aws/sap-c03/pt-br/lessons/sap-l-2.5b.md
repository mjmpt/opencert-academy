---
id: sap-l-2.5b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.5
lang: pt-br
title: 'Governança de IA responsável: avaliação, monitoramento e supervisão humana para sistemas de ML'
summary: Métricas de equidade pertencem ao lado das métricas de precisão na aprovação. O monitoramento de deriva detecta mudanças do mundo que
  verificações de integridade perdem. Superações são sinal de treinamento e evidência de governança, e não defeitos. A pontuação em sombra prova
  um modelo candidato antes que ele decida. A reprodutibilidade de decisões passadas exige modelos e dados versionados.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI (AWS)
  checked: 2026-12-10
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: Amazon Bedrock overview (AWS)
  checked: 2026-12-10
  expect:
  - bedrock
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend (AWS)
  checked: 2026-12-10
  expect:
  - comprehend
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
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
Um credor usa um modelo de aprendizado de máquina para marcar candidaturas para revisão. Reguladores perguntam como o modelo foi testado quanto a viés entre grupos protegidos, o que acontece quando os dados de entrada derivam, quem pode anular uma marcação, e como um candidato pode obter uma decisão humana. A equipe de ciência de dados tem notebooks e um endpoint implantado, mas nenhum monitoramento formal nem trilha de revisão. Você precisa de uma governança que cubra o ciclo de vida do modelo, dos dados de treinamento ao comportamento de anulação.
:::

## O que você precisa saber

### Avaliação antes da implantação

A IA responsável começa com os dados de treinamento e o projeto de avaliação. O Amazon SageMaker Clarify pode analisar conjuntos de dados e modelos quanto a medidas de viés e informações de explicabilidade antes e depois da implantação. Conjuntos de avaliação devem representar a população que o modelo vai pontuar, incluindo grupos protegidos onde a regulamentação exige análise de impacto dispar, reservados dos dados de treinamento para que as métricas sejam honestas. Limites de desempenho cobrem medidas no estilo precisão e medidas de equidade juntas, porque um modelo pode ser preciso na média enquanto falha em um subgrupo. Cartões de modelo ou documentação equivalente registram o uso pretendido, a proveniência dos dados de treinamento, os resultados da avaliação, as limitações conhecidas e os usos proibidos.

Para sistemas generativos, a mesma disciplina aparece como conjuntos offline de avaliação, com casos adversariais e fora do escopo, verificações de citação e comportamento de recusa, como tratado na lição anterior. Para sistemas preditivos, o backtesting em períodos históricos e a análise de sensibilidade sobre recursos de entrada revelam fragilidade antes que os candidatos a vivenciem. A aprovação de implantação deve exigir o registro de avaliação, e não apenas um link de notebook. O exame trata a evidência de avaliação como um componente de arquitetura, com dono e localização, ao lado do próprio endpoint.

A reprodutibilidade de versões é a propriedade de governança que auditores e investigadores realmente testam. Uma decisão contestada meses depois exige a versão exata do modelo, a versão do pipeline de recursos, a configuração de limite e o snapshot de entrada que a produziram, retidos sob os mesmos controles de acesso dos dados de produção. A disciplina no estilo registro de modelos do SageMaker, o rastreamento de experimentos e o versionamento de dados transformam esse requisito em artefatos armazenados em vez de arqueologia de notebook. Os resultados das superações pertencem ao mesmo conjunto de registros, porque o desacordo do revisor concentrado em um segmento costuma ser o primeiro sinal mensurável de deriva ou viés que as métricas agregadas perdem. Gatilhos de retreinamento combinam então a revalidação programada com gatilhos por evento, como alarmes de deriva, picos na taxa de superação e mudanças na população de entrada vindas de um canal novo. Cada retreinamento repete a avaliação de viés e de qualidade antes da promoção, e a versão anterior permanece implantável até que a versão nova complete a comparação em sombra. Organizações que retêm essa cadeia podem responder exatamente a uma pergunta do regulador sobre qualquer decisão histórica, enquanto organizações que sobrescrevem endpoints no lugar só podem descrever o comportamento atual e torcer para que corresponda ao passado.

### Monitorar deriva, qualidade e resultados em produção

Modelos decaem conforme o mundo muda. O SageMaker Model Monitor acompanha deriva de dados, deriva do modelo e qualidade de previsão para endpoints implantados, usando linhas de base da distribuição de treinamento e trabalhos de estatísticas horários ou diários, emitindo métricas e alarmes do CloudWatch. A deriva de entrada, como um canal novo de candidatura com distribuições de campo diferentes, avisa que as pontuações podem estar sem confiabilidade mesmo quando o endpoint está tecnicamente saudável. O monitoramento de resultados compara previsões com resultados observados depois, onde os rótulos chegam, fechando o ciclo que métricas puras de deriva não conseguem fechar. Para serviços gerenciados de IA, a amostragem de qualidade das saídas e as taxas de revisão humana cumprem o papel análogo.

O monitoramento precisa de playbooks de resposta. Um alarme de deriva deve nomear a ação: pausar decisões automatizadas para o segmento afetado, voltar a um processo baseado em regras, retreinar com dados recentes e representativos, ou reverter para a versão anterior do modelo. Limites definidos durante a avaliação dão números ao playbook para agir. Implantações versionadas com pontuação em sombra permitem que um modelo candidato se prove no tráfego ao vivo sem afetar decisões. Monitoramento contínuo sem uma resposta definida é relatório, e não governança.

### Supervisão humana, superação e apelação

Decisões de alto impacto precisam de um caminho humano que seja real no projeto do sistema. O modelo do credor marca candidaturas para revisão em vez de recusar automaticamente, os revisores veem os códigos de motivo e os fatores-chave que o modelo usou, e as superações são registradas com a identidade do revisor e a justificativa. Os candidatos recebem os motivos de ação adversa derivados dos fatores do modelo e um caminho para pedir reconsideração humana com dados corrigidos. Esses fluxos são trabalho de projeto de produto e de API: a resposta do endpoint inclui campos de explicação, o sistema de casos armazena os resultados das superações, e os padrões de superação alimentam a revisão periódica de viés.

A governança atribui donos ao longo do ciclo de vida. A propriedade do risco do modelo fica fora da equipe de desenvolvimento, a revalidação periódica repete a avaliação com dados atuais, e mudanças em recursos, limites ou dados de treinamento acionam revisão proporcional ao impacto. O tratamento de incidentes cobre um viés ou uma falha de qualidade descoberta: congele o uso automatizado para o segmento, notifique o dono responsável, e preserve as versões do modelo e dos dados para investigação. O acesso aos dados de treinamento no SageMaker precisa da mesma disciplina de IAM, KMS e endpoints de VPC dos dados de produção. A resposta profissional apresenta avaliação, monitoramento, supervisão humana e responsabilidade versionada como um único sistema em torno do modelo.

## Como funciona na prática

Adicione a análise de viés do Clarify ao pipeline de treinamento e o Model Monitor ao endpoint, com captura de superações no sistema de casos. O bloco de comandos lista endpoints do SageMaker como o inventário ao qual anexar o monitoramento.

```bash
aws sagemaker list-endpoints --region us-east-1
aws sagemaker describe-endpoint --endpoint-name lending-review --region us-east-1
```

Passo 1: documente o uso pretendido, os usos proibidos e o impacto da decisão. Monte dados de avaliação que representem cada segmento de candidatos, execute a análise de viés e de explicabilidade do Clarify, e registre as métricas de grupo ao lado das métricas de precisão no registro de aprovação do modelo.

Passo 2: implante por um endpoint versionado, com pontuação em sombra para candidatos. Ative o Model Monitor com linhas de base dos dados de treinamento e alarmes do CloudWatch para desvios de deriva de dados, deriva do modelo e qualidade de previsão.

Passo 3: devolva códigos de motivo com cada marcação, exija revisão humana para recusas, e armazene as superações do revisor com justificativa no sistema de casos. Ofereça o caminho de apelação do candidato, com tratamento de dados corrigidos.

Passo 4: agende a revalidação periódica e revisões de deriva, com o dono do risco do modelo fora da equipe de desenvolvimento. Ensaie o caminho de congelamento: desative a marcação automatizada para um segmento e volte à revisão manual sem perder candidaturas.

### Comparação

| Etapa de governança | Mecanismo | Evidência de saída |
| --- | --- | --- |
| Avaliação pré-implantação | Análise de viés do Clarify e conjuntos reservados de testes | Cartão do modelo com métricas de grupo e de precisão |
| Lançamento controlado | Endpoint versionado e pontuação em sombra | Registro de comparação candidato versus vigente |
| Monitoramento em produção | Alarmes de deriva e qualidade do Model Monitor | Relatórios de deriva e ações de resposta |
| Supervisão humana | Códigos de motivo, superação do revisor, caminho de apelação | Log de superações com justificativa e revisor |
| Garantia periódica | Revalidação programada por um dono independente | Relatório de revalidação e aprovações de mudança |

:::predict A precisão geral do modelo de crédito está estável, mas o Model Monitor aponta um novo canal de solicitação cujas distribuições de entrada diferem da linha de base de treinamento, e aumentam as revisões manuais nesse canal. O que a pessoa responsável pelo risco deve fazer antes de permitir decisões automatizadas nele?
Pause as decisões automatizadas no canal afetado, encaminhe os casos para revisão humana, preserve o modelo e as evidências de entrada e investigue a deriva e os padrões de intervenção. Revalide a qualidade e a equidade entre subgrupos com dados recentes representativos antes de decidir se um modelo corrigido pode voltar após uma comparação em modo sombra.
:::

:::warning Armadilhas comuns
- Implantar com base na precisão média sem jamais medir resultados para grupos protegidos.
- Monitorar só a integridade do servidor, de modo que a deriva de entrada degrada decisões sem ninguém perceber.
- Permitir que o modelo recuse automaticamente sem códigos de motivo, revisão humana nem caminho de apelação.
- Retreinar com dados recentes sem repetir a avaliação de viés para a versão nova.
- Manter versões do modelo e snapshots de treinamento irrecuperáveis para investigação.
:::

:::exam-lens Foco do exame
- Avalie viés, explicabilidade e precisão em dados reservados e representativos antes da aprovação.
- Monitore deriva e qualidade de previsão em produção, com playbooks de resposta alarmados.
- Mantenha revisão humana, códigos de motivo e caminhos de apelação no projeto da decisão.
- Versione modelos e dados para que qualquer decisão histórica possa ser reproduzida.
- Atribua propriedade independente do risco do modelo e revalidação periódica.
:::

## Resumo

- Métricas de equidade pertencem ao lado das métricas de precisão na aprovação.
- O monitoramento de deriva detecta mudanças do mundo que verificações de integridade perdem.
- Superações são sinal de treinamento e evidência de governança, e não defeitos.
- A pontuação em sombra prova um modelo candidato antes que ele decida.
- A reprodutibilidade de decisões passadas exige modelos e dados versionados.
