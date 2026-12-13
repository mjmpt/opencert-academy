---
exam: github-foundations
lang: pt-br
id: ghf-l-006
title: Escreva issues e pull requests com Markdown útil
summary: Use títulos, listas, links, tabelas e formatação de código para facilitar a leitura das evidências em issues e pull
  requests.
---

## Cenário

Uma equipe municipal de TI mantém um repositório para seu site público de status. Os chamados de suporte chegam como issues do GitHub, e as alterações são revisadas por meio de pull requests. Os relatórios da equipe são difíceis de ler porque logs, resultados esperados e itens de ação aparecem todos juntos. Uma pessoa mantenedora padroniza o uso de Markdown conciso para que os leitores encontrem rapidamente as evidências e decisões.

## O que você precisa saber


### Markdown adiciona estrutura com texto simples

O GitHub oferece suporte ao GitHub Flavored Markdown, uma sintaxe de texto usada em issues, pull requests e wikis. Os títulos criam um esboço claro, as listas separam ações e o destaque enfatiza um termo importante. Como o conteúdo de origem permanece em texto, é fácil editá-lo na interface web ou em um editor local. Se a estrutura for complexa, visualize o resultado renderizado antes de enviar.

### A formatação de código protege detalhes técnicos

Use código em linha para identificadores curtos, como `HTTP 503`, um comando ou um nome de arquivo. Use blocos de código cercados por crases para comandos com várias linhas, logs ou configurações. Isso separa visualmente as evidências literais da prosa e preserva as quebras de linha. Nunca coloque credenciais ou dados confidenciais de produção em uma issue só porque um bloco de código parece organizado.

### Links e referências facilitam a navegação

Os links do Markdown podem apontar para documentação ou uma issue relacionada. O GitHub também reconhece muitas referências a issues e pull requests e pode conectá-las em diferentes atividades no repositório. Use um texto descritivo para o link, para que o leitor saiba qual é o destino. Um link deve complementar o relatório, não substituir a explicação necessária sobre o que aconteceu.

### Tabelas e listas de tarefas são adequadas para acompanhamento conciso

Uma tabela pode comparar o comportamento esperado e o observado quando cada linha contém poucas informações. As listas de tarefas registram etapas que podem ser executadas e seu andamento. Em geral, narrativas longas ou logs extensos são mais fáceis de ler com títulos e blocos cercados por crases do que em uma tabela carregada. Escolha a estrutura mais simples que deixe clara a questão e as evidências.

### A renderização precisa de uma revisão final

O Markdown é interpretado para gerar uma página renderizada. A ausência de uma linha em branco, um delimitador incompatível ou uma tabela malformada pode alterar o resultado. Verifique se os níveis dos títulos estão organizados de forma consistente, se os blocos de código estão fechados e se os links funcionam. Extensões específicas do GitHub podem ser renderizadas de modo diferente em um visualizador genérico de Markdown; por isso, revise no contexto do GitHub quando o destino final for uma issue ou um pull request.

## Como funciona na prática

Uma issue concisa pode separar a narrativa das evidências desta forma:

```markdown
## Summary
The public status page returned an error after the latest deployment.

## Steps to reproduce
1. Open the status page.
2. Select the regional availability panel.

## Expected and observed
| Expected | Observed |
| --- | --- |
| `HTTP 200` | `HTTP 503` |

## Evidence
```text
GET /api/region/status
HTTP/1.1 503 Service Unavailable
```
```

Na issue real, certifique-se de representar corretamente o delimitador interno do bloco de código, usando um delimitador externo mais longo ou colocando o exemplo à parte. Remova ou generalize nomes de host, tokens, identificadores de clientes e quaisquer dados que não devam ser públicos. A issue deve explicar o que o leitor deve deduzir do trecho; o trecho, sozinho, não determina a causa. No pull request, inclua um link para a issue e diga quais alterações de código ou configuração corrigem o comportamento. Use uma lista de tarefas para as ações pendentes, como adicionar um teste de regressão. Antes de enviar, examine a prévia renderizada: separadores de tabela malformados, um bloco não fechado ou títulos em níveis inconsistentes podem dificultar a leitura de informações úteis. Evite usar tabelas para parágrafos ou logs extensos, pois as células densas são difíceis de ler em telas estreitas.

A formatação faz parte da transferência de informações, pois muitas pessoas leem o conteúdo mais tarde, com pouco tempo e sem a presença de quem o escreveu. Coloque o sintoma principal perto do início e, em seguida, apresente as etapas de reprodução e as evidências em uma ordem previsível. Use títulos que indiquem qual informação vem a seguir. Mantenha cada item da lista focado em uma ação. Se uma tabela comparar valores, identifique claramente as duas colunas e inclua as unidades relevantes. Um bloco cercado por crases deve conter um trecho pequeno e sanitizado, em vez de um despejo completo. Explique o horário, o ambiente e o contexto da solicitação fora do bloco quando esses dados forem necessários para interpretá-lo. Os links devem apontar para documentação estável ou registros relacionados do repositório, e o texto ao redor deve explicar por que são importantes. Essas escolhas tornam o relatório útil para pessoas mantenedoras, equipes de suporte e revisores com diferentes níveis de familiaridade. Também reduzem a chance de que um aviso importante ou uma próxima etapa se perca em um grande bloco de texto sem estrutura.

Antes de publicar, considere o público e a visibilidade do repositório. Uma issue em um repositório público pode ser vista por qualquer pessoa, enquanto o acesso a um repositório privado é limitado conforme as permissões. Em ambos os casos, não inclua segredos, dados pessoais ou informações confidenciais de clientes. Se não for possível compartilhar evidências exatas, forneça um trecho sanitizado e descreva o contexto omitido. Um relatório bem estruturado continua útil sem expor informações que não devem fazer parte do registro do repositório.



## Comparação

A equipe responsável pelo site municipal de status usa um modelo recorrente de issue com um resumo breve, etapas de reprodução, resultado esperado, resultado observado e impacto. A pessoa mantenedora adiciona títulos para cada seção, uma lista numerada para as etapas que podem ser repetidas e um bloco cercado por crases para um trecho sanitizado da resposta. Uma tabela pequena compara os códigos de status esperados e observados. O pull request que corrige o comportamento inclui um link para a issue e resume a alteração. Agora, os revisores conseguem localizar as evidências da falha sem confundir o texto do log com a explicação de quem escreveu o relatório. A estrutura também ajuda quem responder no futuro a distinguir um defeito reproduzível de um relato geral sobre o serviço.

| Elemento do Markdown | Útil para | Exemplo de conteúdo |
|---|---|---|
| Título | Separar as seções do relatório | Resumo, Etapas, Resultado esperado |
| Lista numerada | Organizar etapas de reprodução | Entrar, abrir a página, enviar a solicitação |
| Código em linha | Valor literal curto | `HTTP 503` ou `status.json` |
| Bloco cercado por crases | Evidências de código ou logs com várias linhas | Corpo de resposta sanitizado |
| Tabela | Comparação lado a lado concisa | Resultado esperado versus observado |
| Lista de tarefas | Acompanhar trabalho de continuidade | Confirmar a correção, adicionar teste de regressão |

## Armadilhas comuns

- Usar títulos sem uma hierarquia significativa. Mantenha os detalhes relacionados na seção que os explica.
- Colocar logs com várias linhas em código em linha. Use um bloco cercado por crases e remova os segredos primeiro.
- Colar a saída bruta sem interpretá-la. Diga o que as evidências demonstram e o que permanece desconhecido.
- Usar uma tabela para textos longos. Reserve as tabelas para valores curtos e comparáveis.
- Presumir que o Markdown é renderizado da mesma forma em todos os lugares. Confira o resultado final renderizado pelo GitHub.
- Usar textos vagos em links, como “aqui”. Descreva o destino para que os leitores entendam o link fora de contexto.

## Foco no exame

- Identifique o GitHub Flavored Markdown como a sintaxe de formatação disponível nas áreas de colaboração do GitHub.
- Escolha títulos, listas e listas de tarefas para organizar a comunicação em issues e pull requests.
- Use código em linha e blocos cercados por crases para distinguir valores técnicos literais da prosa.
- Use links e referências para conectar issues, pull requests e documentação de apoio.
- Revise o Markdown renderizado e proteja as evidências confidenciais antes de publicar.

## Resumo

- O GitHub Flavored Markdown permite formatar textos colaborativos em issues, pull requests e wikis.
- Títulos e listas facilitam a leitura dos relatórios e a execução das ações.
- A formatação de código distingue comandos e saídas literais das explicações.
- Tabelas são úteis para comparações concisas, enquanto evidências extensas ficam mais claras em prosa ou blocos cercados por crases.
- Visualize e sanitize o conteúdo antes que ele passe a fazer parte de um registro compartilhado.
