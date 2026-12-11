---
id: dbx-l-3.13
exam: dbx-genai
lang: pt-br
title: "Habilitar sistemas multiagente a recuperar dados por Genie e APIs conversacionais"
summary: "['Especialistas Genie atendem perguntas governadas de dados dentro de um sistema multiagente.', 'Interfaces conversacionais são contratos de ferramenta entre supervisor e especialista.', 'Contexto resolvido viaja com cada pergunta delegada.', 'A delegação deve preservar direitos de quem chama sobre tabelas governadas.', 'Descrições e regras de combinação decidem roteamento e tratamento de discordância.']"
---
## Cenário

Um agente supervisor deve responder perguntas que precisam tanto de evidência em documentos quanto de dados estruturados de negócio. Especialistas em documentos tratam manuais, enquanto um especialista baseado em Genie responde perguntas sobre tabelas governadas em linguagem natural. Usuários reclamam que o supervisor ou adivinha fatos de tabela a partir de documentos ou ignora completamente o especialista de dados. O engenheiro deve ligar o especialista de dados por sua interface conversacional com delegação e permissões claras.

## O que você precisa saber

### Especialistas Genie respondem perguntas de dados conversacionalmente

O Genie fornece uma interface em linguagem natural sobre dados governados, para um usuário ou um agente supervisor poder fazer uma pergunta de negócio e receber uma resposta fundamentada em tabelas que o espaço de trabalho permite. Em um desenho multiagente, esse especialista atende perguntas de dados estruturados, assim como um especialista em documentos atende manuais. O supervisor delega por descrição, como ensinado no domínio um, e o especialista Genie retorna uma resposta que o supervisor pode citar ou repassar. Enunciados de exame descrevem esta ligação quando uma resposta combinada precisa de números de tabelas mais redação de documentos. A habilidade avaliada é desenho de delegação, e não escrever SQL à mão dentro do prompt do supervisor.

### APIs conversacionais são contratos de ferramenta para o supervisor

Seja o especialista alcançado por uma interface de conversa Genie, um endpoint de agente ou um endpoint de serviço com API estilo responses, o supervisor enxerga um contrato de ferramenta: uma pergunta entra, uma resposta fundamentada com sua base volta. A entrada deve carregar o contexto resolvido do domínio 3.4, como produto, região e período, ou o especialista responderá uma pergunta mais vaga do que a que o usuário fez. A saída deve preservar valores e qualquer proveniência que o especialista fornece, para a resposta final não parafrasear números em erros. Enunciados que mencionam números adivinhados ao lado de texto correto de documento apontam para uma delegação ausente de dados estruturados, por mais fluente que o supervisor soe.

### Permissões viajam com a delegação

Um supervisor que pode fazer perguntas a um especialista de dados em nome de usuários não deve ampliar o que esses usuários podem ver. Acesso a Genie e tabelas é governado no Unity Catalog, e o desenho de delegação deve respeitar direitos de quem chama pelo caminho do especialista. Passar uma identidade privilegiada em cada chamada de especialista derrota a governança em nível de tabela e vaza agregados restritos. O desenho declara sob permissões de quem cada delegação executa e testa com um usuário restrito. Cenários de exame sobre um usuário recebendo números de uma região à qual não tem acesso testam este caminho de permissão de delegação, e não redação de prompt. Roteie permissões corretamente e a resposta combinada permanece útil e lícita.

### Descrições decidem roteamento entre especialistas em documentos e em dados

O supervisor roteia por descrições de especialistas, então a descrição do especialista Genie deve atender perguntas estruturadas em linguagem de negócio reconhecível, enquanto o especialista em documentos recusa explicitamente perguntas de fatos de tabela. Instruções de combinação devem declarar como tratar discordância entre uma afirmação de documento e um valor de tabela, favorecendo a fonte de dados governada para números. Teste o roteamento com perguntas de cada domínio e com perguntas mistas que precisam de ambos. Sintomas de roteamento errado viram então correções de descrição, como na lição dividida do Agent Bricks. O exame espera esta ligação em três partes: propriedade de especialista por descrição, contratos que carregam contexto e delegação correta em permissões sob um coordenador.

## Como funciona na prática

O exemplo registra dois especialistas com descrições de propriedade e mostra o supervisor passando contexto resolvido ao especialista de dados. Nomes de endpoints são marcadores de configuração para os serviços do espaço de trabalho em uso.

```python
SPECIALISTS = {
    'documents': 'Owns manual and policy wording questions. Returns cited passages.',
    'business_data': 'Owns figures and facts from governed tables via Genie. '
                      'Returns values with the basis used.',
}

def ask_data(question, context):
    payload = {'question': question, 'context': context}
    return payload  # sent to the Genie specialist conversational interface
```

As descrições fazem o trabalho de roteamento antes de qualquer modelo ser chamado. Uma pergunta de números corresponde à propriedade business_data, uma de redação corresponde a documentos e uma mista aciona ambas as delegações sob as instruções de combinação. O payload mostra contexto viajando com a pergunta, para o especialista responder à pergunta de negócio resolvida, e não a um fragmento cheio de pronomes. Permissões são aplicadas dentro do caminho do especialista, preservando governança Unity Catalog sobre as tabelas. No exame, quando um supervisor adivinha números enquanto trechos precisos estão ao lado, a peça ausente é quase sempre esta ligação do especialista de dados com propriedade, contexto e direitos declarados explicitamente. Leia falhas qualitativamente antes de recorrer a um modelo maior. Classifique uma amostra de respostas ruins em grupos como evidência ausente, evidência errada, formato ignorado, conteúdo inseguro e conteúdo correto no tom errado. Cada grupo aponta para um componente diferente, e apenas alguns grupos respondem à escolha de modelo. Essa etapa de classificação é lenta por uma hora e rápida pelo resto do projeto, porque impede a equipe de pagar por um modelo maior para corrigir um problema de dados. A velocidade de desenvolvimento nesta área esconde uma armadilha: é fácil mudar prompts, modelos e fragmentação na mesma tarde e atribuir o resultado à mudança que pareceu mais promissora. Resista a essa atribuição até uma execução controlada isolar a variável. Um notebook compartilhado de avaliação em que uma variável muda por execução, com resultados registrados ao lado das versões de conjunto de dados e pontuador, se paga na primeira regressão confusa. Equipes experientes tratam esse notebook como infraestrutura, e não como rascunho pessoal, e protegem seus conjuntos rotulados de edições casuais. A disciplina parece lenta por um dia e depois torna cada decisão posterior mais rápida, porque evidência substitui debate em revisões de desenho. Perguntas mistas merecem sua própria classe de teste em avaliação multiagente. Uma pergunta que precisa de um número de tabelas mais uma cláusula de manuais falha se qualquer delegação descartar contexto ou se regras de combinação tratarem discordância mal. Construa essas perguntas deliberadamente, com campos de contexto resolvido anexados, e afirme valores, citações e comportamento de precedência separadamente. Precisão de roteamento em perguntas de domínio único pode esconder falha completa em mistas, que são as perguntas que executivos realmente fazem. Enunciados de exame frequentemente combinam ambas as necessidades em uma frase. Candidatos que testam delegações mistas explicitamente, com verificações de permissão por especialista, respondem a esses enunciados com desenhos que funcionam além da demonstração.

### Comparação

| Elemento de ligação | Comportamento do supervisor | Falha quando ausente |
| --- | --- | --- |
| Descrições de propriedade de especialistas | Roteia números ao especialista de dados | Supervisor adivinha números a partir de documentos |
| Payload que carrega contexto | Campos resolvidos viajam com a pergunta | Especialista responde pergunta mais vaga do que a feita |
| Delegação correta em permissões | Direitos de quem chama governam acesso a tabelas | Números restritos vazam pelo supervisor |
| Instruções de combinação | Dados governados vencem discordâncias de números | Afirmações contraditórias de documento e tabela mescladas às cegas |

Evidência em documentos e fatos governados de tabela são trabalhos diferentes de especialistas sob um coordenador.

## Armadilhas comuns

- Deixar o supervisor inventar números de tabela em vez de delegar ao especialista Genie.
- Rotear por descrições vagas para perguntas de dados caírem no especialista em documentos.
- Enviar perguntas nuas sem contexto resolvido ao especialista de dados.
- Delegar sob uma identidade privilegiada que amplia o acesso de quem chama a tabelas.
- Mesclar discordâncias entre documento e tabela sem regra declarada de precedência.

## Foco do exame

- Delegue perguntas de dados estruturados a um especialista Genie por sua interface conversacional.
- Carregue contexto resolvido no payload do especialista e preserve valores retornados.
- Aplique permissões de quem chama por delegação a tabelas governadas.
- Escreva descrições de propriedade e regras de combinação para perguntas mistas.

## Resumo

- Especialistas Genie atendem perguntas governadas de dados dentro de um sistema multiagente.
- Interfaces conversacionais são contratos de ferramenta entre supervisor e especialista.
- Contexto resolvido viaja com cada pergunta delegada.
- A delegação deve preservar direitos de quem chama sobre tabelas governadas.
- Descrições e regras de combinação decidem roteamento e tratamento de discordância.
