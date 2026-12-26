---
id: dbx-l-3.8
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.8
lang: pt-br
title: Selecionar comprimento de contexto de modelo de embedding de documentos, consultas e otimização
summary: Limites de contexto de embedding delimitam o texto de fragmento que um vetor pode representar fielmente. Estrutura de origem sugere unidades
  e consultas sugerem granularidade de combinação. Desenhos pai-filho reconciliam consultas curtas com necessidades de contexto mais amplo. A
  estratégia de otimização muda qual escolha de contexto é acessível. Limites são fatos específicos de modelo a ler e depois verificar por medição.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-search/ai-search
  title: Databricks AI Search (Databricks docs)
  checked: 2026-12-10
  expect:
  - Databricks AI Search
  - Delta Sync Index
- url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
  title: AI Search retrieval quality guide (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Search retrieval quality guide
  - metadata filtering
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
Um corpus de avisos curtos e contratos longos compartilha uma configuração de embedding. Avisos incorporam bem, enquanto cláusulas de contratos classificam mal quando fragmentos excedem o que o modelo de embedding representa efetivamente. Comprimentos de consulta são curtos, orçamento de otimização é modesto e a equipe debate comprimento de contexto como se maior fosse automaticamente mais seguro. O engenheiro deve selecionar o tratamento de contexto de embedding a partir de documentos de origem, consultas esperadas e estratégia de otimização.
:::

## O que você precisa saber

### O contexto de embedding delimita o significado representável do fragmento

Um modelo de embedding comprime texto de fragmento em um vetor que o índice pode comparar com vetores de consulta. Texto além do contexto efetivo do modelo não pode influenciar esse vetor fielmente, então fragmentos grandes demais produzem representações borradas de seus trechos mais importantes. Contextos pequenos demais forçam divisão que pode cortar contexto governante. A seleção junta, portanto, desenho de fragmentos do domínio dois com limites de modelo do candidato de embedding. Documentos de origem fornecem os tamanhos naturais de unidade, consultas esperadas fornecem a granularidade de combinação e o modelo fornece o limite rígido. Enunciados de exame plantam os três fatos e esperam o desenho que respeita cada um, em vez de um número redondo escolhido isoladamente.

### O formato da consulta argumenta por granularidade de fragmento

Perguntas factuais curtas combinam melhor com fragmentos focados que se assemelham de perto à pergunta. Perguntas amplas de síntese precisam de seções mais amplas para responder completamente. Um corpus que atende majoritariamente perguntas curtas não deve incorporar segmentos do tamanho de livros e esperar que o vetor faça média bem. Conversamente, dividir contratos longos em fragmentos de frase faminta consultas de síntese. Leia a distribuição esperada de consultas no enunciado como requisito de granularidade. Quando consultas misturam ambos os formatos, desenhos pai-filho do domínio dois resolvem a tensão combinando em unidades pequenas e retornando contexto maior. A escolha de contexto de embedding e a estratégia de fragmentação são uma decisão vistas de dois lados, razão pela qual o exame as coloca em domínios adjacentes.

### A estratégia de otimização muda o contexto acessível

Equipes podem otimizar mudando fragmentos, mudando o modelo de embedding, adicionando filtros de metadados ou adicionando um reclassificador. Cada caminho tem custo diferente e efeito diferente sobre comprimento útil de contexto. Gastar com um modelo de embedding de contexto longo é desperdício quando filtros de metadados roteariam consultas ao subconjunto certo com fragmentos curtos. Gastar com engenharia elaborada de fragmentos é desperdício quando o limite de embedding é a restrição vinculante. Declare a estratégia de otimização no registro de seleção, porque o mesmo corpus justifica escolhas diferentes de contexto sob estratégias diferentes. Enunciados que mencionam orçamento limitado de ajuste ou um reclassificador planejado dão a você este fato de estratégia para raciocinar.

### Meça encaixe de embedding em recuperação rotulada outra vez

O ciclo empírico não muda: perguntas rotuladas, trechos aceitáveis, métricas de classificação por classe de falha e inspeção visual dos primeiros resultados. Mudanças de contexto de embedding se revelam como diluição de classificação ou fome de contexto nessa medição, e não como afirmações de fabricante. Teste nos tamanhos de fragmento que seu pipeline realmente produzirá, com tipos reais de documento do corpus, incluindo os contratos longos do cenário. Registre modelo de embedding, estratégia de fragmentação e recall medido juntos, para uma troca posterior de modelo poder ser comparada com justiça. Opções de exame que selecionam comprimento de contexto por um slogan como maior disponível falham nesse hábito de medição todas as vezes.

## Como funciona na prática

O exemplo verifica comprimentos candidatos de fragmento contra um limite ilustrativo de embedding fornecido pela equipe para seu modelo escolhido. Na prática, o limite vem da documentação do modelo e é então confirmado por medição rotulada de recuperação.

```python
def fits_embedding(chunk_text, model_limit_chars):
    # model_limit_chars is read from the chosen embedding model documentation.
    return len(chunk_text) <= model_limit_chars

def needs_smaller_chunks(chunks, model_limit_chars):
    return [c[:40] for c in chunks if not fits_embedding(c, model_limit_chars)]
```

O auxiliar recebe o limite como entrada explícita porque limites de embedding são fatos específicos de modelo, e não constantes universais a memorizar. Um pipeline que codifica um limite de um modelo anterior representará silenciosamente fragmentos errados após uma troca de modelo. A lista needs_smaller também é diagnóstica: quando muitos fragmentos excedem o limite, a correção é divisão estrutural do domínio dois, e não esperança. Quando poucos fragmentos o excedem, recuperação pai-filho pode preservar contexto sem violar o limite. Apresente o limite, a distribuição de tamanhos de fragmento e os resultados rotulados de classificação juntos, e a seleção de comprimento de contexto vira um registro de desenho baseado em evidência.

Uma auditoria prática de contexto evita surpresas de embedding quando corpora evoluem. Amostre periodicamente comprimentos de fragmentos da tabela ao vivo e compare sua distribuição com o limite do modelo de embedding em uso, relatando a parcela de fragmentos perto ou além do limite efetivo. Deriva de distribuição após uma mudança de fragmentação ou um novo tipo de documento aparece nessa auditoria antes de métricas de classificação colapsarem. Emparelhe a auditoria com verificações rotuladas de recuperação nas classes mais longas de fragmentos, pois esses fragmentos carregam o risco de diluição. Enunciados de exame às vezes descrevem uma mudança de corpus para documentos mais longos após uma escolha de contexto ter sido feita. O hábito de auditoria pega o descompasso enquanto a correção ainda é um ajuste de fragmentação, e não uma reconstrução emergencial.

### Comparação

| Entrada de seleção | O que contribui | Consequência de desenho |
| --- | --- | --- |
| Documentos de origem | Tamanhos naturais de unidade e estruturas | Limites estruturais de fragmento a incorporar |
| Consultas esperadas | Granularidade em que perguntas realmente perguntam | Fragmentos focados para combinação factual |
| Limite de modelo de embedding | Texto que o vetor pode representar fielmente | Máximo rígido por fragmento incorporado |
| Estratégia de otimização | Onde esforço é gasto em vez disso | Filtros ou reclassificador podem relaxar pressão sobre fragmentos |

Contexto de embedding, fragmentação, consultas e estratégia de otimização formam uma decisão medida única.

A seção mais longa de um manual cabe no gerador, mas excede o limite de entrada do modelo de embeddings. Coloque uma exceção conhecida no final e verifique se uma consulta sobre ela a recupera. Inspecione o texto realmente incorporado antes de alterar o gerador.

:::predict Avisos curtos são incorporados bem, mas trechos de contrato maiores que a capacidade efetiva de representação do modelo de embeddings têm classificação ruim; as consultas são curtas e o orçamento de otimização é modesto. A equipe deve selecionar por padrão o modelo com a maior janela de contexto?
Não. Ajuste o limite do modelo de embeddings ao tamanho estrutural dos trechos e à granularidade esperada das consultas, depois meça a recuperação com perguntas rotuladas sobre contratos. Um modelo maior só é útil se representar fielmente o texto necessário e melhorar os resultados dentro do custo; filtros ou reclassificação podem corrigir outras falhas.
:::

:::warning Armadilhas comuns
- Escolher o maior contexto disponível sem verificar desfechos rotulados de classificação.
- Incorporar fragmentos grandes demais cujos trechos-chave o vetor mal representa.
- Dividir em fragmentos para consultas curtas e famintar consultas de síntese de contexto.
- Codificar o limite de contexto de um modelo em um pipeline que depois troca de modelos.
- Ignorar caminhos de otimização mais baratos, como filtros de metadados ou reclassificação.
:::

:::exam-lens Foco do exame
- Limite comprimento de fragmento incorporado pela documentação do modelo de embedding escolhido.
- Combine granularidade de fragmento com a distribuição esperada de consultas no cenário.
- Declare a estratégia de otimização que justifica a escolha de contexto.
- Confirme a escolha com medição rotulada de classificação de recuperação.
:::

## Resumo

- Limites de contexto de embedding delimitam o texto de fragmento que um vetor pode representar fielmente.
- Estrutura de origem sugere unidades e consultas sugerem granularidade de combinação.
- Desenhos pai-filho reconciliam consultas curtas com necessidades de contexto mais amplo.
- A estratégia de otimização muda qual escolha de contexto é acessível.
- Limites são fatos específicos de modelo a ler e depois verificar por medição.
