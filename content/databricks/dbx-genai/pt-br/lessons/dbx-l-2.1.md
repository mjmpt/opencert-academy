---
id: dbx-l-2.1
exam: dbx-genai
lang: pt-br
title: "Aplicar uma estratégia de fragmentação para estrutura de documentos e restrições de modelo"
summary: "['Os limites dos fragmentos decidem qual evidência pode ser recuperada junta.', 'A estrutura do documento cria limites e limites de tamanho os refinam.', 'Metadados restauram o contexto do título e apoiam filtragem e citações.', 'Tamanhos de amostra em exemplos são pontos de partida para teste, e não padrões do fabricante.', 'Leia fragmentos de limite antes de confiar em qualquer regra de divisão.']"
---
## Cenário

Um corpus de manuais mistura PDFs longos de políticas, avisos curtos e páginas HTML com títulos claros. O primeiro trabalho de ingestão divide cada documento em pedaços de tamanho fixo, cortando frases ao meio e separando um título do parágrafo que ele introduz. A recuperação retorna fragmentos que quase respondem às perguntas, e o modelo preenche as lacunas com suposições. O engenheiro deve escolher uma estratégia de fragmentação que respeite a estrutura do documento e caiba nas restrições dos modelos posteriores.

## O que você precisa saber

### A fragmentação decide o que a recuperação pode encontrar

A recuperação só pode retornar fragmentos inteiros, então os limites dos fragmentos decidem qual evidência pode ficar junta em um prompt. Um fragmento que começa no meio de uma frase e termina antes da condição que o governa força o modelo a adivinhar o contexto ausente. A estrutura do documento é o primeiro guia para os limites. Títulos, seções, parágrafos, itens de lista e legendas de tabelas existem porque os autores julgaram essas unidades significativas. Respeitá-las mantém uma definição com seu título e uma etapa de procedimento com seus vizinhos. Dividir por tamanho fixo ignora essa autoria e é defensável principalmente para texto plano sem estrutura confiável, caso que o cenário explicitamente não é.

### Restrições de modelo limitam o tamanho do fragmento por cima

O modelo de embedding define quanto texto um fragmento pode representar, e o modelo de geração define quanta evidência o prompt pode carregar junto com a pergunta. Fragmentos grandes demais diluem o embedding com material sem relação e consomem contexto de que evidência posterior precisa. Fragmentos pequenos demais perdem o contexto governante e multiplicam o número de recuperações quase duplicadas. O método prático é partir de unidades estruturais e depois ajustar o comprimento testando a recuperação em perguntas rotuladas. Trate qualquer tamanho de amostra em um exemplo trabalhado como ponto de partida para o seu corpus, e não como padrão do fabricante. O exame espera estrutura primeiro e tamanho como restrição testada, e não a ordem inversa.

### Carregue metadados que restauram o contexto no momento da recuperação

Um fragmento deve carregar sua identidade de documento, caminho de títulos e página ou localização para que o prompt apresente a evidência com coerência e as citações apontem para um lugar exato. O texto do título pai é especialmente valioso para seções curtas, porque um título como exceções governa o parágrafo abaixo dele. Metadados também apoiam filtragem, para uma pergunta sobre uma versão de produto não recuperar fragmentos de outra. Quando você desenha fragmentos, liste os metadados ao lado do texto e decida em quais campos um recuperador pode filtrar. Enunciados que mencionam respostas de versão errada ou citações que apontam para documentos inteiros costumam indicar metadados de fragmento ausentes, e não um modelo fraco.

### Valide a fragmentação com consultas de recuperação, e não com impressões

Leia uma amostra de fragmentos gerados e faça a cada um uma pergunta franca: uma pessoa conseguiria responder a uma pergunta provável só com este fragmento. Teste os casos de limite que a divisão fixa quebra, como um título separado de seu parágrafo e uma tabela dividida entre cabeçalho e linhas. Depois execute perguntas rotuladas pela recuperação e inspecione se o fragmento que cobre a pergunta fica perto do topo. Escolhas de fragmentação que parecem arrumadas em uma listagem de pasta ainda podem falhar nesse teste. O hábito disciplinado é imprimir fragmentos com metadados, avaliar a qualidade dos limites e só então medir a classificação no conjunto rotulado.

## Como funciona na prática

O exemplo divide o texto primeiro em linhas de título e só então aplica uma guarda de comprimento, ilustrando estrutura antes de tamanho. A guarda numérica é um ponto de partida de exemplo para teste, e não um padrão prescrito.

```python
def split_on_headings(text, max_chars=1200):
    chunks, current = [], []
    for line in text.splitlines():
        if line.startswith('#') and current:
            chunks.append('\n'.join(current).strip())
            current = [line]
        else:
            current.append(line)
    if current:
        chunks.append('\n'.join(current).strip())
    return [c for c in chunks if len(c) <= max_chars]
```

Note a ordem das operações. Os títulos criam limites primeiro, porque eles carregam significado. A guarda de comprimento existe para respeitar restrições posteriores, e fragmentos que a excedem precisam de divisão secundária em parágrafos ou frases, em vez de um corte cego. No cenário dos manuais, uma cláusula de política permanece sob seu título, um procedimento permanece em sequência e um aviso curto permanece inteiro. Se um enunciado descreve frases cortadas ao meio ou títulos órfãos de suas seções, a escolha corretiva é divisão estrutural com metadados, seguida de medição. Tamanho fixo como primeiro recurso é a assinatura do protótipo com falha. Mantenha a idempotência da ingestão em mente enquanto você lê qualquer descrição de pipeline. Pergunte o que acontece quando o mesmo documento chega duas vezes, quando um documento é retirado e quando uma correção substitui uma versão anterior. Um pipeline que anexa sem uma chave estável de documento acabará recuperando a redação antiga e a nova e apresentando a contradição ao modelo como se ambas fossem atuais. Chaves estáveis, metadados de origem e um caminho de exclusão são recursos de recuperação, e não detalhes de organização. A disciplina de atualidade merece um calendário, além de um pipeline. Fontes mudam em ritmos diferentes, e um corpus atualizado em bloco ensina operadores a ignorar a desatualização até os usuários perceberem. Escale verificações pela volatilidade da fonte, registre as últimas datas verificadas no registro de fontes e alerte quando uma fonte volátil passar de sua janela esperada de atualização. Fluxos de exclusão e correção precisam do mesmo ensaio que fluxos de ingestão, porque remover evidência com segurança é mais difícil do que adicioná-la. Uma equipe que ensaia retirada de documentos trimestralmente executará um takedown com calma. Uma equipe que nunca testou improvisará durante o incidente que mais importa. A inspeção de limites merece um exercício concreto. Imprima dez fragmentos consecutivos de um documento longo com seus metadados de título e leia-os como um estranho leria, perguntando em cada limite que contexto foi perdido ou carregado. Preste atenção especial ao primeiro fragmento de uma seção, ao fragmento que contém uma tabela e a qualquer fragmento mais curto que seus vizinhos, porque essas três posições concentram defeitos de limite. Marque cada fragmento problemático com o contexto ausente de que ele precisa, como um título governante ou uma condição anterior, e converta essas marcas em regras para o divisor. Um divisor ajustado em limites impressos se comporta melhor do que um ajustado em comprimentos médios, porque falhas de recuperação acontecem primeiro em limites e nunca em médias.

### Comparação

| Base de divisão | Mantém junto | Risco se ignorado |
| --- | --- | --- |
| Títulos e seções | Uma regra com o título que a governa | Parágrafos órfãos recuperados sem seu título |
| Parágrafos e listas | Etapas e condições em sequência | Uma etapa recuperada sem seu pré-requisito |
| Tabelas com legendas | Linha de cabeçalho com suas linhas de dados | Números recuperados sem o significado das colunas |
| Guarda de comprimento aplicada em segundo lugar | Fragmentos dimensionados para limites de embedding e prompt | Embeddings diluídos ou contexto estourado |

A estrutura cria os limites e os limites de tamanho os refinam. Inverter essa ordem é o defeito que o cenário descreve.

## Armadilhas comuns

- Dividir cada documento em uma contagem fixa de caracteres, independentemente de títulos ou tabelas.
- Recuperar fragmentos sem metadados de título ou documento, para contexto e citações sofrerem.
- Escolher tamanho de fragmento sem testar contra as restrições de embedding e prompt em uso.
- Julgar a qualidade dos fragmentos por listagens de pasta em vez de ler fragmentos de limite.
- Tratar tamanhos de amostra de um exemplo como padrões do fabricante para outro corpus.

## Foco do exame

- Escolha limites primeiro a partir de títulos, seções, parágrafos, listas e tabelas.
- Aplique restrições de tamanho de embedding e prompt como uma segunda etapa de refinamento.
- Anexe metadados de documento, título e localização a cada fragmento.
- Valide lendo fragmentos de limite e testando perguntas rotuladas de recuperação.

## Resumo

- Os limites dos fragmentos decidem qual evidência pode ser recuperada junta.
- A estrutura do documento cria limites e limites de tamanho os refinam.
- Metadados restauram o contexto do título e apoiam filtragem e citações.
- Tamanhos de amostra em exemplos são pontos de partida para teste, e não padrões do fabricante.
- Leia fragmentos de limite antes de confiar em qualquer regra de divisão.
