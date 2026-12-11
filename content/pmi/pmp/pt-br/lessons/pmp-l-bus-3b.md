---
id: pmp-l-bus-3b
exam: pmp
lang: pt-br
title: "Gerenciar e controlar mudanças: comunicação e encerramento"
summary: "Comunique o status das mudanças, implemente mudanças aprovadas e atualize a documentação para refletir a realidade."
---

## Cenário

O comitê de mudanças da migração da biblioteca agora aprova mudanças semanalmente, mas as reclamações persistem. Os solicitantes não conseguem ver onde suas propostas estão. Um pedido rejeitado de integração de horários reaparece como uma promessa de corredor feita por um líder de equipe bem-intencionado. Mudanças aprovadas chegam ao fornecedor, mas o manual de operações ainda descreve o processo antigo, e os treinadores ensinam telas que não existem mais. O gerente de projeto precisa comunicar o status das mudanças visivelmente, implementar mudanças aprovadas por completo, incluindo documentação, e fechar o loop para que rejeitado signifique rejeitado e aprovado signifique construído, documentado e treinado.

## O que você precisa saber

### O status das mudanças é comunicado aos solicitantes pelo nome

**O status das mudanças é comunicado aos solicitantes pelo nome**: Comunicar o status de mudanças propostas significa que cada solicitante recebe um resultado datado: recebido, em análise, aprovado com condições, adiado com motivo e data de revisão, ou rejeitado com motivo. O projeto da biblioteca publica um boletim semanal de mudanças listando cada registro aberto, sua etapa e sua próxima data de decisão, enviado aos solicitantes e às equipes afetadas. A visibilidade mata promessas de corredor porque o status autorizado é mais fácil de encontrar que o rumor. Pedidos rejeitados recebem motivos respeitosos ligados à evidência de impacto, convidando à ressubmissão como candidatos da fase dois quando apropriado. Rejeições não comunicadas apodrecem em escopo sombra, em que as equipes silenciosamente constroem o que a governança recusou.

Julgue a comunicação se cada solicitante consegue declarar sua etapa de mudança e próxima data a partir do boletim.

### A implementação inclui documentação, treinamento e configuração

**A implementação inclui documentação, treinamento e configuração**: Implementar mudanças aprovadas cobre mais que código ou construção. Atualizações de documentação, revisões de material de treinamento, baselines de configuração e procedimentos de suporte todos carregam a mudança, ou o projeto entrega um novo sistema embrulhado em instruções antigas. O caso da biblioteca falhou exatamente aí: as telas mudaram, manual e treinamento ficaram para trás. A lista de verificação de implementação por mudança nomeia cada artefato a atualizar, com um dono e verificação. A verificação combina testes de entrega com inspeção de documentação, para que uma mudança não possa fechar enquanto treinadores ensinam telas substituídas. A implementação completa é o que torna as mudanças aprovadas reais nas mãos dos usuários em vez de reais apenas nos registros do projeto.

Julgue a implementação se atualizações de documentação, treinamento e configuração fecham junto com a entrega técnica.

### A documentação reflete as mudanças sob controle de versão

**A documentação reflete as mudanças sob controle de versão**: Atualizar a documentação do projeto para refletir mudanças significa que os documentos de baseline, planos e manuais carregam a nova realidade, com incrementos de versão e referências de mudança. CR-014 aparece no histórico de versões do cronograma, na variação sete do contrato, na versão três do material de treinamento e no apêndice do manual de operações. A disciplina de versões permite a qualquer leitor responder o que mudou, quando e sob qual autoridade. Ela também protege o projeto na aceitação, porque o escopo entregue remonta a mudanças aprovadas em vez de a memória. Documentação que fica para trás da implementação não é um atraso menor; é uma segunda verdade divergente do projeto que as operações acabarão seguindo para o erro.

Julgue a documentação se artefatos alterados citam o registro de mudança e a versão atual em todo lugar onde os usuários procuram.

### O encerramento de mudanças audita a cadeia inteira

**O encerramento de mudanças audita a cadeia inteira**: Encerrar uma mudança audita a cadeia de ponta a ponta: registrada na chegada, analisada, decidida pelo nível certo, comunicada, implementada por completo, documentada e verificada. A auditoria trimestral da biblioteca amostra registros encerrados e encontra atraso de treinamento em duas mudanças, o que vira uma correção de processo adicionando verificação de treinamento à lista de encerramento. A auditoria também procura escopo sombra: trabalho entregue sem registro de mudança, a promessa de corredor feita carne. A disciplina de encerramento importa à medida que os fins de fase se aproximam, quando a pressão para contrabandear acréscimos antes do encerramento atinge o pico. O encerramento auditado é o que permite ao projeto alegar seu escopo final honestamente na entrega, mudança por mudança, até aprovação ou rejeição.

Julgue o encerramento por auditorias amostradas da cadeia, com escopo sombra explicitamente procurado e relatado.

A verificação precisa de uma observação nova, e não de uma lembrança da ação recém executada. Reabra o registro do boletim de mudanças e dos achados da auditoria de encerramento e compare o valor anterior, a decisão tomada e o valor posterior nos mesmos campos. Confira também a persistência, e não apenas o resultado imediato: um acordo guardado no lugar errado, uma data revisada que nunca chegou ao cronograma compartilhado ou uma nota de parte interessada arquivada no grupo errado passam em uma olhada rápida e falham na revisão seguinte. Olhe também para os vizinhos ao lado. Se um plano mudou, confirme que o registro, o backlog ou a lista de comunicação relacionados ainda apontam para a versão atual. Registre a fonte exata consultada, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você reconstrua o raciocínio. Esse hábito transforma uma resposta plausível em evidência, e evidência é o que as opções de cenário recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo declarado, à restrição e ao momento no ciclo de vida do projeto.

## Como funciona na prática

Feche as lacunas de comunicação e documentação no controle de mudanças da migração da biblioteca.

1. Publique um boletim semanal de mudanças, com etapa, data de decisão e resultado por solicitante.
2. Dê a todo pedido rejeitado uma resposta fundamentada e datada, com qualquer rota de fase dois declarada.
3. Adicione atualizações de documentação, treinamento e configuração a toda lista de verificação de implementação de mudanças.
4. Verifique a implementação testando a entrega e inspecionando artefatos atualizados antes do encerramento.
5. Versione todos os documentos atualizados, com referências de mudança em cronograma, contrato, manual e treinamento.
6. Audite mudanças encerradas trimestralmente de ponta a ponta, incluindo uma busca por escopo sombra não registrado.

```text
change bulletin (extract, week 34)
CR-014 exam reporting reduced slice: approved, delivery week 37, training v3 issued
CR-016 timetable historical load: deferred to phase 2 candidate, review month 2
CR-017 corridor promise item: no record found, returned to log by manager
closure audit: 2 changes lagged training, checklist fix applied
```

O boletim torna o status encontrável mais rápido que o rumor, que é o teste operacional da comunicação. A promessa de corredor é nomeada e devolvida à governança sem teatro, ensinando à equipe onde o escopo vive. A verificação de treinamento entra na lista de encerramento depois que a auditoria encontra o atraso, mostrando o sistema de controle melhorando a si mesmo. Cada mudança aprovada agora pousa como construída, documentada e ensinada, que é a única forma que os usuários experimentam.

| Etapa da mudança | Público informado | Artefato atualizado |
|---|---|---|
| Aprovada | Solicitante e equipes | Cronograma, contrato, manual |
| Adiada | Solicitante com motivo | Lista de candidatos da fase 2 |
| Implementada | Treinadores e suporte | Baselines de treinamento e configuração |

## Armadilhas comuns

- **Filas silenciosas.** Solicitantes adivinhando status constroem escopo sombra em torno de propostas sem resposta.
- **Promessas de corredor honradas informalmente.** Escopo verbal ignora por completo análise de impacto e financiamento.
- **Código sem documentação.** Usuários seguindo manuais antigos convertem entrega nova em erro operacional.
- **Atraso de documentação tolerado.** Verdades divergentes garantem que alguém acabará operando a versão errada.
- **Encerramento sem auditoria.** Cadeias não amostradas escondem atraso de treinamento e escopo sombra até a entrega.

## Foco do exame

- Comunique etapa, resultado e próxima data a cada solicitante semanalmente.
- Implemente mudanças por completo: entrega, documentação, treinamento e configuração juntos.
- Versione documentos atualizados, com referências de mudança rastreáveis pelos usuários.
- Audite a cadeia completa no encerramento, caçando escopo sombra explicitamente.

## Resumo

- O status das mudanças é comunicado aos solicitantes pelo nome: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- A implementação inclui documentação, treinamento e configuração: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- A documentação reflete as mudanças sob controle de versão: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- O encerramento de mudanças audita a cadeia inteira: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Trabalhe o boletim de mudanças e os achados da auditoria de encerramento em uma ordem fixa: observe, decida com as pessoas certas, registre e depois verifique com uma leitura nova.
- Escolha a opção que protege o objetivo do projeto e as pessoas que precisam usar o resultado, e não a opção que apenas parece ativa.
