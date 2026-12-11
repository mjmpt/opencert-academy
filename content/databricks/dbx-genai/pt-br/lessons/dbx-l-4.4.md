---
id: dbx-l-4.4
exam: dbx-genai
lang: pt-br
title: "Escolher os elementos básicos necessários para criar um artefato de aplicação RAG"
summary: "['Seis elementos completam um artefato RAG: flavour, embedding, recuperador, dependências, exemplos, assinatura.', 'Flavour e assinatura formam o contrato de serviço em que clientes confiam.', 'Modelo de embedding e recuperador devem permanecer vinculados ao mesmo espaço vetorial.', 'Dependências e exemplos tornam o artefato reproduzível em outro lugar.', 'Um elemento ausente mapeia diretamente para uma classe de falha de serviço.']"
---
## Cenário

Uma cadeia RAG deve se tornar um artefato registrado e servível. A equipe lista o que o pacote do modelo precisa para o ambiente de serviço poder executá-lo e clientes poderem chamá-lo corretamente. Peças ausentes continuam surgindo em revisão: nenhuma configuração de embedding, nenhum vínculo de recuperador, nenhuma lista de dependências e uma assinatura adivinhada de uma única execução em notebook. O engenheiro deve enumerar os elementos básicos completamente antes de registrar qualquer coisa.

## O que você precisa saber

### Seis elementos tornam um artefato RAG completo

O exame nomeia os elementos básicos diretamente: flavour de modelo, modelo de embedding, recuperador, dependências, exemplos de entrada e assinatura de modelo. Flavour decide como o artefato é empacotado e servido, como o flavour pyfunc para lógica Python personalizada. O modelo de embedding decide como consultas e fragmentos se tornam vetores. O recuperador vincula a cadeia a um índice específico e a um comportamento de consulta. Dependências declaram os pacotes que o código importa. Exemplos de entrada mostram a clientes e testes formatos válidos de chamada. A assinatura declara tipos de entrada e saída que o endpoint impõe. Listas de verificação de revisão falham quando qualquer elemento é implícito, porque o serviço descobre a omissão de forma cara. Aprenda os seis como um conjunto e recite-os em ordem durante a revisão de desenho.

### Flavour e assinatura descrevem o contrato de serviço

Flavour é a escolha de empacotamento que diz ao sistema de serviço como carregar e invocar o artefato. Uma assinatura é o contrato tipado de entradas e saídas, inferido ou declarado, que clientes miram e testes validam. Juntos eles respondem como executamos isto e o que podemos enviar a ele. Errá-los produz endpoints que rejeitam chamadas válidas ou aceitam chamadas que o código não pode tratar. A orientação de modelos personalizados enfatiza assinaturas para registro no Unity Catalog por este motivo. Enunciados de exame que descrevem clientes enviando o formato errado, ou um endpoint falhando ao carregar código de notebook, apontam para disciplina de flavour e assinatura, e não para qualidade de modelo.

### Modelo de embedding e recuperador vinculam o artefato a seu índice

Um artefato RAG é vinculado a espaço vetorial por seu modelo de embedding e a evidência por sua configuração de recuperador, incluindo nome do índice, comportamento de filtro e profundidade de resultados. Mudar qualquer um sem mudar o outro quebra silenciosamente a semântica de recuperação, porque vetores de consulta de um modelo não podem buscar um índice construído com outro. Registre ambos os elementos com disciplina de versão dentro dos metadados e da configuração de código do artefato. Nomes de endpoint de índice e tabelas que o recuperador lê pertencem à mesma lista de vínculos. Enunciados que descrevem colapso de recuperação após uma troca de embedding, sem outra mudança, testam se você nota o descompasso de vínculo. A correção é reconstruir ou revincular deliberadamente, nunca trocar um lado sozinho.

### Dependências e exemplos tornam o artefato executável em outro lugar

Dependências listam cada pacote que o artefato importa nas versões testadas, para o ambiente de serviço reconstruir o mesmo comportamento de código. Exemplos de entrada, registrados com o modelo, servem como documentação para chamadores e como testes rápidos para verificação de implantação. Um pacote que só executa no notebook do autor, com importações não declaradas e formatos de entrada lembrados, ainda não é um artefato. Revisores devem poder carregar a versão registrada em um ambiente limpo usando apenas os elementos registrados. Esse teste de reprodutibilidade é a definição prática de completude para este objetivo, e opções de exame que o descrevem são as corretas.

## Como funciona na prática

O exemplo registra os seis elementos como um dicionário de lista de verificação que um script de registro anexaria ao artefato. Valores são marcadores de configuração que uma implantação substitui por seus nomes de plataforma.

```python
ARTEFACT = {
    'flavour': 'pyfunc',
    'embedding_model': 'platform embedding endpoint name',
    'retriever': 'manuals index with filters and depth',
    'dependencies': ['mlflow', 'databricks-sdk'],
    'input_examples': [{'question': 'how do returns work?'}],
    'signature': 'question string in, answer and citations out',
}
```

Percorra a lista de verificação contra uma falha de serviço. Um endpoint que não consegue carregar o código carece de flavour ou dependências. Clientes falhando na validação de formato carecem de assinatura ou exemplos. Recuperação retornando bobagem após uma mudança carece de disciplina de vínculo de embedding e recuperador. Cada elemento mapeia para uma classe de falha, e a lista de verificação transforma depuração em combinar sintomas a elementos ausentes. No exame, opções que refinam o prompt omitindo elementos desta lista são incompletas por definição. Recite flavour, modelo de embedding, recuperador, dependências, exemplos e assinatura sempre que um enunciado de empacotamento RAG aparecer e depois verifique os fatos do enunciado contra a lista buscando o elemento ausente de que ele realmente trata. A promoção entre ambientes deve mover um artefato registrado, e não uma cópia reconstruída. Registre uma vez, avalie a versão registrada e promova essa mesma versão mantendo prompt e índice com que ela foi avaliada. Uma reconstrução durante a promoção pode mudar silenciosamente uma dependência e invalidar a avaliação que justificou o lançamento. Se um enunciado oferece escolha entre reconstruir e promover, promover é a resposta disciplinada neste domínio. Revisões de implantação devem ensaiar as operações tediosas antes do lançamento empolgante. Teste rollback da versão do modelo, do alias de prompt e do vínculo de índice separadamente e depois teste reverter o conjunto coerente junto. Confirme que registros da versão anterior permanecem consultáveis após rollback, porque análise de incidentes precisa dos dois lados do limite. Verifique que permissões ainda negam usuários restritos no caminho revertido, pois concessões emergenciais de acesso feitas durante o lançamento têm hábito de virar permanentes. Uma equipe que ensaiou esses movimentos restaura o serviço em minutos. Uma equipe que os ensaia pela primeira vez durante um incidente visível a executivos os aprenderá a preço cheio. Revisões de completude dos seis elementos podem ser executadas como um exercício de combinação de falhas. Para cada elemento, nomeie o sintoma de serviço que sua ausência produziria, usando a tabela desta lição, e depois verifique o registro do artefato buscando essa classe de sintoma durante testes de implantação. Equipes que ensaiam sintomas pegam omissões durante revisão, enquanto equipes que apenas recitam nomes de elementos os descobrem por falhas de clientes. O exercício leva minutos por elemento e converte uma lista de verificação em conhecimento diagnóstico. No exame, enunciados apresentam o sintoma e perguntam qual elemento está ausente ou mal tratado. Praticar antes o mapeamento de sintomas transforma essas questões em lembrança direta de uma tabela ensaiada.

### Comparação

| Elemento | Pergunta que responde | Falha quando ausente |
| --- | --- | --- |
| Flavour de modelo | Como o artefato é empacotado e carregado | Serviço não pode invocar lógica de notebook diretamente |
| Modelo de embedding | Como consultas e fragmentos se tornam vetores | Espaços vetoriais de índice e consulta divergem |
| Recuperador | De onde evidência vem e como é moldada | Cadeia lê índice ou profundidade errados |
| Dependências | Quais pacotes o código precisa | Ambiente limpo falha ao reconstruir comportamento |
| Exemplos de entrada e assinatura | O que clientes podem enviar e receber | Chamadores adivinham formatos e validação falha |

Os seis elementos são uma única lista de verificação de completude. Qualquer elemento ausente é uma falha de serviço esperando tráfego.

## Armadilhas comuns

- Registrar um modelo sem flavour declarado apropriado para código personalizado de serviço.
- Trocar o modelo de embedding sem revincular recuperador e índice.
- Omitir dependências para o artefato executar apenas no notebook do autor.
- Enviar sem exemplos de entrada nem assinatura para clientes mirarem.
- Tratar trabalho de qualidade de prompt como substituto de completude de elementos do artefato.

## Foco do exame

- Recite e verifique flavour, modelo de embedding, recuperador, dependências, exemplos e assinatura.
- Vincule modelo de embedding e recuperador juntos como um único contrato de espaço vetorial.
- Declare dependências em versões testadas para reconstrução em ambiente limpo.
- Registre assinatura e exemplos de entrada como o contrato voltado a clientes e teste rápido.

## Resumo

- Seis elementos completam um artefato RAG: flavour, embedding, recuperador, dependências, exemplos, assinatura.
- Flavour e assinatura formam o contrato de serviço em que clientes confiam.
- Modelo de embedding e recuperador devem permanecer vinculados ao mesmo espaço vetorial.
- Dependências e exemplos tornam o artefato reproduzível em outro lugar.
- Um elemento ausente mapeia diretamente para uma classe de falha de serviço.
