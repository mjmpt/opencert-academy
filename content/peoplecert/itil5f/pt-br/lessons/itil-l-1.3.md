---
id: itil-l-1.3
exam: itil5f
lang: pt-br
title: "Ofertas de serviço e interações de serviço"
summary: "Explique ofertas de serviço e as interações que conectam provedor, consumidor e parceiros."
---

## Cenário

Uma equipe de instalações e de TI apoia um serviço compartilhado de impressão e identidade para escritórios regionais. Os gerentes de escritório reclamam que os chamados ricocheteiam entre equipes, enquanto o fornecedor diz que seu contrato cobre apenas dispositivos. Os usuários vivenciam falha de login, contas bloqueadas e impressoras que falham na semana de folha de pagamento. O responsável pelo serviço precisa descrever a oferta em linguagem sobre a qual cada parte possa agir, mostrando quem provê o quê, quem consome o quê e onde cada passagem pode perder tempo ou responsabilidade.

## O que você precisa saber

### Uma oferta declara valor e limites

Uma oferta de serviço é o conjunto definido de capacidades e resultados disponibilizados a um consumidor, com limites explícitos. Uma declaração de oferta útil nomeia o consumidor, o resultado, as capacidades incluídas, as exclusões e as condições sob as quais o valor é realizado. Os limites importam porque um contrato apenas de dispositivos e um resultado de ambiente de trabalho são ofertas diferentes, com custos diferentes. A maioria das disputas sobre responsabilidade começa como linguagem vaga de oferta.

Escreva a oferta de forma que uma pessoa recém-chegada possa decidir se um pedido está dentro do escopo. Se dois leitores razoáveis chegarem a respostas opostas, o limite precisa de uma frase a mais, e não de outra reunião.

### Interações criam e consomem valor

O valor é realizado por meio de interações. O provedor oferece capacidades, o consumidor as aplica ao seu próprio trabalho e parceiros podem fornecer elementos intermediários. Cada interação pode adicionar clareza ou atrito: um formulário de pedido claro ajuda, uma redefinição repetida de senha perde confiança e um atraso silencioso do fornecedor quebra a cadeia. As interações de serviço incluem pedidos, incidentes, mudanças, aconselhamento e o próprio uso, então o registro do serviço deve mostrar o caminho que um usuário realmente percorre.

Mapeie as passagens, e não apenas o estado final. Chamados que ricocheteiam são uma falha de interação mesmo quando cada equipe individualmente executa bem a sua tarefa. A resposta certa repara a passagem ou nomeia o responsável por ela.

### Ofertas são empacotadas para uma necessidade do consumidor

Uma oferta de serviço é projetada em torno de uma necessidade do consumidor, e não em torno do catálogo interno do provedor. O empacotamento decide quais capacidades viajam juntas, quais são extras opcionais e quais o consumidor deve fornecer por conta própria. Um bom empacotamento mantém o resultado alcançável com um conjunto coerente de ações, bens e direitos de acesso. Um empacotamento ruim força os consumidores a montar o serviço a partir de fragmentos e depois culpar o provedor quando o resultado conjunto fica incompleto. Cenários de exame testam isso perguntando quem é responsável pelo resultado montado quando as partes vêm de vários fornecedores.

Julgue o empacotamento pela completude do resultado para o consumidor, e não pela aparência organizada do catálogo do provedor.

### Consumidor e provedor são papéis, não prédios

A mesma equipe pode ser provedora em uma direção e consumidora em outra. Um serviço de escritório consome serviços de rede e identidade enquanto provê resultados de ambiente de trabalho à equipe. Essa visão de papéis evita confusão quando equipes internas cobram, financiam ou dependem umas das outras. Os papéis também esclarecem quem pode aceitar risco, quem julga a experiência e quem deve ser consultado antes de uma mudança. Prédios e nomes de departamentos mudam; os papéis em uma interação específica continuam utilizáveis.

Em um cenário, fixe os papéis para aquela interação antes de julgar uma ação. O fornecedor é provedor para reparo de dispositivos e consumidor de credenciais de acesso ao mesmo tempo, e cada papel carrega deveres diferentes.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para a declaração da oferta compartilhada de ambiente de trabalho e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Rascunhe a declaração da oferta e o caminho de interação para o serviço compartilhado de ambiente de trabalho e depois teste-o contra a falha da semana de folha de pagamento.

1. Nomeie o grupo consumidor, o resultado e as condições mensais sob as quais o resultado mais importa.
2. Liste as capacidades incluídas e as duas exclusões mais disputadas em palavras claras.
3. Desenhe o caminho do pedido do usuário do escritório até a central de serviços, a equipe de identidade, a equipe de rede e o fornecedor.
4. Marque cada passagem com um responsável nomeado e a evidência que viaja com o chamado.
5. Reescreva um tipo de chamado que ricocheteia como um único caminho responsável, com um limite de tempo para escalonamento.
6. Publique a declaração onde solicitantes e fornecedores possam lê-la e vincule-a a partir do registro do serviço.

```text
offering: workplace sign in and printing for regional offices
consumer outcome: staff work without access delay
included: identity support, print repair, guided requests
excluded: personal device repair (separate offering)
handoff owner: service desk for user facing path
```

A declaração resolve a disputa com o fornecedor separando o reparo de dispositivos do resultado mais amplo de ambiente de trabalho. O responsável pela passagem é dono do caminho do usuário mesmo quando equipes especializadas executam o trabalho de reparo. Cenários de exame recompensam essa separação porque ela mostra onde fica a responsabilidade sem negar que parceiros executam trabalho real dentro do serviço.

| Elemento | Pergunta que ele responde | Falha quando falta |
|---|---|---|
| Limite da oferta | O que está incluído e excluído? | Disputas de escopo e chamados que ricocheteiam |
| Caminho de interação | Como o valor viaja? | Passagens perdem evidência e tempo |
| Visão de papéis | Quem provê e quem consome aqui? | A responsabilidade segue os prédios |

## Armadilhas comuns

- **Escrever uma oferta sem exclusões.** Tudo parece incluído, então toda falha vira culpa de outra pessoa.
- **Mapear caixas, mas não passagens.** As equipes podem parecer completas enquanto o caminho do usuário entre elas desmorona.
- **Tratar departamentos como papéis.** Uma equipe pode prover um serviço e consumir outro na mesma semana.
- **Permitir que o fornecedor defina o resultado do usuário.** Uma cláusula de dispositivo não cobre a experiência de login nem a pressão da folha de pagamento.
- **Manter a declaração em uma apresentação de slides.** Publique-a no registro do serviço, onde os solicitantes agem sobre ela.

## Foco do exame

- Declare consumidor, resultado, inclusões e exclusões antes de julgar questões de escopo.
- Siga o caminho de interação quando um cenário descreve chamados que ricocheteiam ou evidência perdida.
- Fixe os papéis de provedor e consumidor por interação, e não pelo organograma de departamentos.
- Escolha o responsável pela passagem em vez da equipe especializada mais próxima.

## Resumo

- A declaração da oferta compartilhada de ambiente de trabalho: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Uma oferta declara valor e limites**: Uma oferta de serviço é o conjunto definido de capacidades e resultados disponibilizados a um consumidor, com limites explícitos.
- **Interações criam e consomem valor**: O valor é realizado por meio de interações.
- **Ofertas são empacotadas para uma necessidade do consumidor**: Uma oferta de serviço é projetada em torno de uma necessidade do consumidor, e não em torno do catálogo interno do provedor.
- **Consumidor e provedor são papéis, não prédios**: A mesma equipe pode ser provedora em uma direção e consumidora em outra.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
