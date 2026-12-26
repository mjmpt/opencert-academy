---
id: gail-l-3.3b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.3
lang: pt-br
title: Controle da saída do modelo com parâmetros de amostragem e filtros de segurança
summary: Como parâmetros de amostragem, controles de parada e filtros de segurança configuráveis moldam tamanho, aleatoriedade, formato e segurança
  do conteúdo no Agent Platform.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - Token sampling parameters
  - Stopping parameters
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/adjust-parameter-values
  title: Experiment with parameter values
  checked: 2026-12-13
  expect:
  - Maximum number of tokens
  - recommended starting value
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/configure-safety-filters
  title: Safety and content filters
  checked: 2026-12-13
  expect:
  - Configurable content filters
  - Non-configurable safety filters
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
Uma seguradora regional de saúde cria duas ferramentas internas na mesma implantação do Gemini: um resumidor para analistas de sinistros e um assistente de conversa sobre bem-estar dos funcionários. Na revisão mensal de qualidade, os analistas dizem que os resumos de sinistros descrevem fatores de risco de forma diferente a cada execução e às vezes terminam no meio da frase. A equipe de bem-estar reclama que o assistente soa robótico e uma vez forneceu uma resposta genérica de contingência. A área jurídica quer saber como saídas ofensivas ou sensíveis são bloqueadas antes de chegarem aos usuários. Ninguém ajustou os parâmetros de amostragem nem os filtros de segurança para cada carga de trabalho.
:::

## O que você precisa saber

### Parâmetros de amostragem de tokens: Top-K, Top-P e temperatura

Cada solicitação de geração permite ajustar como o modelo escolhe o próximo token do vocabulário, embora os parâmetros disponíveis variem por modelo. Nos modelos compatíveis, três parâmetros de amostragem atuam em sequência para equilibrar previsibilidade e criatividade:

- **Top-K.** Limita a seleção aos K tokens seguintes mais prováveis. Um `topK` igual a `1` sempre escolhe o token de maior probabilidade, o que se chama decodificação gulosa; o valor `3` mantém os três principais candidatos. Valores menores reduzem a aleatoriedade e valores maiores permitem mais variedade. No Gemini 3.5 Flash, `topK` é fixo em `64` e não pode ser alterado.
- **Top-P (amostragem de núcleo).** Filtra ainda mais a lista de candidatos, do mais provável ao menos provável, até que a soma das probabilidades alcance o limite `topP`. Por exemplo, se os tokens A, B e C têm probabilidades `0.3`, `0.2` e `0.1`, e `topP` é `0.5`, o modelo considera apenas A e B e exclui C.
- **Temperatura.** Em modelos compatíveis, controla o grau de aleatoriedade durante a amostragem do conjunto filtrado. Modelos Gemini compatíveis aceitam temperaturas de `0.0` a `2.0`; `1.0` é o padrão e o valor inicial recomendado. Temperatura `0` torna as respostas em grande parte determinísticas, escolhendo tokens de maior probabilidade, o que atende a extração factual ou resumo, embora ainda possa haver pequenas variações. Temperaturas maiores geram formulações mais diversas ou criativas. Se a resposta ficar genérica ou curta demais, ou o modelo usar uma resposta de contingência inesperadamente, tente aumentar a temperatura. Se houver repetição infinita, aumentar a temperatura para pelo menos `0.1` pode ajudar.

Confira o modelo de destino antes de enviar valores de amostragem personalizados. No Gemini 3.6 Flash e em modelos posteriores, valores personalizados de `temperature`, `topP` e `topK` não são compatíveis e são ignorados. Valores personalizados de `frequencyPenalty` e `presencePenalty` retornam erro. Configure parâmetros aceitos na configuração da solicitação. Uma instrução de sistema em texto não define esses parâmetros, e temperature baixa não garante respostas idênticas.

### Controles de tamanho, parada, penalidade e formato

Além da aleatoriedade da amostragem, o Agent Platform oferece parâmetros para controlar o tamanho, a estrutura e a repetição da saída:

- **Máximo de tokens de saída (`maxOutputTokens`).** Limita o número de tokens gerados em uma resposta. Um token equivale a cerca de quatro caracteres; 100 tokens correspondem aproximadamente a 60 a 80 palavras. Em modelos sem Thinking, um limite baixo mantém as respostas curtas. Em modelos com Thinking, `maxOutputTokens` inclui os tokens internos de pensamento e os tokens visíveis da saída. Se o pensamento consumir todo o limite, a geração termina com `MAX_TOKENS` e retorna texto vazio ou truncado. Para reduzir latência ou uso de tokens sem truncar saídas de modelos com Thinking, reduza o nível ou o orçamento de pensamento em vez de apertar `maxOutputTokens`.
- **Sequências de parada (`stopSequences`).** Textos que diferenciam maiúsculas de minúsculas e instruem o modelo a parar imediatamente quando os encontrar. A saída é truncada na primeira ocorrência.
- **Penalidades de frequência e presença.** Em modelos anteriores ao Gemini 3.6 Flash, valores de `-2.0` até, mas sem incluir, `2.0` penalizam tokens que aparecem repetidamente (`frequencyPenalty`) ou que já apareceram (`presencePenalty`), incentivando formulações mais variadas.
- **Tipo MIME da resposta (`responseMimeType`).** Exige `text/plain` (padrão), `application/json` para saídas estruturadas ou `text/x.enum` para esquemas de classificação.
- **Contagem de candidatos e seed.** `candidateCount` (Preview em `generateContent`) retorna várias versões. A cobrança considera uma vez os tokens de entrada e os tokens de saída de todos os candidatos. Definir `seed` (Preview) busca retornar saídas consistentes em chamadas repetidas, mas não garante determinismo se os modelos ou parâmetros mudarem.

### Filtros de segurança e comportamento de bloqueio

Filtros de segurança impedem a passagem de prompts ou respostas prejudiciais, mas não direcionam o tom do modelo como fazem as instruções do sistema. O Agent Platform aplica três camadas distintas:

- **Filtros de segurança não configuráveis.** Estão sempre ativos para bloquear danos graves, como material de abuso sexual infantil (`PROHIBITED_CONTENT`) e informações pessoais sensíveis identificáveis (`SPII`).
- **Filtros de conteúdo configuráveis.** Avaliam respostas do modelo em quatro categorias de dano: discurso de ódio, assédio, conteúdo sexualmente explícito e conteúdo perigoso. Cada categoria recebe uma pontuação de probabilidade e outra de gravidade entre `0.0` e `1.0`, agrupadas em `NEGLIGIBLE`, `LOW`, `MEDIUM` e `HIGH`. Na Gemini API, o método padrão `SEVERITY` avalia probabilidade e gravidade, enquanto `PROBABILITY` avalia apenas probabilidade. Os limites da API incluem `BLOCK_LOW_AND_ABOVE`, `BLOCK_MEDIUM_AND_ABOVE`, `BLOCK_ONLY_HIGH`, `OFF` (padrão a partir de `gemini-3.5-flash`) e `BLOCK_NONE` (retorna pontuações sem bloquear, para que o aplicativo aplique regras próprias). No console do Google Cloud, os limites consideram apenas probabilidade (`Off`, `Block few`, `Block some`, `Block most`). Filtros de conteúdo configuráveis avaliam respostas, não prompts.
- **Filtros de citação e jailbreak.** O filtro Citation impede a reprodução extensa de texto existente na Web (`RECITATION`) e anexa citações de fontes quando necessário. Em `gemini-3-flash-preview`, um classificador Jailbreak opcional e gratuito (Preview, desativado por padrão) também pode bloquear prompts que tentam contornar regras de segurança.

Quando um prompt é bloqueado, `promptFeedback.blockReason` explica o motivo. Quando uma resposta para ou é apagada (`Candidate.content` fica vazio), `finishReason` informa códigos como `STOP`, `MAX_TOKENS`, `SAFETY`, `RECITATION`, `SPII` ou `PROHIBITED_CONTENT`.

| Controle | O que controla | Valores ou opções principais | Melhor carga de trabalho |
|---|---|---|---|
| Temperature | Aleatoriedade entre tokens amostrados | 0.0 a 2.0 (padrão 1.0) | Baixa para extração de sinistros, padrão para conversa aberta |
| Top-P | Limite de probabilidade acumulada | 0.0 a 1.0 | Valores menores para texto focado e previsível |
| Top-K | Número de tokens candidatos principais | Inteiro (fixo em 64 no Gemini 3.5 Flash) | Valores menores para restringir as opções de vocabulário |
| Máximo de tokens de saída | Orçamento total de tokens gerados | Contagem de tokens (100 equivalem a cerca de 60 a 80 palavras) | Acima do necessário para pensamento e resposta visível |
| Sequências de parada | Gatilhos de texto exato que interrompem a saída | Lista de textos que diferencia maiúsculas de minúsculas | Modelos estruturados ou diálogos de turno único |
| Filtros de segurança configuráveis | Bloqueio de danos na saída gerada | Quatro categorias de dano, gravidade ou probabilidade | Limites mais rígidos para conversas com clientes |

## Como funciona na prática

A seguradora separa a configuração compartilhada em dois perfis de carga de trabalho, testados no Agent Studio e registrados nos modelos de implantação.

```text
Perfil de carga A: resumidor de sinistros (modelo anterior à versão 3.6)
- temperature: 0.0 (minimize a variação entre as análises de sinistros)
- topP: 0.85, topK: 20 (mantenha o vocabulário focado)
- maxOutputTokens: 1200 (espaço para campos estruturados sem atingir o limite MAX_TOKENS)
- responseMimeType: application/json (exija um esquema legível por máquina)
- safetySettings: BLOCK_MEDIUM_AND_ABOVE nas 4 categorias de dano
-> Resultado: resumos de sinistros em JSON consistentes; termos médicos raros são verificados por meio de testes

Perfil de carga B: assistente de chat de bem-estar dos funcionários
- temperature: 1.0 (valor inicial recomendado para respostas naturais)
- maxOutputTokens: 600 (orçamento de pensamento reduzido para que a resposta visível não fique vazia)
- stopSequences: ["END_TURN"]
- safetySettings: BLOCK_LOW_AND_ABOVE para discurso de ódio e assédio
-> Resultado: tom conversacional com bloqueio rigoroso de respostas nocivas
```

Ao testar os dois perfis, a liderança de engenharia também confere `finishReason` nos registros. Assim, qualquer evento `MAX_TOKENS` ou `SAFETY` gera um alerta, em vez de exibir uma tela em branco aos usuários.

:::predict A seguradora reduz a variabilidade da amostragem e agora obtém o mesmo limite incorreto da apólice em todas as execuções. A mudança melhorou a precisão factual?
A saída está mais consistente, mas o limite ainda falha na comparação com a referência. Compare o trecho recuperado com a apólice aprovada e valide o valor. Meça consistência e precisão separadamente.
:::

:::warning Erros comuns
- **Enviar parâmetros antigos de amostragem a modelos novos.** Gemini 3.6 Flash e versões posteriores ignoram `temperature`, `topP` e `topK` personalizados, e retornam erro se receberem `frequencyPenalty` ou `presencePenalty`.
- **Deixar modelos com Thinking sem tokens suficientes em `maxOutputTokens`.** Como o limite conta tokens de pensamento e texto final, um valor baixo pode gerar respostas vazias com `finishReason` igual a `MAX_TOKENS`.
- **Contar com temperatura 0 ou seed para determinismo estrito.** Ainda pode haver pequenas variações, mesmo com `temperature` igual a `0` ou um `seed` fixo.
- **Supor que filtros configuráveis examinam prompts dos usuários.** Eles verificam respostas geradas. Combine-os com instruções do sistema, verificações de prompts ou camadas de segurança dedicadas quando as entradas não forem confiáveis.
- **Não testar os limites de segurança.** Limites rígidos demais podem bloquear termos médicos ou de seguros benignos, enquanto `OFF`, o padrão em `gemini-3.5-flash` e versões posteriores, desativa o bloqueio configurável de respostas se não for alterado.
:::

:::exam-lens Foco no exame
- Explique como Top-K, Top-P e temperatura interagem na seleção de tokens e quando usar valores mais baixos ou mais altos.
- Saiba o que `maxOutputTokens` conta, incluindo tokens de pensamento em modelos com Thinking, como funcionam `stopSequences` e o que `responseMimeType` exige.
- Diferencie filtros não configuráveis (`PROHIBITED_CONTENT`, `SPII`), filtros configuráveis (discurso de ódio, assédio, conteúdo sexualmente explícito e conteúdo perigoso) e o filtro Citation (`RECITATION`).
- Conheça a diferença entre os métodos de bloqueio `SEVERITY` e `PROBABILITY` e o significado de valores `finishReason` como `STOP`, `MAX_TOKENS` e `SAFETY`.
:::

## Resumo

- Top-K, Top-P e temperatura controlam a aleatoriedade nos modelos que aceitam amostragem personalizada. A temperatura padrão recomendada é `1.0`.
- Gemini 3.6 Flash e modelos posteriores ignoram parâmetros de amostragem personalizados e rejeitam parâmetros de penalidade. Verifique a compatibilidade antes de ajustar.
- `maxOutputTokens` limita o tamanho da resposta e inclui tokens internos de pensamento em modelos com Thinking. `stopSequences` interrompe a geração ao encontrar textos exatos.
- Filtros não configuráveis bloqueiam automaticamente material de abuso sexual infantil e SPII. Filtros configuráveis permitem ajustar limites em quatro categorias de dano.
- Teste combinações de parâmetros e filtros com prompts reais do domínio e monitore `finishReason` e `promptFeedback` em produção.
