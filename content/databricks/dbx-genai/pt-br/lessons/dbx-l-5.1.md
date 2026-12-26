---
id: dbx-l-5.1
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-5.1
lang: pt-br
title: Usar técnicas de mascaramento como guardrails para atingir um objetivo de desempenho
summary: O mascaramento substitui valores sensíveis estruturados enquanto as interações continuam. O bloqueio continua correto para pedidos inseguros
  e acertos de segredos personalizados. Verificações de padrão tratam formatos de cartão e identificador de forma determinística. O mascaramento
  deve preceder registro e armazenamento, e não seguir a exibição. Amostras acionadas e de falso positivo provam o objetivo de desempenho.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies
  title: Guardrails for AI services (Databricks docs)
  checked: 2026-12-10
  expect:
  - Guardrails for AI services
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
  title: What is Unity Catalog (Databricks docs)
  checked: 2026-12-10
  expect:
  - Unity Catalog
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
Um assistente de suporte deve manter respostas úteis enquanto números de cartão e identificadores nacionais em trechos recuperados nunca chegam a usuários ou registros. Bloquear cada resposta que contém um padrão sensível quebraria ajuda legítima de faturamento, pois usuários frequentemente precisam que a discussão dos últimos dígitos seja mascarada, e não recusada. O engenheiro deve usar mascaramento como guardrail que atinja o objetivo de desempenho da resposta sem vazar dados sensíveis estruturados.
:::

## O que você precisa saber

### O mascaramento preserva a interação removendo o segredo

Um guardrail de mascaramento substitui valores sensíveis correspondentes por marcadores redigidos para a conversa continuar sem expor os dados subjacentes. O bloqueio serve a pedidos que não devem prosseguir, enquanto o mascaramento serve a respostas cujo conteúdo legítimo envolve um segredo substituível. O objetivo de desempenho no cenário é duplo: valores sensíveis não devem aparecer, e ajuda de faturamento deve permanecer utilizável. O mascaramento é a técnica que satisfaz as duas metades, onde um bloqueio geral satisfaz apenas a primeira. A detecção de dados sensíveis do Databricks ilustra a distinção, pois verificações baseadas em padrão podem mascarar valores estruturados como números de cartão, em vez de apenas negar interações. Enunciados de exame codificam o objetivo em uma cláusula sobre manter o serviço útil, e mascaramento é a técnica correspondente.

### Combine mascaramento com padrões estruturados e valores personalizados

O mascaramento baseado em padrão funciona bem para dados sensíveis estruturados com formatos reconhecíveis, como números de cartão de pagamento e identificadores governamentais, incluindo validação estilo checksum onde a plataforma a fornece. Segredos específicos da organização, como codinomes de projeto, precisam de regras personalizadas porque nenhum padrão genérico os conhece. Esses casos personalizados podem bloquear em vez de mascarar quando até o contexto do marcador é sensível. Posicione verificações de mascaramento nos limites onde segredos viajam: conteúdo recuperado entrando em prompts e saída indo para usuários e registros. Um enunciado que descreve um codinome em um trecho aponta para filtragem mais regras personalizadas de saída, enquanto um enunciado que descreve números de cartão em respostas de outro modo legítimas aponta para mascaramento por padrão. Nomear o formato dos dados seleciona a técnica.

### Mascare antes de registro, armazenamento e exibição

Um segredo mascarado apenas no momento da exibição já foi copiado para prompts, traces, tabelas de inferência e argumentos de ferramentas pelo caminho. A colocação do guardrail deve, portanto, mascarar também em limites de ingestão e recuperação, além da saída, para chunks e registros armazenados nunca carregarem os valores brutos. O objetivo de desempenho inclui operabilidade: valores mascarados em registros permanecem úteis para depurar contagens e padrões sem se tornarem um arquivo de segredos. Revisores devem inspecionar uma linha de registro de amostra e um trace de prompt de amostra após a configuração. Opções de exame que mascaram a resposta final mas registram pedidos brutos invertem a ordem de proteção e falham na cláusula do cenário que menciona registros ou evidência armazenada.

### Teste o mascaramento com amostras acionadas e legítimas

Testes de mascaramento incluem amostras acionadas para cada padrão, amostras legítimas que se assemelham a formatos sensíveis sem serem segredos e execuções de ponta a ponta provando que a ajuda de faturamento ainda conclui. Taxas de falso positivo importam porque mascaramento excessivo destrói o objetivo de desempenho na outra direção. Verificações determinísticas de padrão se comportam consistentemente, o que torna amostras de regressão estáveis entre mudanças de modelo. Registre por padrão contagens de acionamento e falsos positivos no monitoramento para novos tipos de documento não ampliarem silenciosamente a exposição. O exame espera este hábito de medição. Uma proposta de mascaramento sem amostras acionadas, sem amostras de falso positivo e sem inspeção de registros é uma promessa, e não um guardrail.

## Como funciona na prática

O exemplo codifica substituição por marcador para padrões estruturados como uma forma de função revisável. O mascaramento em produção usa as verificações de guardrail da plataforma anexadas ao serviço, com regras personalizadas para valores específicos da organização.

```python
PATTERNS_TO_MASK = ['payment card', 'national identifier']

def mask_value(value):
    # Production checks match structured formats and checksums before replacement.
    return '***MASKED***' if value else value
```

A função de marcador marca o contrato em vez de reimplementar detectores: valores estruturados correspondentes são substituídos, texto legítimo ao redor sobrevive e o valor bruto nunca chega à exibição ou ao armazenamento. A equipe de faturamento ainda pode discutir a referência mascarada com o cliente, que é o objetivo de desempenho preservado. Codinomes personalizados seguem o caminho adjacente de regra personalizada do domínio três, bloqueando onde marcadores ainda vazariam contexto. Quando a revisão pergunta onde o mascaramento fica, responda com limites: conteúdo recuperado entrante, respostas saintes e cada registro ou tabela que esses fluxos tocam. Mascare tarde e o segredo já viajou. Mascare nos limites e todo o pipeline permanece útil sem carregar valores brutos.

Revisões de mascaramento devem inspecionar artefatos armazenados, e não apenas respostas ao vivo. Amostre tabelas de fragmentos, traces de prompt e registros de inferência após a configuração e busque padrões brutos com os mesmos detectores usados no limite. Uma resposta final limpa ao lado de traces armazenados sujos significa que o mascaramento foi colocado tarde demais no fluxo. Trate a própria busca como um portão de lançamento com resultados registrados por armazenamento. Enunciados de exame ocasionalmente mencionam registros explicitamente para testar este raciocínio de colocação. O desenho correto mascara na ingestão e na recuperação, além da saída, e depois prova limpeza nos armazéns que revisores podem consultar depois, porque segredos em repouso são a violação que sobrevive ao fim da conversa.

### Comparação

| Técnica | Desfecho da interação | Melhor encaixe |
| --- | --- | --- |
| Mascaramento | Resposta continua com valores substituídos | Segredos estruturados dentro de ajuda legítima |
| Bloqueio | Interação negada | Pedidos inseguros e acertos de codinomes personalizados |
| Somente registro | Conteúdo completo flui, sinal registrado | Períodos de observação antes da aplicação |
| Filtragem de origem | Trechos sensíveis nunca entram em prompts | Segredos conhecidos no momento da ingestão |

O mascaramento atinge um objetivo duplo: nenhum valor sensível bruto e interações úteis que continuam.

Uma regra de ocultação remove todos os números, inclusive o código do produto necessário para encaminhar um reparo. Teste a regra em exemplos pareados com referências de produto e identificadores pessoais. Meça os valores protegidos que não foram detectados, os valores úteis perdidos e o tempo acrescentado à solicitação.

:::predict O assistente precisa ajudar com cobrança sem que números de cartão ou identificadores nacionais em trechos recuperados cheguem a usuários ou registros. Bloquear toda resposta com um padrão confidencial impediria ajuda legítima. Que proteção atende melhor aos dois objetivos?
Oculte valores estruturados correspondentes nos limites de entrada, recuperação, saída e registro, preservando o texto legítimo ao redor. Use bloqueio para codinomes personalizados ou solicitações inseguras quando a substituição não for suficiente e inspecione rastros e tabelas armazenados com os mesmos detectores.
:::

```oca-lab
{
  "id": "dbx-genai-5-1-mask-boundary",
  "type": "branch",
  "title": "Oculte valores confidenciais sem prejudicar a ajuda com cobrança",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "Uma resposta sobre cobrança precisa mencionar uma referência de cartão, mas o trecho recuperado inclui o número completo. Bloquear toda resposta com um padrão de cartão também impediria ajuda legítima com cobrança. O que o serviço deve fazer?",
      "choices": [
        {
          "label": "Oculte o número estruturado correspondente e preserve a explicação de cobrança ao redor.",
          "verdict": "best",
          "outcome": "A resposta continua útil sem expor o valor bruto",
          "explain": "A ocultação é adequada para valores estruturados confidenciais em uma ajuda legítima. Ela substitui o valor e permite que o contexto ao redor permaneça.",
          "next": "logs"
        },
        {
          "label": "Permita a resposta completa porque o cliente perguntou sobre cobrança.",
          "verdict": "avoid",
          "outcome": "O valor bruto do cartão chega ao usuário",
          "explain": "Uma solicitação legítima não justifica expor um identificador confidencial completo. O limite de saída ainda precisa de um controle."
        }
      ]
    },
    "logs": {
      "prompt": "A resposta exibida está ocultada, mas um rastro de inferência ainda contém o valor original. A proteção está completa?",
      "choices": [
        {
          "label": "Sim. Somente a saída visível ao cliente precisa ocultar o valor.",
          "verdict": "avoid",
          "outcome": "Valores confidenciais brutos continuam consultáveis nos registros armazenados",
          "explain": "Registros e rastros armazenados podem expor o mesmo valor depois que uma conversa termina. Eles fazem parte do limite protegido."
        },
        {
          "label": "Não. Aplique a mesma política de detecção e ocultação ao conteúdo recuperado e aos rastros armazenados; depois, verifique tabelas e registros.",
          "verdict": "best",
          "outcome": "Dados confidenciais são verificados nos limites de exibição e armazenamento",
          "explain": "Ocultar somente a resposta final é tarde demais se o conteúdo bruto já chegou a registros ou tabelas. Revise os artefatos armazenados com os mesmos detectores."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Bloquear cada resposta acionada e quebrar fluxos legítimos de ajuda de faturamento.
- Mascarar apenas a resposta exibida enquanto registros e traces mantêm valores brutos.
- Supor que padrões genéricos capturam codinomes específicos da organização sem regras personalizadas.
- Pular amostras de falso positivo para o mascaramento excessivo destruir silenciosamente a utilidade.
- Tratar mascaramento como redação de prompt em vez de verificação de guardrail no limite.
:::

:::exam-lens Foco do exame
- Escolha mascaramento quando segredos estruturados estão dentro de interações de outro modo legítimas.
- Prefira verificações gerenciadas de dados sensíveis e adicione regras personalizadas para segredos locais.
- Mascare em limites de recuperação, saída e registro antes de o armazenamento ocorrer.
- Teste amostras acionadas, falsos positivos e conclusão de tarefa de ponta a ponta.
:::

## Resumo

- O mascaramento substitui valores sensíveis estruturados enquanto as interações continuam.
- O bloqueio continua correto para pedidos inseguros e acertos de segredos personalizados.
- Verificações de padrão tratam formatos de cartão e identificador de forma determinística.
- O mascaramento deve preceder registro e armazenamento, e não seguir a exibição.
- Amostras acionadas e de falso positivo provam o objetivo de desempenho.
