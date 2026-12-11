---
id: dbx-l-1.2
exam: dbx-genai
lang: pt-br
title: "Combinar tarefas de modelo com requisitos de negócio"
summary: "['Nomeie o formato da tarefa e o consumidor da saída antes de nomear qualquer modelo.', 'Tarefas de geração, embedding e extração falham de modos diferentes e precisam de testes diferentes.', 'Fatos de latência e volume em um cenário são critérios de seleção de tarefa.', 'Um aplicativo comumente compõe vários formatos de tarefa em sequência.', 'Uma configuração única para cada pedido costuma ter desempenho pior em etapas de recuperação e extração.']"
---
## Cenário

Um patrocinador de negócio lista quatro pedidos para um único assistente. A equipe quer resumos curtos de documentos de política longos, uma caixa de busca que responde a partir de manuais internos, extração de datas e valores de e-mails de fornecedores e um rascunho de resposta no tom da empresa. O patrocinador pergunta se uma única configuração de tarefa de modelo pode cobrir os quatro. O engenheiro deve mapear cada pedido para uma tarefa de modelo distinta e explicar por que uma configuração única teria desempenho pior em pelo menos dois deles.

## O que você precisa saber

### Uma tarefa de modelo é um formato de trabalho, não uma marca

As ofertas de modelos de fundação agrupam o trabalho em formatos de tarefa como conclusão de chat, embedding e pedidos estilo classificação, cada um com seu contrato de entrada e saída. O requisito de negócio decide o formato antes de qualquer nome de fabricante ou modelo entrar na discussão. Resumir e redigir respostas são tarefas de geração que retornam texto para uma pessoa ler. Responder a partir de manuais é uma tarefa de recuperação em que o modelo recebe evidência encontrada e deve permanecer fundamentado nela. Extrair datas e valores é uma tarefa de transformação em que a saída deve ser estruturada o bastante para um sistema consumir. Nomear primeiro o formato da tarefa evita o erro comum de comparar marcas de modelo para um trabalho que nunca foi definido.

### Geração, embedding e extração falham de modos diferentes

Um modelo de chat falha ao soar plausível enquanto omite uma cláusula ou muda o tom. Um modelo de embedding falha ao classificar um trecho quase correto acima do trecho que realmente responde à pergunta. Uma tarefa estilo extração falha ao retornar o valor certo no campo errado ou ao inventar uma data que não está no e-mail. Como as falhas diferem, os testes diferem, e a correção difere também. Se um enunciado descreve trechos errados sendo recuperados, a correção fica nas camadas de embedding e recuperação. Se um enunciado descreve texto fluente com um valor inventado, a correção está na fundamentação, nas restrições de extração e na validação. Escolher um modelo de chat maior para uma falha de embedding desperdiça dinheiro e tempo.

### Combine tarefa, consumidor da saída e expectativa de latência

Pergunte quem consome a saída e com que rapidez precisa dela. Uma pessoa que lê um resumo tolera alguns segundos e pode julgar o tom. Uma etapa de recuperação dentro de uma resposta de chat precisa de embeddings rápidos o bastante para manter toda a interação responsiva. Uma extração em lote sobre milhares de e-mails pode trocar latência por vazão e custo por documento. Essas restrições costumam eliminar modelos que, de outro modo, seriam capazes. O exame codifica esse raciocínio em fatos simples de cenário, como milhares de documentos durante a noite, respostas durante uma conversa ao vivo ou uma pessoa revisando cada rascunho. Leia esses fatos como critérios de seleção de tarefa, porque eles estão ali colocados de propósito.

### Um aplicativo costuma precisar de vários formatos de tarefa

Aplicativos reais de IA generativa compõem tarefas. O exemplo dos manuais precisa de uma tarefa de embedding para encontrar trechos, uma tarefa de geração para escrever a resposta e, às vezes, uma etapa de classificação para rotear a pergunta. Apresentar essa composição com clareza é a habilidade testada quando um patrocinador pede um único botão que faz tudo. Seu desenho deve listar cada etapa, sua entrada, sua saída e o componente que a executa. Quando um enunciado oferece um único modelo fazendo embedding, recuperação e redação sem separação, trate isso como sinal de problema. A opção correta costuma atribuir cada etapa ao formato de tarefa cujo contrato corresponde a essa etapa.

## Como funciona na prática

O exemplo mapeia os quatro pedidos do patrocinador para formatos de tarefa e registra o mapeamento antes de qualquer modelo ser escolhido. Em um notebook, esse mapeamento se torna a primeira célula do desenho, para que experimentos posteriores possam ser julgados etapa por etapa.

```python
TASKS = {
    "summarise policy": "generation",
    "answer from manuals": "retrieval then generation",
    "extract dates and amounts": "structured extraction",
    "draft reply in company tone": "generation",
}

for request, shape in TASKS.items():
    print(f"{request}: {shape}")
```

Note que dois pedidos compartilham o formato de geração, mas diferem em suas restrições. O resumo deve preservar obrigações de um documento longo, enquanto o rascunho de resposta deve corresponder às regras de tom. Mesmo formato, avaliação diferente. O pedido dos manuais é o único que precisa de uma etapa de embedding, e o pedido de extração é o único cuja saída deve ser analisável como registro. Quando você apresenta essa tabela ao patrocinador, a conversa sai da preferência de marca para a definição do trabalho, que é onde a economia acontece. Em termos de exame, qualquer enunciado que nomeie um resultado de negócio sem nomear um formato de tarefa pede que você forneça o formato a partir do resultado e do consumidor. Prototipar nesta área funciona melhor com um pedido representativo e um pedido deliberadamente incômodo. O pedido representativo prova o caminho feliz. O pedido incômodo, como um campo ausente, uma instrução conflitante ou um pedido fora do escopo declarado, prova que o desenho falha de modo controlado. Registre as duas execuções com o prompt exato, a evidência recuperada e as escolhas de ferramentas, para que um revisor posterior veja qual parte do desenho produziu o comportamento, em vez de adivinhar apenas pelo texto final. Quando os requisitos ainda estão fluidos, congele uma pequena amostra de aceitação antes de otimizar qualquer coisa. Escolha pedidos representativos e pedidos incômodos, registre o comportamento desejado de cada um em palavras simples e mantenha essa amostra fixa enquanto os desenhos mudam. Amostras de aceitação evitam um desvio comum em que cada nova demonstração redefine sucesso em torno do que o protótipo atual produz. Elas também dão aos patrocinadores um artefato concreto para aprovar, o que é mais rápido e honesto do que debater adjetivos como útil ou inteligente. Na avaliação posterior, a mesma amostra cresce para um conjunto rotulado sem mudar seu propósito, então o trabalho inicial de aceitação nunca é esforço desperdiçado.

### Comparação

| Pedido de negócio | Formato de tarefa | Principal falha a testar |
| --- | --- | --- |
| Resumir uma política longa | Geração | Obrigações omitidas ou redação suavizada |
| Responder a partir de manuais internos | Recuperação e depois geração | Resposta com aparência correta a partir do trecho errado |
| Extrair datas e valores | Extração estruturada | Valor certo colocado no campo errado |
| Redigir uma resposta no tom da empresa | Geração com regras de estilo | Texto factualmente correto na voz errada |

Dois pedidos podem compartilhar um formato de tarefa e ainda precisar de testes separados, enquanto um pedido pode exigir dois formatos em sequência.

## Armadilhas comuns

- Escolher uma marca de modelo antes de nomear o formato da tarefa e o consumidor da saída.
- Tratar qualidade de recuperação como problema de geração e trocar o modelo de chat por um maior.
- Supor que uma configuração de endpoint serve igualmente à latência de chat ao vivo e ao volume em lote durante a noite.
- Esquecer que a saída de extração deve ser analisável, então fluência é a medida errada de sucesso.
- Deixar o patrocinador formular um aplicativo como uma tarefa só quando o desenho claramente tem várias etapas.

## Foco do exame

- Mapeie um requisito de negócio para um formato de tarefa de geração, embedding, extração ou recuperação.
- Preveja a falha característica de cada formato de tarefa e teste essa falha.
- Use fatos de consumidor e latência em um enunciado para eliminar opções que, de outro modo, seriam capazes.
- Decomponha um pedido único de aplicativo em etapas com formatos de tarefa separados.

## Resumo

- Nomeie o formato da tarefa e o consumidor da saída antes de nomear qualquer modelo.
- Tarefas de geração, embedding e extração falham de modos diferentes e precisam de testes diferentes.
- Fatos de latência e volume em um cenário são critérios de seleção de tarefa.
- Um aplicativo comumente compõe vários formatos de tarefa em sequência.
- Uma configuração única para cada pedido costuma ter desempenho pior em etapas de recuperação e extração.
