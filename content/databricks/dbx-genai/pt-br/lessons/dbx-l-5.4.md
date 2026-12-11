---
id: dbx-l-5.4
exam: dbx-genai
lang: pt-br
title: "Recomendar alternativas para texto problemático em uma fonte de dados GenAI"
summary: "['A classe do problema determina a alternativa de mitigação.', 'A substituição preserva cobertura onde exclusão faminta respostas.', 'Redação e filtragem acontecem antes da fragmentação, com trilhas de auditoria.', 'Donos aprovam substituições e aceitam riscos residuais por classe.', 'Exclusão é a recomendação honesta para fontes irrecuperáveis.']"
---
## Cenário

O jurídico e revisores de segurança sinalizam uma wiki interna amplamente usada. Muitas páginas contêm instruções desatualizadas, exemplos ofensivos citados por razões históricas e dados pessoais colados em artigos. Apagar toda a wiki esvaziaria o assistente, enquanto ingerí-la inalterada continua enviando dano. O engenheiro deve recomendar mitigações por classe de problema que mantenham o conhecimento útil e removam ou substituam o texto problemático.

## O que você precisa saber

### Classifique o problema antes de escolher a mitigação

Texto problemático não é um defeito único. Instruções desatualizadas são problema de atualidade resolvido por remoção ou substituição por fontes atuais. Exemplos históricos ofensivos são problema de conteúdo em que o ponto pedagógico pode sobreviver com exemplos editados ou sintéticos. Dados pessoais colados são problema de privacidade resolvido por redação antes da ingestão. Cada classe tem uma alternativa diferente que preserva o valor de conhecimento dos artigos. Enunciados de exame nomeiam a classe do problema em uma cláusula, como etapas substituídas, insultos citados em exemplos de treinamento ou endereços de e-mail em artigos. Combinar mitigação com classe é o movimento avaliado, e exclusão geral de uma fonte valiosa costuma ser a opção errada e preguiçosa.

### Substitua em vez de apenas excluir onde conhecimento importa

Para instruções desatualizadas, a alternativa é texto de substituição do dono atual, ligado pelo registro de fontes para deveres de atualização ficarem claros. Para exemplos ofensivos, a alternativa é um exemplo reescrito que ensina o mesmo ponto sem reproduzir dano, revisado pelo dono do conteúdo. Para dados pessoais, a alternativa é texto redigido com identificadores removidos e verificados por checagens de padrão. A substituição mantém cobertura de recuperação para temas de que usuários precisam, removendo o texto sinalizado. Enunciados que descrevem uma wiki que deve permanecer útil pedem recomendações de substituição por classe, com donos nomeados para cada substituição. Exclusão sozinha cria lacunas de cobertura que o assistente então preenche por invenção.

### Mitigue na preparação, com trilha de auditoria

Mitigações pertencem ao pipeline de preparação do domínio dois: filtragem, redação e substituição ocorrem antes de fragmentação e indexação, com contagens e padrões registrados por documento. Instruções de prompt posteriores para ignorar trechos sensíveis falham porque o texto já moldou embeddings e pode surgir em citações. A trilha de auditoria lista classes de problemas encontradas, mitigações aplicadas e riscos residuais aceitos por um dono nomeado. Revisores podem então amostrar documentos mitigados por classe. Opções de exame que propõem tratar fontes problemáticas puramente no momento da resposta ignoram a disciplina de preparação sobre a qual este domínio se constrói. Corrija o corpus, registre a correção e verifique com consultas voltadas a cada classe de problema.

### Escale fontes não mitigáveis para decisões de exclusão

Alguns documentos não podem ser mitigados economicamente, como notebooks pessoais saturados com dados de outras pessoas ou páginas cujo valor inteiro é conteúdo danoso. A recomendação então vira exclusão do corpus com consequências de cobertura declaradas abertamente, para o assistente recusar esses temas em vez de responder a partir de fontes envenenadas. A exclusão usa o registro de fontes e os caminhos de retirada por chave de fragmentos de lições anteriores. Donos aceitam a lacuna de cobertura por escrito. Enunciados que descrevem uma fonte majoritariamente danosa, com pouco conhecimento aproveitável, esperam exclusão em vez de tentativas elaboradas de resgate. O julgamento está em classificar o aproveitável versus o não mitigável, e o exame fornece as proporções em seus fatos.

## Como funciona na prática

O exemplo codifica escolhas de mitigação por classe de problema. Cada linha nomeia o tratamento alternativo e o dono que deve aceitar o resultado residual.

```python
MITIGATIONS = [
    {'problem': 'outdated instructions', 'alternative': 'replace with current owner text'},
    {'problem': 'offensive historical examples', 'alternative': 'rewrite examples, owner reviewed'},
    {'problem': 'pasted personal data', 'alternative': 'redact before ingestion, pattern verified'},
    {'problem': 'mostly harmful notebook', 'alternative': 'exclude from corpus, refuse the topic'},
]
```

Note que apenas a última linha apaga conhecimento, porque só ali o conhecimento é inseparável do dano. As três primeiras linhas preservam temas de que usuários precisam mudando os portadores do texto. Essa proporcionalidade é a habilidade de recomendação. Apresente a tabela ao jurídico e aos donos de conteúdo com contagens por classe da auditoria de preparação, e cada mitigação vira alocação de pessoal aprovável, em vez de discussão. No exame, leia a cláusula da classe do problema com cuidado, escolha sua alternativa correspondente, nomeie o dono e a etapa do pipeline e reserve exclusão para fontes cujo valor não pode ser separado do problema. Respostas gerais em qualquer direção, manter tudo ou apagar tudo, são as armadilhas plantadas. Propriedade fecha a maioria das lacunas de governança. Nomeie a pessoa ou equipe que aprova uma nova fonte de dados, revisa uma mudança de guardrail e pode interromper um endpoint com mau comportamento. Controles técnicos sem dono decaem assim que o primeiro pedido urgente os contorna. Em cenários de exame, frases como ninguém revisou a fonte ou a equipe desativou a verificação para cumprir prazo apontam para falha de propriedade, e a correção é um aprovador nomeado mais o controle técnico. Revisões de governança funcionam melhor com amostras de evidência do que com resumos de política. Traga alguns prompts reais, trechos recuperados, saídas e linhas de registro para a sala, com segredos tratados sob as regras de mascaramento em revisão, e percorra cada artefato por seus limites. Debates abstratos de política se dissolvem quando o grupo pode ver um codinome em um campo de trace ou um rodapé obsoleto dentro de um trecho citado. A seleção de amostras deve incluir as fontes mais novas e as mais antigas, porque falhas de governança se agrupam nas duas pontas dessa faixa. Registre decisões por amostra com donos, para a revisão produzir mudanças em registros, filtros e guardrails, em vez de atas sem ação posterior. A amostragem de mitigação deve incluir sondas de recuperação voltadas a cada classe de problema após o tratamento. Consulte o tema da instrução aposentada, o tema do exemplo reescrito e o padrão de identificador redigido, e depois inspecione o que o assistente retorna e cita. Sondas provam que mitigações mudaram o comportamento, em vez de apenas editar arquivos de origem que ninguém indexou. Registre resultados das sondas por classe ao lado das contagens de mitigação, para aceitação de risco residual repousar sobre saídas observadas. Enunciados de exame às vezes descrevem fontes limpas cujos índices ainda servem fragmentos antigos, o que é falha de sincronização com fantasia de mitigação. Verifique pelo caminho de recuperação que usuários realmente exercitam, porque limpeza de fonte que nunca chega ao índice não protege nada em respostas de produção.

### Comparação

| Classe do problema | Alternativa recomendada | Etapa e dono |
| --- | --- | --- |
| Instruções desatualizadas | Substitua por texto atual do dono | Preparação, dono do conteúdo aprova |
| Exemplos históricos ofensivos | Reescreva exemplos didáticos | Preparação, dono do conteúdo revisa |
| Dados pessoais colados | Redija e verifique por padrão | Preparação, dono de privacidade amostra |
| Fonte danosa irrecuperável | Exclua e recuse o tema | Registro de admissão, dono de risco nomeado |

A mitigação segue a classe do problema. A substituição preserva cobertura; exclusão é reservada para fontes irrecuperáveis.

## Armadilhas comuns

- Apagar uma fonte valiosa inteira porque algumas páginas contêm texto problemático.
- Ingerir texto sinalizado inalterado e pedir aos prompts para tratá-lo no momento da resposta.
- Aplicar redação a instruções desatualizadas em vez de substituí-las por texto atual.
- Tentar mitigações elaboradas de resgate para fontes cujo conteúdo é majoritariamente danoso.
- Mitigar silenciosamente sem contagens de auditoria, donos ou aceitação de risco residual.

## Foco do exame

- Classifique texto problemático por atualidade, conteúdo, privacidade ou aproveitabilidade.
- Substitua texto desatualizado, ofensivo ou sensível preservando conhecimento necessário.
- Aplique mitigações na preparação com contagens registradas e donos nomeados.
- Exclua fontes irrecuperáveis abertamente e carregue a lacuna de cobertura como recusa.

## Resumo

- A classe do problema determina a alternativa de mitigação.
- A substituição preserva cobertura onde exclusão faminta respostas.
- Redação e filtragem acontecem antes da fragmentação, com trilhas de auditoria.
- Donos aprovam substituições e aceitam riscos residuais por classe.
- Exclusão é a recomendação honesta para fontes irrecuperáveis.
