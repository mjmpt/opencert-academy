---
id: dbx-l-1.3
exam: dbx-genai
lang: pt-br
title: "Selecionar componentes de cadeia para entradas e saídas desejadas"
summary: "['Uma cadeia é uma sequência de etapas, cada uma com um formato de entrada e um formato de saída.', 'Trabalhe para trás a partir da saída final desejada para encontrar as etapas que devem existir.', 'A recuperação deve preceder a construção do prompt quando a evidência pertence ao prompt.', 'Validação e análise após a chamada ao modelo são etapas da cadeia, e não pensamentos posteriores.', 'Diagnostique testando uma etapa com uma entrada fixa de cada vez.']"
---
## Cenário

Uma equipe tem um prompt funcionando e endpoints de modelo, mas a aplicação ainda falha. Os usuários digitam perguntas curtas, o sistema precisa de trechos de apoio de um repositório de documentos, o prompt deve combinar pergunta e evidência, e a resposta deve retornar como texto com citações. O responsável pede ao engenheiro que desenhe a cadeia componente por componente e justifique cada componente pelas entradas e saídas que a etapa exige, em vez de descrever toda a aplicação como um único prompt.

## O que você precisa saber

### Uma cadeia é uma sequência de etapas tipadas

Cada componente de uma cadeia consome um formato de dados e produz outro. Um recuperador consome uma pergunta e produz trechos. Um modelo de prompt consome trechos e uma pergunta e produz um texto formatado ou uma lista de mensagens. Um componente de modelo consome esse prompt e produz texto gerado. Um parser consome o texto gerado e produz um registro ou uma forma de exibição. Desenhar a cadeia dessa forma expõe etapas ausentes imediatamente. Se nenhum componente produz citações, a aplicação não pode retornar citações, por melhor que o prompt soe. Enunciados de exame que descrevem uma saída final desejada pedem que você trabalhe para trás pelas etapas que poderiam produzi-la.

### Os componentes são escolhidos pelo contrato

Selecione cada componente perguntando o que ele aceita e o que retorna. Um recuperador de armazenamento vetorial retorna trechos classificados por similaridade com uma consulta incorporada como embedding. Um componente de palavras-chave retorna trechos correspondentes por termos. Um componente SQL retorna linhas. Nenhum deles é universalmente melhor; a pergunta e os dados decidem. A mesma lógica vale no fim da cadeia. Uma chamada de modelo em texto simples serve a um leitor humano, enquanto um componente de saída estruturada serve a um parser. Quando duas opções diferem apenas na ordem dos componentes, teste a ordem pelos contratos. A evidência deve ser recuperada antes de poder ser inserida em um prompt, e um prompt deve ser construído antes de o modelo poder consumi-lo.

### Pré-processamento e pós-processamento também são componentes

Código a montante que reescreve uma pergunta do usuário, extrai um ano ou um nome de produto, ou filtra trechos recuperados pela data do documento faz parte da cadeia mesmo sem nunca chamar um modelo. Código a jusante que valida uma resposta, anexa citações ou converte texto em registro também faz parte da cadeia. Deixar essas etapas implícitas é como as aplicações acabam com formatos que só funcionam para as entradas que o desenvolvedor testou. Em cenários de exame, uma etapa descrita como limpar a pergunta ou verificar a resposta antes da exibição é um componente da cadeia com contrato, e omiti-la do seu desenho é um erro de desenho que o enunciado convida você a detectar.

### Troque um componente de cada vez durante o diagnóstico

Quando uma cadeia se comporta mal, substitua uma etapa por uma entrada conhecida e boa e observe a saída. Alimente o construtor de prompt com um conjunto fixo de trechos e uma pergunta fixa. Se a saída ainda estiver errada, a falha está no prompt ou na etapa do modelo. Se a saída ficar correta, a falha está a montante, na recuperação. Esse método de isolamento espelha como o exame constrói enunciados, com uma etapa descrita como correta e o sintoma localizado em outra. Nomear a etapa com falha pelo contrato, e não por uma vaga impressão sobre a aplicação, é a habilidade avaliada neste objetivo.

## Como funciona na prática

O exemplo esboça uma cadeia como funções pequenas com entradas e saídas explícitas. Cada função pode ser testada sozinha, que é exatamente como uma aplicação com mau comportamento é diagnosticada na prática.

```python
def retrieve(question):
    return ["Passage A", "Passage B"]

def build_prompt(question, passages):
    evidence = "\n".join(passages)
    return f"Question: {question}\nEvidence:\n{evidence}"

def run_chain(question):
    passages = retrieve(question)
    prompt = build_prompt(question, passages)
    return prompt  # the model call consumes this prompt downstream
```

Leia as funções como contratos: retrieve aceita uma pergunta e retorna trechos, build_prompt aceita ambos e retorna um prompt, e a etapa de modelo a jusante aceita esse prompt. Se um requisito aparecer, como retornar citações, uma nova etapa deve ser adicionada ou uma etapa existente deve mudar seu formato de retorno. Esse é o raciocínio que o objetivo testa. Um enunciado pode afirmar que o modelo recebe uma pergunta nua sem evidência e perguntar qual componente está ausente. A resposta é a etapa de recuperação, colocada antes da construção do prompt, porque sem ela o construtor de prompt não tem o que inserir. Versione o artefato de desenho que você acabou de produzir, seja um prompt, uma definição de cadeia ou uma lista de ferramentas, e mantenha as entradas de teste ao lado dele. O comportamento de IA generativa muda quando qualquer uma dessas peças muda, então um resultado sem suas entradas não pode ser reproduzido nem comparado. Equipes que guardam o prompt, a escolha do modelo e os exemplos de avaliação juntos podem explicar uma regressão em minutos. Equipes que guardam apenas capturas de tela de boas respostas costumam reconstruir o mesmo teste de memória durante o próximo incidente. Um hábito útil de revisão em trabalho de desenho é ler o artefato em voz alta como uma sequência de entregas entre etapas. Nomeie a entrada que uma etapa recebe, a decisão que ela toma e a saída que a próxima etapa herda. Qualquer entrega que você não consiga nomear em uma frase é um ponto onde suposições entram, e suposições nas entregas são os defeitos que sobrevivem a demonstrações porque o autor fornece sem perceber o valor ausente. Escrever a lista de entregas no ticket, antes do código, transforma essas suposições em escolhas explícitas de desenho que um revisor pode aprovar ou substituir. Mantenha a lista ao lado dos prompts e das definições de ferramentas para que edições posteriores atualizem o mesmo artefato em vez de bifurcá-lo em conversas de chat. Outra verificação de contrato pega um deslize frequente de redação. Escreva a saída final desejada em um cartão antes de desenhar as etapas, incluindo se citações, identificadores ou apenas texto de exibição devem sobreviver até o fim. Depois trace esse cartão para trás pelas etapas de parser, modelo, prompt e recuperador. Uma saída exigida sem etapa produtora fica visível imediatamente quando o traçado é desenhado nessa direção, enquanto redigir para frente a partir da pergunta do usuário tende a esquecer a cauda da cadeia até o teste de integração. Mantenha o cartão no ticket de desenho, porque os revisores podem então auditar a cadeia contra a saída prometida sem reconstruir a intenção a partir do código.

### Comparação

| Etapa da cadeia | Entrada | Saída |
| --- | --- | --- |
| Recuperador | Pergunta do usuário | Trechos ou linhas classificados |
| Construtor de prompt | Pergunta mais evidência recuperada | Prompt formatado para o modelo |
| Chamada ao modelo | Prompt formatado | Texto gerado |
| Parser ou validador | Texto gerado | Registro, texto de exibição ou lista de citações |

Se uma saída desejada não tiver etapa produtora no desenho, o desenho está incompleto independentemente da qualidade do prompt.

## Armadilhas comuns

- Descrever a aplicação como um único prompt quando etapas de recuperação e análise também são exigidas.
- Colocar a construção do prompt antes da recuperação, para a evidência não ter onde entrar no prompt.
- Escolher um componente pela popularidade em vez do contrato de entrada e saída que ele oferece.
- Esquecer o pré-processamento que extrai campos ou reescreve a pergunta antes da recuperação.
- Diagnosticar toda a cadeia pela resposta final em vez de testar uma etapa de cada vez.

## Foco do exame

- Desenhe uma cadeia como etapas com entradas e saídas explícitas para um requisito dado.
- Selecione e ordene componentes combinando seus contratos com os formatos desejados.
- Inclua etapas de pré-processamento e pós-processamento no desenho.
- Isole uma etapa com falha alimentando-a com uma entrada fixa e verificando sua saída.

## Resumo

- Uma cadeia é uma sequência de etapas, cada uma com um formato de entrada e um formato de saída.
- Trabalhe para trás a partir da saída final desejada para encontrar as etapas que devem existir.
- A recuperação deve preceder a construção do prompt quando a evidência pertence ao prompt.
- Validação e análise após a chamada ao modelo são etapas da cadeia, e não pensamentos posteriores.
- Diagnostique testando uma etapa com uma entrada fixa de cada vez.
