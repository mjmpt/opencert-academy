---
id: dbx-l-4.1
exam: dbx-genai
lang: pt-br
title: "Codificar uma cadeia como modelo pyfunc com pré e pós-processamento"
summary: "['Um modelo pyfunc transforma lógica de cadeia em notebook em um artefato servível.', 'Pré-processamento resolve contexto deterministicamente em código.', 'Pós-processamento impõe o contrato de saída antes de clientes verem resultados.', 'Assinaturas e dependências tornam o serviço reproduzível.', 'Cada etapa é testável em unidade sem gastar chamadas de modelo.']"
---
## Cenário

Uma cadeia de recuperação funciona em um notebook, mas servir precisa de um único artefato que aceite uma pergunta mais contexto opcional, limpe a entrada, chame a lógica de modelo e retorne um registro de resposta validado. A equipe deve empacotar a cadeia como um modelo de função Python do MLflow com etapas explícitas de pré e pós-processamento, para o endpoint de serviço receber uma assinatura estável em vez de estado de notebook.

## O que você precisa saber

### Um modelo pyfunc é um contrato de serviço em forma Python

O flavour Python function permite que código Python arbitrário atue como o artefato de modelo que o Model Serving invoca. O ponto de entrada predict recebe entrada tabular conforme a assinatura do modelo e retorna saída que o endpoint pode serializar. Envolver a lógica da cadeia nesse contrato significa que chamadas de recuperação, construção de prompt e validação viajam com o artefato, em vez de viver em um notebook que ninguém serve. O pré-processamento pertence ao topo de predict, convertendo linhas brutas de entrada nos campos de que a cadeia precisa. O pós-processamento pertence ao fim, convertendo geração bruta no formato combinado de saída. Enunciados de exame que descrevem lógica em notebook que não pode ser servida pedem exatamente este movimento de empacotamento.

### O pré-processamento resolve contexto antes da chamada ao modelo

O pré-processamento trata o trabalho determinístico identificado no domínio três: extrair campos, resolver referências elípticas, aplicar filtros de direitos e montar evidência do recuperador. Ele deve falhar alto em entrada malformada, em vez de passar espaços esperançosos a jusante. Manter o pré-processamento como função nomeada o torna testável em unidade com linhas fixas, independentemente de qualquer chamada de modelo. A mesma função executa então dentro da avaliação, para comportamento offline e servido compartilharem um único caminho de código. Enunciados que colocam resolução de contexto dentro de prosa de prompt, em vez de código, descrevem a ausência desta etapa, e o desenho correto move a resolução para pré-processamento.

### O pós-processamento impõe o contrato de saída

O pós-processamento analisa a geração, valida campos obrigatórios ou citações, aplica mascaramento onde a política exige e molda o registro retornado à assinatura. Uma geração que falha na validação deve produzir um desfecho controlado sob o desenho, como um campo estruturado de recusa ou uma tentativa registrada de reparo, e não uma string malformada empurrada a clientes. Separar o pós-processamento como sua própria função permite que testes o alimentem com gerações enlatadas e afirmem comportamento de contrato sem gastar chamadas de modelo. Esse é o contrato de formato do domínio um, agora vivendo dentro do artefato servido. Opções de exame que retornam texto bruto do modelo a partir de predict pulam a etapa que este objetivo existe para ensinar.

### Assinatura e dependências tornam o artefato reproduzível

Um artefato pyfunc precisa de uma assinatura de modelo descrevendo entradas e saídas, mais as dependências Python que o código importa, para o ambiente de serviço poder reconstruí-lo. Exemplos de entrada registrados com o modelo atuam também como documentação e testes rápidos. Quando qualquer dependência muda, o artefato é retestado como uma versão, e não editado no lugar em um endpoint. Essa reprodutibilidade é o que separa uma cadeia implantável de um notebook persuasivo. Enunciados que mencionam deriva de versão entre notebook e endpoint apontam para disciplina ausente de assinatura e dependências. Nomeie assinatura, exemplos e lista de dependências sempre que uma pergunta de empacotamento aparecer.

## Como funciona na prática

O exemplo mostra pré-processamento, uma etapa provisória de modelo e pós-processamento dentro de um método predict pyfunc. Chamadas de recuperação e modelo são representadas por funções auxiliares que um artefato real preencheria com clientes da plataforma.

```python
import mlflow

def preprocess(question):
    cleaned = ' '.join(str(question).split())
    return {'question': cleaned}

def postprocess(raw_text):
    text = raw_text.strip()
    if not text:
        return {'answer': '', 'refused': True}
    return {'answer': text, 'refused': False}

class ChainModel(mlflow.pyfunc.PythonModel):
    def predict(self, context, model_input):
        outputs = []
        for row in model_input.to_dict('records'):
            request = preprocess(row['question'])
            raw = request['question']  # placeholder for the chain model call
            outputs.append(postprocess(raw))
        return outputs
```

Trace uma linha pelo artefato. O pré-processamento limpa e estrutura a pergunta, o provisório marca onde recuperação e chamada de modelo pertencem dentro do mesmo caminho de código e o pós-processamento retorna um registro correspondente ao formato declarado de saída. Um teste unitário pode chamar preprocess e postprocess diretamente com valores enlatados, enquanto um teste de endpoint chama predict com entrada em formato de assinatura. Esse teste em camadas é o padrão profissional que o objetivo recompensa. No exame, identifique o flavour do artefato e depois verifique se pré-processamento resolve contexto em código, pós-processamento valida saída e assinatura mais dependências estão registradas. Perder qualquer peça localiza a falha. A promoção entre ambientes deve mover um artefato registrado, e não uma cópia reconstruída. Registre uma vez, avalie a versão registrada e promova essa mesma versão mantendo prompt e índice com que ela foi avaliada. Uma reconstrução durante a promoção pode mudar silenciosamente uma dependência e invalidar a avaliação que justificou o lançamento. Se um enunciado oferece escolha entre reconstruir e promover, promover é a resposta disciplinada neste domínio. Deriva de configuração é o inimigo silencioso de sistemas montados. Nomes de endpoints, identidades de índices, aliases de prompt e vínculos de embedding são registrados no lançamento e depois editados informalmente durante incidentes e esquecidos. Agende auditorias de deriva que comparem configuração ao vivo com o registro de lançamento e investiguem cada diferença como mudança aprovada sem papelada ou atalho de incidente precisando reversão. Auditorias de deriva são baratas quando vínculos são nomeados em código e configuração, e quase impossíveis quando vivem em estado de notebook. Trate o registro de lançamento como fonte da verdade de configuração e faça edições de produção fluírem pelas mesmas etapas de pipeline que criaram o registro originalmente. Um hábito de teste protege artefatos pyfunc de surpresas de serviço. Carregue o modelo registrado em um ambiente novo durante o pipeline e chame predict com os exemplos exatos de entrada guardados ao lado da assinatura, incluindo variações de campos opcionais. Cargas novas expõem dependências ausentes e importações não declaradas que sessões de notebook escondem por estado acumulado do kernel. A mesma chamada rápida em pipelines de implantação pega deriva de assinatura antes dos clientes. Enunciados de exame que descrevem artefatos que funcionavam para o autor e falhavam para todos os outros descrevem este teste ausente de carga limpa. Trate sucesso no ambiente do autor como nenhuma evidência e faça a carga nova com exemplos o portão de lançamento para flavour, assinatura e dependências juntas.

### Comparação

| Elemento do artefato | Trabalho | Falha quando ausente |
| --- | --- | --- |
| Pré-processamento | Resolva campos e evidência deterministicamente | Modelo adivinha contexto e entradas |
| Etapa de modelo | Execute recuperação, prompt e geração | Lógica em notebook que não pode ser servida |
| Pós-processamento | Valide e molde o registro retornado | Texto bruto quebrando contratos de clientes |
| Assinatura e dependências | Ambiente de serviço reproduzível | Deriva de endpoint do comportamento em notebook |

O contrato pyfunc carrega etapas determinísticas em código e reserva a chamada de modelo para a tarefa de linguagem.

## Armadilhas comuns

- Servir células brutas de notebook em vez de um artefato pyfunc assinado com dependências.
- Deixar resolução de contexto para prosa de prompt, em vez de código de pré-processamento.
- Retornar texto bruto de geração sem etapa de validação de pós-processamento.
- Registrar um modelo sem assinatura nem exemplos de entrada para clientes mirarem.
- Testar apenas de ponta a ponta e nunca testar em unidade pré e pós-processamento sozinhos.

## Foco do exame

- Empacote lógica de cadeia como modelo pyfunc com contrato de serviço predict.
- Resolva campos e evidência em funções de pré-processamento fora da chamada de modelo.
- Valide e molde saídas em pós-processamento antes de retornar registros.
- Registre assinatura, dependências e exemplos de entrada com a versão do artefato.

## Resumo

- Um modelo pyfunc transforma lógica de cadeia em notebook em um artefato servível.
- Pré-processamento resolve contexto deterministicamente em código.
- Pós-processamento impõe o contrato de saída antes de clientes verem resultados.
- Assinaturas e dependências tornam o serviço reproduzível.
- Cada etapa é testável em unidade sem gastar chamadas de modelo.
