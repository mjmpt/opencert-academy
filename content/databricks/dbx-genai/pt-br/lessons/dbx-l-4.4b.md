---
id: dbx-l-4.4b
exam: dbx-genai
lang: pt-br
title: "Elementos de artefato RAG em profundidade: flavour, assinatura e registro de pacote"
summary: "['Assinaturas inferidas registram acidentes, a menos que revisores as corrijam.', 'Flavour decide como lógica personalizada de predict é empacotada e servida.', 'Dependências são importações curadas em versões testadas.', 'Exemplos de entrada se tornam testes de contrato repetidos na implantação.', 'Carregamento em ambiente limpo é a prova de completude do artefato.']"
---
## Cenário

A lista de verificação RAG existe no papel, mas o primeiro artefato registrado falha em verificações de implantação. A assinatura foi inferida de uma única entrada de string, enquanto a cadeia também aceita campos opcionais de contexto. Dependências eram quaisquer que a sessão do notebook tinha instalado naquele dia. Testes de implantação pegam descompassos de formato que o autor do prompt nunca viu. O engenheiro deve aprofundar disciplina de flavour, assinatura e dependências até um ambiente limpo carregar o artefato corretamente.

## O que você precisa saber

### Inferir assinaturas de uma única execução consagra acidentes

Inferência de assinatura a partir de uma execução de amostra registra exatamente os formatos que essa execução por acaso usou, incluindo tipos acidentais e campos opcionais ausentes. Uma cadeia que às vezes recebe contexto, filtros ou um identificador de usuário precisa desses dados declarados deliberadamente, com padrões declarados em código onde o desenho os permite. Inferência é um rascunho inicial que um revisor corrige contra o contrato de clientes. Teste a assinatura com entradas de borda dos requisitos, e não apenas com o exemplo que a produziu. Enunciados de exame que descrevem campos opcionais rejeitados no endpoint, ou clientes forçados a enviar valores fictícios, apontam para uma assinatura inferida não revisada. Declare o contrato que a aplicação promete e depois verifique-o.

### A escolha de flavour determina comportamento de serviço

O flavour pyfunc serve lógica Python arbitrária, o que serve a cadeias de recuperação que chamam clientes da plataforma dentro de predict. Outros flavours servem a estimadores treinados com contratos mais estreitos. Escolher flavour é escolher como código personalizado, dependências e pontos de entrada são empacotados para o endpoint. Uma cadeia que precisa consultar um índice durante a predição deve declarar essa capacidade por seu código e dependências, e não por estado do kernel do notebook. Revisores devem ler a escolha de flavour ao lado da implementação de predict e perguntar se o ambiente de serviço pode fornecer tudo que predict toca. Enunciados sobre falhas de carga em endpoint após sucesso em notebook normalmente remontam a lacunas de flavour e dependências.

### Dependências são versões testadas, e não desejos

Uma lista de dependências colhida da sessão do autor inclui qualquer coisa que essa sessão acumulou, incluindo pacotes que o código nunca importa e versões que ninguém testou juntas. Cure a lista para o que o artefato importa, fixe versões que a equipe executou e inclua pacotes da plataforma, como o Databricks SDK quando predict os usa. Teste carregar o artefato registrado em um ambiente limpo como parte das verificações de lançamento. Esse é um trabalho sem glamour que decide se o ensino de implantação do domínio quatro é real. Opções de exame que listam dependências como versões mais recentes a resolver no momento do serviço trocam reprodutibilidade por conveniência e falham no contrato do artefato.

### Exemplos de entrada são testes de contrato em miniatura

Exemplos registrados de entrada devem cobrir os formatos que clientes realmente enviarão, incluindo variações de campos opcionais e o menor pedido válido. Testes rápidos de implantação repetem esses exemplos contra o endpoint e comparam saídas com expectativas. Quando um exemplo não pode ser repetido, a assinatura ou o código derivou do contrato documentado. Mantenha exemplos ao lado da assinatura no registro do artefato para revisores os lerem como um único contrato. O exame codifica isso como um enunciado em que verificações de implantação passam no exemplo feliz e falham em um campo opcional documentado. A correção é cobertura de exemplos combinada à assinatura, verificada em uma carga limpa.

## Como funciona na prática

O exemplo constrói um quadro de entrada para inferência de assinatura e mostra o hábito de curadoria: declare o contrato completo e depois teste com exemplos em uma carga limpa. Nomes de modelo e endpoint são marcadores para os valores de implantação.

```python
import pandas as pd
from mlflow.models.signature import infer_signature

examples = pd.DataFrame({
    'question': ['how do returns work?'],
    'region': ['eu'],
})
# The signature is reviewed against the client contract before logging.
signature = infer_signature(examples, pd.DataFrame({'answer': ['text']}))
```

A chamada de inferência é apenas a etapa do meio. Antes dela, a equipe decide quais campos o contrato promete, incluindo região neste exemplo. Depois dela, revisores comparam a assinatura inferida com essa promessa e repetem cada formato de exemplo contra um artefato carregado limpo. Dependências recebem o mesmo tratamento: curadas para importações, fixadas em versões testadas, carregadas do zero. Quando um enunciado descreve um endpoint rejeitando um campo opcional, percorra esta lição em ordem: o campo estava no contrato prometido, a inferência o capturou e um teste de carga limpa o repetiu. A etapa ausente é sua resposta. Um artefato de implantação é reproduzível apenas quanto a sua dependência menos visível. Liste modelo, modelo de embedding, índice ou tabela, prompt e cada versão de pacote antes de chamar uma montagem de terminada. Quando um endpoint de serviço se comporta mal, essa lista diz qual camada testar primeiro e para o erro comum de reconstruir a cadeia enquanto a falha real está em um índice desatualizado. Guarde a lista com a versão do modelo, e não em uma mensagem de chat. Deriva de configuração é o inimigo silencioso de sistemas montados. Nomes de endpoints, identidades de índices, aliases de prompt e vínculos de embedding são registrados no lançamento e depois editados informalmente durante incidentes e esquecidos. Agende auditorias de deriva que comparem configuração ao vivo com o registro de lançamento e investiguem cada diferença como mudança aprovada sem papelada ou atalho de incidente precisando reversão. Auditorias de deriva são baratas quando vínculos são nomeados em código e configuração, e quase impossíveis quando vivem em estado de notebook. Trate o registro de lançamento como fonte da verdade de configuração e faça edições de produção fluírem pelas mesmas etapas de pipeline que criaram o registro originalmente. Testes de carga limpa merecem um lugar fixo no script de lançamento, em vez de depender de memória de revisores. O script instala apenas dependências declaradas, carrega o artefato registrado por seu nome governado e versão, repete cada formato documentado de entrada e registra aprovação ou falha por formato ao lado da assinatura. Falhas apontam então para a cláusula exata de contrato que quebrou, seja um campo opcional, uma versão de dependência ou um formato de saída. Automação importa porque cargas limpas manuais decaem para cargas do notebook do autor sob pressão de prazo. Enunciados de exame que descrevem verificações de implantação que passam apenas na sessão do autor descrevem a ausência deste portão roteirizado. Automatize a prova ou a prova deixa de existir.

### Comparação

| Disciplina | Ação de revisão | Defeito que pega |
| --- | --- | --- |
| Declaração de assinatura | Compare formatos inferidos com o contrato prometido | Campos opcionais rejeitados no endpoint |
| Seleção de flavour | Leia empacotamento ao lado do código predict | Endpoint não pode fornecer o que predict toca |
| Curadoria de dependências | Liste importações em versões testadas, carga limpa | Artefatos de sessão do autor que falham em outro lugar |
| Cobertura de exemplos | Repita cada formato documentado na implantação | Verificações de caminho feliz escondendo deriva de contrato |

Inferência rascunha a assinatura. Revisão e testes de carga limpa decidem se o contrato é verdadeiro.

## Armadilhas comuns

- Aceitar uma assinatura inferida sem compará-la com o contrato prometido ao cliente.
- Registrar dependências como qualquer coisa que a sessão do notebook por acaso continha.
- Escolher um flavour que não pode empacotar a lógica personalizada de recuperação de que predict precisa.
- Testar rapidamente apenas o único exemplo feliz usado para inferência.
- Tratar carregamento em ambiente limpo como polimento opcional de lançamento.

## Foco do exame

- Revise assinaturas inferidas contra o contrato deliberado de clientes, incluindo campos opcionais.
- Combine empacotamento de flavour com o código personalizado que predict realmente executa.
- Cure dependências para importações em versões testadas e carregue o artefato limpo.
- Repita todos os formatos documentados de entrada como testes rápidos de implantação.

## Resumo

- Assinaturas inferidas registram acidentes, a menos que revisores as corrijam.
- Flavour decide como lógica personalizada de predict é empacotada e servida.
- Dependências são importações curadas em versões testadas.
- Exemplos de entrada se tornam testes de contrato repetidos na implantação.
- Carregamento em ambiente limpo é a prova de completude do artefato.
