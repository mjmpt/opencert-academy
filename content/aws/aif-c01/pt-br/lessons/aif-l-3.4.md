---
id: aif-l-3.4
exam: aif-c01
lang: pt-br
title: "Avaliação de modelos de fundação: revisão humana, benchmarks, avaliações do Bedrock e métricas"
summary: "Como avaliar a saída de FMs com revisão humana, conjuntos de benchmark e as avaliações do Amazon Bedrock, e o que medem ROUGE, BLEU, BERTScore e LLM-as-a-judge."
---

## Cenário

Uma empresa de mídia quer usar um modelo de fundação para escrever os resumos curtos que aparecem abaixo de cada notícia e para traduzi-los ao alemão e ao francês. O editor-chefe não aprova nada sem provas: "Mostre que os resumos são precisos e estão no nosso tom, e que as traduções são boas, antes de publicar qualquer um." A engenheira de ML tem três modelos candidatos e duas semanas. Ela precisa de um plano de avaliação em que a liderança possa confiar e que a equipe consiga executar de novo sempre que um modelo ou prompt mudar.

## O que você precisa saber

### Abordagens de avaliação

| Abordagem | O que é | Ponto forte | Ponto fraco |
|---|---|---|---|
| Avaliação com humanos no ciclo | Pessoas avaliam ou comparam as saídas segundo critérios | Captura nuances, tom e precisão factual | Lenta, cara, pode variar entre avaliadores |
| Conjuntos de benchmark | Conjuntos públicos padronizados com respostas ou saídas de referência conhecidas | Comparáveis entre modelos, repetíveis | Podem não corresponder ao seu domínio; os modelos podem já tê-los visto |
| Seu próprio conjunto de teste | Prompts reais do seu caso de uso com respostas de referência | O mais relevante | Dá trabalho para criar e manter |
| Métricas automáticas | Algoritmos pontuam a saída comparando com referências | Rápidas, baratas, repetíveis | Não percebem sentido e tom |
| LLM-as-a-judge | Um segundo modelo pontua as saídas segundo critérios e explica a nota | Escala como automação, mais próximo do julgamento humano | O juiz tem seus próprios vieses; faça checagens por amostragem com humanos |

Bons planos combinam essas abordagens: métricas automáticas e um juiz LLM em centenas de exemplos, mais revisão humana de uma amostra.

### Avaliações do Amazon Bedrock

As avaliações do Amazon Bedrock podem avaliar modelos e bases de conhecimento, inclusive modelos e fontes de RAG fora do Bedrock, se você trouxer as respostas deles:

- **Jobs de avaliação automática (programática)** pontuam um modelo em uma tarefa usando conjuntos de dados integrados ou o seu próprio conjunto de prompts.
- **Jobs de avaliação humana** usam uma equipe de avaliadores, seus próprios funcionários ou especialistas no assunto, para avaliar as respostas segundo métricas que você define.
- **Avaliações com modelo juiz** usam um segundo LLM para pontuar cada resposta e dar uma explicação.
- **Avaliações de RAG** medem se uma base de conhecimento recupera informações relevantes e se as respostas geradas estão corretas e são úteis.

Os resultados vêm em um relatório com as notas por métrica, para que você compare os modelos lado a lado. Para revisão humana de previsões individuais em produção, o Amazon Augmented AI (Amazon A2I) oferece fluxos de revisão humana.

### Métricas para texto gerado

| Métrica | Mede | Tarefa típica |
|---|---|---|
| ROUGE (Recall-Oriented Understudy for Gisting Evaluation) | Sobreposição de palavras ou sequências de palavras entre o texto gerado e uma referência, com foco na revocação (recall) | Sumarização |
| BLEU (Bilingual Evaluation Understudy) | Sobreposição de sequências de palavras com traduções de referência, com foco na precisão | Tradução automática |
| BERTScore | Similaridade semântica entre o texto gerado e o de referência, usando embeddings, para que paráfrases ainda pontuem bem | Resumos, respostas, tradução |
| LLM-as-a-judge | Um modelo avalia critérios como correção, completude, utilidade e potencial de dano | Respostas abertas, chat |

Outras medidas comuns incluem a acurácia em tarefas de classificação ou de perguntas e respostas, a robustez (a saída continua correta quando o prompt muda um pouco) e a toxicidade.

ROUGE e BLEU premiam palavras coincidentes. Um resumo que diz a mesma coisa com outras palavras pode pontuar baixo. BERTScore e juízes LLM lidam melhor com o sentido, mas precisam ser checados contra o julgamento humano.

### Montando um bom conjunto de teste

A qualidade de uma avaliação depende mais do conjunto de teste do que da métrica. Um conjunto útil é tirado de pedidos reais, e não de pedidos inventados, e cobre os casos fáceis, os difíceis e os casos limite: artigos muito longos, artigos com muitos números, temas sensíveis e conteúdo em cada idioma-alvo. Cada item precisa de uma resposta de referência escrita ou aprovada por um especialista, para que as métricas automáticas e os juízes tenham com que comparar. Mantenha o conjunto de teste separado de quaisquer exemplos usados em prompts ou no ajuste fino; caso contrário, as notas medem memória, e não capacidade. Versione o conjunto de teste como código e acrescente novos itens quando a produção mostrar uma falha que o conjunto não cobria.

### Desenhando a avaliação humana

As notas humanas só são tão consistentes quanto as instruções. Dê aos avaliadores uma rubrica curta com escalas claras, por exemplo "precisão: 1 = contém uma afirmação falsa, 5 = totalmente precisa", e alguns exemplos já avaliados. Use pelo menos dois avaliadores por item em uma amostra, e verifique com que frequência eles concordam. Oculte qual modelo produziu cada saída, para que os avaliadores não sejam influenciados pelas expectativas. Os jobs de avaliação humana do Amazon Bedrock permitem definir as métricas e o método de avaliação para a sua equipe de trabalho.

## Como funciona na prática

A engenheira de ML monta o plano de avaliação.

```text
Avaliação de resumo e tradução de notícias (EVAL-31)

Conjunto de teste  400 artigos recentes com resumos escritos pelos editores (referência)
                   150 desses resumos com traduções profissionais para DE e FR
Candidatos         Modelo A (grande), Modelo B (médio), Modelo C (pequeno)
Prompt             mesmo template, temperatura 0,2, máximo de 60 palavras

Automática         job de avaliação programática do Bedrock: sumarização no conjunto personalizado
                   ROUGE-L e BERTScore vs. resumos dos editores
                   BLEU para DE e FR vs. traduções profissionais
Juiz LLM           job de modelo juiz do Bedrock: correção (nenhum fato ausente do artigo),
                   completude, estilo da casa; nota de 1 a 5 com explicação
Humana             job de avaliação humana do Bedrock: 3 editores avaliam 60 resumos por modelo
                   (precisão, tom, publicaria sim/não)
Critério de aprovação  zero erros factuais na amostra humana; correção do juiz >= 4,5;
                       "publicaria" >= 90%
```

### Resultados

```text
Modelo  ROUGE-L  BERTScore  BLEU-DE  BLEU-FR  Correção (juiz)  Editores: publicar
A       0,41     0,90       0,38     0,42     4,7              94%
B       0,39     0,89       0,36     0,41     4,6              92%
C       0,33     0,85       0,27     0,31     4,0              71%
```

O Modelo C não atinge o critério. Os modelos A e B estão próximos em todas as medidas, e o B é mais barato e mais rápido, então o B segue adiante. Uma observação de um editor mostra por que os humanos importam: o Modelo A usou uma vez uma expressão que os editores consideraram sensacionalista. Nenhuma métrica automática percebeu.

### Executando a avaliação de novo

O conjunto de teste, o prompt e as configurações dos jobs ficam salvos. Quando a equipe muda o prompt ou surge uma nova versão do modelo, ela roda os mesmos jobs de novo e compara com essa linha de base antes de trocar.

## Armadilhas comuns

- **Confiar apenas em benchmarks públicos.** Eles mostram a capacidade geral, não o desempenho no seu conteúdo e no seu estilo.
- **Tratar ROUGE ou BLEU como verdade.** Eles contam palavras sobrepostas e deixam passar paráfrases corretas e erros factuais.
- **Pular a revisão humana.** Tom, sensibilidade e erros factuais sutis exigem pessoas, pelo menos em uma amostra.
- **Confiar cegamente em um juiz LLM.** Compare as notas dele com as avaliações humanas antes de depender dele.
- **Avaliar uma vez só.** Refaça as avaliações sempre que o modelo, o prompt ou os dados mudarem.

## Foco do exame

- Escolha entre avaliação humana, conjuntos de benchmark, métricas automáticas e LLM-as-a-judge para um cenário.
- Descreva o que as avaliações do Amazon Bedrock oferecem: avaliações programáticas, humanas, com modelo juiz e de RAG.
- Associe ROUGE à sumarização, BLEU à tradução e BERTScore à similaridade semântica.
- Explique os limites das métricas baseadas em sobreposição.

## Resumo

- Combine métricas automáticas, um juiz LLM e revisão humana para uma avaliação confiável.
- As avaliações do Bedrock executam jobs programáticos, humanos, com modelo juiz e de RAG, e reportam as notas.
- ROUGE mede sobreposição em resumos, BLEU em traduções, e BERTScore mede o sentido.
- LLM-as-a-judge amplia a avaliação no estilo humano, mas precisa de checagens humanas por amostragem.
- Mantenha o conjunto de teste e refaça as avaliações a cada mudança.
