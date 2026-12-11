---
id: dbx-l-3.3
exam: dbx-genai
lang: pt-br
title: "Selecionar estratégia de fragmentação a partir de avaliação de modelo e recuperação"
summary: "['A seleção de fragmentação é uma comparação empírica em recuperação rotulada.', 'Limites de modelo eliminam desenhos antes de métricas serem comparadas.', 'Perfis de falha apontam para a estratégia corretiva correspondente.', 'O reparo pai-filho serve à fome de contexto por fragmentos pequenos.', 'O registro da decisão preserva evidência para mudanças posteriores de corpus.']"
---
## Cenário

Dois desenhos de fragmentação estão sobre a mesa para contratos. O desenho A usa fragmentos pequenos de parágrafo e recupera com nitidez, mas perde contexto de cláusulas. O desenho B usa fragmentos maiores de seção e responde com contexto, mas classifica cláusulas vizinhas acima da que cobre. A equipe deve selecionar entre eles usando restrições de modelo e evidência de avaliação de recuperação, e não debatendo estética de documentos.

## O que você precisa saber

### Evidência de avaliação decide entre desenhos de fragmentação

A seleção de fragmentação é uma questão empírica uma vez que candidatos estruturais existem. Execute ambos os desenhos contra o conjunto rotulado de recuperação e compare recall e qualidade das posições do topo, classes de falha e completude de contexto dos fragmentos recuperados. Depois execute o lado de geração nas mesmas perguntas e verifique se a evidência recuperada realmente apoia as respostas. O desenho vencedor é aquele cuja classe de falha é mais barata de reparar. Fragmentos pequenos com perda de contexto frequentemente cedem à recuperação pai-filho. Fragmentos grandes com diluição de classificação frequentemente cedem a metadados ou reclassificação. Enunciados de exame que oferecem argumentos estéticos para tamanho de fragmento testam se você exige a comparação rotulada em vez disso.

### Restrições de modelo entram como limites rígidos

O modelo de embedding limita o comprimento útil do fragmento, porque texto além de sua capacidade efetiva é representado mal, por mais que classifique. O modelo de geração limita a evidência total, porque orçamento de prompt gasto em um fragmento grande demais desloca outra evidência e instruções. Um desenho que viola qualquer limite precisa de reparo estrutural, como divisão recursiva dentro de seções ou separação pai-filho. Esses limites são propriedades dos modelos específicos da pilha, então a lição ensina o método de seleção, e não números universais. Quando um enunciado nomeia uma restrição de contexto de modelo, trate-a como filtro que elimina desenhos antes mesmo de métricas de classificação serem comparadas.

### Combine a estratégia com o perfil de classe de falha

Leia o perfil de falhas de cada candidato. Fome de contexto significa respostas sem definições governantes, o que aponta para desenhos pai-filho ou metadados de título. Diluição de classificação significa fragmentos que cobrem perdendo para vizinhos, o que aponta para unidades estruturais menores, melhor filtragem por metadados ou um reclassificador. Dano de limite significa frases e tabelas cortadas, o que aponta para divisão estrutural recursiva. Selecionar a estratégia pelo perfil evita o erro comum de aplicar uma técnica favorita a cada perfil. O exame codifica perfis em cláusulas de sintoma, como etapa certa sem sua definição ou cláusula certa classificada em quinto, e espera a estratégia correspondente.

### Registre a decisão com sua evidência

O artefato de seleção é um registro curto: desenhos comparados, versão do conjunto rotulado, métricas de recuperação por classe de falha, restrições de modelo aplicadas, custo de prompt e desenho escolhido com seu plano de reparo para o perfil perdedor. Esse registro permite que uma mudança posterior de corpus acione reavaliação, em vez de redescoberta. Ela também protege a equipe durante revisão, porque a escolha é rastreável a medições, e não à senioridade. Mantenha o desenho perdedor reproduzível para uma execução de regressão após o lançamento. Registros de decisão deste tipo são o que um engenheiro sênior produz, e opções de exame que descrevem o registro costumam ser as corretas neste objetivo.

## Como funciona na prática

O exemplo compara dois desenhos em desfechos rotulados de recuperação e seleciona pelo perfil de falha. Números são medições ilustrativas que uma equipe substituiria por seus próprios resultados rotulados.

```python
DESIGNS = {
    'small paragraphs': {'recall': 0.91, 'context_complete': 0.62, 'miss': 'context'},
    'large sections': {'recall': 0.84, 'context_complete': 0.93, 'miss': 'ranking'},
}

def choose(designs):
    return max(designs, key=lambda name: designs[name]['recall'])
```

O vencedor em recall é fragmentos pequenos de parágrafo, mas a decisão não terminou. Sua classe de falha é contexto, que a equipe pode reparar com recuperação pai-filho usando os mesmos fragmentos pequenos para combinação. O desenho de seção grande falha em classificação, mais difícil de reparar sem encolher os fragmentos ao redor dos quais foi construído. Então a escolha medida é fragmentos pequenos mais um mecanismo de contexto pai, registrados com ambos os perfis. Note como restrições de modelo ainda valem: seções pai retornadas ao prompt devem caber no orçamento de geração tratado como entrada medida de desenho. Avaliação, restrições e perfil de falha juntos fazem a seleção. Preferência por documentos arrumados não aparece em lugar nenhum. Trate cada mudança de prompt durante o desenvolvimento como um experimento com uma variável de cada vez. Mude a instrução, ou o contexto recuperado, ou o modelo, e depois reexecute o mesmo pequeno conjunto rotulado. Mudar três coisas ao mesmo tempo produz uma pontuação e nenhuma explicação, e a explicação é a parte de que você precisa quando a pontuação cai em produção. Um registro curto de execução que nomeia a única variável mudada ao lado do desfecho é disciplina suficiente para a maioria das equipes. A velocidade de desenvolvimento nesta área esconde uma armadilha: é fácil mudar prompts, modelos e fragmentação na mesma tarde e atribuir o resultado à mudança que pareceu mais promissora. Resista a essa atribuição até uma execução controlada isolar a variável. Um notebook compartilhado de avaliação em que uma variável muda por execução, com resultados registrados ao lado das versões de conjunto de dados e pontuador, se paga na primeira regressão confusa. Equipes experientes tratam esse notebook como infraestrutura, e não como rascunho pessoal, e protegem seus conjuntos rotulados de edições casuais. A disciplina parece lenta por um dia e depois torna cada decisão posterior mais rápida, porque evidência substitui debate em revisões de desenho. O custo pertence à tabela de comparação de fragmentação ao lado de métricas de classificação. Fragmentos maiores e retornos de pais gastam tokens de prompt em cada consulta, então um desenho que vence recall por um ponto dobrando tokens de evidência pode perder a decisão de implantação para um quase equivalente mais barato. Registre distribuições de tokens de prompt para cada desenho no conjunto rotulado, usando profundidades realistas de recuperação. Perguntas financeiras posteriores focam no desenho que ninguém mediu quanto a custo durante a seleção. O exame planta cláusulas de orçamento em enunciados de fragmentação por este motivo. Um registro completo de seleção mostra qualidade, perfil de falha, conformidade com limites de modelo e custo em tokens juntos, para aprovadores trocarem conscientemente em vez de descobrirem gasto após elogios à precisão.

### Comparação

| Critério | Desenho de parágrafo pequeno | Desenho de seção grande |
| --- | --- | --- |
| Recall de recuperação | Maior no conjunto rotulado | Menor, vizinhos superam cláusulas |
| Completude de contexto | Fraca sem definições governantes | Contexto governante forte incluído |
| Classe dominante de falha | Fome de contexto | Diluição de classificação |
| Caminho de reparo | Retorno de contexto pai-filho | Encolha unidades ou adicione reclassificação |

Selecione pelo perfil medido de falha e custo de reparo, com limites de modelo aplicados como restrições rígidas.

## Armadilhas comuns

- Escolher tamanho de fragmento por estética de documento em vez de evidência rotulada de recuperação.
- Ignorar limites de embedding e prompt até o desenho vencedor estourá-los.
- Tratar ambas as classes de falha com uma estratégia favorita independentemente do perfil.
- Registrar apenas a métrica do vencedor e perder o plano de reparo para sua classe de falha.
- Reusar uma decisão de corpus anterior sem remedir nos novos tipos de documento.

## Foco do exame

- Compare desenhos de fragmentação em um conjunto fixo rotulado de recuperação por classe de falha.
- Aplique limites de contexto de embedding e geração como restrições rígidas de desenho.
- Combine a estratégia corretiva com o perfil dominante de falha.
- Registre a evidência de seleção e o plano de reparo para falhas restantes.

## Resumo

- A seleção de fragmentação é uma comparação empírica em recuperação rotulada.
- Limites de modelo eliminam desenhos antes de métricas serem comparadas.
- Perfis de falha apontam para a estratégia corretiva correspondente.
- O reparo pai-filho serve à fome de contexto por fragmentos pequenos.
- O registro da decisão preserva evidência para mudanças posteriores de corpus.
