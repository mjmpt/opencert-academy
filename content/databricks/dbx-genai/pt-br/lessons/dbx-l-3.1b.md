---
id: dbx-l-3.1b
exam: dbx-genai
lang: pt-br
title: "Componentes LangChain no Databricks na prática"
summary: "['Wrappers de chat da plataforma chamam endpoints nomeados do Databricks sem código de pedido espalhado.', 'Componentes recuperadores dão um único dono aos parâmetros de índice.', 'O autologging do MLflow produz evidência de spans para diagnóstico de cadeias.', 'Modelos de prompt e parsers mantêm a cola do framework fina e testável.', 'Credenciais pertencem a mecanismos da plataforma, nunca a literais em notebooks.']"
---
## Cenário

A equipe seleciona uma montagem baseada em LangChain para o assistente de manuais. A cadeia deve chamar um endpoint de modelo Databricks, recuperar trechos por uma ferramenta de busca vetorial e emitir traces do MLflow para falhas serem inspecionadas span a span. Uma primeira tentativa codifica uma chave de API externa e constrói prompts por concatenação de strings em três lugares. O engenheiro deve reconstruir a montagem com wrappers de modelo da plataforma, um componente recuperador e tracing automático.

## O que você precisa saber

### Use wrappers de chat da plataforma para endpoints Databricks

O código do framework precisa de um componente de modelo de chat que vise o endpoint de onde a aplicação realmente serve. Integrações Databricks fornecem um wrapper de chat vinculado a um nome de endpoint Model Serving ou Foundation Model. O nome do endpoint vira configuração, e não código espalhado pelos prompts. Segredos e credenciais pertencem a mecanismos da plataforma e tratamento de ambiente, nunca a chaves literais em células de notebook copiadas para documentos. Enunciados que descrevem uma chave externa codificada ao lado de um endpoint Databricks apontam para este wrapper e para a disciplina de credenciais como correção.

### Exponha a recuperação como componente que a cadeia pode reusar

Um componente recuperador envolve a consulta ao índice vetorial atrás de uma interface padrão, retornando documentos que a etapa de prompt pode consumir. Esse wrapper permite que a mesma recuperação sirva a uma cadeia simples hoje e a uma ferramenta de agente amanhã, e permite à avaliação chamar a recuperação sozinha para as medições de classificação do domínio dois. Construir o recuperador como componente nomeado também fixa onde vivem consultas de embedding, filtros e configurações de top k. Se três células de notebook consultam o índice com parâmetros ligeiramente diferentes, o comportamento de recuperação tem três donos e nenhum dono. A disciplina de componentes do domínio um vale inalterada dentro do framework.

### O tracing automático transforma execuções de cadeia em evidência

O autologging do MLflow para LangChain registra spans para inícios de cadeia, chamadas de modelo e chamadas de recuperador quando o tracing está habilitado para o experimento. Essa árvore de spans é a diferença entre saber que uma resposta estava errada e saber qual etapa produziu a entrada errada. Habilite o tracing no experimento do notebook, execute entradas representativas e incômodas e inspecione spans antes de ajustar prompts. O tracing também cria os artefatos que pontuadores posteriores de avaliação consomem no domínio seis. Um enunciado de exame que pergunta como provar qual etapa falhou em uma cadeia de framework espera a resposta de trace, e não um palpite baseado no texto final.

### Mantenha a cola do framework fina e a lógica da plataforma explícita

A montagem mais saudável usa o framework para contratos e intercâmbio de componentes, enquanto comportamento específico do Databricks permanece visível em configuração: nomes de endpoints, nomes de índices, objetos Unity Catalog e caminhos de experimento. O texto do prompt vive em modelos que o framework formata, para mudanças de prompt serem diferenças revisáveis, e não concatenações espalhadas. A análise de saída estruturada pertence a um componente parser cujas falhas podem ser registradas. Quando um enunciado oferece escolha entre componentes padrão do framework e cirurgia artesanal de strings em cinco células, os componentes padrão vencem em testabilidade. Cola fina também torna o caminho eventual de saída mais barato se o framework algum dia for substituído.

## Como funciona na prática

O exemplo liga um modelo de prompt a um modelo de chat Databricks e habilita o autologging LangChain do MLflow. Nomes de endpoint e experimento são valores de configuração que uma equipe substitui por ambiente.

```python
import mlflow
from databricks_langchain import ChatDatabricks
from langchain_core.prompts import ChatPromptTemplate
from langchain_core.output_parsers import StrOutputParser

mlflow.set_tracking_uri('databricks')
mlflow.set_experiment('/Shared/manuals-assistant')
mlflow.langchain.autolog()

prompt = ChatPromptTemplate.from_template(
    'Answer from the evidence.\nEvidence: {evidence}\nQuestion: {question}'
)
llm = ChatDatabricks(endpoint='manuals-model')
chain = prompt | llm | StrOutputParser()
result = chain.invoke({'evidence': 'passages go here', 'question': 'what changed?'})
```

Leia a montagem pela propriedade. O modelo é dono do formato do prompt, o wrapper de chat é dono da chamada ao endpoint, o parser é dono da conversão de saída e o autologging é dono da criação de traces. A recuperação entraria como componente produzindo o valor de evidência, mantendo parâmetros de índice em um só lugar. Credenciais nunca aparecem, porque o wrapper usa autenticação da plataforma para o endpoint nomeado. Em uma revisão de desenho, essa separação permite que cada classe de falha seja inspecionada no trace: spans de prompt mostram a entrada formatada, spans de recuperação mostram documentos retornados e spans de modelo mostram a resposta bruta. Frameworks ganham seu valor exatamente quando falhas se tornam legíveis desta forma. Leia falhas qualitativamente antes de recorrer a um modelo maior. Classifique uma amostra de respostas ruins em grupos como evidência ausente, evidência errada, formato ignorado, conteúdo inseguro e conteúdo correto no tom errado. Cada grupo aponta para um componente diferente, e apenas alguns grupos respondem à escolha de modelo. Essa etapa de classificação é lenta por uma hora e rápida pelo resto do projeto, porque impede a equipe de pagar por um modelo maior para corrigir um problema de dados. A velocidade de desenvolvimento nesta área esconde uma armadilha: é fácil mudar prompts, modelos e fragmentação na mesma tarde e atribuir o resultado à mudança que pareceu mais promissora. Resista a essa atribuição até uma execução controlada isolar a variável. Um notebook compartilhado de avaliação em que uma variável muda por execução, com resultados registrados ao lado das versões de conjunto de dados e pontuador, se paga na primeira regressão confusa. Equipes experientes tratam esse notebook como infraestrutura, e não como rascunho pessoal, e protegem seus conjuntos rotulados de edições casuais. A disciplina parece lenta por um dia e depois torna cada decisão posterior mais rápida, porque evidência substitui debate em revisões de desenho. A disciplina de modelos merece mais uma passagem porque texto de prompt migra entre notebooks com facilidade. Mantenha o modelo de produção em um único local revisado, carregue-o na cadeia por nome ou versão como o domínio quatro ensina e proíba cópias locais com pequenas edições. Cópias locais derivam silenciosamente até dois ambientes executarem instruções diferentes sob a mesma interface de chat. Modelos versionados transformam mudanças de prompt em artefatos revisáveis com registros de avaliação anexados. A mesma regra protege configurações do recuperador, que devem viver em um único objeto de configuração que a cadeia lê na inicialização. Revisores podem então auditar o comportamento atual lendo configuração e modelos, em vez de comparar cinco notebooks que cada um alega ser a aplicação.

### Comparação

| Componente | É dono de | Inspecione no trace |
| --- | --- | --- |
| Modelo de prompt de chat | Formato e variáveis da mensagem | Entrada do span de prompt formatado |
| Wrapper de chat Databricks | Chamada ao endpoint do modelo nomeado | Pedido e resposta do span de modelo |
| Componente recuperador | Consulta ao índice, filtros e profundidade | Documentos retornados por execução |
| Autologging do MLflow | Criação de spans em toda a cadeia | Spans de cadeia, recuperação e modelo |

A cola fina de framework mantém explícita a configuração de endpoint, índice e experimento e falhas inspecionáveis.

## Armadilhas comuns

- Codificar chaves de API externas em notebooks em vez de usar wrappers de endpoint da plataforma.
- Concatenar prompts em várias células para nenhum modelo único ser dono do formato do prompt.
- Consultar o índice vetorial inline em vários lugares com parâmetros divergentes.
- Ajustar prompts às cegas porque spans de autologging nunca foram habilitados nem inspecionados.
- Esconder configuração do Databricks dentro de código do framework em vez de nomeá-la explicitamente.

## Foco do exame

- Vincule o componente de chat da cadeia a um endpoint Databricks nomeado pelo wrapper da plataforma.
- Envolva a recuperação vetorial como componente recuperador reutilizável com um único dono de parâmetros.
- Habilite o autologging LangChain do MLflow e inspecione spans para localizar falhas.
- Mantenha modelos de prompt, parsers e configuração como componentes separados revisáveis.

## Resumo

- Wrappers de chat da plataforma chamam endpoints nomeados do Databricks sem código de pedido espalhado.
- Componentes recuperadores dão um único dono aos parâmetros de índice.
- O autologging do MLflow produz evidência de spans para diagnóstico de cadeias.
- Modelos de prompt e parsers mantêm a cola do framework fina e testável.
- Credenciais pertencem a mecanismos da plataforma, nunca a literais em notebooks.
