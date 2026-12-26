---
id: dbx-l-2.7
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-2.7
lang: pt-br
title: Desenhar estratégias avançadas de fragmentação para sistemas de recuperação
summary: Estratégias avançadas de fragmentação reparam cada uma uma falha estrutural nomeada. Desenhos pai-filho combinam em texto pequeno e respondem
  a partir de contexto maior. Títulos, cláusulas e etapas são sinais para o divisor usar primeiro. Agrupamento semântico é reserva para texto
  sem estrutura utilizável. Nenhuma estratégia entra sem vencer a linha de base no conjunto rotulado.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ai-search/retrieval-quality
  title: AI Search retrieval quality guide (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Search retrieval quality guide
  - metadata filtering
- url: https://docs.databricks.com/aws/en/agents/tutorials/ai-cookbook/quality-data-pipeline-rag
  title: Build an unstructured data pipeline for RAG (Databricks docs)
  checked: 2026-12-10
  expect:
  - unstructured data pipeline for RAG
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
Fragmentação estrutural de linha de base funciona para manuais, mas o corpus se expande para contratos com cláusulas aninhadas, relatórios longos com resumos repetidos e documentos de procedimento em que uma etapa depende de definição páginas antes. Fragmentos simples de parágrafo recuperam etapas sem suas definições governantes. O engenheiro deve desenhar estratégias avançadas de fragmentação e declarar o problema de recuperação que cada uma resolve.
:::

## O que você precisa saber

### Estratégias avançadas corrigem falhas estruturais específicas

Fragmentação avançada não é sinônimo de fragmentos menores. Cada estratégia responde a uma falha nomeada. Divisão recursiva que respeita títulos, parágrafos, frases e palavras nessa ordem evita cortes no meio de frase mantendo limite de tamanho. Desenhos pai-filho armazenam fragmentos pequenos para combinação e retornam sua seção pai maior para contexto, então a classificação usa texto preciso enquanto o prompt recebe definições governantes. Desenhos hierárquicos anexam contexto de resumo e título a fragmentos finos. Divisão semântica agrupa frases por significado onde não existe marcação confiável. Selecionar entre elas começa pela classe de falha no conjunto rotulado de recuperação, exatamente como a lição anterior exercitou. Uma opção que aplica uma estratégia da moda sem nomear sua classe de falha pulou a etapa de desenho.

### Desenhos pai-filho separam combinação de contexto

O problema de combinar e o problema de responder querem tamanhos diferentes de fragmento. A classificação afina com texto focado que se assemelha de perto à consulta. Responder precisa de contexto suficiente ao redor para interpretar condições, exceções e definições. A fragmentação pai-filho serve aos dois incorporando o filho pequeno e retornando a seção pai quando o filho classifica alto. O contrato deve declarar lógica de tamanho do filho, limites do pai a partir da estrutura do documento e como citações apontam de volta para localizações exatas. O custo também entra no desenho, porque pais maiores consomem orçamento de prompt. Enunciados de exame descrevendo classificação precisa faminta de contexto, ou contexto rico com classificação vaga, apontam para esta separação de preocupações.

### Divisão consciente da estrutura usa marcação antes de estatística

Contratos carregam números de cláusulas, relatórios carregam títulos e legendas, e procedimentos carregam etapas ordenadas. Software de divisão que lê esses sinais primeiro produz fragmentos que respeitam a autoria, com métodos estatísticos reservados para trechos longos sem estrutura. Caminhos de título anexados como metadados restauram contexto governante para fragmentos curtos. O tratamento consciente de tabelas mantém legendas e linhas de cabeçalho com seus dados. A ordem é a mesma disciplina da fragmentação estrutural de linha de base, estendida a documentos mais bagunçados. Onde marcação está ausente ou não confiável, agrupamento de frases por similaridade é a reserva, e seu custo e instabilidade devem ser aceitos conscientemente. Um enunciado que fornece numeração de cláusulas ou caminhos de título está entregando o desenho do divisor em seus fatos.

### Avalie estratégias avançadas contra a linha de base

Toda estratégia avançada deve vencer a linha de base estrutural no conjunto rotulado de recuperação, por classe de falha, ou é complexidade sem benefício. Desenhos pai-filho devem elevar a completude de contexto com o mesmo recall. Desenhos semânticos devem reduzir dano de limite em texto sem marcação. Registre o custo de tokens do prompt junto com ganhos de classificação, porque uma estratégia que recupera perfeitamente e estoura o prompt moveu a falha para jusante. Mantenha a configuração de linha de base no registro do experimento para regressões ficarem visíveis. O exame recompensa esta disciplina de comparação e pune seleção de estratégia por novidade, que é a armadilha em opções que nomeiam uma técnica sem uma falha medida que ela repara.

## Como funciona na prática

O exemplo implementa divisão recursiva em forma simplificada: tente limites de título, depois limites de parágrafo, depois uma guarda rígida de comprimento. Uma versão de produção adiciona metadados e vínculo pai-filho ao redor do mesmo esqueleto.

```python
def split_recursive(text, max_chars):
    if len(text) <= max_chars:
        return [text]
    parts = text.split('\n\n')
    if len(parts) == 1:
        return [text[:max_chars], text[max_chars:]]
    chunks = []
    current = ''
    for part in parts:
        if len(current) + len(part) + 2 <= max_chars:
            current = (current + '\n\n' + part).strip()
        else:
            if current:
                chunks.append(current)
            chunks.extend(split_recursive(part, max_chars))
            current = ''
    if current:
        chunks.append(current)
    return chunks
```

Trace uma seção longa pela função. Limites de parágrafo são tentados antes de qualquer corte rígido, a guarda de comprimento é respeitada e parágrafos únicos grandes caem para a guarda final. Essa cascata é o padrão de desenho a internalizar, qualquer que seja a biblioteca. O vínculo pai-filho envolveria este divisor registrando, para cada fragmento pequeno, o identificador da seção estrutural de onde ele veio. A avaliação compara então esta cascata contra divisão plana no conjunto rotulado, classe de falha por classe de falha. Se o desenho avançado não vencer na classe para a qual foi construído, volte à linha de base e mantenha o sistema mais simples.

Desenhos pai-filho precisam de uma cláusula extra de contrato que equipes costumam omitir: o alvo da citação. Quando um fragmento filho pequeno vence a classificação e sua seção pai entra no prompt, citações ainda devem apontar para a localização precisa dentro do pai que apoia a afirmação. Registre identificadores de filho, identificadores de pai e deslocamentos ou caminhos de seção na criação do fragmento para a etapa de resposta poder citar localizações exatas. Sem essa cláusula, a recuperação pai-filho melhora o contexto da resposta degradando a precisão das citações, trocando um ganho medido por uma perda não medida. Adicione verificações de precisão de citação à avaliação rotulada sempre que retornos de pai forem introduzidos, e a troca permanece honesta.

### Comparação

| Estratégia | Falha que repara | Principal custo a observar |
| --- | --- | --- |
| Divisão estrutural recursiva | Cortes no meio de frase e no meio de tabela | Cuidado de implementação nos limites |
| Recuperação pai-filho | Classificação precisa com contexto faminto | Orçamento de prompt gasto em seções pai |
| Metadados conscientes de títulos | Fragmentos curtos perdendo contexto governante | Desenho de metadados e correção de filtros |
| Agrupamento semântico de frases | Sem marcação utilizável na origem | Custo de computação e limites instáveis |

Escolha a estratégia pela classe de falha e depois prove o ganho contra a linha de base estrutural.

Um procedimento de manutenção começa com uma condição de segurança e termina com uma instrução de reversão. Recupere apenas a etapa intermediária. Se o leitor não conseguir determinar quando a etapa é permitida, inclua no contexto retornado o título principal e o pré-requisito.

:::predict Uma etapa de procedimento depende de uma definição várias páginas antes, enquanto cláusulas contratuais são aninhadas e relatórios repetem resumos. Fragmentos planos de parágrafo recuperam a etapa sem sua condição. Que estratégia avançada deve ser avaliada?
Avalie a recuperação pai-filho ou metadados atentos a títulos para que uma correspondência precisa de filho possa trazer o contexto que a rege. Preserve caminhos de seção e locais de citação, depois compare tipos de falha e precisão das citações com a linha de base estrutural. Use a estratégia somente se ela melhorar as falhas visadas.
:::

:::warning Armadilhas comuns
- Adotar uma estratégia avançada nomeada sem identificar a falha que ela deve reparar.
- Encolher fragmentos uniformemente e chamar o resultado de avançado, enquanto a fome de contexto piora.
- Retornar seções pai sem contabilidade de orçamento de prompt.
- Usar agrupamento semântico onde títulos e cláusulas confiáveis já existem.
- Lançar o divisor complexo sem comparação de linha de base em perguntas rotuladas.
:::

:::exam-lens Foco do exame
- Nomeie a classe de falha estrutural antes de selecionar uma estratégia avançada.
- Use desenhos pai-filho para separar precisão de classificação de contexto de prompt.
- Prefira limites conscientes de marcação e reserve agrupamento por similaridade para texto sem marcação.
- Vença a linha de base estrutural na recuperação rotulada, com custo de prompt registrado.
:::

## Resumo

- Estratégias avançadas de fragmentação reparam cada uma uma falha estrutural nomeada.
- Desenhos pai-filho combinam em texto pequeno e respondem a partir de contexto maior.
- Títulos, cláusulas e etapas são sinais para o divisor usar primeiro.
- Agrupamento semântico é reserva para texto sem estrutura utilizável.
- Nenhuma estratégia entra sem vencer a linha de base no conjunto rotulado.
