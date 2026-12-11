---
id: itil-l-3.3
exam: itil5f
lang: pt-br
title: "Atividades de adquirir e construir"
summary: "Explique adquirir e construir ofertas, incluindo escolhas de fazer, comprar e estabelecer parceria."
---

## Cenário

Um grupo de logística precisa substituir ferramentas de planejamento de rotas em vários depósitos. Um fabricante oferece um produto padrão com regras locais fracas, uma equipe interna propõe uma construção sob medida e um parceiro regional sugere adaptar sua plataforma para três depósitos. O financeiro vê três preços, as operações veem três perfis de risco e o patrocinador quer uma regra de decisão que pondere adequação ao resultado, custo total, velocidade, habilidades e custo de saída antes que alguém assine. O estágio do ciclo de vida é adquirir e construir, e o registro precisa provar a escolha.

## O que você precisa saber

### Adquirir ou construir é uma decisão de valor

As atividades de adquirir e construir criam ou obtêm os elementos da oferta necessários para o resultado: software, dispositivos, serviços de fornecedores, configuração, dados e documentação. A decisão compara adequação ao resultado, custo total ao longo da vida útil, tempo até o valor, risco, habilidades exigidas e capacidade de sair ou mudar depois. O preço da licença isolado engana porque suporte, integração, treinamento e custo de substituição frequentemente dominam. Cenários de exame escondem esses custos à vista de quem lê com cuidado.

Leia cada menção a custo como parte da decisão. Treinamento, integração e termos de saída pertencem ao lado do preço principal na tabela de comparação.

### Configuração protege a adequação padrão

Ao comprar um produto padrão, a configuração adapta configurações, fluxos de trabalho e dados às necessidades locais sem reescrever o núcleo. Personalização excessiva pode destruir caminhos de atualização e o valor do suporte do fornecedor. O registro de desenho deve declarar quais regras locais realmente importam, quais hábitos podem mudar e onde o produto deve permanecer padrão. Essa disciplina mantém decisões de aquisição econômicas em toda a frota.

Prefira configuração para variação local, a menos que uma regra legal ou crítica para o resultado exija mudança mais profunda. Opções que personalizam tudo geralmente sinalizam risco de custo e de suporte.

### Resultados da construção devem provar prontidão para a transição

O trabalho de construção produz mais do que um serviço configurado. Ele produz evidência de teste, pontos de monitoramento, procedimentos de implantação e reversão e documentação operacional dos quais a transição dependerá. Quando equipes de construção tratam esses artefatos como burocracia, a transição herda uma oferta não provada e descobre lacunas em produção. As atividades de adquirir e construir, portanto, carregam critérios explícitos de saída compartilhados com a transição, para que a prontidão seja demonstrada por artefatos em vez de afirmada em uma reunião.

Julgue a completude da construção pelos artefatos de transição: reversão testada, painéis, manuais de operação e prontidão de suporte, e não apenas listas de funcionalidades.

### O trabalho de construção precisa de operabilidade desde o início

Construir inclui codificação, configuração, teste, documentação, material de treinamento e prontidão operacional. Operabilidade significa que monitoramento, procedimentos de suporte, controle de acesso, backup e tratamento de falhas conhecidas existem antes da transição. Uma construção que não pode ser sustentada se torna um gerador de incidentes com data de lançamento. O pensamento de ciclo de vida, portanto, julga os resultados da construção pelo ônus operacional que eles criam, e não apenas pela completude de funcionalidades.

Pergunte o que a equipe de suporte recebe na transferência. Manuais de operação, medidas e equipe treinada são entregáveis da construção, e não detalhes posteriores da transição.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para a decisão de aquisição do planejamento de rotas e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Compare as três opções de planejamento de rotas usando um único registro de decisão em que financeiro e operações confiem.

1. Pontue cada opção frente às regras de resultado, incluindo diferenças entre depósitos e limites legais de direção.
2. Some o custo ao longo da vida esperada: licença ou construção, integração, treinamento, suporte e saída.
3. Teste a profundidade de personalização frente às consequências de atualização e suporte para o produto padrão.
4. Avalie as habilidades necessárias internamente e de parceiros, com ações de contratação ou treinamento precificadas.
5. Faça um piloto da opção líder em um depósito e meça resultado, experiência e carga de suporte.
6. Assine somente depois que prontidão de transição, operabilidade e termos de saída estiverem no mesmo registro.

```text
options: standard product, custom build, partner platform
cost span: licence/build, integration, training, support, exit
fit test: local rules, legal limits, depot variation
operability: monitoring, run books, trained support
decision proof: pilot outcome and support load
```

O registro substitui a comparação de preços por julgamento de ciclo de vida. A licença mais barata pode perder quando custos de integração e saída entram. A opção do parceiro ganha uma audiência justa porque a profundidade de adaptação e os termos de suporte são explícitos. As operações confiam mais na evidência do piloto do que em demonstrações do fabricante.

| Escolha | Força | Custo oculto a precificar |
|---|---|---|
| Adquirir padrão | Velocidade e suporte do fornecedor | Lacunas de adequação e termos de saída |
| Construir sob medida | Adequação exata às regras | Habilidades, suporte, cuidado de longo prazo |
| Adaptar com parceiro | Especialização local | Dependência e direitos de mudança |

## Armadilhas comuns

- **Comparar apenas o preço da licença.** O custo total ao longo da vida decide o valor, e não a primeira fatura.
- **Personalizar um produto padrão até destruí-lo.** Atualizações e suporte colapsam sob mudanças profundas.
- **Tratar construção como apenas código.** Entregáveis de operabilidade evitam surpresas na transição.
- **Pular o piloto.** A realidade do depósito expõe problemas de adequação que o material de vendas esconde.
- **Ignorar o custo de saída.** Termos de aprisionamento moldam toda negociação e substituição futuras.

## Foco do exame

- Compare opções de fazer, comprar e parceria quanto a adequação, custo total, risco, velocidade e saída.
- Precifique integração, treinamento, suporte e saída ao lado do custo principal.
- Proteja o valor do produto padrão por disciplina de configuração.
- Exija evidência de operabilidade antes da aprovação da transição.

## Resumo

- A decisão de aquisição do planejamento de rotas: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Adquirir ou construir é uma decisão de valor**: As atividades de adquirir e construir criam ou obtêm os elementos da oferta necessários para o resultado: software, dispositivos, serviços de fornecedores, configuração, dados e documentação.
- **Configuração protege a adequação padrão**: Ao comprar um produto padrão, a configuração adapta configurações, fluxos de trabalho e dados às necessidades locais sem reescrever o núcleo.
- **Resultados da construção devem provar prontidão para a transição**: O trabalho de construção produz mais do que um serviço configurado.
- **O trabalho de construção precisa de operabilidade desde o início**: Construir inclui codificação, configuração, teste, documentação, material de treinamento e prontidão operacional.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
