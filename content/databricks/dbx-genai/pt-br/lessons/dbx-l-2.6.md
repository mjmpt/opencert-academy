---
id: dbx-l-2.6
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-2.6
lang: pt-br
title: Avaliar desempenho de recuperação com ferramentas e métricas
summary: Falhas de recuperação e falhas de geração precisam de medições separadas. Perguntas rotuladas com identificadores aceitáveis de trecho
  tornam a classificação mensurável. Classes de falha apontam para correções de fragmentação, embedding, filtros ou metadados. Métricas agregadas
  devem ser combinadas com inspeção de classificações individuais. Uma resposta fluente a partir de evidência errada é falha de recuperação, e
  não triunfo do modelo.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
  title: AI Search retrieval quality guide (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Search retrieval quality guide
  - metadata filtering
- url: https://docs.databricks.com/aws/en/ai-search/ai-search
  title: Databricks AI Search (Databricks docs)
  checked: 2026-12-10
  expect:
  - Databricks AI Search
  - Delta Sync Index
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
Usuários relatam que respostas ignoram a seção certa do manual mesmo com geração fluente. A equipe suspeita da recuperação, mas opiniões diferem e cada experimento muda alguma coisa. O engenheiro monta um conjunto rotulado de perguntas em que cada pergunta nomeia os trechos que devem ser recuperados e depois mede com que frequência trechos aceitáveis aparecem perto do topo da classificação, antes de tocar no modelo.
:::

## O que você precisa saber

### Meça recuperação separadamente de geração

Uma resposta RAG pode falhar porque a recuperação nunca forneceu o trecho que cobre a pergunta, ou porque a geração usou mal um trecho presente. Medir satisfação de ponta a ponta mistura as duas falhas em um número e uma discussão. A medição de recuperação isola a primeira falha com um conjunto rotulado: perguntas mais os identificadores de trecho que as responderiam. Execute a recuperação sozinha, inspecione os fragmentos melhor classificados e pontue-os antes de qualquer chamada ao modelo. Enunciados de exame sinalizam este objetivo quando o sintoma é evidência certa ausente das respostas, ou quando evidência correta é descrita como presente mas mal usada, o que aponta para longe da recuperação e para a geração. Nomear a camada pelo sintoma é metade da habilidade.

### Métricas de classificação recompensam trechos aceitáveis perto do topo

Medidas comuns de recuperação perguntam onde trechos aceitáveis se classificam. Recall em k pergunta qual fração dos trechos relevantes conhecidos aparece nos primeiros k resultados. Precision em k pergunta qual fração dos primeiros k resultados é relevante. Medidas estilo reciprocal rank recompensam colocar o primeiro trecho relevante o mais alto possível. Você não precisa de veneração de fórmulas para usar bem essas ideias. Calcule contagens estilo recall no seu conjunto rotulado, observe como se movem quando escolhas de fragmentação ou embedding mudam e sempre inspecione visualmente algumas classificações individuais. Uma métrica que sobe enquanto a inspeção visual mostra lixo entrando nos primeiros resultados está dizendo que rótulos ou métrica precisam de atenção.

### Inspecione falhas por classe, e não por anedota

Agrupe falhas de recuperação em classes como nenhum fragmento contém a resposta, o fragmento certo existe mas classifica baixo, o fragmento certo classifica alto mas um filtro o remove e metadados roteiam a consulta para o subconjunto errado. Cada classe tem correção diferente: fragmentação e cobertura de fontes, embedding ou tamanho de fragmento, desenho de filtro e desenho de metadados. Um exemplo irritado de usuário pertence a alguma classe, e encontrar a classe importa mais do que o exemplo em si. Mantenha exemplos de falha com seus rótulos de classe no conjunto de avaliação, para uma correção poder ser verificada contra a classe que afirma reparar. Enunciados que descrevem uma falha vívida única e oferecem troca global de modelo testam este hábito de classificação.

### Use as ferramentas de qualidade de recuperação da plataforma onde elas servem

A orientação de qualidade de recuperação do Databricks AI Search cobre práticas como filtragem por metadados e inspeção do comportamento de recuperação, e a mesma disciplina de conjunto rotulado vale se você mede por cálculo em notebook ou por ferramentas da plataforma. A ferramenta importa menos que o conjunto rotulado e o ciclo de inspeção de falhas. Fixe perguntas e trechos aceitáveis enquanto experimentos executam, registre a configuração de fragmentação e embedding ao lado de cada medição e compare o comparável. Quando um enunciado nomeia um guia de qualidade de recuperação ou pergunta como provar que uma mudança de fragmentação ajudou, a resposta esperada é medição rotulada de recuperação com inspeção de falhas, e não uma pontuação de fluência da resposta.

## Como funciona na prática

O exemplo calcula contagens simples estilo recall e precision em um corte fixo a partir de um conjunto rotulado. Os números importam menos que o hábito de medir classificação antes da geração.

```python
def recall_at_k(ranked_ids, relevant_ids, k):
    found = set(ranked_ids[:k]).intersection(relevant_ids)
    return len(found) / len(relevant_ids) if relevant_ids else 0.0

def precision_at_k(ranked_ids, relevant_ids, k):
    found = set(ranked_ids[:k]).intersection(relevant_ids)
    return len(found) / k if k else 0.0

ranked = ["p7", "p2", "p9", "p4"]
relevant = {"p2", "p9"}
print(recall_at_k(ranked, relevant, 3), precision_at_k(ranked, relevant, 3))
```

A classificação de amostra coloca um trecho relevante em segundo e o outro em terceiro, então recall em três é completo enquanto precision em três é dois terços. Essa combinação conta uma história precisa: tudo o que era necessário foi encontrado dentro do corte, ao custo de um trecho irrelevante ocupando espaço de prompt. Uma avaliação somente de geração nunca poderia contar essa história. Execute o mesmo cálculo após cada mudança de fragmentação ou metadados e leia os fragmentos melhor classificados das perguntas rotuladas piores. No exame, uma opção que relata apenas satisfação com a resposta para uma suspeita de recuperação mediu a camada errada, e uma opção que ajusta a geração para uma falha de recall corrigiu a etapa errada.

### Comparação

| Classe de falha | O que a inspeção mostra | Primeira correção a tentar |
| --- | --- | --- |
| Nenhum fragmento contém a resposta | Lacuna de fonte ou fragmentação | Revisão de admissão e fragmentação estrutural |
| Fragmento certo classifica baixo | Descompasso de embedding ou tamanho de fragmento | Ajuste fragmentos ou escolha de embedding e meça de novo |
| Fragmento certo filtrado para fora | Filtro de metadados estrito demais | Inspecione campos e valores do filtro |
| Fragmento certo no prompt, resposta ainda errada | Falha da camada de geração | Mova o diagnóstico para a etapa de prompt e modelo |

A quarta linha é o caso de limite que prova por que a recuperação deve ser medida sozinha.

Para dez perguntas de suporte, os revisores registram uma passagem obrigatória por pergunta. Oito consultas recuperam essa passagem entre os cinco primeiros resultados, mas apenas três a colocam em primeiro lugar. Informe as duas contagens junto com o limite. O conjunto de cinco resultados dá ao gerador mais oportunidades de encontrar a resposta, enquanto a posição ruim em primeiro lugar importa se o chamador enviar apenas um resultado. Inspecione as duas falhas completas antes de ajustar a classificação. Uma passagem ausente pode exigir uma correção de ingestão que uma mudança de ordenação não consegue fornecer.

:::predict Em um conjunto rotulado, o trecho correto aparece entre os candidatos recuperados para a maioria das perguntas, mas costuma ficar abaixo de trechos irrelevantes. A equipe altera o prompt de geração, a fluência melhora e as posições na recuperação continuam iguais. O que o próximo experimento deve medir?
Meça a recuperação nas perguntas rotuladas fixas antes de alterar a geração: verifique se há um trecho relevante e sua posição. Inspecione as falhas por fonte, fragmento e filtro. Mantenha estável o conjunto de perguntas para comparar mudanças na recuperação sem confundi-las com a redação da resposta.
:::

```oca-lab
{
  "id": "dbx-genai-2-6-retrieval-evaluation",
  "type": "branch",
  "title": "Diagnostique a recuperação antes da geração",
  "start": "labelled-set",
  "nodes": {
    "labelled-set": {
      "prompt": "Os usuários dizem que as respostas ignoram a seção correta do manual. O conjunto rotulado registra os trechos esperados, e uma alteração no prompt de geração deixou a prosa mais fluente sem mudar as posições de recuperação. O que o engenheiro deve medir em seguida?",
      "choices": [
        {
          "label": "Meça a presença e a posição dos trechos nas perguntas rotuladas fixas, depois inspecione as falhas por fragmento, fonte e filtro.",
          "verdict": "best",
          "outcome": "A qualidade da recuperação é isolada da fluência da resposta",
          "explain": "Os rótulos dos trechos esperados mostram se a recuperação encontrou e classificou as evidências. Um conjunto estável de perguntas torna comparáveis os experimentos de recuperação.",
          "next": "miss"
        },
        {
          "label": "Continue reescrevendo o prompt de resposta até os usuários gostarem do texto.",
          "verdict": "avoid",
          "outcome": "A evidência ausente ou mal posicionada continua sem ser medida",
          "explain": "Uma redação melhor não comprova que o trecho correto entrou no prompt. Ela altera a geração e deixa sem solução a falha suspeita de recuperação."
        }
      ]
    },
    "miss": {
      "prompt": "A inspeção mostra que o trecho esperado está ausente dos candidatos porque um filtro de metadados exclui o documento. Qual é o próximo experimento?",
      "choices": [
        {
          "label": "Altere a temperatura do modelo e mantenha o filtro como está.",
          "verdict": "avoid",
          "outcome": "O trecho esperado continua indisponível para geração",
          "explain": "A temperatura afeta a geração, não determina se a recuperação retorna um trecho filtrado. A falha observada ocorre antes da chamada do modelo."
        },
        {
          "label": "Inspecione os campos e valores do filtro, corrija a regra de admissão ou filtragem e meça novamente o mesmo conjunto rotulado.",
          "verdict": "best",
          "outcome": "O experimento trata a falha de recuperação identificada",
          "explain": "O fragmento esperado foi filtrado; portanto, a primeira correção deve ser na lógica do filtro ou nos metadados. Mantenha fixo o conjunto de avaliação para medir se a cobertura da recuperação melhora."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Julgar recuperação pela fluência da resposta, o que mistura duas camadas de falha em uma pontuação.
- Mudar o conjunto de perguntas entre experimentos, tornando comparações sem sentido.
- Citar uma única métrica agregada sem inspecionar falhas individuais por classe.
- Trocar para um modelo de geração maior quando a medição de recall mostra que a evidência nunca chegou.
- Ajustar tamanho de fragmento por impressão em vez de resultados rotulados de classificação.
:::

:::exam-lens Foco do exame
- Meça recuperação em um conjunto rotulado antes de qualquer chamada de geração ser pontuada.
- Use contagens estilo recall e precision em corte fixo para comparar experimentos.
- Classifique falhas e corrija a classe que você de fato encontrou.
- Mantenha perguntas rotuladas fixas enquanto escolhas de fragmentação e embedding variam.
:::

## Resumo

- Falhas de recuperação e falhas de geração precisam de medições separadas.
- Perguntas rotuladas com identificadores aceitáveis de trecho tornam a classificação mensurável.
- Classes de falha apontam para correções de fragmentação, embedding, filtros ou metadados.
- Métricas agregadas devem ser combinadas com inspeção de classificações individuais.
- Uma resposta fluente a partir de evidência errada é falha de recuperação, e não triunfo do modelo.
