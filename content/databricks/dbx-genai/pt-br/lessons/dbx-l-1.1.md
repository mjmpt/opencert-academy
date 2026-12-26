---
id: dbx-l-1.1
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-1.1
lang: pt-br
title: Projetar prompts para um formato de saída específico
summary: Um prompt formatado é um contrato com o sistema que consome a próxima saída. Mostre um exemplo concreto e enumere os valores permitidos
  para campos codificados. Estabeleça o comportamento para informação ausente em vez de deixar o modelo inventá-la. Valide a resposta em código
  antes de qualquer sistema posterior usá-la. Pontue a conformidade de formato separadamente da correção do conteúdo nos testes.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
  title: AI Playground (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Playground
- url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
  title: RAG on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - retrieval-augmented generation
  - Delta Lake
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
Uma equipe de suporte quer que um modelo transforme tickets de texto livre em um registro fixo para um fluxo de trabalho posterior. O registro precisa de uma categoria, um valor de prioridade de uma lista curta e um resumo de uma frase, sem prosa extra. As primeiras tentativas retornam parágrafos úteis que o parser do fluxo rejeita, e a equipe pede um desenho de prompt que produza o formato exigido com confiabilidade e ainda use o texto do ticket como evidência.
:::

## O que você precisa saber

### Comece pelo parser posterior, não pelo modelo

Uma resposta formatada é um contrato com quem consumir a saída em seguida. Antes de escrever qualquer instrução, nomeie o consumidor, os campos exatos, os valores permitidos e o que deve acontecer quando um campo não puder ser determinado. No exemplo do ticket, o consumidor é um parser do fluxo, então o prompt deve pedir um único objeto JSON com chaves nomeadas e valores enumerados, e não uma explicação educada. Essa ordem importa porque um modelo que responde com fluência no formato errado ainda assim falhou na tarefa. Enunciados do exame sinalizam este objetivo com frases como a saída deve ser legível por máquina, deve conter apenas estes campos ou deve corresponder a um esquema que o próximo sistema valida. Quando você vê essas palavras, seu primeiro movimento é especificar estrutura, comportamento para valores nulos e formato do exemplo, e só então escolher a redação que ajuda o modelo a preencher a estrutura.

### Especifique a estrutura com um exemplo e restrições

Modelos seguem exemplos concretos com mais confiabilidade do que descrições abstratas. Mostre um objeto de exemplo completo com valores realistas, declare que os valores do campo de categoria devem vir do conjunto listado e declare que informação desconhecida deve ser representada do modo combinado, em vez de inventada. Mantenha as instruções de formato separadas das instruções sobre a tarefa subjacente, porque misturá-las dificulta raciocinar sobre edições posteriores. Se o formato necessário for uma tabela, uma lista separada por vírgulas ou um modelo fixo com títulos, mostre esse modelo com os marcadores substituídos por valores de exemplo. Evite pedir um formato e depois convidar o modelo a explicar seu raciocínio na mesma resposta, pois a prosa explicativa é o motivo mais comum de um parser quebrar diante de uma resposta correta.

### Separe o raciocínio do artefato retornado

Algumas tarefas se beneficiam de raciocínio interno antes da resposta final, mas o artefato retornado ainda deve corresponder ao contrato. Um padrão prático é pedir que o modelo trabalhe a partir da evidência fornecida e depois retorne apenas o objeto estruturado. Em código, valide o texto retornado analisando-o e verificando chaves obrigatórias e valores permitidos antes de o fluxo o ver. Falhas de validação devem acionar um caminho de reparo, como uma nova tentativa com um prompt mais curto que repita o esquema, em vez de repassar texto malformado. Essa separação também ajuda a avaliação, porque você pode pontuar a precisão dos campos separadamente da conformidade de formato. Um enunciado que elogia uma resposta longa e cuidadosa enquanto o sistema posterior precisa de um registro rígido testa se você percebe que qualidade em prosa não é o mesmo que conformidade com um contrato de formato.

### Teste a conformidade de formato como métrica própria

O sucesso de formato deve ser medido com entradas de teste criadas para esse fim, incluindo casos-limite como informação ausente, valores conflitantes no texto de origem e texto que menciona um nome de campo de passagem. Conte com que frequência a resposta é analisável, com que frequência os valores enumerados permanecem dentro do conjunto permitido e com que frequência os campos obrigatórios estão presentes. Acompanhe essas contagens separadamente da correção do conteúdo, porque uma revisão do prompt pode melhorar o conteúdo e quebrar silenciosamente o formato. Quando uma falha de formato aparece, aperte o exemplo, remova instruções concorrentes e encurte o prompt antes de trocar o modelo. A resposta disciplinada em uma questão de desenho costuma ser um esquema mais claro, um exemplo concreto e validação programática, e não uma instrução mais enfática como pedir que o modelo tome cuidado.

## Como funciona na prática

O exemplo trabalhado constrói um prompt que pede um registro de ticket e depois valida a resposta em código antes de qualquer fluxo usá-la. Note que a validação fica fora da chamada ao modelo, então uma resposta malformada é detectada mesmo quando a redação soa confiante.

```python
import json

ALLOWED = {"billing", "access", "delivery", "other"}

def build_prompt(ticket_text):
    return (
        "Classify the ticket and return only a JSON object.\n"
        "Keys: category, priority, summary.\n"
        f"category must be one of {sorted(ALLOWED)}.\n"
        "priority must be low, medium, or high.\n"
        'Example: {"category": "billing", "priority": "high", '
        '"summary": "Customer charged twice for one order."}\n'
        f"Ticket: {ticket_text}"
    )

def validate(reply):
    record = json.loads(reply)
    assert record["category"] in ALLOWED
    assert record["priority"] in {"low", "medium", "high"}
    assert set(record) == {"category", "priority", "summary"}
    return record
```

Execute o construtor com um ticket normal, um ticket sem categoria clara e um ticket que cita a palavra categoria em seu corpo. O primeiro deve ser analisável e válido, o segundo ainda deve retornar o formato combinado com o valor de reserva que seu desenho especifica, e o terceiro testa se o modelo confunde uma pista no texto com uma instrução. Se a validação falhar, registre a resposta bruta ao lado da versão do prompt para que a falha possa ser reproduzida. Em uma revisão de desenho, aponte para a função de validação e diga que a conformidade de formato é imposta por código, enquanto o prompt apenas a torna provável. Essa distinção é o centro deste objetivo e se transfere para qualquer esquema, de um registro JSON a um modelo fixo de relatório.

### Comparação

| Elemento do prompt | Por que ajuda | Falha que evita |
| --- | --- | --- |
| Chaves nomeadas e valores permitidos | Dá ao parser um contrato fixo para verificar | Prosa livre que nenhum sistema consegue consumir com confiabilidade |
| Um objeto de exemplo concreto | Mostra o formato melhor do que uma descrição abstrata | Conteúdo correto retornado na estrutura errada |
| Regra de reserva para dados ausentes | Evita valores inventados preenchendo campos vazios | Suposições confiantes apresentadas como fatos |
| Validação em código após a chamada | Detecta respostas malformadas antes do uso posterior | Quebras do parser no fluxo consumidor |

Uma opção de exame que apenas reforça a redação do prompt, sem esquema, exemplo ou validação, deixa todas essas falhas possíveis.

:::predict O chamado relata um “problema de cobrança”, mas não informa prioridade; a saída aceita somente `low`, `normal` ou `urgent`, além de um resumo de uma frase. O modelo retorna um parágrafo com `high`. O que o construtor deve fazer antes de enviar o registro às etapas seguintes?
Mantenha explícitos o esquema acordado e os valores permitidos, defina o valor alternativo para prioridade ausente e valide a resposta em código. Rejeite ou corrija uma saída malformada segundo uma regra documentada; uma instrução mais forte no prompt, por si só, não garante o contrato das etapas seguintes.
:::

```oca-lab
{
  "id": "dbx-genai-1-1-output-contract",
  "type": "branch",
  "title": "Imponha o contrato do registro do chamado",
  "start": "schema",
  "nodes": {
    "schema": {
      "prompt": "Um chamado de suporte não tem prioridade clara. O registro das etapas seguintes permite apenas low, normal ou urgent e exige um resumo de uma frase. O que o prompt deve incluir?",
      "choices": [
        {
          "label": "Peça uma resposta útil e concisa e confie que o modelo deduzirá a estrutura do registro.",
          "verdict": "avoid",
          "outcome": "O analisador das etapas seguintes ainda recebe texto sem controle",
          "explain": "Uma instrução genérica não especifica as chaves, os valores permitidos nem o comportamento para dados ausentes. A falha original continua possível."
        },
        {
          "label": "Nomeie as chaves e os valores permitidos, mostre um objeto de exemplo e defina um valor alternativo para prioridade ausente.",
          "verdict": "best",
          "outcome": "O modelo recebe um contrato de saída que pode ser verificado",
          "explain": "Um formato concreto e uma alternativa atendem às expectativas para dados ausentes e para o analisador. Eles aumentam a chance de conformidade sem substituir a validação em código.",
          "next": "reply"
        }
      ]
    },
    "reply": {
      "prompt": "O modelo retorna JSON válido, mas define a prioridade como `high`, que não é um valor permitido. O que deve ocorrer antes do uso pelas etapas seguintes?",
      "choices": [
        {
          "label": "Valide o valor pelo esquema e aplique a alternativa documentada ou rejeite a resposta para revisão.",
          "verdict": "best",
          "outcome": "Somente registros que atendem ao contrato seguem adiante",
          "explain": "A validação em código verifica a semântica após a geração. Uma alternativa ou etapa de revisão trata um valor incompatível sem inventar uma categoria em silêncio."
        },
        {
          "label": "Aceite porque a resposta é sintaticamente um JSON válido.",
          "verdict": "avoid",
          "outcome": "Um valor de negócio inválido passa apesar da estrutura correta",
          "explain": "Validar a sintaxe não impõe o contrato de valores permitidos. O registro ainda pode quebrar a lógica seguinte ou encaminhar o chamado incorretamente."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Pedir uma resposta curta e depois aceitar um parágrafo com um pedido de desculpas anexo, o que quebra o parser.
- Listar campos obrigatórios sem valores permitidos, para o modelo inventar categorias novas plausíveis.
- Colocar o pedido de raciocínio e o pedido rígido de formato em um único bloco de instrução indiferenciado.
- Testar apenas tickets do caminho feliz e descobrir o comportamento de reserva em produção.
- Tratar uma falha de análise como problema de qualidade do modelo quando o esquema nunca foi mostrado como exemplo.
:::

:::exam-lens Foco do exame
- Projete um prompt que obtenha uma resposta em formato específico para um consumidor posterior nomeado.
- Escolha esquema, exemplo e redação de reserva quando um enunciado descreve falhas de análise ou validação.
- Coloque a validação em código e mantenha o artefato retornado separado da prosa explicativa.
- Meça a conformidade de formato em casos-limite, e não apenas em entradas representativas.
:::

## Resumo

- Um prompt formatado é um contrato com o sistema que consome a próxima saída.
- Mostre um exemplo concreto e enumere os valores permitidos para campos codificados.
- Estabeleça o comportamento para informação ausente em vez de deixar o modelo inventá-la.
- Valide a resposta em código antes de qualquer sistema posterior usá-la.
- Pontue a conformidade de formato separadamente da correção do conteúdo nos testes.
