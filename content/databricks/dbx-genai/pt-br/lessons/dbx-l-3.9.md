---
id: dbx-l-3.9
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.9
lang: pt-br
title: Selecionar modelos de um hub ou marketplace usando metadados e cartões de modelo
summary: Cartões de modelo fornecem fatos de licença, limites, idioma e tarefa para filtragem. Falhas de direitos eliminam entradas antes de precisão
  ser considerada. Limites e tarefas pretendidas devem corresponder ao trabalho da aplicação. Versão e proveniência são entradas de risco de seleção
  a registrar. O orçamento de avaliação é gasto apenas em sobreviventes de cartão.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
  title: Databricks Foundation Model APIs (Databricks docs)
  checked: 2026-12-10
  expect:
  - Foundation Model APIs
- url: https://docs.databricks.com/aws/en/mlflow/
  title: MLflow on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - MLflow
  - Unity Catalog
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
Uma equipe deve escolher um modelo para classificação de documentos de uma listagem de hub. Várias entradas alegam alta precisão, mas cartões diferem em termos de licença, limites de entrada, idiomas, notas de dados de treinamento e status de manutenção. A entrada mais barata proíbe o uso comercial pretendido segundo seu cartão, e outra foi substituída no ano passado. O engenheiro deve fazer lista curta a partir de metadados antes de qualquer execução de avaliação.
:::

## O que você precisa saber

### Cartões de modelo são evidência de seleção, e não decoração

Um cartão de modelo ou listagem de hub registra os fatos de que uma seleção responsável precisa: tarefas pretendidas, formatos de entrada e saída, limites de contexto ou tamanho, idiomas, termos de licença, resumos de dados de treinamento, notas de avaliação e status de versão ou manutenção. Ler cartões antes de executar benchmarks evita avaliação cara de modelos que falham em uma condição rígida, como licença ou idioma. O exame codifica fatos de cartão em cláusulas de cenário, como uma licença que proíbe redistribuição comercial ou um cartão que limita entradas abaixo do tamanho de documento. Trate cada cláusula como um filtro. Opções que pulam a leitura de cartões e saltam para alegações de precisão ignoraram a primeira etapa avaliada.

### Termos de licença e uso são filtros rígidos

Um modelo tecnicamente excelente cuja licença proíbe o uso pretendido não é candidato algum. Restrições de uso, limites de redistribuição e deveres de atribuição variam por entrada e pertencem ao registro de seleção ao lado do nome do modelo. O domínio cinco de governança retorna à licença, mas o momento da seleção é onde o filtro primeiro morde. Enunciados que mencionam implantação comercial, redistribuição pública ou derivados modificados apontam para termos do cartão. O hábito disciplinado é copiar a declaração relevante de licença para a justificativa da lista curta, para um revisor posterior ver por que uma entrada forte foi rejeitada. Precisão medida depois não pode curar um problema de direitos descoberto antes.

### Limites e tarefas pretendidas devem corresponder ao trabalho

Cartões declaram limites de entrada, idiomas suportados e as tarefas para as quais o modelo foi construído e testado. Um modelo de classificação com limite pequeno de entrada não pode classificar os documentos longos do cenário sem um desenho de fragmentação ou truncamento que a equipe deve declarar explicitamente. Um modelo ajustado para um idioma não deve ser presumido bilíngue porque uma resposta de demonstração pareceu plausível. Descompassos de tarefa pretendida, como usar uma entrada ajustada para geração em extração rígida, falham de modos em formato de produção. Combine fatos do cartão com atributos da aplicação da lição anterior e deixe descompassos eliminarem entradas antes de sondas serem agendadas.

### Versão, proveniência e manutenção afetam risco

Entradas de hub diferem em quem as publicou, qual versão é atual e se a entrada é mantida. Uma entrada substituída ainda pode executar perdendo correções que a versão atual carrega. Proveniência afeta confiança em avaliações relatadas e em artefatos baixáveis. O registro de seleção deve nomear a entrada e a versão exatas escolhidas, o publicador e a versão do cartão lida. Quando um enunciado menciona um lançamento mais novo ou uma listagem abandonada, esse fato é entrada de risco, e não trivialidade. A seleção de modelo é um ato de contratação tanto quanto de engenharia, e cartões são os documentos de contratação que o exame espera que você leia primeiro.

## Como funciona na prática

O exemplo filtra entradas de hub por fatos de cartão antes de qualquer pontuação. Cada filtro corresponde a um tipo de cláusula que enunciados de exame plantam em cenários de seleção.

```python
ENTRIES = [
    {'name': 'entry-a', 'commercial_ok': True, 'max_input': 8000, 'languages': ['en', 'pt']},
    {'name': 'entry-b', 'commercial_ok': False, 'max_input': 8000, 'languages': ['en', 'pt']},
    {'name': 'entry-c', 'commercial_ok': True, 'max_input': 1000, 'languages': ['en']},
]

def shortlist(entries, needed_input, needed_languages):
    return [
        e['name'] for e in entries
        if e['commercial_ok']
        and e['max_input'] >= needed_input
        and set(needed_languages).issubset(e['languages'])
    ]
```

A entrada B é eliminada por licença antes mesmo de sua precisão ser considerada, e a entrada C falha tanto no limite de entrada quanto no requisito de idioma desta aplicação. Apenas entradas que sobrevivem a filtros de cartão merecem orçamento de avaliação. Note que os números aqui são fatos ilustrativos de cartão para o exercício. Na seleção real eles são lidos da listagem real e copiados para o registro com a versão do cartão. O padrão do exame é idêntico: uma cláusula sobre licença, limites ou idiomas elimina uma opção de outro modo atraente, e candidatos que classificam apenas pela precisão de manchete caem na armadilha. Leia o cartão, filtre rigidamente e depois avalie sobreviventes.

Verificações de proveniência merecem um hábito concreto: verifique que a identidade da entrada de hub corresponde à identidade do artefato no momento da implantação. Contagens de download e nomes são fáceis de copiar incorretamente entre entradas similares, e uma versão substituída de mesmo nome pode deslizar para um pipeline construído para sua sucessora. Registre nome da entrada, versão, publicador e uma referência de instantâneo do cartão no registro de seleção e depois confirme esses valores outra vez na lista de verificação de implantação. Termos de licença também podem mudar entre versões, então o cartão lido durante a seleção deve corresponder à versão implantada. Armadilhas de exame frequentemente dependem de versões. Ler o cartão atual da versão exata implantada é a etapa sem glamour que impede a armadilha de disparar.

### Comparação

| Fato do cartão | Filtro que aplica | Armadilha típica |
| --- | --- | --- |
| Termos de licença e uso | Uso comercial e de redistribuição permitido | Modelo forte que não pode legalmente ser implantado |
| Limites de entrada e escopo de tarefa | Correspondência de tamanhos de documento e tarefa pretendida | Documentos longos forçados em um modelo de entrada curta |
| Idiomas | Idiomas de usuários na aplicação | Suporte multilíngue presumido a partir de uma demonstração |
| Versão e publicador | Atualidade e proveniência da entrada | Listagem substituída ou abandonada escolhida por contagem de download |

Filtros de cartão executam antes da avaliação. Uma falha de direitos ou limites não pode ser curada por uma pontuação de benchmark.

Uma ficha de modelo informa resultados fortes para chamados de suporte em inglês. A aplicação também precisa lidar com códigos de produto curtos em japonês dentro de mensagens de clientes. Registre a revisão do modelo e os idiomas representados nos testes publicados. Use uma amostra aprovada com os códigos para medir se permanecem intactos. Uma pontuação agregada por idioma não responde a essa pergunta específica.

:::predict Uma ficha de modelo mostra alta precisão de classificação, mas a licença proíbe o uso comercial planejado; outra opção lista idiomas e limites de entrada compatíveis, mas tem menos downloads. Que evidências devem orientar a seleção?
Rejeite o modelo incompatível com a licença, independentemente da precisão ou do custo. Compare as fichas elegíveis quanto à tarefa pretendida, aos limites de entrada, aos idiomas, às informações de treinamento, ao publicador e ao estado de manutenção; em seguida, valide os candidatos em documentos representativos. Popularidade e downloads não comprovam que o modelo seja adequado para implantação.
:::

:::warning Armadilhas comuns
- Classificar entradas de hub por precisão de manchete antes de ler fatos de licença e limites.
- Implantar um modelo cujos termos proíbem o uso comercial no cenário.
- Presumir suporte de idioma e entrada que o cartão não declara.
- Escolher uma entrada substituída porque sua contagem de download pareceu tranquilizadora.
- Não manter registro de qual versão do cartão justificou a lista curta.
:::

:::exam-lens Foco do exame
- Leia cartões de modelo e metadados de hub como o primeiro filtro de seleção.
- Trate licença, limites, idiomas e escopo de tarefa como eliminadores rígidos.
- Registre nome da entrada, versão, publicador e fatos do cartão na justificativa.
- Avalie apenas sobreviventes de cartão contra sondas em formato de aplicação.
:::

## Resumo

- Cartões de modelo fornecem fatos de licença, limites, idioma e tarefa para filtragem.
- Falhas de direitos eliminam entradas antes de precisão ser considerada.
- Limites e tarefas pretendidas devem corresponder ao trabalho da aplicação.
- Versão e proveniência são entradas de risco de seleção a registrar.
- O orçamento de avaliação é gasto apenas em sobreviventes de cartão.
