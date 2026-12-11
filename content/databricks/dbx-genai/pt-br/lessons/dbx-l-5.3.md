---
id: dbx-l-5.3
exam: dbx-genai
lang: pt-br
title: "Usar requisitos legais e de licenciamento para fontes de dados e evitar risco legal"
summary: "['Direitos de licença são filtros de admissão de fontes antes do trabalho de pipeline.', 'Usos permitidos distinguem indexação interna de exibição visível ao cliente.', 'Registros de proveniência e aprovador tornam direitos auditáveis por fonte.', 'Regras de exibição seguem a base de direitos por classe de fonte.', 'Expiração, retirada e takedown são caminhos operacionais ensaiados.']"
---
## Cenário

Uma equipe propõe ingerir uma base de conhecimento parceira, páginas web obtidas por scraping e manuais licenciados no corpus RAG. O jurídico pergunta quais fontes podem legalmente ser copiadas, indexadas e mostradas a clientes em respostas. O engenheiro deve aplicar requisitos de licenciamento e legais como filtros de admissão de fontes antes de qualquer trabalho de pipeline começar.

## O que você precisa saber

### Direitos de copiar e indexar são requisitos de admissão

Construir um corpus RAG copia documentos para tabelas, índices e prompts, e exibe trechos em respostas. Cada etapa precisa de uma base de direitos sob a licença ou a propriedade da fonte. A revisão de admissão pergunta, portanto, quais usos a licença permite: indexação interna, citação visível ao cliente, redistribuição dentro de respostas e extração derivada. Uma fonte que permite leitura por funcionários pode não permitir exibição visível ao cliente. Tratar o escopo da licença como detalhe de pipeline descobre risco legal depois de o corpus construído. Enunciados de exame plantam cláusulas de licença como somente uso interno ou sem redistribuição. Essas cláusulas são fatos de rejeição de fonte, por mais conveniente que o caminho técnico de ingestão pareça.

### A proveniência de propriedade deve ser registrada por fonte

O registro de fontes do domínio dois ganha uma coluna legal: dono, licença ou base de direitos, usos permitidos, termos de expiração ou renovação onde relevantes e o aprovador que aceitou a fonte. Perguntas de proveniência como de onde veio este texto e quem concedeu direitos devem ser respondíveis por conjunto de documentos durante auditorias. Material obtido por scraping com proveniência desconhecida falha nesta coluna mesmo com conteúdo excelente. Enunciados que mencionam origem desconhecida, capturas de documentos ou amostras de fabricante sem termos testam a disciplina de proveniência. Registre a base de direitos na admissão, ligue-a às tabelas governadas que o pipeline escreve e a recuperação herda uma cadeia auditável.

### A exibição de respostas é uma superfície legal distinta

Melhorias de fundamentação da recuperação podem colidir com limites de licença sobre comprimento de citação, atribuição e visibilidade ao cliente. Um corpus licenciado para respostas internas da equipe pode precisar de regras diferentes de exibição quando o mesmo assistente enfrenta clientes. Desenhos devem declarar, por classe de fonte, se trechos podem ser citados, devem ser parafraseados ou devem apoiar respostas sem exibição direta. Exigências de citação de licenças podem ser tratadas como elementos do contrato de prompt e saída. Opções de exame que maximizam fundamentação citando tudo, independentemente dos termos da fonte, falham no teste da superfície legal. Combine o comportamento de exibição com a base de direitos de cada fonte, em vez de aplicar uma política global única de citação.

### Expiração, retirada e takedown são deveres operacionais

Licenças expiram, parceiros retiram permissão e detentores de direitos emitem takedowns. O pipeline precisa de um caminho de retirada que remova fragmentos afetados de tabelas e índices e prove a remoção por comportamento de sincronização e reconstrução. O desenho de chaves do domínio dois torna isso viável por documento. Agendas de revisão legal pertencem ao lado das agendas de atualização em operações. Enunciados que descrevem uma fonte cuja permissão terminou, com trechos ainda recuperados, testam a execução da retirada. O desenho correto nomeia a entrada do registro, as chaves de fragmentos, a atualização do índice e a consulta de verificação provando que o conteúdo sumiu. Gestão de risco legal é um ciclo operacional, e não uma assinatura de lançamento.

## Como funciona na prática

O exemplo estende o registro de fontes com campos de direitos. Cada fonte admitida carrega usos permitidos e um aprovador, para etapas do pipeline herdarem restrições legais junto com os dados.

```python
SOURCE_REGISTER = [
    {
        'source': 'partner knowledge base',
        'rights_basis': 'licence on file',
        'permitted': ['index internally', 'quote to staff'],
        'approver': 'counsel',
    },
    {
        'source': 'scraped web pages',
        'rights_basis': 'unknown',
        'permitted': [],
        'approver': 'none',
    },
]
```

A segunda entrada falha na admissão antes de qualquer debate de fragmentação começar, porque direitos desconhecidos não podem apoiar cópia para tabelas governadas e respostas visíveis ao cliente. A primeira entrada carrega permissões específicas por uso que regras posteriores de exibição devem honrar. Estenda o registro com datas de expiração e procedimentos de retirada e o ciclo legal da admissão ao takedown se torna operacional. No exame, cláusulas de licença nunca são decorativas. Quando um enunciado menciona termos somente internos, proveniência desconhecida ou permissão expirada, elimine as opções que ingerem mesmo assim e escolha o desenho que filtra por direitos, registra proveniência, restringe exibição e executa retirada por chaves e sincronização. Registros fazem parte da superfície de controle em sistemas de IA generativa. Prompts, trechos recuperados e argumentos de ferramentas podem carregar texto sensível para uma tabela que muitas pessoas podem consultar. Decida o que pertence a um registro, quem pode lê-lo e por quanto tempo fica, antes de habilitar registro detalhado de inferência. Uma etapa de mascaramento colocada após o registro já falhou, porque o texto sensível foi copiado no momento da chamada. Lacunas de propriedade merecem a mesma instrumentação que lacunas técnicas. Acompanhe quanto tempo aprovações de fonte esperam, com que frequência exceções de guardrail são pedidas e quais equipes repetidamente contornam a revisão sob pressão de prazo. Essas métricas de processo revelam se um controle é odiado porque está errado ou porque falta pessoal. Um controle que todos contornam não protege nada, por mais sólido que seu desenho pareça. Publicar tempo de aprovação e contagens de exceção em revisões operacionais permite à liderança financiar o gargalo em vez de culpar o portão. Cenários de exame codificam falhas de propriedade como frases de ninguém revisou. A correção sempre emparelha um controle técnico com um dono nomeado medido em sua operação. Fontes de parceiros precisam de clareza em nível de contrato além de um nome de arquivo de licença. Registre se o parceiro garante direitos para conceder os usos tomados, com que rapidez avisos de retirada chegam e se embeddings derivados e campos extraídos contam como cópias permitidas sob o acordo. Essas cláusulas decidem se reconstruções de índice e vetores em cache também devem ser expurgados na retirada. O jurídico é dono da interpretação; engenheiros são donos de executá-la por chaves e sincronização. Enunciados de exame ocasionalmente codificam termos de parceiro em uma frase sobre obras derivadas. Ler essa frase como dever operacional, com escopo de expurgo declarado, é o movimento avaliado. Papelada de direitos vira comportamento de pipeline apenas quando alguém traduz cláusulas em listas de exclusão.

### Comparação

| Pergunta legal | Campo do registro | Consequência no pipeline |
| --- | --- | --- |
| Podemos copiar e indexar isto | Base de direitos e usos permitidos | Admissão ou rejeição antes da ingestão |
| Usuários podem ver trechos | Regras de exibição por classe de fonte | Limites de citação no desenho de prompt e saída |
| Quem aprovou esta fonte | Aprovador nomeado e data | Proveniência auditável por conjunto de documentos |
| E se a permissão terminar? | Procedimento de expiração e retirada | Exclusão com chave mais verificação de índice |

O escopo da licença filtra fontes na admissão, restringe a exibição e orienta operações de retirada.

## Armadilhas comuns

- Ingerir primeiro fontes convenientes e perguntar ao jurídico depois de o corpus existir.
- Tratar permissão de leitura como permissão para copiar, indexar e exibir a clientes.
- Não manter registro de direitos por fonte, para proveniência não poder ser auditada.
- Citar trechos licenciados a clientes além dos termos que permitem exibição.
- Ignorar expiração e retirada até pedidos de takedown encontrarem trechos vivos.

## Foco do exame

- Filtre a admissão de fontes por direitos de cópia, índice e exibição nos termos da licença.
- Registre base de direitos, usos permitidos, aprovador e expiração por fonte.
- Restrinja a exibição de citações por classe de direitos da fonte.
- Execute a retirada por chaves de fragmentos, sincronização de índice e consultas de verificação.

## Resumo

- Direitos de licença são filtros de admissão de fontes antes do trabalho de pipeline.
- Usos permitidos distinguem indexação interna de exibição visível ao cliente.
- Registros de proveniência e aprovador tornam direitos auditáveis por fonte.
- Regras de exibição seguem a base de direitos por classe de fonte.
- Expiração, retirada e takedown são caminhos operacionais ensaiados.
