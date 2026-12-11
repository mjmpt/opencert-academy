---
id: itil-l-1.5b
exam: itil5f
lang: pt-br
title: "Clientes, usuários, patrocinadores e parceiros"
summary: "Distinga cliente, usuário, patrocinador e parceiro em decisões de relação de serviço."
---

## Cenário

Uma universidade introduz um serviço de computação para pesquisa usado por candidatos a doutorado, comprado por orçamentos de faculdades, patrocinado pelo vice-reitor adjunto e operado com um parceiro externo de nuvem. Uma mudança na cota de armazenamento agrada o patrocinador, enfurece usuários intensivos e viola uma cláusula de suporte do parceiro que ninguém leu em voz alta. O responsável pelo serviço precisa separar quem paga, quem usa, quem decide e quem fornece, porque a revisão do incidente continua misturando essas vozes em uma única reunião irritada sem nenhuma decisão responsável.

## O que você precisa saber

### Cliente, usuário e patrocinador desempenham papéis diferentes

O usuário consome o serviço diretamente e vivencia sua qualidade no nível da tarefa. O cliente é a organização ou grupo que seleciona e financia o serviço e julga o valor no nível do orçamento. O patrocinador defende o investimento e carrega a responsabilidade organizacional pela decisão de avançar. Uma pessoa pode ocupar os três papéis em um contexto pequeno, mas organizações grandes os separam, e cenários de exame exploram essa separação deliberadamente.

Pergunte de quem é o julgamento descrito no cenário. Uma reclamação de usuário sobre velocidade e uma preocupação de cliente sobre custo total podem ser ambas válidas enquanto apontam para ações diferentes.

### Parceiros e fornecedores apoiam sob termos diferentes

Um fornecedor fornece bens ou serviços sob um contrato com entregáveis definidos. Um parceiro trabalha em uma relação colaborativa mais próxima em direção a um resultado compartilhado, frequentemente com planejamento conjunto e risco compartilhado. A distinção afeta escalonamento, transparência e direitos de mudança. Tratar um parceiro como um fornecedor distante perde a resolução conjunta de problemas, enquanto tratar um fornecedor como parceiro pode criar compromissos que ninguém financiou.

Leia a linguagem contratual do cenário em busca de pistas. Entregáveis definidos e penalidades sinalizam termos de fornecedor. Objetivos conjuntos e planejamento compartilhado sinalizam termos de parceiro. A ação certa segue o tipo real de relação.

### A ênfase dos papéis muda ao longo do ciclo de vida

As mesmas pessoas ocupam papéis de patrocinador, cliente e usuário, mas a ênfase muda ao longo do tempo. Durante o investimento, o patrocinador e o cliente dominam as decisões sobre financiamento e requisitos. Durante a operação, os usuários dominam por meio da experiência, da adoção e do retorno. Parceiros e fornecedores ocupam suas próprias posições contratuais ao longo de todo o período. O gerenciamento de relacionamentos adapta seus fóruns e medidas à ênfase atual em vez de tratar a relação como fixa na data da assinatura.

Associe o papel dominante ao estágio do ciclo de vida. Questões de financiamento pertencem aos patrocinadores, questões de valor diário pertencem aos usuários.

### Influência de compra não é experiência de uso

Patrocinadores e clientes moldam demanda, financiamento e critérios de aceitação. Usuários moldam o valor por meio da prática diária e do retorno. Uma decisão que agrada o patrocinador enquanto quebra as tarefas dos usuários surgirá depois como gambiarras, compras paralelas ou baixa adoção. O gerenciamento de relacionamentos, portanto, coleta evidência dos dois níveis e torna as trocas explícitas quando elas entram em conflito, em vez de permitir que o financiador mais alto resolva questões de experiência.

Quando a satisfação do patrocinador e a experiência do usuário entram em conflito, procure a opção que apresenta ambas as medidas e atribui a troca ao responsável. Sobrepor os usuários silenciosamente acumula falha de adoção.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para o registro de partes interessadas em computação para pesquisa e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Prepare o registro de decisão das partes interessadas para a mudança na cota de armazenamento para que cada papel fale em sua própria capacidade.

1. Registre o impacto sobre os usuários em termos de tarefa, com grupos afetados e comportamento de gambiarra.
2. Registre o efeito de custo para o cliente e a justificativa do patrocinador em termos orçamentários.
3. Declare a cláusula do parceiro afetada pela mudança e o consentimento ou aviso que ela exige.
4. Atribua a decisão de troca ao responsável nomeado pelo serviço, com visibilidade do patrocinador.
5. Escolha a mitigação para os usuários antes da data da mudança, e não depois que as reclamações atingirem o pico.
6. Publique o registro para que revisões posteriores possam ver qual julgamento de papel conduziu a decisão.

```text
users: doctoral candidates, task impact listed
customer: faculties, cost effect listed
sponsor: deputy vice chancellor, rationale recorded
partner: cloud provider, clause checked
decision owner: research service owner
```

O registro impede a mistura de papéis durante uma revisão acalorada. A satisfação do patrocinador continua sendo evidência real, mas não pode cancelar a falha de tarefa do usuário pelo volume. Os termos do parceiro são lidos antes que os compromissos endureçam. O responsável agora pode fazer trocas abertamente e financiar a mitigação enquanto os usuários ainda confiam no serviço.

| Papel | Julga por | Direito de decisão típico |
|---|---|---|
| Usuário | Sucesso da tarefa e experiência | Relata, adota, contorna |
| Cliente | Valor do resultado frente ao custo | Seleciona e financia o serviço |
| Patrocinador | Adequação estratégica e responsabilidade | Defende o investimento |
| Parceiro | Termos do resultado conjunto | Consente sob termos de parceria |

## Armadilhas comuns

- **Permitir que quem paga fale pelos usuários.** Aprovação orçamentária não prova sucesso diário da tarefa.
- **Permitir que usuários definam sozinhos as trocas orçamentárias.** A experiência importa, mas as escolhas de financiamento pertencem aos papéis de cliente.
- **Ignorar cláusulas do parceiro.** Termos colaborativos ainda contêm regras vinculantes de aviso e consentimento.
- **Fundir patrocinador e responsável.** O patrocínio financia a decisão, enquanto o responsável pelo serviço carrega o risco operacional.
- **Ocultar conflitos.** Trocas não registradas retornam depois como falha de adoção e gasto paralelo.

## Foco do exame

- Separe usuário, cliente, patrocinador e fornecedor ou parceiro antes de ponderar a evidência.
- Associe cada julgamento do cenário ao papel autorizado a fazê-lo.
- Apresente explicitamente conflitos entre patrocinador e usuário e atribua o responsável pela troca.
- Verifique os termos de parceria ou de fornecedor antes de prometer datas de mudança.

## Resumo

- O registro de partes interessadas em computação para pesquisa: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Cliente, usuário e patrocinador desempenham papéis diferentes**: O usuário consome o serviço diretamente e vivencia sua qualidade no nível da tarefa.
- **Parceiros e fornecedores apoiam sob termos diferentes**: Um fornecedor fornece bens ou serviços sob um contrato com entregáveis definidos.
- **A ênfase dos papéis muda ao longo do ciclo de vida**: As mesmas pessoas ocupam papéis de patrocinador, cliente e usuário, mas a ênfase muda ao longo do tempo.
- **Influência de compra não é experiência de uso**: Patrocinadores e clientes moldam demanda, financiamento e critérios de aceitação.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
