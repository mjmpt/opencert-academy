---
id: dbx-l-2.8
exam: dbx-genai
lang: pt-br
title: "O papel da reclassificação na recuperação da informação"
summary: "['A recuperação de primeiro estágio otimiza recall em escala de corpus.', 'A reclassificação pontua consulta e trecho juntos para melhorar posições do topo.', 'A profundidade dos candidatos limita o que a reclassificação pode alcançar.', 'A profundidade final controla o orçamento de prompt após a reclassificação.', 'A reclassificação não pode inventar evidência que o primeiro estágio nunca retornou.']"
---
## Cenário

O recall de recuperação medido no conjunto rotulado é forte, então o trecho que cobre a pergunta está normalmente em algum lugar dos resultados. Ainda assim respostas citam trechos medíocres classificados acima do trecho que cobre, porque a classificação do primeiro estágio favorece fragmentos que compartilham vocabulário com a pergunta sem realmente respondê-la. A equipe adiciona uma etapa de reclassificação e deve explicar o que a segunda etapa enxerga que a primeira não pode, e o que custa.

## O que você precisa saber

### A recuperação encontra candidatos e a reclassificação os ordena

O primeiro estágio de recuperação otimiza encontrar um conjunto de candidatos com baixo custo em escala de corpus. Similaridade vetorial sobre embeddings de fragmentos é rápida e ampla, razão pela qual recall pode ser alto enquanto posições do topo permanecem medíocres. A reclassificação pega uma lista curta de candidatos desse primeiro estágio e a ordena com um julgamento mais caro e preciso por candidato. A divisão de trabalho é o ponto: amplitude primeiro, precisão depois. Enunciados de exame sinalizam este desenho quando recall já é adequado e a reclamação é sobre o que está no topo. A correção é um segundo estágio sobre candidatos, e não um primeiro estágio maior sobre todo o corpus.

### Reclassificadores julgam consulta e trecho juntos

Uma comparação por embedding comprime consulta e fragmento em vetores separados antes de qualquer pontuação, então relações finas entre termos da pergunta e afirmações do trecho podem se perder. Um modelo de reclassificação normalmente lê a consulta e um trecho candidato juntos e pontua diretamente seu encaixe. Essa leitura conjunta pega negação, correspondência de entidades e frases que carregam a resposta que a proximidade vetorial borra. O ganho aparece como trechos que cobrem subindo para as primeiras posições que o prompt realmente usa. O custo é computação por candidato, então o comprimento da lista de candidatos vira um botão de desenho que equilibra precisão contra latência e gasto.

### A reclassificação não pode inventar evidência ausente

Se o primeiro estágio nunca retorna o trecho que cobre a pergunta, nenhuma reordenação dos candidatos o criará. A reclassificação repara falhas de ordenação dentro de um conjunto de candidatos com recall adequado, e a medição de recuperação das lições anteriores diz se esse pré-requisito vale. Esse limite importa no diagnóstico. Um enunciado que descreve recall adequado com posições pobres no topo convida à reclassificação. Um enunciado que descreve o fragmento que cobre ausente por completo dos resultados convida a trabalho de fragmentação, fonte ou embedding, em vez disso. Opções que adicionam um reclassificador a uma falha de recall estão gastando dinheiro na etapa errada, e o exame planta essa opção regularmente.

### Ajuste profundidade de candidatos e profundidade final separadamente

Dois números governam a etapa: quantos candidatos o primeiro estágio entrega e quantos trechos reclassificados o prompt recebe. Entregar candidatos de menos limita o recall na entrada do reclassificador. Enviar trechos demais ao prompt desperdiça contexto e pode diluir a resposta. Ambos os números são medidos no conjunto rotulado com latência e custo registrados ao lado da qualidade. Modelos de reclassificação variam em custo por candidato, então o desenho declara juntos a escolha do modelo, a profundidade de candidatos e a profundidade final. Em revisão, apresente recall antes da reclassificação, precision no topo após a reclassificação e a latência adicionada como uma tabela única.

## Como funciona na prática

O exemplo mostra o formato de dois estágios com um pontuador provisório no lugar de um modelo de reclassificação. O provisório retorna a ordem dos candidatos inalterada, marcando exatamente onde um pontuador conjunto de consulta e trecho ficaria.

```python
def rerank(question, candidates):
    # Each candidate is a dict with text and a first stage rank.
    # A production scorer reads question and text together per candidate.
    return sorted(candidates, key=lambda c: c['rank'])

def top_for_prompt(question, candidates, final_depth):
    return rerank(question, candidates)[:final_depth]
```

Não deixe o provisório enganar você a pensar que reclassificação é uma chamada de ordenação. O ponto didático é o contrato: candidatos chegam com uma classificação barata do primeiro estágio, o reclassificador retorna uma nova ordem baseada em leitura conjunta e o prompt recebe apenas a profundidade final. Meça o conjunto rotulado de três modos: antes da reclassificação, após a reclassificação e com latência anexada a cada um. Se recall para o conjunto de candidatos é fraco, corrija primeiro o estágio um. Se recall é forte e as posições do topo melhoram após a reclassificação, o segundo estágio ganhou seu custo. Esse padrão de evidência é o que o objetivo testa. Meça a recuperação antes de ajustar a geração. Um pequeno conjunto rotulado de perguntas com trechos de origem conhecidos permite dizer se uma mudança ajudou a encontrar ou apenas mudou a redação de uma resposta errada. Fixe as perguntas de avaliação enquanto você experimenta, ou cada comparação vira uma discussão sobre qual teste era mais difícil. Quando uma métrica se move, verifique visualmente algumas recuperações individuais, porque agregados podem esconder uma falha sistemática em um tipo de documento. Um pipeline de preparação merece o mesmo ceticismo que código de produção. Execute nele uma entrada deliberadamente quebrada, como um documento sem título, uma página duplicada ou texto em codificação inesperada, e observe se a falha é alta ou silenciosa. Degradação silenciosa é o desfecho perigoso, porque a qualidade da recuperação se erode enquanto dashboards ficam verdes. Falhas altas com identificadores de documento anexados permitem que operadores ponham uma fonte em quarentena, em vez de depurar todo o corpus. Incorpore essas sondas em verificações de ingestão desde o início e registre resultados por documento para que a saúde do corpus possa ser acompanhada por fonte, dono e formato ao longo do tempo, em vez de descoberta por reclamações de usuários. A profundidade de candidatos merece uma verificação de sensibilidade após a introdução da reclassificação. Meça recall para o conjunto de candidatos em várias profundidades no conjunto rotulado e depois meça a qualidade das posições do topo após a reclassificação para cada profundidade. A profundidade útil costuma ser o menor conjunto de candidatos cujo teto de recall não mais limita a qualidade final, porque cada candidato extra custa latência de pontuador. Registre a curva, e não um único número escolhido, para um crescimento posterior do corpus poder revisitar a profundidade com evidência, em vez de folclore. Enunciados de exame às vezes apresentam um reclassificador que não consegue elevar a qualidade porque apenas três candidatos foram entregues. A curva de sensibilidade teria exposto esse teto antes da implantação.

### Comparação

| Etapa | Entrada | Saída | Otimiza para |
| --- | --- | --- | --- |
| Recuperação de primeiro estágio | Pergunta sobre todo o corpus | Conjunto de candidatos com classificações baratas | Recall em escala |
| Reclassificação | Pergunta mais cada trecho candidato | Ordem precisa sobre candidatos | Qualidade das posições do topo |
| Montagem do prompt | Apenas trechos finais do topo | Bloco de evidência para o modelo | Disciplina do orçamento de contexto |

A reclassificação repara ordenação dentro de um conjunto de candidatos com recall adequado. Ela não pode recuperar evidência que o estágio um nunca retornou.

## Armadilhas comuns

- Adicionar um reclassificador quando o trecho que cobre está ausente por completo dos resultados.
- Entregar ao reclassificador candidatos de menos e limitar seu teto de recall.
- Enviar cada candidato reclassificado ao prompt e estourar o orçamento de contexto.
- Comparar qualidade de reclassificador sem registrar latência e custo por candidato.
- Tratar classificação vetorial do primeiro estágio como julgamento semântico de encaixe da resposta.

## Foco do exame

- Posicione a reclassificação após um conjunto de candidatos do primeiro estágio com recall adequado.
- Explique pontuação conjunta de consulta e trecho versus comparação separada por embedding.
- Ajuste profundidade de candidatos e profundidade final do prompt como números separados medidos.
- Recuse a reclassificação como correção para falhas de evidência ausente ou cobertura de fontes.

## Resumo

- A recuperação de primeiro estágio otimiza recall em escala de corpus.
- A reclassificação pontua consulta e trecho juntos para melhorar posições do topo.
- A profundidade dos candidatos limita o que a reclassificação pode alcançar.
- A profundidade final controla o orçamento de prompt após a reclassificação.
- A reclassificação não pode inventar evidência que o primeiro estágio nunca retornou.
