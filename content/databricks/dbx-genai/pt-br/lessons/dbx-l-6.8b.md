---
id: dbx-l-6.8b
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-6.8
lang: pt-br
title: 'Acompanhamento com AI Gateway em profundidade: perguntas de uso, perguntas de payload e limites'
summary: Perguntas de uso, payload e limites precisam de evidência diferente de gateway. Revisões de atribuição fatiam por serviço, chamador,
  causa e tempo. Revisões de payload são delimitadas, governadas e rotuladas por defeito. Revisões de limites usam janelas de pico, nunca médias
  semanais. Cada achado sai com um dono e uma alavanca nomeada.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
  title: Governance for model serving endpoints (Databricks docs)
  checked: 2026-12-10
  expect:
  - Enable inference tables
  - Rate limits
- url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
  title: Set up production monitoring (Databricks docs)
  checked: 2026-12-10
  expect:
  - production monitoring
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
Recursos de gateway estão habilitados, mas revisões ainda confundem tipos de evidência. O financeiro traz capturas de payload para uma reunião de custo, operações traz totais de tokens para um incidente de conteúdo e uma violação de limite de taxa é debatida usando médias semanais. O engenheiro deve executar revisões de acompanhamento que combinem cada pergunta com sua evidência de gateway e produzam achados por serviço com donos.
:::

## O que você precisa saber

### Separe as três perguntas de revisão antes de abrir dados

Perguntas de uso perguntam quem consumiu o quê. Perguntas de payload perguntam o que foi dito. Perguntas de limite perguntam se volume violou limites configurados e quando. Cada pergunta lê registros diferentes de gateway com granularidade e retenção diferentes. Abrir a evidência errada primeiro desperdiça a revisão e produz bobagem confiante, como atribuir um incidente de conteúdo a partir de totais de tokens. A agenda da revisão começa, portanto, classificando perguntas e depois consultando as tabelas de uso, tabelas de inferência ou sinais de limite correspondentes. Enunciados de exame codificam o tipo de pergunta em seus substantivos: tokens e chamadores significam uso, pedidos e respostas significam payload, violações e tetos significam limites. Classifique primeiro e o caminho de evidência é mecânico.

### Revisões de uso atribuem com dimensões e alinhamento temporal

Revisões de gasto em tokens fatiam registros de uso por serviço, chamador ou identidade de carga, modelo e janela de tempo, e depois alinham picos a lançamentos, trabalhos e eventos de tráfego. A decomposição de crescimento separa mais pedidos de pedidos maiores e de multiplicação por novas tentativas, usando as classes de causa da lição de custo. Achados nomeiam o serviço e a identidade donos de cada direcionador com a alavanca aplicada. O acesso de leitores às tabelas de sistema de uso segue a governança do espaço de trabalho para essas tabelas. Uma revisão que termina com tokens totais do espaço de trabalho produziu uma manchete sem dono. Atribua a um serviço e a uma causa, ou a reunião não terminou seu trabalho.

### Revisões de payload amostram incidentes com disciplina de privacidade

A investigação de payload começa de uma janela delimitada de incidente ou conjunto amostrado de pedidos em tabelas de inferência, lendo prompts, contexto recuperado onde registrado, respostas e sinais associados juntos. O tratamento de conteúdo sensível segue regras de mascaramento e retenção, e o acesso fica com respondedores de incidentes e papéis de conformidade. A seleção da amostra importa: pedidos em formato de reclamação e janelas de violação revelam classes que amostras aleatórias perdem. Achados são rotulados por classe de defeito e roteados a donos, ecoando a disciplina de revisão qualitativa. Enunciados de exame que descrevem revisores lendo payloads brutos sem limites ou permissões estão culpando o método de revisão. Delimite a amostra, governe o acesso, rotule defeitos e roteie donos.

### Revisões de limites testam tetos contra comportamento por classe de identidade

Achados de limite de taxa comparam consultas ou tokens observados por minuto contra tetos configurados por serviço e classe de identidade, usando janelas de pico em vez de médias semanais que escondem explosões. O tratamento de violações declara se o serviço limitou, enfileirou ou errou, e quais explosões legítimas o teto deve absorver após ajuste. Cotas de espaço de trabalho para modelos gerenciados formam um teto separado lido da documentação atual, e não um substituto de limites configurados. A saída da revisão é uma decisão de limite por classe com propriedade de violações. Enunciados que mencionam uso médio dentro de um incidente de explosão testam raciocínio de janela de pico. A maturidade do acompanhamento de gateway aparece em revisões que mantêm as três evidências separadas e em nível de minuto onde limites exigem.

## Como funciona na prática

O exemplo codifica roteamento de revisão por tipo de pergunta. Uma revisão real vincula cada linha aos sinais governados de uso, inferência e limite que o gateway do espaço de trabalho fornece.

```python
REVIEWS = [
    {'question': 'who spent the tokens', 'evidence': 'usage tables by service and caller'},
    {'question': 'what was said in the incident', 'evidence': 'bounded inference payload sample'},
    {'question': 'did a cap breach and when', 'evidence': 'per minute limit signals by identity class'},
]
```

Execute as perguntas da liderança pelo roteador. A reunião de custo recebe fatias de uso por serviço e chamador alinhadas a eventos de mudança, e não capturas de payload. O incidente de conteúdo recebe uma amostra de payload delimitada, com acesso governado e defeitos rotulados. O debate de explosão recebe evidência por minuto contra tetos por classe, onde médias são expostas como granularidade errada. Cada achado sai da sala com um dono e uma alavanca, que é o que o acompanhamento existe para produzir. No exame, descompassos de tipo de evidência são a armadilha em quase todo enunciado de gateway. Classifique a pergunta por seus substantivos, abra os registros de gateway correspondentes na granularidade correspondente e mantenha disciplina de privacidade nos payloads. Esse hábito de roteamento é a profundidade que esta lição dividida adiciona.

Atas de revisão devem registrar identificadores de evidência ao lado de achados, como janelas de consulta de tabela de uso, identificadores de amostras de inferência e registros de violação de limite. Essas referências permitem que interessados ausentes verifiquem conclusões e que a próxima revisão comece de evidência, em vez de afirmações parafraseadas. A retenção dos próprios identificadores segue a governança dos registros subjacentes, com acesso correspondente ao público da revisão. Prazos para ações de alavanca ligam cada achado a um dono e a uma data, ênfase desta lição. Respostas de exame que descrevem análise completa sem trilha registrada de evidência perdem a camada de responsabilização. O acompanhamento de gateway vale apenas pelos achados que pode provar depois.

### Comparação

| Pergunta de revisão | Evidência correta | Armadilha de evidência errada |
| --- | --- | --- |
| Atribuição de tokens | Tabelas de uso fatiadas por serviço, chamador e janela | Anedotas de payload oferecidas como totais |
| Conteúdo de incidente | Amostra delimitada de payload de inferência com rótulos | Totais de tokens oferecidos como prova de conteúdo |
| Momento da violação de teto | Sinais de limite por minuto por classe de identidade | Médias semanais escondendo a explosão |
| Decomposição de causa de custo | Uso alinhado a lançamentos e novas tentativas | Gasto total citado sem dono de causa |

O tipo de pergunta seleciona tipo e granularidade de evidência. Misturar os dois produz revisões erradas e confiantes.

A equipe financeira pergunta quantas solicitações um projeto fez. A equipe de qualidade pergunta por que uma resposta específica omitiu uma citação. Comece com registros de uso para a primeira pergunta. Para a segunda, verifique se há detalhes autorizados da solicitação ou um rastro. Contagens agregadas não conseguem recuperar o conteúdo de uma interação individual.

:::predict A equipe financeira apresenta capturas de tela de cargas úteis em uma análise de custos, operações usa médias semanais de tokens para investigar uma violação de limite de taxa e ninguém consegue associar as solicitações aos chamadores. Que evidência deve responder a cada pergunta?
Use registros de uso de tokens e chamadores para atribuir custos, registros de cargas úteis para investigar conteúdo e evidências do limite de taxa por janela de tempo para a violação. Médias semanais podem ocultar um pico. Preserve os controles de acesso e a retenção dos dados de carga útil.
:::

:::warning Armadilhas comuns
- Trazer payloads a reuniões de atribuição e totais de tokens a incidentes de conteúdo.
- Julgar tetos de taxa por médias semanais que apagam explosões em nível de minuto.
- Amostrar payloads sem limites, rótulos ou disciplina de permissões de leitura.
- Terminar revisões com totais do espaço de trabalho que não nomeiam dono de serviço nem alavanca.
- Confundir cotas de modelos gerenciados com limites de taxa configurados por identidade.
:::

:::exam-lens Foco do exame
- Classifique perguntas de acompanhamento primeiro como perguntas de uso, payload ou limite.
- Atribua gasto por serviço, chamador, causa e janelas alinhadas à mudança.
- Investigue incidentes de payload a partir de amostras delimitadas e governadas com rótulos de defeito.
- Julgue tetos por picos por minuto por classe de identidade com donos de violações.
:::

## Resumo

- Perguntas de uso, payload e limites precisam de evidência diferente de gateway.
- Revisões de atribuição fatiam por serviço, chamador, causa e tempo.
- Revisões de payload são delimitadas, governadas e rotuladas por defeito.
- Revisões de limites usam janelas de pico, nunca médias semanais.
- Cada achado sai com um dono e uma alavanca nomeada.
